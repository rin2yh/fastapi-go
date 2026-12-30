//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p10"
	"unsafe"
)

func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66500)
	a = m.M
	return 0
}
func Fn10224(m *base.Module, l0 int32) int32 {
	a := m.M
	var dI, Nb, b, Nc, m5, Nd, Ne, Nf, m6, m7, dJ, ay, m8, m9, na, nb int32
	var nc, nd, ei, Ng, Nh, Ni, Nj, ej, ek, ne, Nk, el, Nl, em, Nm, nf int32
	var en, ng, nh, eo, ni, nj, ep, G, bo, nk, nl, eq, Nn, No, bg, dK int32
	var aZ, Np, Nq, nm, nn, Nr, no, np, er, bp, Ns, Nt, es, dL, et, eu int32
	var dM, dN, ev, dO, ew, ex, Nu, Nv, nq, nr, dP, Nw, dQ, ns, nt, Nx int32
	var nu, nv, Ny, bq, nw, Nz, nx, NA, ny, NB, nz, NC, nA, nB, nC, ey int32
	var br, ND, NE, NF, nD, NG, nE, NH, nF, NI, nG, NJ, nH, dR, NK, NL int32
	var nI, bs, nJ, nK, nL, nM, NM, NN, nN, NO, NP, NQ, NR, nO, ez, NS int32
	var NT, NU, NV, eA, NW, NX, nP, nQ, NY, NZ, nR, N0, nS, N1, nT, N2 int32
	var N3, nU, dS, N4, N5, N6, nV, N7, nW, H, N8, dT, nX, N9, Oa, eB int32
	var nY, nZ, Ob, Oc, Od, eC, n0, n1, bt, n2, Oe, Of, eD, n3, n4, Og int32
	var Oh, Oi, eE, n5, n6, bu, n7, Oj, Ok, eF, n8, n9, Ol, Om, On, eG int32
	var oa, ob, bv, oc, Oo, Op, eH, od, oe, Oq, Or, Os, eI, of, og, bw int32
	var oh, Ot, Ou, eJ, oi, oj, Ov, Ow, Ox, eK, ok, ol, bx, om, Oy, Oz int32
	var eL, dU, on, OA, OB, OC, eM, oo, op, eN, oq, OD, by, eO, OE, eP int32
	var eQ, OF, or, eR, os, OG, OH, OI, eS, ot, ou, ov, eT, ow, ox, oy int32
	var dV, OJ, OK, OL, eU, OM, oz, oA, eV, ON, OO, OP, oB, OQ, OR, eW int32
	var OS, OT, OU, OV, OW, eX, oC, oD, oE, oF, eY, oG, oH, oI, eZ, OX int32
	var OY, e0, OZ, oJ, oK, oL, O0, O1, oM, O2, O3, e1, O4, O5, O6, O7 int32
	var O8, e2, oN, oO, oP, oQ, oR, e3, oS, oT, bz, e4, oU, O9, Pa, e5 int32
	var oV, oW, Pb, Pc, Pd, e6, oX, oY, e7, bA, Pe, Pf, Pg, Ph, e8, Pi int32
	var oZ, o0, dW, Pj, Pk, Pl, Pm, o1, Pn, Po, e9, Pp, Pq, Pr, Ps, Pt int32
	var fa, o2, o3, o4, o5, fb, o6, o7, fc, fd, Pu, Pv, Pw, Px, Py, Pz int32
	var bB, PA, o8, PB, o9, PC, PD, fe, ff, pa, pb, fg, pc, pd, pe, pf int32
	var PE, PF, PG, PH, PI, PJ, PK, pg, fh, ph, pi, fi, PL, PM, PN, pj int32
	var bh, pk, fj, pl, pm, fk, pn, PO, PP, PQ, PR, fl, po, pp, fm, fn int32
	var dX, pq, pr, PS, PT, PU, ps, pt, PV, PW, PX, PY, pu, dY, PZ, P0 int32
	var P1, P2, bC, P3, P4, P5, P6, fo, P7, P8, fp, pv, fq, pw, px, fr int32
	var py, P9, Qa, Qb, Qc, fs, pz, pA, pB, ft, pC, bi, bD, pD, Qd, Qe int32
	var Qf, pE, pF, Qg, Qh, Qi, Qj, pG, fu, Qk, Ql, Qm, Qn, bE, Qo, Qp int32
	var Qq, Qr, fv, Qs, Qt, fw, pH, fx, pI, pJ, fy, pK, Qu, Qv, Qw, Qx int32
	var fz, pL, pM, pN, Qy, Qz, fA, QA, QB, pO, fB, pP, pQ, fC, pR, QC int32
	var QD, QE, QF, fD, pS, pT, pU, QG, QH, bF, pV, pW, pX, QI, pY, QJ int32
	var QK, pZ, p0, fE, p1, p2, p3, QL, QM, fF, QN, QO, p4, bG, p5, fG int32
	var p6, p7, fH, p8, QP, QQ, QR, QS, fI, p9, qa, fJ, QT, QU, bH, qb int32
	var qc, qd, qe, QV, qf, QW, QX, qg, qh, fK, qi, qj, qk, QY, QZ, fL int32
	var Q0, Q1, ql, fM, qm, qn, fN, qo, Q2, Q3, Q4, Q5, fO, qp, qq, qr int32
	var Q6, Q7, bI, qs, qt, qu, Q8, qv, Q9, Ra, qw, qx, fP, qy, qz, qA int32
	var Rb, Rc, fQ, Rd, Re, qB, bJ, qC, fR, qD, qE, fS, qF, Rf, Rg, Rh int32
	var Ri, fT, qG, qH, fU, Rj, Rk, bK, qI, qJ, qK, qL, Rl, qM, Rm, Rn int32
	var qN, qO, fV, qP, qQ, qR, Ro, Rp, fW, Rq, Rr, qS, fX, qT, qU, fY int32
	var qV, Rs, Rt, Ru, Rv, fZ, qW, qX, qY, Rw, Rx, bL, qZ, q0, q1, Ry int32
	var q2, Rz, RA, q3, q4, f0, q5, q6, q7, RB, RC, f1, RD, RE, q8, bM int32
	var q9, f2, ra, rb, f3, rc, RF, RG, RH, RI, f4, rd, re, f5, RJ, RK int32
	var bN, rf, rg, rh, ri, RL, rj, RM, RN, rk, rl, f6, rm, rn, ro, RO int32
	var RP, f7, RQ, RR, rp, f8, rq, rr, f9, rs, RS, RT, RU, RV, ga, rt int32
	var ru, rv, RW, RX, bO, rw, rx, ry, RY, rz, RZ, R0, rA, rB, gb, rC int32
	var rD, rE, R1, R2, gc, R3, R4, rF, bP, rG, gd, rH, rI, ge, rJ, R5 int32
	var R6, R7, R8, gf, rK, rL, gg, R9, Sa, bQ, rM, rN, rO, rP, Sb, rQ int32
	var Sc, Sd, rR, rS, gh, rT, rU, rV, Se, Sf, gi, Sg, Sh, rW, gj, rX int32
	var rY, gk, rZ, Si, Sj, Sk, Sl, gl, r0, r1, r2, Sm, Sn, bR, r3, r4 int32
	var r5, So, r6, Sp, Sq, r7, r8, gm, r9, sa, sb, Sr, Ss, gn, St, Su int32
	var sc, bS, sd, gp, se, sf, gq, sg, Sv, Sw, Sx, Sy, gr, sh, si, gs int32
	var Sz, SA, bT, sj, sk, sl, sm, SB, sn, SC, SD, so, sp, gt, sq, sr int32
	var ss, SE, SF, gu, SG, SH, st, gv, su, sv, gw, sw, SI, SJ, SK, SL int32
	var gx, sx, sy, sz, SM, SN, bU, sA, sB, sC, SO, sD, SP, SQ, sE, sF int32
	var gy, sG, sH, sI, SR, SS, gz, ST, SU, sJ, a0, sK, gA, sL, sM, gB int32
	var sN, SV, SW, SX, SY, gC, sO, sP, gD, SZ, S0, bV, sQ, sR, sS, sT int32
	var S1, sU, S2, S3, sV, sW, gE, sX, sY, gF, gG, gH, sZ, s0, S4, S5 int32
	var S6, s1, dZ, S7, S8, S9, Ta, bW, Tb, Tc, Td, Te, gI, Tf, Tg, gJ int32
	var s2, gK, s3, s4, gL, s5, Th, Ti, Tj, Tk, gM, s6, s7, s8, Tl, Tm int32
	var gN, Tn, To, s9, bX, ta, gO, tb, tc, gP, td, Tp, Tq, Tr, Ts, gQ int32
	var te, tf, gR, Tt, Tu, bY, tg, th, ti, tj, Tv, tk, Tw, Tx, tl, tm int32
	var gS, tn, to, tp, Ty, Tz, gT, TA, TB, tq, gU, tr, ts, gV, tt, TC int32
	var TD, TE, TF, gW, tu, tv, tw, TG, TH, bZ, tx, ty, tz, TI, tA, TJ int32
	var TK, tB, tC, gX, tD, tE, tF, TL, TM, gY, TN, TO, tG, b0, tH, gZ int32
	var tI, tJ, g0, tK, TP, TQ, TR, TS, g1, tL, tM, g2, TT, TU, b1, tN int32
	var tO, tP, tQ, TV, tR, TW, TX, tS, tT, g3, tU, tV, tW, TY, TZ, g4 int32
	var T1, T2, tX, g5, tY, tZ, g6, t0, T3, T4, T5, T6, g7, t1, t2, t3 int32
	var T7, T8, b2, t4, t5, t6, T9, t7, Ua, Ub, t8, t9, g8, ua, ub, uc int32
	var Uc, Ud, g9, Ue, Uf, ud, b3, ue, ha, uf, ug, hb, uh, Ug, Uh, Ui int32
	var Uj, hc, ui, uj, hd, Uk, Ul, b4, uk, ul, um, un, Um, uo, Un, Uo int32
	var up, uq, he, ur, us, ut, Up, Uq, hf, Ur, Us, uu, hg, uv, uw, hh int32
	var ux, Ut, Uu, Uv, Uw, hi, uy, uz, uA, Ux, Uy, b5, uB, uC, uD, Uz int32
	var uE, UA, UB, uF, uG, hj, uH, uI, uJ, UC, UD, hk, UE, UF, uK, b6 int32
	var uL, hl, uM, uN, hm, uO, UG, UH, UI, UJ, hn, uP, uQ, ho, UK, UL int32
	var b7, uR, uS, uT, uU, UM, uV, UN, UO, uW, uX, hp, uY, uZ, u0, UP int32
	var UQ, hq, UR, US, u1, hr, u2, u3, hs, u4, UT, UU, UV, UW, ht, u5 int32
	var u6, u7, UX, UY, b8, u8, u9, va, UZ, vb, U0, U1, vc, vd, hu, ve int32
	var vf, vg, U2, U3, hv, U4, U5, vh, b9, vi, hw, vj, vk, hx, vl, U6 int32
	var U7, U8, U9, hy, vm, vn, hz, Va, Vb, ca, vo, vp, vq, vr, Vc, vs int32
	var Vd, Ve, vt, vu, hA, vv, vw, vx, Vf, Vg, hB, Vh, Vi, vy, hC, vz int32
	var vA, hD, vB, Vj, Vk, Vl, Vm, hE, vC, vD, vE, Vn, Vo, cb, vF, vG int32
	var vH, Vp, vI, Vq, Vr, vJ, vK, hF, vL, vM, vN, Vs, Vt, hG, Vu, Vv int32
	var vO, cc, vP, hH, vQ, vR, hI, vS, Vw, Vx, Vy, Vz, hJ, vT, vU, hK int32
	var VA, VB, cd, vV, vW, vX, vY, VC, vZ, VD, VE, v0, v1, hL, v2, v3 int32
	var v4, VF, VG, hM, VH, VI, v5, hN, v6, v7, hO, v8, VJ, VK, VL, VM int32
	var hP, v9, wa, wb, VN, VO, ce, wc, wd, we, VP, wf, VQ, VR, wg, wh int32
	var hQ, wi, wj, wk, VS, VT, hR, VU, VV, wl, cf, wm, hS, wn, wo, hT int32
	var wp, VW, VX, VY, VZ, hU, wq, wr, hV, V0, V1, cg, ws, wt, wu, wv int32
	var V2, ww, V3, V4, wx, wy, hW, wz, wA, wB, V5, V6, hX, V7, V8, wC int32
	var hY, wD, wE, hZ, wF, V9, Wa, Wb, Wc, h0, wG, wH, wI, Wd, We, ch int32
	var wJ, wK, wL, Wf, wM, Wg, Wh, wN, wO, h1, wP, wQ, wR, Wi, Wj, h2 int32
	var Wk, Wl, wS, ci, wT, h3, wU, wV, h4, wW, Wm, Wn, Wo, Wp, h5, wX int32
	var wY, h6, Wq, Wr, cj, wZ, w0, w1, w2, Ws, w3, Wt, Wu, w4, w5, h7 int32
	var w6, w7, w8, Wv, Ww, h8, Wx, Wy, w9, h9, xa, xb, ia, xc, Wz, WA int32
	var WB, WC, ib, xd, xe, xf, WD, WE, az, ic, WF, WG, WH, WI, xg, xh int32
	var WJ, d0, xi, xj, xk, xl, id, xm, d1, d2, xn, WK, WL, WM, xo, ie int32
	var WN, WO, WP, WQ, ck, WR, WS, WT, WU, ig, WV, WW, ih, xp, ii, xq int32
	var xr, cl, xs, WX, WY, WZ, W0, ij, xt, xu, xv, W1, W2, ik, W3, W4 int32
	var xw, il, xx, xy, im, xz, W5, W6, W7, W8, in, xA, xB, xC, xD, xE int32
	var cm, xF, W9, Xa, cn, xG, xH, xI, Xb, xJ, Xc, Xd, xK, xL, io, xM int32
	var xN, xO, Xe, Xf, ip, Xg, Xh, xP, co, xQ, iq, xR, xS, ir, xT, Xi int32
	var Xj, Xk, Xl, is, xU, xV, it, Xm, Xn, cp, xW, xX, xY, xZ, Xo, x0 int32
	var Xp, Xq, x1, x2, iu, x3, x4, iv, Xr, Xs, cq, Xt, x5, Xu, x6, Xv int32
	var Xw, iw, ix, x7, x8, iy, Xx, cr, Xy, Xz, XA, x9, iz, ya, yb, iA int32
	var XB, XC, cs, XD, yc, XE, yd, XF, XG, iB, iC, ye, yf, iD, XH, XI int32
	var ct, XJ, yg, XK, yh, XL, XM, a1, iE, yi, yj, yk, XN, yl, iF, ym int32
	var yn, yo, yp, yq, yr, XO, XP, XQ, XR, iG, ys, yt, yu, iH, yv, d3 int32
	var yw, XS, XT, XU, yx, iI, XV, XW, XX, XY, cu, XZ, X0, X1, X2, aA int32
	var X3, iJ, yy, iK, yz, yA, yB, yC, X4, X5, X6, yD, yE, X7, X8, aB int32
	var X9, yF, Ya, yG, Yb, Yc, iL, yH, yI, yJ, yK, Yd, Ye, Yf, Yg, iM int32
	var yL, yM, yN, iN, yO, d4, yP, Yh, Yi, Yj, yQ, iO, Yk, Yl, Ym, Yn int32
	var cv, Yo, Yp, Yq, Yr, aC, Ys, iP, yR, iQ, yS, yT, yU, yV, Yt, Yu int32
	var Yv, yW, yX, yY, yZ, Yw, Yx, aD, y0, y1, y2, Yy, y3, Yz, YA, y4 int32
	var y5, y6, c, YB, YC, cw, YD, y7, YE, y8, YF, YG, iR, iS, y9, za int32
	var zb, YH, YI, cx, YJ, zc, YK, zd, YL, YM, Z, iT, ze, zf, zg, YN int32
	var zh, YO, zi, YP, YQ, iU, zj, zk, zl, A, YR, YS, YT, iV, zm, zn int32
	var zo, iW, zp, zq, zr, YU, YV, cy, YW, zs, YX, zt, YY, YZ, iX, iY int32
	var zu, zv, iZ, Y0, Y1, cz, Y2, zw, Y3, zx, Y4, Y5, aa, i0, zy, zz int32
	var zA, Y6, zB, Y7, zC, Y8, Y9, i1, zD, zE, zF, Za, Zb, Zc, i2, zG int32
	var zH, zI, i3, zJ, zK, zL, Zd, Ze, cA, Zf, zM, Zg, zN, Zh, Zi, i4 int32
	var i5, zO, zP, i6, Zj, Zk, cB, Zl, zQ, Zm, zR, Zn, Zo, ab, i7, zS int32
	var zT, zU, Zp, zV, Zq, zW, Zr, Zs, i8, zX, zY, zZ, Zt, Zu, Zv, i9 int32
	var z0, z1, z2, ja, z3, z4, z5, Zw, Zx, cC, Zy, z6, Zz, z7, ZA, ZB int32
	var jb, jc, z8, z9, jd, ZC, ZD, cD, ZE, Aa, ZF, Ab, ZG, ZH, ac, je int32
	var Ac, Ad, Ae, ZI, Af, ZJ, Ag, ZK, ZL, jf, Ah, Ai, Aj, ZM, ZN, ZO int32
	var jg, Ak, Al, Am, jh, An, Ao, Ap, ZP, ZQ, cE, ZR, Aq, ZS, Ar, ZT int32
	var ZU, ji, jj, As, At, jk, ZV, ZW, cF, ZX, Au, ZY, Av, ZZ, Z0, ad int32
	var jl, Aw, Ax, Ay, Z1, Az, Z2, AA, Z3, Z4, jm, AB, AC, AD, Z5, Z6 int32
	var Z7, jn, AE, AF, AG, jo, AH, AI, AJ, Z8, Z9, cG, aaa, AK, aab, AL int32
	var aac, aad, jp, jq, AM, AN, jr, aae, aaf, cH, aag, AO, aah, AP, aai, aaj int32
	var ae, js, AQ, AR, AS, aak, AT, aal, AU, aam, aan, jt, AV, AW, AX, aao int32
	var aap, aaq, ju, AY, AZ, A0, jv, A1, A2, A3, aar, aas, cI, aat, A4, aau int32
	var A5, aav, aaw, jw, jx, A6, A7, jy, aax, aay, cJ, aaz, A8, aaA, A9, aaB int32
	var aaC, af, jz, Ba, Bb, Bc, aaD, Bd, aaE, Be, aaF, aaG, jA, Bf, Bg, Bh int32
	var aaH, aaI, aaJ, jB, Bi, Bj, Bk, jC, Bl, Bm, Bn, aaK, aaL, cK, aaM, Bo int32
	var aaN, Bp, aaO, aaP, jD, jE, Bq, Br, jF, aaQ, aaR, cL, aaS, Bs, aaT, Bt int32
	var aaU, aaV, ag, jG, Bu, Bv, Bw, aaW, Bx, aaX, By, aaY, aaZ, jH, Bz, BA int32
	var BB, aa0, aa1, aa2, jI, BC, BD, BE, jJ, BF, BG, BH, aa3, aa4, cM, aa5 int32
	var BI, aa6, BJ, aa7, aa8, jK, jL, BK, BL, jM, aa9, aba, cN, abb, BM, abc int32
	var BN, abd, abe, ah, jN, BO, BP, BQ, abf, BR, abg, BS, abh, abi, jO, BT int32
	var BU, BV, abj, abk, abl, jP, BW, BX, BY, jQ, BZ, B0, B1, abm, abn, cO int32
	var abo, B2, abp, B3, abq, abr, jR, jS, B4, B5, jT, abs, abt, cP, abu, B6 int32
	var abv, B7, abw, abx, ai, jU, B8, B9, Ca, aby, Cb, abz, Cc, abA, abB, jV int32
	var Cd, Ce, Cf, abC, abD, abE, jW, Cg, Ch, Ci, jX, Cj, Ck, Cl, abF, abG int32
	var cQ, abH, Cm, abI, Cn, abJ, abK, jY, jZ, Co, Cp, j0, abL, abM, cR, abN int32
	var Cq, abO, Cr, abP, abQ, aj, j1, Cs, Ct, Cu, abR, Cv, abS, Cw, abT, abU int32
	var j2, Cx, Cy, Cz, abV, abW, abX, j3, CA, CB, CC, j4, CD, CE, CF, abY int32
	var abZ, cS, ab0, CG, ab1, CH, ab2, ab3, j5, j6, CI, CJ, j7, ab4, ab5, cT int32
	var ab6, CK, ab7, CL, ab8, ab9, ak, j8, CM, CN, CO, aca, CP, acb, CQ, acc int32
	var acd, j9, CR, CS, CT, ace, acf, acg, ka, CU, CV, CW, kb, CX, CY, CZ int32
	var ach, aci, cU, acj, C0, ack, C1, acl, acm, kc, kd, C2, C3, ke, acn, aco int32
	var cV, acp, C4, acq, C5, acr, acs, al, kf, C6, C7, C8, act, C9, acu, Da int32
	var acv, acw, kg, Db, Dc, Dd, acx, acy, acz, kh, De, Df, Dg, ki, Dh, Di int32
	var Dj, acA, acB, cW, acC, Dk, acD, Dl, acE, acF, kj, kk, Dm, Dn, kl, acG int32
	var acH, cX, acI, Do, acJ, Dp, acK, acL, am, km, Dq, Dr, Ds, acM, Dt, acN int32
	var Du, acO, acP, kn, Dv, Dw, Dx, acQ, acR, acS, ko, Dy, Dz, DA, kp, DB int32
	var DC, DD, acT, acU, cY, acV, DE, acW, DF, acX, acY, kq, kr, DG, DH, ks int32
	var acZ, ac0, cZ, ac1, DI, ac2, DJ, ac3, ac4, an, kt, DK, DL, DM, ac5, DN int32
	var ac6, DO, ac7, ac8, ku, DP, DQ, DR, ac9, ada, adb, kv, DS, DT, DU, kw int32
	var DV, DW, DX, adc, add, c0, ade, DY, adf, DZ, adg, adh, kx, ky, D0, D1 int32
	var kz, adi, adj, c1, adk, D2, adl, D3, adm, adn, ao, kA, D4, D5, D6, ado int32
	var D7, adp, D8, adq, adr, kB, D9, Ea, Eb, ads, adt, adu, kC, Ec, Ed, Ee int32
	var kD, Ef, Eg, Eh, adv, adw, c2, adx, Ei, ady, Ej, adz, adA, kE, kF, Ek int32
	var El, kG, adB, adC, c3, adD, Em, adE, En, adF, adG, ap, kH, Eo, Ep, Eq int32
	var adH, Er, adI, Es, adJ, adK, kI, Et, Eu, Ev, adL, adM, adN, kJ, Ew, Ex int32
	var Ey, kK, Ez, EA, EB, adO, adP, c4, adQ, EC, adR, ED, adS, adT, kL, kM int32
	var EE, EF, kN, adU, adV, c5, adW, EG, adX, EH, adY, adZ, aq, kO, EI, EJ int32
	var EK, ad0, EL, ad1, EM, ad2, ad3, kP, EN, EO, EP, ad4, ad5, ad6, kQ, EQ int32
	var ER, ES, kR, ET, EU, ad7, ad8, c6, ad9, EV, aea, EW, aeb, aec, kS, kT int32
	var EX, kU, EY, EZ, E0, aed, aee, aef, kV, E1, E2, E3, aeg, aeh, c7, aei int32
	var E4, aej, E5, aek, ael, kW, kX, E6, E7, kY, aem, aen, aeo, kZ, E8, E9 int32
	var k0, aep, aeq, c8, aer, Fa, aes, Fb, aet, aeu, k1, k2, Fc, Fd, k3, aev int32
	var aew, c9, aex, Fe, aey, Ff, aez, aeA, a2, O, Fg, Fh, k4, Fi, Fj, Fk int32
	var aeB, aeC, k5, Fl, Fm, Fn, Fo, aeD, aeE, aE, aeF, Fp, aeG, Fq, aeH, aeI int32
	var k6, Fr, Fs, aeJ, aeK, aeL, k7, Ft, Fu, aeM, aeN, da, aeO, Fv, aeP, Fw int32
	var aeQ, aeR, a3, k8, Fx, Fy, Fz, aeS, aeT, FA, FB, aeU, aeV, aF, aeW, FC int32
	var aeX, FD, aeY, aeZ, k9, FE, FF, ae0, ae1, aG, ae2, FG, ae3, FH, ae4, ae5 int32
	var la, FI, FJ, ae6, FK, lb, ae7, FL, ae8, ae9, a4, db, FM, lc, FN, FO int32
	var FP, afa, afb, ld, FQ, FR, FS, FT, afc, afd, aH, afe, FU, aff, FV, afg int32
	var afh, le, FW, FX, afi, afj, aI, afk, FY, afl, FZ, afm, afn, lf, F0, F1 int32
	var afo, F2, lg, afp, F3, afq, afr, a5, dc, F4, lh, F5, F6, F7, afs, aft int32
	var li, F8, F9, Ga, Gb, afu, afv, aJ, afw, Gc, afx, Gd, afy, afz, lj, Ge int32
	var Gf, afA, afB, aK, afC, Gg, afD, Gh, afE, afF, lk, Gi, Gj, afG, Gk, ll int32
	var afH, Gl, afI, afJ, a6, dd, Gm, lm, Gn, Go, Gp, afK, afL, ln, Gq, Gr int32
	var Gs, Gt, afM, afN, aL, afO, Gu, afP, Gv, afQ, afR, lo, Gw, Gx, afS, afT int32
	var aM, afU, Gy, afV, Gz, afW, afX, lp, GA, GB, afY, GC, lq, afZ, GD, af0 int32
	var af1, a7, a8, GE, lr, GF, GG, GH, af2, af3, ls, GI, GJ, GK, GL, af4 int32
	var af5, aN, af6, GM, af7, GN, af8, af9, lt, GO, GP, aga, agb, agc, lu, GQ int32
	var GR, GS, agd, age, de, agf, GT, agg, GU, agh, agi, ar, lv, GV, GW, agj int32
	var agk, df, agl, GX, agm, GY, agn, ago, lw, lx, GZ, G2, Ha, agp, agq, Hb int32
	var Hc, ly, Hd, He, Hf, agr, ags, dg, agt, Hg, agu, Hh, agv, agw, as, lz int32
	var Hi, Hj, Hk, agx, agy, dh, agz, Hl, agA, Hm, agB, agC, lA, d5, Hn, Ho int32
	var lB, Hp, Hq, Hr, agD, agE, Hs, Ht, lC, Hu, Hv, Hw, agF, agG, di, agH int32
	var Hx, agI, Hy, agJ, agK, at, lD, Hz, HA, agL, agM, dj, agN, HB, agO, HC int32
	var agP, agQ, lE, lF, HD, HE, HF, agR, agS, HG, HH, lG, HI, HJ, HK, agT int32
	var agU, dk, agV, HL, agW, HM, agX, agY, au, lH, HN, HO, HP, agZ, ag0, dl int32
	var ag1, HQ, ag2, HR, ag3, ag4, lI, d6, HS, HT, lJ, HU, HV, HW, ag5, ag6 int32
	var HX, HY, lK, HZ, H0, H1, ag7, ag8, dm, ag9, H2, aha, H3, ahb, ahc, W int32
	var lL, H4, H5, ahd, ahe, dn, ahf, H6, ahg, H7, ahh, ahi, lM, lN, H8, H9 int32
	var Ia, ahj, Ib, lO, ahk, Ic, ahl, ahm, lP, d7, lQ, Id, Ie, If, ahn, aho int32
	var Ig, Ih, lR, Ii, Ij, Ik, ahp, ahq, do, ahr, Il, ahs, Im, aht, ahu, X int32
	var lS, In, Io, ahv, ahw, dp, ahx, Ip, ahy, Iq, ahz, ahA, lT, lU, Ir, Is int32
	var It, ahB, Iu, lV, ahC, Iv, ahD, ahE, lW, aO, lX, Iw, Ix, Iy, ahF, ahG int32
	var Iz, IA, lY, IB, IC, ahH, ahI, dq, ahJ, ID, ahK, IE, ahL, ahM, a9, lZ int32
	var IF, IG, IH, ahN, ahO, II, IJ, ahP, ahQ, aP, ahR, IK, ahS, IL, ahT, ahU int32
	var l1, IM, IN, ahV, ahW, aQ, ahX, IO, ahY, IP, ahZ, ah0, l2, IQ, IR, IS int32
	var ah1, ah2, ah3, l3, IT, IU, IV, l4, IW, IX, IY, ah4, ah5, dr, ah6, IZ int32
	var ah7, I0, ah8, ah9, l5, l6, I1, I2, l7, aia, aib, ds, aic, I3, aid, I4 int32
	var aie, aif, ba, dt, I5, I6, l8, I7, I8, I9, aig, aih, l9, Ja, Jb, Jc int32
	var Jd, aii, aij, aR, aik, Je, ail, Jf, aim, ain, ma, Jg, Jh, aio, aip, aS int32
	var aiq, Ji, air, Jj, ais, ait, mb, Jk, Jl, Jm, aiu, aiv, aiw, mc, Jn, Jo int32
	var Jp, md, Jq, Jr, Js, aix, aiy, du, aiz, Jt, aiA, Ju, aiB, aiC, me, mf int32
	var Jv, Jw, mg, aiD, aiE, dv, aiF, Jx, aiG, Jy, aiH, aiI, bb, bj, Jz, JA int32
	var mh, JB, JC, JD, aiJ, aiK, mi, JE, JF, JG, JH, JI, JJ, aiL, aiM, aiN int32
	var JK, JL, Y, dw, aiO, aiP, d8, aiQ, JM, aiR, aiS, aiT, aiU, aiV, JN, mj int32
	var JO, JP, JQ, bc, aiW, aiX, aiY, JR, mk, aiZ, JS, JT, JU, ml, ai0, JV int32
	var JW, dx, JX, ai1, ai2, ai3, ai4, JY, ai5, ai6, ai7, mm, JZ, J0, J1, J2 int32
	var J3, mn, ai8, J4, J5, J6, mo, ai9, J7, J8, J9, Ka, Kb, aja, ajb, ajc int32
	var Kc, Kd, ajd, aje, dy, ajf, Ke, ajg, Kf, ajh, aji, mp, mq, mr, ms, Kg int32
	var Kh, Ki, mt, ajj, ajk, mu, dz, Kj, Kk, mv, mw, mx, Kl, Km, dA, d9 int32
	var ea, ajl, P, my, Kn, Ko, mz, Kp, ajm, ajn, ajo, Kq, Kr, bk, Ks, Kt int32
	var B, Ku, mA, Kv, Kw, ajp, mB, ajq, Q, Kx, Ky, ajr, ajs, Kz, KA, eb int32
	var KB, mC, KC, KD, mD, KE, ajt, KF, mE, KG, mF, mG, KH, KI, mH, ec int32
	var I, KJ, mI, KK, KL, mJ, aju, mK, aT, KM, KN, KO, KP, ajv, ajw, ajx int32
	var KQ, KR, aU, KS, KT, KU, ajy, ajz, ajA, KV, KW, KX, ajB, ajC, ajD, ajE int32
	var mL, KY, KZ, K0, ajF, ajG, K1, ajH, ajI, dB, bl, ed, ajJ, K2, ajK, K3 int32
	var ajL, ajM, bd, mM, K4, K5, ajN, K6, mN, K7, K8, K9, La, Lb, ajO, ajP int32
	var ajQ, ajR, ee, Lc, Ld, ajS, ajT, ajU, Le, Lf, ajV, ajW, be, ajX, ajY, mO int32
	var ajZ, aj0, Lg, Lh, mP, Li, Lj, mQ, Lk, Ll, Lm, aj1, Ln, Lo, aV, Lp int32
	var mR, Lq, Lr, aj2, aj3, aj4, Ls, Lt, aj5, aj6, aj7, Lu, Lv, aj8, aj9, aka int32
	var Lw, Lx, Ly, Lz, akb, akc, akd, mS, LA, dC, ake, akf, akg, akh, LB, mT int32
	var LC, LD, LE, LF, aki, akj, akk, av, LG, mU, akl, LH, LI, LJ, mV, akm int32
	var mW, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY int32
	var J, K, L, LZ, L0, L3, L4, L6, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh int32
	var Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, N, u, v, w, Mt int32
	var Mu, Mv, Mw, bm, bn, Mx, x, y, z, My, Mz, MA, dD, dE, C, D int32
	var E, MB, R, S, F, s, t, dF, dG, dH, MC, i, j, k, MD, l int32
	var n, o, ME, mX, mY, mZ, MF, p, q, r, MG, bf, MH, MI, MJ, MK int32
	var ML, MM, MN, MO, MP, MQ, m0, akn, ako, akp, MR, MS, MT, MU, MV, m1 int32
	var aW, aw, ax, m2, d, e, f, g, h, ef, MW, MX, T, aX, U, V int32
	var aY, eg, MY, MZ, M0, M1, M2, M3, M4, M5, akq, M6, akr, aks, m3, M7 int32
	var eh, akt, M8, M9, aku, akv, akw, akx, aky, akz, Na, m4 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = Nk, PI, P7, Qs, Tf, WV, X3, Ys, aiT, akd, akh, akk
	dI = 0
	Nb = m.G0
	b = Nb - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	Nc = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[0])))
	if m5 == dI {
		goto f8
	}
	if m5 == l0 {
		m4 = dI
		goto Q
	}
	Nd = m.G1
	Ne = m.G6
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)))
	m.Env.PyErr_SetString(m, Nf, Nd+97706)
	a = m.M
	m4 = -1
Q:
	m.G0 = b + 352
	return m4
f8:
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m6 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m6 + 1
f9:
	m7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[0]))) = l0
	dJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1]))) = dJ
	ay = 1
	if dJ == 0 {
		aW = ay
		goto m
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < m8 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = m8 + 1
ga:
	m9 = m.G1
	na = m.Env.PyImport_AddModuleRef(m, m9+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[2]))) = na
	if na == 0 {
		aW = ay
		goto m
	}
	nb = m.G1
	nc = m.Env.PyImport_AddModuleRef(m, nb+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[3]))) = nc
	if nc == 0 {
		aW = ay
		goto m
	}
	nd = 0
	ei = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[0])))
	Nh = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[2])))
	Ni = m.Env.PyObject_SetAttrString(m, Ng, ei+82552, Nh)
	a = m.M
	if Ni < nd {
		aw = nd
		ax = ay
		goto n
	}
	Nj = m.G7
	ej = *(*int32)(unsafe.Add(a, uint32(Nj)))
	if ej&-65536 == 51314688 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = int32(uint32(ej) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+116))) = int32(uint32(ej)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 64424509443
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek + 13822
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ek + 45249
	ne = b + 144
	Nk = m.Env.PyOS_snprintf(m, ne, int32(200), ek+66868, b+96)
	a = m.M
	el = 0
	Nl = m.Env.PyErr_WarnEx(m, el, ne, int32(1))
	a = m.M
	if el <= Nl {
		goto R
	}
	aw = el
	ax = 1
n:
	m2 = 0
	d = aw
	e = ax
	f = m2
	g = m2
	h = m2
a:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ef == 0 {
		goto A
	}
	MW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < MW {
		goto A
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = MX
	if MX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
A:
	T = d
	aX = e
	U = f
	V = g
	aY = h
p:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eg == 0 {
		goto B
	}
	MY = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < MY {
		goto B
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = MZ
	if MZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < M0 {
		goto C
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = M1
	if M1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < M2 {
		goto D
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = M3
	if M3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if T == 0 {
		goto E
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < M4 {
		goto E
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = M5
	if M5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	akq = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(akq)+uint32(_consts[0])))
	if M6 == 0 {
		goto gb
	}
	akr = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(akr)+uint32(_consts[1])))
	if aY^1|base.B2i32(aks == 0) != 0 {
		eh = M6
		goto gc
	}
	m3 = m.G1
	Fn10242(m, m3+13817, aX, m3+1074)
	a = m.M
	M7 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[0])))
	if M7 == 0 {
		goto o
	}
	eh = M7
gc:
	akt = m.G1
	*(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[0]))) = 0
	M8 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < M8 {
		goto o
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = M9
	if M9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
o:
	aky = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[0])))
	if akz != 0 {
		goto gd
	}
	Na = -1
ge:
	m4 = Na
	goto Q
m:
	aw = 0
	ax = aW
	goto n
R:
	em = 0
	Nm = m.G1
	nf = m.Env.PyTuple_New(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[4]))) = nf
	if nf == em {
		aw = em
		ax = ay
		goto n
	}
	en = 0
	ng = m.G1
	nh = m.Env.PyBytes_FromStringAndSize(m, ng+102944, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[5]))) = nh
	if nh == en {
		aw = en
		ax = ay
		goto n
	}
	eo = 0
	ni = m.G1
	nj = m.Env.PyUnicode_FromStringAndSize(m, ni+102944, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[6]))) = nj
	if nj == eo {
		aw = eo
		ax = ay
		goto n
	}
	ep = 0
	G = m.Env.PyBytes_FromStringAndSize(m, ep, int32(8580))
	a = m.M
	if G == ep {
		aw = ep
		ax = ay
		goto n
	}
	bo = G + 16
	nk = 0
	nl = nk
	eq = nk
gf:
	Nn = m.G1
	No = int32(*(*uint8)(unsafe.Add(a, uint32(Nn+574048+eq))))
	bg = nl
	dK = No | 65280
	aZ = eq + 1
gg:
	if dK&1 == 0 {
		goto gh
	}
	Np = m.G1
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(Np+574048+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(bo+bg))) = uint8(Nq)
	nm = 1
	dM = bg + nm
	dN = aZ + nm
gi:
	if 8580 <= uint32(dM) {
		goto gj
	}
	if dK&512 == 0 {
		nl = dM
		eq = dN
		goto gf
	}
	bg = dM
	dK = int32(uint32(dK) >> 1)
	aZ = dN
	goto gg
gj:
	if dN != 3472 {
		goto gk
	}
	ev = 0
	dO = ev
	ew = ev
	ex = ev
gl:
	Nu = m.G1
	Nv = int32(*(*uint16)(unsafe.Add(a, uint32(Nu+573168+dO))))
	nq = Nv & 1023
	nr = 0
	dP = m.Env.PyUnicode_DecodeUTF8(m, bo+ew, nq, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	if dP == nr {
		dQ = dP
		goto S
	}
	if uint32(ex) < 48 {
		dQ = dP
		goto S
	}
	m.Env.PyUnicode_InternInPlace(m, b+144)
	a = m.M
	Nw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dQ = Nw
S:
	if dQ != 0 {
		goto gm
	}
	ns = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ns {
		goto T
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nt
	if nt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	aw = 0
	ax = 1
	goto n
gh:
	nn = aZ + 2
	Nr = m.G1
	no = Nr + 574048 + aZ
	np = int32(*(*int8)(unsafe.Add(a, uint32(no))))
	er = np & 255
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(no+1))))
	if np <= -1 {
		goto gn
	}
	es = nn
	dL = bp
	et = er
U:
	eu = dL + 3
	if eu == 0 {
		goto gp
	}
	base.MemoryCopy(m, bo+bg, bo+(bg-(et+dL))+-3, eu)
gp:
	dM = eu + bg
	dN = es
	goto gi
gn:
	if !(base.I32_extend8_s(bp) < 0) {
		es = nn
		dL = bp & 31
		et = bp<<2&384 + er
		goto U
	}
	Ns = m.G1
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(Ns+574048+aZ+2))))
	es = aZ + 3
	dL = Nt
	et = bp<<7&16256 + er
	goto U
V:
	m1 = 0
	d = m1
	e = MR
	f = MV
	g = m1
	h = m1
	goto a
W:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aw = 0
	ax = MU
	goto n
gk:
	akn = m.G1
	ako = m.G6
	akp = *(*int32)(unsafe.Add(a, uint32(ako)))
	m.Env.PyErr_SetString(m, akp, akn+66037)
	a = m.M
	MR = 1
	MS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < MS {
		MV = 0
		goto V
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = MT
	if MT != 0 {
		MV = 0
		goto V
	}
	MU = MR
	goto W
gq:
	Ny = m.G1
	bq = bo + nu
	nw = m.Env.PyBytes_FromStringAndSize(m, bq, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[7]))) = nw
	if nw == 0 {
		goto u
	}
	Nz = m.G1
	nx = m.Env.PyBytes_FromStringAndSize(m, bq+40, int32(232))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[8]))) = nx
	if nx == 0 {
		goto u
	}
	NA = m.G1
	ny = m.Env.PyBytes_FromStringAndSize(m, bq+272, int32(230))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[9]))) = ny
	if ny == 0 {
		goto u
	}
	NB = m.G1
	nz = m.Env.PyBytes_FromStringAndSize(m, bq+502, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[10]))) = nz
	if nz == 0 {
		goto u
	}
	NC = m.G1
	nA = m.Env.PyBytes_FromStringAndSize(m, bq+520, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[11]))) = nA
	if nA == 0 {
		goto u
	}
	nB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nB {
		goto X
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nC
	if nC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	ey = 244
gr:
	br = 1
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND+951108+ey)))
	NF = m.Env.PyObject_Hash(m, NE)
	a = m.M
	if NF == -1 {
		aW = br
		goto m
	}
	nD = ey + 4
	if nD != 1136 {
		ey = nD
		goto gr
	}
	NG = m.G1
	nE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[12]))) = nE
	if nE == 0 {
		aW = br
		goto m
	}
	NH = m.G1
	nF = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[13]))) = nF
	if nF == 0 {
		aW = br
		goto m
	}
	NI = m.G1
	nG = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[14]))) = nG
	if nG == 0 {
		aW = br
		goto m
	}
	NJ = m.G1
	nH = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[15]))) = nH
	if nH == 0 {
		aW = br
		goto m
	}
	dR = 0
	NK = m.Env.PyErr_Occurred(m)
	a = m.M
	if NK != 0 {
		bf = dR
		goto q
	}
	NL = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NL
	nI = 1
	bs = m.Env.PyTuple_Pack(m, nI, b+80)
	a = m.M
	if bs == 0 {
		goto gs
	}
	nJ = m.G1
	nK = Fn10225(m, 0, nJ+829152, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[16]))) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nL {
		nN = nK
		goto gt
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nM
	if nM != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
gu:
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[16])))
	nN = NN
gt:
	if nN != 0 {
		goto gv
	}
gs:
	NO = m.Env.PyErr_Occurred(m)
	a = m.M
	if NO != 0 {
		MH = dR
		MI = nI
		goto Y
	}
gv:
	NP = m.Env.PyErr_Occurred(m)
	a = m.M
	if NP != 0 {
		bf = dR
		goto q
	}
	NQ = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[17])))
	if NR == 0 {
		goto Z
	}
	nO = 0
	ez = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[0])))
	NT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[18])))
	NU = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	NV = m.Env.PyObject_SetAttr(m, NS, NT, NU)
	a = m.M
	if nO <= NV {
		goto Z
	}
	MJ = 0
	MK = 1
	ML = nO
gw:
	d = MJ
	e = MK
	f = ML
	g = 0
	h = 1
	goto a
gm:
	Nx = m.G1
	*(*int32)(unsafe.Add(a, uint32(Nx+951108+dO+244))) = dQ
	nu = ew + nq
	nv = ex + 1
	if nv != 218 {
		dO = dO + 4
		ew = nu
		ex = nv
		goto gl
	}
	goto gq
u:
	MM = 1
	MN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < MN {
		MQ = 0
		goto gx
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = MO
	MP = 0
	if MO == MP {
		MU = MM
		goto W
	}
	MQ = MP
gx:
	m0 = 0
	d = m0
	e = MM
	f = m0
	g = MQ
	h = m0
	goto a
Y:
	MJ = MH
	MK = MI
	ML = 0
	goto gw
q:
	MH = bf
	MI = 1
	goto Y
Z:
	eA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eA == 0 {
		bf = dR
		goto q
	}
	NW = m.G1
	NX = m.Env.PyDict_GetItemString(m, eA, NW+13822)
	a = m.M
	if NX != 0 {
		goto gy
	}
	nP = 0
	nQ = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[0])))
	NZ = m.Env.PyDict_SetItemString(m, eA, nQ+13822, NY)
	a = m.M
	if NZ < nP {
		bf = nP
		goto q
	}
gy:
	nR = 0
	N0 = Fn10226(m)
	a = m.M
	if N0 < nR {
		bf = nR
		goto q
	}
	nS = 0
	N1 = Fn10227(m)
	a = m.M
	if N1 < nS {
		bf = nS
		goto q
	}
	nT = 0
	N2 = Fn10228(m)
	a = m.M
	if N2 < nT {
		bf = nT
		goto q
	}
	N3 = m.G1
	nU = m.G5
	*(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[20]))) = nU
	dS = *(*int32)(unsafe.Add(a, uint32(nU)))
	if dS < 1073741824 {
		goto gz
	}
	N4 = m.G1
	N5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[21]))) = N5
aa:
	nW = 0
	H = 1
	N8 = Fn10229(m)
	a = m.M
	if nW <= N8 {
		goto gA
	}
	p = nW
	q = 1
	r = H
d:
	MG = 0
	d = p
	e = q
	f = MG
	g = MG
	h = r
	goto a
gz:
	N6 = m.G1
	nV = m.G5
	*(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[21]))) = nV
	*(*int32)(unsafe.Add(a, uint32(nV))) = dS + 1
	if dS == 1073741823 {
		goto aa
	}
	N7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(N7))) = dS + 2
	goto aa
gA:
	dT = 0
	nX = 8
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[22])))
	eB = Fn10230(m, Oa, dT, dT)
	a = m.M
	if eB == dT {
		mX = nX
		mY = dT
		mZ = H
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eB
	nY = 0
	nZ = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	Oc = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[23])))
	Od = m.Env.PyDict_SetItem(m, Ob, Oc, eB)
	a = m.M
	if Od < nY {
		l = nX
		n = nY
		o = H
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < n0 {
		goto ab
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = n1
	if n1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ab:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	n2 = 9
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[24])))
	eD = Fn10230(m, Of, bt, bt)
	a = m.M
	if eD == bt {
		mX = n2
		mY = bt
		mZ = H
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eD
	n3 = 0
	n4 = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	Oh = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[24])))
	Oi = m.Env.PyDict_SetItem(m, Og, Oh, eD)
	a = m.M
	if Oi < n3 {
		l = n2
		n = n3
		o = H
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n5 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < n5 {
		goto ac
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = n6
	if n6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ac:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	n7 = 10
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[25])))
	eF = Fn10230(m, Ok, bu, bu)
	a = m.M
	if eF == bu {
		i = n7
		j = bu
		k = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eF
	n8 = 0
	n9 = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[1])))
	Om = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[25])))
	On = m.Env.PyDict_SetItem(m, Ol, Om, eF)
	a = m.M
	if On < n8 {
		l = n7
		n = n8
		o = H
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oa = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < oa {
		goto ad
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = ob
	if ob != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ad:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	oc = 11
	Oo = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[26])))
	eH = Fn10230(m, Op, bv, bv)
	a = m.M
	if eH == bv {
		i = oc
		j = bv
		k = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eH
	od = 0
	oe = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	Or = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[26])))
	Os = m.Env.PyDict_SetItem(m, Oq, Or, eH)
	a = m.M
	if Os < od {
		l = oc
		n = od
		o = H
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	of = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < of {
		goto ae
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = og
	if og != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ae:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	oh = 12
	Ot = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[27])))
	eJ = Fn10230(m, Ou, bw, bw)
	a = m.M
	if eJ == bw {
		i = oh
		j = bw
		k = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	oi = 0
	oj = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	Ow = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[27])))
	Ox = m.Env.PyDict_SetItem(m, Ov, Ow, eJ)
	a = m.M
	if Ox < oi {
		l = oh
		n = oi
		o = H
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ok = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ok {
		goto af
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ol
	if ol != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
af:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	om = 13
	Oy = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[28])))
	eL = Fn10230(m, Oz, bx, bx)
	a = m.M
	if eL == bx {
		i = om
		j = bx
		k = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eL
	dU = 0
	on = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[1])))
	OB = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[28])))
	OC = m.Env.PyDict_SetItem(m, OA, OB, eL)
	a = m.M
	if OC < dU {
		d = dU
		e = om
		f = dU
		g = dU
		h = H
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oo = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < oo {
		goto ag
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = op
	if op != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ag:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eN
	oq = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = OD
	by = 1
	eO = 14
	OE = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[30])))
	eP = Fn10230(m, OE, b+144, by)
	a = m.M
	if eP == eN {
		i = eO
		j = eN
		k = by
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eP
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eQ
	OF = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[29])))
	eR = Fn10231(m, eP, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eR
	if eR == eQ {
		i = eO
		j = eQ
		k = by
		goto b
	}
	os = 0
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[1])))
	OI = m.Env.PyDict_SetItem(m, OH, or, eR)
	a = m.M
	if OI < os {
		l = eO
		n = os
		o = by
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ot = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ot {
		goto ah
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ou
	if ou != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ah:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ov
	eT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ow = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ow {
		goto ai
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = ox
	if ox != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ai:
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oy
	dV = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = OJ
	OK = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = OL
	eU = 15
	OM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[34])))
	oz = Fn10230(m, OM, b+144, 3)
	a = m.M
	if oz == oy {
		i = eU
		j = ov
		k = by
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oz
	oA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oA
	eV = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ON
	OO = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = OO
	OP = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = OP
	oB = oA
gB:
	OQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	OR = *(*int32)(unsafe.Add(a, uint32(b+144+oB<<2)))
	eW = Fn10231(m, OQ, OR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eW
	if eW == 0 {
		bk = eU
		goto s
	}
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[1])))
	OU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	OV = *(*int32)(unsafe.Add(a, uint32(b+144+OU<<2)))
	OW = m.Env.PyDict_SetItem(m, OT, OV, eW)
	a = m.M
	if OW < 0 {
		bk = eU
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	oC = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < oC {
		goto aj
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = oD
	if oD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	oF = oE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oF
	if oE < 2 {
		oB = oF
		goto gB
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oG = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < oG {
		goto ak
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = oH
	if oH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
ak:
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oI
	eZ = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = OX
	OY = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = OY
	e0 = 16
	OZ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[27])))
	oJ = Fn10230(m, OZ, b+144, 2)
	a = m.M
	if oJ != 0 {
		goto gC
	}
	p = oI
	q = e0
	r = 1
	goto d
F:
	MF = 0
	d = MF
	e = mX
	f = mY
	g = MF
	h = mZ
	goto a
c:
	ME = 0
	d = ME
	e = l
	f = ME
	g = n
	h = o
	goto a
b:
	MD = 0
	d = MD
	e = i
	f = MD
	g = j
	h = k
	goto a
v:
	MC = 0
	T = MC
	aX = dF
	U = MC
	V = dG
	aY = dH
	goto p
e:
	dF = s
	dG = t
	dH = 1
	goto v
i:
	s = F
	t = 0
	goto e
al:
	F = 58
	goto i
l:
	p = 0
	q = R
	r = S
	goto d
h:
	MB = 0
	d = MB
	e = C
	f = D
	g = MB
	h = E
	goto a
w:
	C = dD
	D = 0
	E = dE
	goto h
am:
	C = 538
	D = Mz
	E = MA
	goto h
an:
	s = 539
	t = My
	goto e
ao:
	C = 539
	D = 0
	E = 1
	goto h
f:
	T = 0
	aX = x
	U = y
	V = z
	aY = 1
	goto p
t:
	Mx = 0
	d = Mx
	e = bm
	f = Mx
	g = bn
	h = 1
	goto a
ap:
	Mw = 0
	d = Mw
	e = Mu
	f = Mw
	g = Mv
	h = 1
	goto a
aq:
	Mt = 0
	d = Mt
	e = 567
	f = Mt
	g = c
	h = 1
	goto a
g:
	T = 0
	aX = u
	U = v
	V = w
	aY = 1
	goto p
j:
	d = 0
	e = A
	f = N
	g = c
	h = 1
	goto a
ar:
	x = 568
	y = Ms
	z = c
	goto f
as:
	Mr = 0
	d = Mr
	e = 568
	f = Mr
	g = c
	h = 1
	goto a
at:
	x = 569
	y = Mq
	z = c
	goto f
au:
	Mp = 0
	d = Mp
	e = 569
	f = Mp
	g = c
	h = 1
	goto a
av:
	x = 570
	y = Mo
	z = c
	goto f
aw:
	Mn = 0
	d = Mn
	e = 570
	f = Mn
	g = c
	h = 1
	goto a
ax:
	x = 571
	y = Mm
	z = c
	goto f
ay:
	Ml = 0
	d = Ml
	e = 571
	f = Ml
	g = c
	h = 1
	goto a
az:
	x = 572
	y = Mk
	z = c
	goto f
aA:
	Mj = 0
	d = Mj
	e = 572
	f = Mj
	g = c
	h = 1
	goto a
aB:
	x = 573
	y = Mi
	z = c
	goto f
aC:
	Mh = 0
	d = Mh
	e = 573
	f = Mh
	g = c
	h = 1
	goto a
aD:
	x = 574
	y = Mg
	z = c
	goto f
aE:
	Mf = 0
	d = Mf
	e = 574
	f = Mf
	g = c
	h = 1
	goto a
aF:
	x = 575
	y = Me
	z = c
	goto f
aG:
	Md = 0
	d = Md
	e = 575
	f = Md
	g = c
	h = 1
	goto a
aH:
	x = 576
	y = Mc
	z = c
	goto f
aI:
	Mb = 0
	d = Mb
	e = 576
	f = Mb
	g = c
	h = 1
	goto a
aJ:
	x = 577
	y = Ma
	z = c
	goto f
aK:
	L6 = 0
	d = L6
	e = 577
	f = L6
	g = c
	h = 1
	goto a
aL:
	x = 579
	y = L4
	z = c
	goto f
aM:
	L3 = 0
	d = L3
	e = 579
	f = L3
	g = c
	h = 1
	goto a
aN:
	x = 580
	y = L0
	z = c
	goto f
aO:
	LZ = 0
	d = LZ
	e = 580
	f = LZ
	g = c
	h = 1
	goto a
k:
	d = 0
	e = J
	f = K
	g = L
	h = 1
	goto a
aP:
	x = 581
	y = LY
	z = c
	goto f
aQ:
	LX = 0
	d = LX
	e = 581
	f = LX
	g = c
	h = 1
	goto a
aR:
	x = 582
	y = LW
	z = c
	goto f
aS:
	LV = 0
	d = LV
	e = 582
	f = LV
	g = c
	h = 1
	goto a
aT:
	x = 583
	y = LU
	z = c
	goto f
aU:
	LT = 0
	d = LT
	e = 583
	f = LT
	g = c
	h = 1
	goto a
aV:
	x = 584
	y = LS
	z = c
	goto f
aW:
	LR = 0
	d = LR
	e = 584
	f = LR
	g = c
	h = 1
	goto a
aX:
	x = 585
	y = LQ
	z = c
	goto f
aY:
	LP = 0
	d = LP
	e = 585
	f = LP
	g = c
	h = 1
	goto a
aZ:
	x = 588
	y = LO
	z = c
	goto f
a0:
	i = 596
	j = c
	k = a8
	goto b
a1:
	i = 598
	j = c
	k = d5
	goto b
a2:
	i = 600
	j = c
	k = d6
	goto b
a3:
	i = 601
	j = c
	k = d7
	goto b
a4:
	x = 605
	y = LN
	z = c
	goto f
a5:
	x = 607
	y = LM
	z = c
	goto f
r:
	LG = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[20])))
	akl = m.G5
	*(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[20]))) = akl
	LH = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < LH {
		goto a6
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = LI
	if LI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
a6:
	LJ = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[21])))
	akm = m.G5
	*(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[21]))) = akm
	mW = 613
	LK = *(*int32)(unsafe.Add(a, uint32(mV)))
	if LK <= 1073741823 {
		goto gD
	}
	d = 0
	e = mW
	f = av
	g = Y
	h = bj
	goto a
a7:
	Ks = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Ks {
		goto a8
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Kt
	if Kt != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ku = *(*int32)(unsafe.Add(a, uint32(B)))
	if Ku < 1073741824 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ajp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ajp < 1 {
		goto a9
	}
	mB = 0
gF:
	ajq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(ajq+mB<<2)))
	Kx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Kx {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = Kx + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	Ky = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ajr = m.G29
	if Ky == ajr {
		goto gH
	}
	ajs = m.G12
	if Ky != ajs {
		goto gI
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if Kz == 2 {
		goto gJ
	}
	dC = Kz
gK:
	if dC < 3 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ake = m.G1
	akf = m.G35
	akg = *(*int32)(unsafe.Add(a, uint32(akf)))
	akh = m.Env.PyErr_Format(m, akg, ake+102482, b+32)
	a = m.M
	LB = 0
	d = LB
	e = 618
	f = LB
	g = B
	h = 1
	goto a
s:
	p = 0
	q = bk
	r = 1
	goto d
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oJ
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oK
	oL = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O0
	O1 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O1
	oM = oK
gM:
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	O3 = *(*int32)(unsafe.Add(a, uint32(b+144+oM<<2)))
	e1 = Fn10231(m, O2, O3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	if e1 == 0 {
		bk = e0
		goto s
	}
	O4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[1])))
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O7 = *(*int32)(unsafe.Add(a, uint32(b+144+O6<<2)))
	O8 = m.Env.PyDict_SetItem(m, O5, O7, e1)
	a = m.M
	if O8 < 0 {
		bk = e0
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	oN = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < oN {
		goto ba
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = oO
	if oO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	oQ = 1
	oR = oP + oQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oR
	if oP < oQ {
		oM = oR
		goto gM
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oS = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < oS {
		goto bb
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = oT
	if oT != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bb:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	e4 = 1
	oU = 18
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[37])))
	e5 = Fn10230(m, Pa, bz, bz)
	a = m.M
	if e5 == bz {
		i = oU
		j = bz
		k = e4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e5
	oV = 0
	oW = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[1])))
	Pc = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[37])))
	Pd = m.Env.PyDict_SetItem(m, Pb, Pc, e5)
	a = m.M
	if Pd < oV {
		l = oU
		n = oV
		o = e4
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oX = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oX {
		goto bc
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = oY
	if oY != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bc:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e7
	bA = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Pe
	Pf = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Pf
	Pg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Pg
	Ph = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Ph
	e8 = 19
	Pi = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	oZ = Fn10230(m, Pi, b+144, 4)
	a = m.M
	if oZ == e7 {
		i = e8
		j = e7
		k = e4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oZ
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o0
	dW = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Pj
	Pk = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Pk
	Pl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Pm
	o1 = o0
gN:
	Pn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Po = *(*int32)(unsafe.Add(a, uint32(b+144+o1<<2)))
	e9 = Fn10231(m, Pn, Po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e9
	if e9 == 0 {
		bk = e8
		goto s
	}
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[1])))
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Ps = *(*int32)(unsafe.Add(a, uint32(b+144+Pr<<2)))
	Pt = m.Env.PyDict_SetItem(m, Pq, Ps, e9)
	a = m.M
	if Pt < 0 {
		bk = e8
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	o2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < o2 {
		goto bd
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = o3
	if o3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	o5 = o4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o5
	if o4 < 3 {
		o1 = o5
		goto gN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < o6 {
		goto be
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = o7
	if o7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
be:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fc
	fd = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	Pv = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[42])))
	Pw = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[43])))
	Px = m.Env.PyDict_SetItem(m, Pu, Pv, Pw)
	a = m.M
	if !(fc <= Px) {
		p = fc
		q = 21
		r = 1
		goto d
	}
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[26])))
	bB = Fn10232(m, Pz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	if bB == 0 {
		goto al
	}
	PA = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[44])))
	PB = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(PB)+72))
	if o9 == 0 {
		goto gO
	}
	PC = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, bB, o8)
	a = m.M
	fe = PC
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fe
	if fe != 0 {
		goto gQ
	}
	p = 0
	q = 58
	r = 1
	goto d
gO:
	PD = m.Env.PyObject_GetAttr(m, bB, o8)
	a = m.M
	fe = PD
	goto gP
gQ:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pa = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < pa {
		goto bf
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = pb
	if pb != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bf:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	pc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+56))
	if pe == fg {
		goto gR
	}
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	if pf != 0 {
		goto gS
	}
gR:
	PE = *(*int32)(unsafe.Add(a, uint32(pd)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = PE
	PF = m.G1
	PG = m.G15
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	PI = m.Env.PyErr_Format(m, PH, PF+60018, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	s = 58
	t = fg
	goto e
gS:
	PJ = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[45])))
	pg = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, pc, PK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pg
	if pg == 0 {
		goto al
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ph = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < ph {
		goto bg
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = pi
	if pi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bg:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fi
	PL = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	PN = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[46])))
	pj = m.Env.PyObject_RichCompare(m, PM, PN, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pj
	bh = 1
	pk = 58
	if pj == fi {
		i = pk
		j = fi
		k = bh
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pl = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < pl {
		goto bh
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = pm
	if pm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
bh:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fk
	pn = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[1])))
	PP = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[47])))
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	PR = m.Env.PyDict_SetItem(m, PO, PP, PQ)
	a = m.M
	if PR < fk {
		l = pk
		n = fk
		o = bh
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	po = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < po {
		goto bi
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pp
	if pp != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bi:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fm
	fn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fn
	dX = 61
	if fn == fm {
		i = dX
		j = fm
		k = bh
		goto b
	}
	pq = 0
	pr = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[48])))
	PT = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[38])))
	PU = m.Env.PyDict_SetItem(m, fn, PS, PT)
	a = m.M
	if PU < pq {
		i = dX
		j = pq
		k = bh
		goto b
	}
	ps = m.G1
	pt = 0
	PV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	PW = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[49])))
	PX = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[38])))
	PY = m.Env.PyDict_SetItem(m, PV, PW, PX)
	a = m.M
	if PY < pt {
		i = dX
		j = pt
		k = bh
		goto b
	}
	pu = m.G1
	dY = 0
	PZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	P0 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[50])))
	P1 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[31])))
	P2 = m.Env.PyDict_SetItem(m, PZ, P0, P1)
	a = m.M
	if P2 < dY {
		d = dY
		e = dX
		f = dY
		g = dY
		h = bh
		goto a
	}
	bC = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[51])))
	P4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[52])))
	P5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	P6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[53])))
	fo = Fn10233(m, bC+829056, P3, P4, P5, P6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fo
	if fo == 0 {
		F = 61
		goto i
	}
	P7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(P8)+76)) = fp
	pv = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < pv {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = pv + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pw = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < pw {
		goto H
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = px
	if px != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
H:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fr
	py = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[1])))
	Qa = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[51])))
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Qc = m.Env.PyDict_SetItem(m, P9, Qa, Qb)
	a = m.M
	if !(fr <= Qc) {
		p = fr
		q = 61
		r = 1
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pz = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < pz {
		goto bj
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = pA
	if pA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bj:
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pB
	ft = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ft
	if ft == 0 {
		s = 116
		t = pB
		goto e
	}
	pC = 0
	bi = 1
	bD = 116
	pD = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[48])))
	Qe = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[38])))
	Qf = m.Env.PyDict_SetItem(m, ft, Qd, Qe)
	a = m.M
	if Qf < pC {
		i = bD
		j = pC
		k = bi
		goto b
	}
	pE = m.G1
	pF = 0
	Qg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Qh = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[49])))
	Qi = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[38])))
	Qj = m.Env.PyDict_SetItem(m, Qg, Qh, Qi)
	a = m.M
	if Qj < pF {
		i = bD
		j = pF
		k = bi
		goto b
	}
	pG = m.G1
	fu = 0
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ql = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[50])))
	Qm = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[31])))
	Qn = m.Env.PyDict_SetItem(m, Qk, Ql, Qm)
	a = m.M
	if Qn < fu {
		i = bD
		j = fu
		k = bi
		goto b
	}
	bE = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[54])))
	Qp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[52])))
	Qq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Qr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[55])))
	fv = Fn10233(m, bE+829072, Qo, Qp, Qq, Qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if fv == 0 {
		i = bD
		j = fu
		k = bi
		goto b
	}
	Qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	Qt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(Qt)+76)) = fw
	pH = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < pH {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = pH + 1
	fx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pI = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < pI {
		goto I
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = pJ
	if pJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
I:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	pK = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	Qv = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[54])))
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Qx = m.Env.PyDict_SetItem(m, Qu, Qv, Qw)
	a = m.M
	if Qx < fy {
		l = bD
		n = fy
		o = bi
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < pL {
		goto bk
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = pM
	if pM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bk:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pN
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[51])))
	fA = Fn10232(m, Qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fA
	if fA == 0 {
		p = pN
		q = 159
		r = bi
		goto d
	}
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[56])))
	pO = Fn10234(m, fA, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pO
	if pO == 0 {
		F = 159
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pP = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pP {
		goto bl
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pQ
	if pQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bl:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fC
	pR = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[1])))
	QD = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[57])))
	QE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	QF = m.Env.PyDict_SetItem(m, QC, QD, QE)
	a = m.M
	if !(fC <= QF) {
		p = fC
		q = 159
		r = 1
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pS = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < pS {
		goto bm
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = pT
	if pT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bm:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pU
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[57])))
	bF = Fn10232(m, QH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	if bF == 0 {
		s = 160
		t = pU
		goto e
	}
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[58])))
	pX = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[59])))
	QI = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(QI)+76))
	if pY == 0 {
		goto gT
	}
	QJ = m.T0[pY].(func(*base.Module, int32, int32, int32) int32)(m, bF, pX, pW)
	a = m.M
	pZ = QJ
gU:
	p0 = 0
	if p0 <= pZ {
		goto gV
	}
	p = p0
	q = 160
	r = 1
	goto d
gT:
	QK = m.Env.PyObject_SetAttr(m, bF, pX, pW)
	a = m.M
	pZ = QK
	goto gU
gV:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	p1 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < p1 {
		goto bn
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = p2
	if p2 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bn:
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p3
	QL = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[51])))
	fF = Fn10232(m, QM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fF
	if fF == 0 {
		s = 171
		t = p3
		goto e
	}
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[60])))
	p4 = Fn10234(m, fF, QO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p4
	bG = 1
	p5 = 171
	if p4 == 0 {
		R = p5
		S = bG
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	p6 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < p6 {
		goto bo
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = p7
	if p7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bo:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fH
	p8 = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	QQ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[61])))
	QR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	QS = m.Env.PyDict_SetItem(m, QP, QQ, QR)
	a = m.M
	if QS < fH {
		l = p5
		n = fH
		o = bG
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	p9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < p9 {
		goto bp
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = qa
	if qa != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bp:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fJ
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[61])))
	bH = Fn10232(m, QU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	qb = 172
	if bH == fJ {
		i = qb
		j = fJ
		k = bG
		goto b
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[62])))
	qe = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[59])))
	QV = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(QV)+76))
	if qf == 0 {
		goto gW
	}
	QW = m.T0[qf].(func(*base.Module, int32, int32, int32) int32)(m, bH, qe, qd)
	a = m.M
	qg = QW
gX:
	qh = 0
	if qg < qh {
		l = qb
		n = qh
		o = bG
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	qi = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < qi {
		goto bq
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = qj
	if qj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bq:
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qk
	QY = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[51])))
	fL = Fn10232(m, QZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fL
	if fL != 0 {
		goto gY
	}
	p = qk
	q = 181
	r = bG
	goto d
gW:
	QX = m.Env.PyObject_SetAttr(m, bH, qe, qd)
	a = m.M
	qg = QX
	goto gX
gY:
	Q0 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[63])))
	ql = Fn10234(m, fL, Q1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ql
	if ql == 0 {
		F = 181
		goto i
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	qm = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < qm {
		goto br
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = qn
	if qn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
br:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fN
	qo = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[1])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[64])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Q5 = m.Env.PyDict_SetItem(m, Q2, Q3, Q4)
	a = m.M
	if !(fN <= Q5) {
		p = fN
		q = 181
		r = 1
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	qp = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qp {
		goto bs
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = qq
	if qq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bs:
	qr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qr
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[64])))
	bI = Fn10232(m, Q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	if bI == 0 {
		s = 182
		t = qr
		goto e
	}
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[65])))
	qu = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[59])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(Q8)+76))
	if qv == 0 {
		goto gZ
	}
	Q9 = m.T0[qv].(func(*base.Module, int32, int32, int32) int32)(m, bI, qu, qt)
	a = m.M
	qw = Q9
g0:
	qx = 0
	if qx <= qw {
		goto g1
	}
	p = qx
	q = 182
	r = 1
	goto d
gZ:
	Ra = m.Env.PyObject_SetAttr(m, bI, qu, qt)
	a = m.M
	qw = Ra
	goto g0
g1:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	qy = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qy {
		goto bt
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = qz
	if qz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bt:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qA
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[51])))
	fQ = Fn10232(m, Rc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fQ
	if fQ == 0 {
		s = 193
		t = qA
		goto e
	}
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[66])))
	qB = Fn10234(m, fQ, Re)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qB
	bJ = 1
	qC = 193
	if qB == 0 {
		R = qC
		S = bJ
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	qD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qD {
		goto bu
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = qE
	if qE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bu:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fS
	qF = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1])))
	Rg = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[67])))
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ri = m.Env.PyDict_SetItem(m, Rf, Rg, Rh)
	a = m.M
	if Ri < fS {
		l = qC
		n = fS
		o = bJ
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	qG = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qG {
		goto bv
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = qH
	if qH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bv:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fU
	Rj = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[67])))
	bK = Fn10232(m, Rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	qI = 194
	if bK == fU {
		i = qI
		j = fU
		k = bJ
		goto b
	}
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[68])))
	qL = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[59])))
	Rl = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(Rl)+76))
	if qM == 0 {
		goto g2
	}
	Rm = m.T0[qM].(func(*base.Module, int32, int32, int32) int32)(m, bK, qL, qK)
	a = m.M
	qN = Rm
g3:
	qO = 0
	if qN < qO {
		l = qI
		n = qO
		o = bJ
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	qP = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < qP {
		goto bw
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = qQ
	if qQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
bw:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qR
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[51])))
	fW = Fn10232(m, Rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fW
	if fW != 0 {
		goto g4
	}
	p = qR
	q = 205
	r = bJ
	goto d
g2:
	Rn = m.Env.PyObject_SetAttr(m, bK, qL, qK)
	a = m.M
	qN = Rn
	goto g3
g4:
	Rq = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[69])))
	qS = Fn10234(m, fW, Rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qS
	if qS == 0 {
		F = 205
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	qT = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < qT {
		goto bx
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = qU
	if qU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bx:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fY
	qV = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[1])))
	Rt = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[70])))
	Ru = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Rv = m.Env.PyDict_SetItem(m, Rs, Rt, Ru)
	a = m.M
	if !(fY <= Rv) {
		p = fY
		q = 205
		r = 1
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	qW = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < qW {
		goto by
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = qX
	if qX != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
by:
	qY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qY
	Rw = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[70])))
	bL = Fn10232(m, Rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if bL == 0 {
		s = 206
		t = qY
		goto e
	}
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[71])))
	q1 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[59])))
	Ry = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(Ry)+76))
	if q2 == 0 {
		goto g5
	}
	Rz = m.T0[q2].(func(*base.Module, int32, int32, int32) int32)(m, bL, q1, q0)
	a = m.M
	q3 = Rz
g6:
	q4 = 0
	if q4 <= q3 {
		goto g7
	}
	p = q4
	q = 206
	r = 1
	goto d
g5:
	RA = m.Env.PyObject_SetAttr(m, bL, q1, q0)
	a = m.M
	q3 = RA
	goto g6
g7:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q5 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < q5 {
		goto bz
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = q6
	if q6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bz:
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q7
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[54])))
	f1 = Fn10232(m, RC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f1
	if f1 == 0 {
		s = 221
		t = q7
		goto e
	}
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[72])))
	q8 = Fn10234(m, f1, RE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q8
	bM = 1
	q9 = 221
	if q8 == 0 {
		R = q9
		S = bM
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ra = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ra {
		goto bA
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = rb
	if rb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bA:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f3
	rc = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[1])))
	RG = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[73])))
	RH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	RI = m.Env.PyDict_SetItem(m, RF, RG, RH)
	a = m.M
	if RI < f3 {
		l = q9
		n = f3
		o = bM
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rd = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < rd {
		goto bB
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = re
	if re != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bB:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f5
	RJ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[73])))
	bN = Fn10232(m, RK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	rf = 222
	if bN == f5 {
		i = rf
		j = f5
		k = bM
		goto b
	}
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[74])))
	ri = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[59])))
	RL = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(RL)+76))
	if rj == 0 {
		goto g8
	}
	RM = m.T0[rj].(func(*base.Module, int32, int32, int32) int32)(m, bN, ri, rh)
	a = m.M
	rk = RM
g9:
	rl = 0
	if rk < rl {
		l = rf
		n = rl
		o = bM
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rm = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rm {
		goto bC
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = rn
	if rn != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bC:
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ro
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[51])))
	f7 = Fn10232(m, RP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f7
	if f7 != 0 {
		goto ha
	}
	p = ro
	q = 232
	r = bM
	goto d
g8:
	RN = m.Env.PyObject_SetAttr(m, bN, ri, rh)
	a = m.M
	rk = RN
	goto g9
ha:
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[75])))
	rp = Fn10234(m, f7, RR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rp
	if rp == 0 {
		F = 232
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rq = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < rq {
		goto bD
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = rr
	if rr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bD:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f9
	rs = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[1])))
	RT = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[76])))
	RU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	RV = m.Env.PyDict_SetItem(m, RS, RT, RU)
	a = m.M
	if !(f9 <= RV) {
		p = f9
		q = 232
		r = 1
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+140))
	rt = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rt {
		goto bE
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = ru
	if ru != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bE:
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rv
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[76])))
	bO = Fn10232(m, RX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	if bO == 0 {
		s = 233
		t = rv
		goto e
	}
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[77])))
	ry = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[59])))
	RY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(RY)+76))
	if rz == 0 {
		goto hb
	}
	RZ = m.T0[rz].(func(*base.Module, int32, int32, int32) int32)(m, bO, ry, rx)
	a = m.M
	rA = RZ
hc:
	rB = 0
	if rB <= rA {
		goto hd
	}
	p = rB
	q = 233
	r = 1
	goto d
hb:
	R0 = m.Env.PyObject_SetAttr(m, bO, ry, rx)
	a = m.M
	rA = R0
	goto hc
hd:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	rC = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < rC {
		goto bF
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = rD
	if rD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
bF:
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rE
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[51])))
	gc = Fn10232(m, R2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gc
	if gc == 0 {
		s = 244
		t = rE
		goto e
	}
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[78])))
	rF = Fn10234(m, gc, R4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rF
	bP = 1
	rG = 244
	if rF == 0 {
		R = rG
		S = bP
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	rH = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rH {
		goto bG
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rI
	if rI != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bG:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ge
	rJ = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[1])))
	R6 = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[79])))
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	R8 = m.Env.PyDict_SetItem(m, R5, R6, R7)
	a = m.M
	if R8 < ge {
		l = rG
		n = ge
		o = bP
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rK = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < rK {
		goto bH
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = rL
	if rL != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bH:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gg
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[79])))
	bQ = Fn10232(m, Sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	rM = 245
	if bQ == gg {
		i = rM
		j = gg
		k = bP
		goto b
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[80])))
	rP = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[59])))
	Sb = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(Sb)+76))
	if rQ == 0 {
		goto he
	}
	Sc = m.T0[rQ].(func(*base.Module, int32, int32, int32) int32)(m, bQ, rP, rO)
	a = m.M
	rR = Sc
hf:
	rS = 0
	if rR < rS {
		l = rM
		n = rS
		o = bP
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rT = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < rT {
		goto bI
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = rU
	if rU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bI:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rV
	Se = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[54])))
	gi = Fn10232(m, Sf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gi
	if gi != 0 {
		goto hg
	}
	p = rV
	q = 259
	r = bP
	goto d
he:
	Sd = m.Env.PyObject_SetAttr(m, bQ, rP, rO)
	a = m.M
	rR = Sd
	goto hf
hg:
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[81])))
	rW = Fn10234(m, gi, Sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rW
	if rW == 0 {
		F = 259
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rX = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < rX {
		goto bJ
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = rY
	if rY != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
bJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gk
	rZ = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[1])))
	Sj = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[82])))
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Sl = m.Env.PyDict_SetItem(m, Si, Sj, Sk)
	a = m.M
	if !(gk <= Sl) {
		p = gk
		q = 259
		r = 1
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r0 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < r0 {
		goto bK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = r1
	if r1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bK:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r2
	Sm = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[82])))
	bR = Fn10232(m, Sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	if bR == 0 {
		s = 260
		t = r2
		goto e
	}
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[83])))
	r5 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[59])))
	So = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(So)+76))
	if r6 == 0 {
		goto hh
	}
	Sp = m.T0[r6].(func(*base.Module, int32, int32, int32) int32)(m, bR, r5, r4)
	a = m.M
	r7 = Sp
hi:
	r8 = 0
	if r8 <= r7 {
		goto hj
	}
	p = r8
	q = 260
	r = 1
	goto d
hh:
	Sq = m.Env.PyObject_SetAttr(m, bR, r5, r4)
	a = m.M
	r7 = Sq
	goto hi
hj:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r9 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < r9 {
		goto bL
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = sa
	if sa != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bL:
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sb
	Sr = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[54])))
	gn = Fn10232(m, Ss)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gn
	if gn == 0 {
		s = 272
		t = sb
		goto e
	}
	St = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[84])))
	sc = Fn10234(m, gn, Su)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sc
	bS = 1
	sd = 272
	if sc == 0 {
		R = sd
		S = bS
		goto l
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	se = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < se {
		goto bM
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = sf
	if sf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
bM:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gq
	sg = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[1])))
	Sw = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[85])))
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Sy = m.Env.PyDict_SetItem(m, Sv, Sw, Sx)
	a = m.M
	if Sy < gq {
		l = sd
		n = gq
		o = bS
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	sh = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < sh {
		goto bN
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = si
	if si != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
bN:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gs
	Sz = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[85])))
	bT = Fn10232(m, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	sj = 273
	if bT == gs {
		i = sj
		j = gs
		k = bS
		goto b
	}
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[86])))
	sm = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[59])))
	SB = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(SB)+76))
	if sn == 0 {
		goto hk
	}
	SC = m.T0[sn].(func(*base.Module, int32, int32, int32) int32)(m, bT, sm, sl)
	a = m.M
	so = SC
hl:
	sp = 0
	if so < sp {
		l = sj
		n = sp
		o = bS
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	sq = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < sq {
		goto bO
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = sr
	if sr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bO:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ss
	SE = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[54])))
	gu = Fn10232(m, SF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gu
	if gu != 0 {
		goto hm
	}
	p = ss
	q = 283
	r = bS
	goto d
hk:
	SD = m.Env.PyObject_SetAttr(m, bT, sm, sl)
	a = m.M
	so = SD
	goto hl
hm:
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[87])))
	st = Fn10234(m, gu, SH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = st
	if st == 0 {
		F = 283
		goto i
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	su = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < su {
		goto bP
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = sv
	if sv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bP:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gw
	sw = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[1])))
	SJ = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[88])))
	SK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	SL = m.Env.PyDict_SetItem(m, SI, SJ, SK)
	a = m.M
	if !(gw <= SL) {
		p = gw
		q = 283
		r = 1
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	sx = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < sx {
		goto bQ
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = sy
	if sy != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
bQ:
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sz
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[88])))
	bU = Fn10232(m, SN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	if bU == 0 {
		s = 284
		t = sz
		goto e
	}
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[89])))
	sC = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[59])))
	SO = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(SO)+76))
	if sD == 0 {
		goto hn
	}
	SP = m.T0[sD].(func(*base.Module, int32, int32, int32) int32)(m, bU, sC, sB)
	a = m.M
	sE = SP
ho:
	sF = 0
	if sF <= sE {
		goto hp
	}
	p = sF
	q = 284
	r = 1
	goto d
hn:
	SQ = m.Env.PyObject_SetAttr(m, bU, sC, sB)
	a = m.M
	sE = SQ
	goto ho
hp:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	sG = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < sG {
		goto bR
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = sH
	if sH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
bR:
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sI
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[51])))
	gz = Fn10232(m, SS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gz
	if gz == 0 {
		s = 294
		t = sI
		goto e
	}
	ST = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[90])))
	sJ = Fn10234(m, gz, SU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sJ
	a0 = 1
	sK = 294
	if sJ == 0 {
		R = sK
		S = a0
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	sL = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < sL {
		goto bS
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = sM
	if sM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
bS:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gB
	sN = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[1])))
	SW = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[91])))
	SX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	SY = m.Env.PyDict_SetItem(m, SV, SW, SX)
	a = m.M
	if SY < gB {
		l = sK
		n = gB
		o = a0
		goto c
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	sO = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < sO {
		goto bT
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = sP
	if sP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bT:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gD
	SZ = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[91])))
	bV = Fn10232(m, S0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	sQ = 295
	if bV == gD {
		i = sQ
		j = gD
		k = a0
		goto b
	}
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[92])))
	sT = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[59])))
	S1 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(S1)+76))
	if sU == 0 {
		goto hq
	}
	S2 = m.T0[sU].(func(*base.Module, int32, int32, int32) int32)(m, bV, sT, sS)
	a = m.M
	sV = S2
hr:
	sW = 0
	if sV < sW {
		l = sQ
		n = sW
		o = a0
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	sX = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < sX {
		goto bU
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = sY
	if sY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
bU:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gF
	gG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gG
	gH = 313
	if gG == gF {
		i = gH
		j = gF
		k = a0
		goto b
	}
	sZ = 0
	s0 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[93])))
	S5 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[35])))
	S6 = m.Env.PyDict_SetItem(m, gG, S4, S5)
	a = m.M
	if S6 < sZ {
		i = gH
		j = sZ
		k = a0
		goto b
	}
	s1 = m.G1
	dZ = 0
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	S8 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[50])))
	S9 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[94])))
	Ta = m.Env.PyDict_SetItem(m, S7, S8, S9)
	a = m.M
	if Ta < dZ {
		d = dZ
		e = gH
		f = dZ
		g = dZ
		h = a0
		goto a
	}
	bW = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[95])))
	Tc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[52])))
	Td = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	Te = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[96])))
	gI = Fn10233(m, bW+829088, Tb, Tc, Td, Te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gI
	if gI != 0 {
		goto hs
	}
	F = 313
	goto i
hq:
	S3 = m.Env.PyObject_SetAttr(m, bV, sT, sS)
	a = m.M
	sV = S3
	goto hr
hs:
	Tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gI)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(Tg)+76)) = gJ
	s2 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < s2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = s2 + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	s3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < s3 {
		goto J
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = s4
	if s4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
J:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gL
	s5 = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	Ti = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[95])))
	Tj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Tk = m.Env.PyDict_SetItem(m, Th, Ti, Tj)
	a = m.M
	if !(gL <= Tk) {
		p = gL
		q = 313
		r = 1
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	s6 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < s6 {
		goto bV
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = s7
	if s7 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bV:
	s8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s8
	Tl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[51])))
	gN = Fn10232(m, Tm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gN
	if gN == 0 {
		s = 339
		t = s8
		goto e
	}
	Tn = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[97])))
	s9 = Fn10234(m, gN, To)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s9
	bX = 1
	ta = 339
	if s9 == 0 {
		R = ta
		S = bX
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	tb = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tb {
		goto bW
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tc
	if tc != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bW:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gP
	td = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	Tq = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[98])))
	Tr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ts = m.Env.PyDict_SetItem(m, Tp, Tq, Tr)
	a = m.M
	if Ts < gP {
		l = ta
		n = gP
		o = bX
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	te = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < te {
		goto bX
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = tf
	if tf != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
bX:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gR
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[98])))
	bY = Fn10232(m, Tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	tg = 340
	if bY == gR {
		i = tg
		j = gR
		k = bX
		goto b
	}
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[99])))
	tj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[59])))
	Tv = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(Tv)+76))
	if tk == 0 {
		goto ht
	}
	Tw = m.T0[tk].(func(*base.Module, int32, int32, int32) int32)(m, bY, tj, ti)
	a = m.M
	tl = Tw
hu:
	tm = 0
	if tl < tm {
		l = tg
		n = tm
		o = bX
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	tn = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < tn {
		goto bY
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = to
	if to != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bY:
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = tp
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[51])))
	gT = Fn10232(m, Tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gT
	if gT != 0 {
		goto hv
	}
	p = tp
	q = 349
	r = bX
	goto d
ht:
	Tx = m.Env.PyObject_SetAttr(m, bY, tj, ti)
	a = m.M
	tl = Tx
	goto hu
hv:
	TA = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[100])))
	tq = Fn10234(m, gT, TB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tq
	if tq == 0 {
		F = 349
		goto i
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	tr = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < tr {
		goto bZ
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = ts
	if ts != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bZ:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gV
	tt = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[1])))
	TD = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[101])))
	TE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	TF = m.Env.PyDict_SetItem(m, TC, TD, TE)
	a = m.M
	if !(gV <= TF) {
		p = gV
		q = 349
		r = 1
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	tu = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < tu {
		goto b0
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = tv
	if tv != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
b0:
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tw
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[101])))
	bZ = Fn10232(m, TH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ
	if bZ == 0 {
		s = 350
		t = tw
		goto e
	}
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[102])))
	tz = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[59])))
	TI = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(TI)+76))
	if tA == 0 {
		goto hw
	}
	TJ = m.T0[tA].(func(*base.Module, int32, int32, int32) int32)(m, bZ, tz, ty)
	a = m.M
	tB = TJ
hx:
	tC = 0
	if tC <= tB {
		goto hy
	}
	p = tC
	q = 350
	r = 1
	goto d
hw:
	TK = m.Env.PyObject_SetAttr(m, bZ, tz, ty)
	a = m.M
	tB = TK
	goto hx
hy:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	tD = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < tD {
		goto b1
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = tE
	if tE != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
b1:
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tF
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[54])))
	gY = Fn10232(m, TM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gY
	if gY == 0 {
		s = 359
		t = tF
		goto e
	}
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[103])))
	tG = Fn10234(m, gY, TO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = tG
	b0 = 1
	tH = 359
	if tG == 0 {
		R = tH
		S = b0
		goto l
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	tI = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tI {
		goto b2
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tJ
	if tJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
b2:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g0
	tK = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[1])))
	TQ = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[104])))
	TR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	TS = m.Env.PyDict_SetItem(m, TP, TQ, TR)
	a = m.M
	if TS < g0 {
		l = tH
		n = g0
		o = b0
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	tL = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < tL {
		goto b3
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = tM
	if tM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
b3:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g2
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[104])))
	b1 = Fn10232(m, TU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	tN = 360
	if b1 == g2 {
		i = tN
		j = g2
		k = b0
		goto b
	}
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[105])))
	tQ = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[59])))
	TV = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(TV)+76))
	if tR == 0 {
		goto hz
	}
	TW = m.T0[tR].(func(*base.Module, int32, int32, int32) int32)(m, b1, tQ, tP)
	a = m.M
	tS = TW
hA:
	tT = 0
	if tS < tT {
		l = tN
		n = tT
		o = b0
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	tU = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < tU {
		goto b4
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = tV
	if tV != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
b4:
	tW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = tW
	TY = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[51])))
	g4 = Fn10232(m, TZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g4
	if g4 != 0 {
		goto hB
	}
	p = tW
	q = 370
	r = b0
	goto d
hz:
	TX = m.Env.PyObject_SetAttr(m, b1, tQ, tP)
	a = m.M
	tS = TX
	goto hA
hB:
	T1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[106])))
	tX = Fn10234(m, g4, T2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tX
	if tX == 0 {
		F = 370
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	tY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < tY {
		goto b5
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = tZ
	if tZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
b5:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g6
	t0 = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[1])))
	T4 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[107])))
	T5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T6 = m.Env.PyDict_SetItem(m, T3, T4, T5)
	a = m.M
	if !(g6 <= T6) {
		p = g6
		q = 370
		r = 1
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t1 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < t1 {
		goto b6
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = t2
	if t2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
b6:
	t3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t3
	T7 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[107])))
	b2 = Fn10232(m, T8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if b2 == 0 {
		s = 371
		t = t3
		goto e
	}
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[108])))
	t6 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[59])))
	T9 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(T9)+76))
	if t7 == 0 {
		goto hC
	}
	Ua = m.T0[t7].(func(*base.Module, int32, int32, int32) int32)(m, b2, t6, t5)
	a = m.M
	t8 = Ua
hD:
	t9 = 0
	if t9 <= t8 {
		goto hE
	}
	p = t9
	q = 371
	r = 1
	goto d
hC:
	Ub = m.Env.PyObject_SetAttr(m, b2, t6, t5)
	a = m.M
	t8 = Ub
	goto hD
hE:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ua = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < ua {
		goto b7
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = ub
	if ub != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
b7:
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = uc
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[51])))
	g9 = Fn10232(m, Ud)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g9
	if g9 == 0 {
		s = 380
		t = uc
		goto e
	}
	Ue = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[109])))
	ud = Fn10234(m, g9, Uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ud
	b3 = 1
	ue = 380
	if ud == 0 {
		R = ue
		S = b3
		goto l
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+140))
	uf = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < uf {
		goto b8
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = ug
	if ug != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
b8:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hb
	uh = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	Uh = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[110])))
	Ui = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Uj = m.Env.PyDict_SetItem(m, Ug, Uh, Ui)
	a = m.M
	if Uj < hb {
		l = ue
		n = hb
		o = b3
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ui = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < ui {
		goto b9
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = uj
	if uj != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
b9:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hd
	Uk = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[110])))
	b4 = Fn10232(m, Ul)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	uk = 381
	if b4 == hd {
		i = uk
		j = hd
		k = b3
		goto b
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[111])))
	un = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[59])))
	Um = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	uo = *(*int32)(unsafe.Add(a, uint32(Um)+76))
	if uo == 0 {
		goto hF
	}
	Un = m.T0[uo].(func(*base.Module, int32, int32, int32) int32)(m, b4, un, um)
	a = m.M
	up = Un
hG:
	uq = 0
	if up < uq {
		l = uk
		n = uq
		o = b3
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ur = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < ur {
		goto ca
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = us
	if us != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
ca:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ut
	Up = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[51])))
	hf = Fn10232(m, Uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hf
	if hf != 0 {
		goto hH
	}
	p = ut
	q = 390
	r = b3
	goto d
hF:
	Uo = m.Env.PyObject_SetAttr(m, b4, un, um)
	a = m.M
	up = Uo
	goto hG
hH:
	Ur = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[112])))
	uu = Fn10234(m, hf, Us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = uu
	if uu == 0 {
		F = 390
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	uv = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < uv {
		goto cb
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = uw
	if uw != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
cb:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hh
	ux = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	Uu = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[113])))
	Uv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Uw = m.Env.PyDict_SetItem(m, Ut, Uu, Uv)
	a = m.M
	if !(hh <= Uw) {
		p = hh
		q = 390
		r = 1
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	uy = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < uy {
		goto cc
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = uz
	if uz != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
cc:
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = uA
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[113])))
	b5 = Fn10232(m, Uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	if b5 == 0 {
		s = 391
		t = uA
		goto e
	}
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[114])))
	uD = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[59])))
	Uz = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(Uz)+76))
	if uE == 0 {
		goto hI
	}
	UA = m.T0[uE].(func(*base.Module, int32, int32, int32) int32)(m, b5, uD, uC)
	a = m.M
	uF = UA
hJ:
	uG = 0
	if uG <= uF {
		goto hK
	}
	p = uG
	q = 391
	r = 1
	goto d
hI:
	UB = m.Env.PyObject_SetAttr(m, b5, uD, uC)
	a = m.M
	uF = UB
	goto hJ
hK:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	uH = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < uH {
		goto cd
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = uI
	if uI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cd:
	uJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = uJ
	UC = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[51])))
	hk = Fn10232(m, UD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hk
	if hk == 0 {
		s = 402
		t = uJ
		goto e
	}
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[115])))
	uK = Fn10234(m, hk, UF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = uK
	b6 = 1
	uL = 402
	if uK == 0 {
		R = uL
		S = b6
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	uM = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < uM {
		goto ce
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = uN
	if uN != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
ce:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hm
	uO = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	UH = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[116])))
	UI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	UJ = m.Env.PyDict_SetItem(m, UG, UH, UI)
	a = m.M
	if UJ < hm {
		l = uL
		n = hm
		o = b6
		goto c
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	uP = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < uP {
		goto cf
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = uQ
	if uQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
cf:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ho
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[116])))
	b7 = Fn10232(m, UL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	uR = 403
	if b7 == ho {
		i = uR
		j = ho
		k = b6
		goto b
	}
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[117])))
	uU = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[59])))
	UM = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(UM)+76))
	if uV == 0 {
		goto hL
	}
	UN = m.T0[uV].(func(*base.Module, int32, int32, int32) int32)(m, b7, uU, uT)
	a = m.M
	uW = UN
hM:
	uX = 0
	if uW < uX {
		l = uR
		n = uX
		o = b6
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	uY = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < uY {
		goto cg
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = uZ
	if uZ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
cg:
	u0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u0
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[54])))
	hq = Fn10232(m, UQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hq
	if hq != 0 {
		goto hN
	}
	p = u0
	q = 412
	r = b6
	goto d
hL:
	UO = m.Env.PyObject_SetAttr(m, b7, uU, uT)
	a = m.M
	uW = UO
	goto hM
hN:
	UR = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[118])))
	u1 = Fn10234(m, hq, US)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u1
	if u1 == 0 {
		F = 412
		goto i
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	u2 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < u2 {
		goto ch
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = u3
	if u3 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
ch:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hs
	u4 = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[1])))
	UU = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[119])))
	UV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	UW = m.Env.PyDict_SetItem(m, UT, UU, UV)
	a = m.M
	if !(hs <= UW) {
		p = hs
		q = 412
		r = 1
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u5 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < u5 {
		goto ci
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = u6
	if u6 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
ci:
	u7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u7
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[119])))
	b8 = Fn10232(m, UY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	if b8 == 0 {
		s = 413
		t = u7
		goto e
	}
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[120])))
	va = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[59])))
	UZ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	vb = *(*int32)(unsafe.Add(a, uint32(UZ)+76))
	if vb == 0 {
		goto hO
	}
	U0 = m.T0[vb].(func(*base.Module, int32, int32, int32) int32)(m, b8, va, u9)
	a = m.M
	vc = U0
hP:
	vd = 0
	if vd <= vc {
		goto hQ
	}
	p = vd
	q = 413
	r = 1
	goto d
hO:
	U1 = m.Env.PyObject_SetAttr(m, b8, va, u9)
	a = m.M
	vc = U1
	goto hP
hQ:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ve = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ve {
		goto cj
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = vf
	if vf != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
cj:
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vg
	U2 = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[54])))
	hv = Fn10232(m, U3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hv
	if hv == 0 {
		s = 423
		t = vg
		goto e
	}
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[121])))
	vh = Fn10234(m, hv, U5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = vh
	b9 = 1
	vi = 423
	if vh == 0 {
		R = vi
		S = b9
		goto l
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vj = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < vj {
		goto ck
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = vk
	if vk != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ck:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hx
	vl = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[1])))
	U7 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[122])))
	U8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U9 = m.Env.PyDict_SetItem(m, U6, U7, U8)
	a = m.M
	if U9 < hx {
		l = vi
		n = hx
		o = b9
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	vm = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < vm {
		goto cl
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = vn
	if vn != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
cl:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hz
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[122])))
	ca = Fn10232(m, Vb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	vo = 424
	if ca == hz {
		i = vo
		j = hz
		k = b9
		goto b
	}
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[123])))
	vr = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[59])))
	Vc = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(Vc)+76))
	if vs == 0 {
		goto hR
	}
	Vd = m.T0[vs].(func(*base.Module, int32, int32, int32) int32)(m, ca, vr, vq)
	a = m.M
	vt = Vd
hS:
	vu = 0
	if vt < vu {
		l = vo
		n = vu
		o = b9
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	vv = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < vv {
		goto cm
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = vw
	if vw != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cm:
	vx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = vx
	Vf = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[51])))
	hB = Fn10232(m, Vg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hB
	if hB != 0 {
		goto hT
	}
	p = vx
	q = 434
	r = b9
	goto d
hR:
	Ve = m.Env.PyObject_SetAttr(m, ca, vr, vq)
	a = m.M
	vt = Ve
	goto hS
hT:
	Vh = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[124])))
	vy = Fn10234(m, hB, Vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vy
	if vy == 0 {
		F = 434
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	vz = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < vz {
		goto cn
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = vA
	if vA != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
cn:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hD
	vB = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[1])))
	Vk = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[125])))
	Vl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Vm = m.Env.PyDict_SetItem(m, Vj, Vk, Vl)
	a = m.M
	if !(hD <= Vm) {
		C = 434
		D = hD
		E = 1
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vC = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < vC {
		goto co
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = vD
	if vD != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
co:
	vE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vE
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[125])))
	cb = Fn10232(m, Vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb
	if cb == 0 {
		s = 435
		t = vE
		goto e
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[126])))
	vH = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[59])))
	Vp = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(Vp)+76))
	if vI == 0 {
		goto hU
	}
	Vq = m.T0[vI].(func(*base.Module, int32, int32, int32) int32)(m, cb, vH, vG)
	a = m.M
	vJ = Vq
hV:
	vK = 0
	if vK <= vJ {
		goto hW
	}
	C = 435
	D = vK
	E = 1
	goto h
hU:
	Vr = m.Env.PyObject_SetAttr(m, cb, vH, vG)
	a = m.M
	vJ = Vr
	goto hV
hW:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vL = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < vL {
		goto cp
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = vM
	if vM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cp:
	vN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vN
	Vs = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[51])))
	hG = Fn10232(m, Vt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hG
	if hG == 0 {
		s = 444
		t = vN
		goto e
	}
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[127])))
	vO = Fn10234(m, hG, Vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = vO
	cc = 1
	vP = 444
	if vO == 0 {
		dD = vP
		dE = cc
		goto w
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vQ = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < vQ {
		goto cq
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = vR
	if vR != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
cq:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hI
	vS = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	Vx = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[128])))
	Vy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Vz = m.Env.PyDict_SetItem(m, Vw, Vx, Vy)
	a = m.M
	if Vz < hI {
		l = vP
		n = hI
		o = cc
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	vT = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < vT {
		goto cr
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = vU
	if vU != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
cr:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hK
	VA = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[128])))
	cd = Fn10232(m, VB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	vV = 445
	if cd == hK {
		i = vV
		j = hK
		k = cc
		goto b
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[129])))
	vY = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[59])))
	VC = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(VC)+76))
	if vZ == 0 {
		goto hX
	}
	VD = m.T0[vZ].(func(*base.Module, int32, int32, int32) int32)(m, cd, vY, vX)
	a = m.M
	v0 = VD
hY:
	v1 = 0
	if v0 < v1 {
		l = vV
		n = v1
		o = cc
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	v2 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < v2 {
		goto cs
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = v3
	if v3 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
cs:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v4
	VF = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[51])))
	hM = Fn10232(m, VG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hM
	if hM != 0 {
		goto hZ
	}
	C = 454
	D = v4
	E = cc
	goto h
hX:
	VE = m.Env.PyObject_SetAttr(m, cd, vY, vX)
	a = m.M
	v0 = VE
	goto hY
hZ:
	VH = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[130])))
	v5 = Fn10234(m, hM, VI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v5
	if v5 == 0 {
		F = 454
		goto i
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	v6 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < v6 {
		goto ct
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = v7
	if v7 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
ct:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hO
	v8 = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[1])))
	VK = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[131])))
	VL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	VM = m.Env.PyDict_SetItem(m, VJ, VK, VL)
	a = m.M
	if !(hO <= VM) {
		C = 454
		D = hO
		E = 1
		goto h
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	v9 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < v9 {
		goto cu
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = wa
	if wa != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cu:
	wb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wb
	VN = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[131])))
	ce = Fn10232(m, VO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	if ce == 0 {
		s = 455
		t = wb
		goto e
	}
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[132])))
	we = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[59])))
	VP = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(VP)+76))
	if wf == 0 {
		goto h0
	}
	VQ = m.T0[wf].(func(*base.Module, int32, int32, int32) int32)(m, ce, we, wd)
	a = m.M
	wg = VQ
h1:
	wh = 0
	if wh <= wg {
		goto h2
	}
	C = 455
	D = wh
	E = 1
	goto h
h0:
	VR = m.Env.PyObject_SetAttr(m, ce, we, wd)
	a = m.M
	wg = VR
	goto h1
h2:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wi = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < wi {
		goto cv
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = wj
	if wj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
cv:
	wk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wk
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[51])))
	hR = Fn10232(m, VT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hR
	if hR == 0 {
		s = 466
		t = wk
		goto e
	}
	VU = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[133])))
	wl = Fn10234(m, hR, VV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wl
	cf = 1
	wm = 466
	if wl == 0 {
		dD = wm
		dE = cf
		goto w
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wn = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < wn {
		goto cw
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = wo
	if wo != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
cw:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hT
	wp = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[1])))
	VX = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[134])))
	VY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	VZ = m.Env.PyDict_SetItem(m, VW, VX, VY)
	a = m.M
	if VZ < hT {
		l = wm
		n = hT
		o = cf
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	wq = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < wq {
		goto cx
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = wr
	if wr != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
cx:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hV
	V0 = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[134])))
	cg = Fn10232(m, V1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	ws = 467
	if cg == hV {
		i = ws
		j = hV
		k = cf
		goto b
	}
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[135])))
	wv = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[59])))
	V2 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ww = *(*int32)(unsafe.Add(a, uint32(V2)+76))
	if ww == 0 {
		goto h3
	}
	V3 = m.T0[ww].(func(*base.Module, int32, int32, int32) int32)(m, cg, wv, wu)
	a = m.M
	wx = V3
h4:
	wy = 0
	if wx < wy {
		l = ws
		n = wy
		o = cf
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	wz = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < wz {
		goto cy
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = wA
	if wA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
cy:
	wB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wB
	V5 = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[51])))
	hX = Fn10232(m, V6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hX
	if hX != 0 {
		goto h5
	}
	C = 476
	D = wB
	E = cf
	goto h
h3:
	V4 = m.Env.PyObject_SetAttr(m, cg, wv, wu)
	a = m.M
	wx = V4
	goto h4
h5:
	V7 = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[136])))
	wC = Fn10234(m, hX, V8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wC
	if wC == 0 {
		F = 476
		goto i
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	wD = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < wD {
		goto cz
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = wE
	if wE != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
cz:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hZ
	wF = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[1])))
	Wa = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[137])))
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Wc = m.Env.PyDict_SetItem(m, V9, Wa, Wb)
	a = m.M
	if !(hZ <= Wc) {
		C = 476
		D = hZ
		E = 1
		goto h
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wG = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < wG {
		goto cA
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = wH
	if wH != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cA:
	wI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wI
	Wd = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[137])))
	ch = Fn10232(m, We)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	if ch == 0 {
		s = 477
		t = wI
		goto e
	}
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[138])))
	wL = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[59])))
	Wf = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(Wf)+76))
	if wM == 0 {
		goto h6
	}
	Wg = m.T0[wM].(func(*base.Module, int32, int32, int32) int32)(m, ch, wL, wK)
	a = m.M
	wN = Wg
h7:
	wO = 0
	if wO <= wN {
		goto h8
	}
	C = 477
	D = wO
	E = 1
	goto h
h6:
	Wh = m.Env.PyObject_SetAttr(m, ch, wL, wK)
	a = m.M
	wN = Wh
	goto h7
h8:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wP = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < wP {
		goto cB
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = wQ
	if wQ != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
cB:
	wR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wR
	Wi = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[51])))
	h2 = Fn10232(m, Wj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h2
	if h2 == 0 {
		s = 486
		t = wR
		goto e
	}
	Wk = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[139])))
	wS = Fn10234(m, h2, Wl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wS
	ci = 1
	wT = 486
	if wS == 0 {
		dD = wT
		dE = ci
		goto w
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wU = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < wU {
		goto cC
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = wV
	if wV != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
cC:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h4
	wW = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[1])))
	Wn = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[140])))
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Wp = m.Env.PyDict_SetItem(m, Wm, Wn, Wo)
	a = m.M
	if Wp < h4 {
		l = wT
		n = h4
		o = ci
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	wX = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < wX {
		goto cD
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = wY
	if wY != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
cD:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h6
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[140])))
	cj = Fn10232(m, Wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	wZ = 487
	if cj == h6 {
		i = wZ
		j = h6
		k = ci
		goto b
	}
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[141])))
	w2 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[59])))
	Ws = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(Ws)+76))
	if w3 == 0 {
		goto h9
	}
	Wt = m.T0[w3].(func(*base.Module, int32, int32, int32) int32)(m, cj, w2, w1)
	a = m.M
	w4 = Wt
ia:
	w5 = 0
	if w4 < w5 {
		l = wZ
		n = w5
		o = ci
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	w6 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < w6 {
		goto cE
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = w7
	if w7 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
cE:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w8
	Wv = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[54])))
	h8 = Fn10232(m, Ww)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h8
	if h8 != 0 {
		goto ib
	}
	C = 496
	D = w8
	E = ci
	goto h
h9:
	Wu = m.Env.PyObject_SetAttr(m, cj, w2, w1)
	a = m.M
	w4 = Wu
	goto ia
ib:
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[142])))
	w9 = Fn10234(m, h8, Wy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w9
	if w9 == 0 {
		F = 496
		goto i
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	xa = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < xa {
		goto cF
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = xb
	if xb != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
cF:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ia
	xc = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[1])))
	WA = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[143])))
	WB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	WC = m.Env.PyDict_SetItem(m, Wz, WA, WB)
	a = m.M
	if !(ia <= WC) {
		C = 496
		D = ia
		E = 1
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xd = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < xd {
		goto cG
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = xe
	if xe != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cG:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = xf
	WD = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[47])))
	az = Fn10232(m, WE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	ic = 1
	if az == 0 {
		dF = 499
		dG = xf
		dH = ic
		goto v
	}
	WF = m.G23
	if az == WF {
		goto cH
	}
	WG = m.G24
	if az == WG {
		goto cH
	}
	WH = m.G5
	if az != WH {
		goto ic
	}
cH:
	WI = m.G23
	d0 = az
	xi = base.B2i32(az != WI)
id:
	xj = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < xj {
		goto cI
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = xk
	if xk != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
cI:
	xl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = xl
	if xi != 0 {
		goto ie
	}
	id = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = id
	if id != 0 {
		goto ig
	}
	dF = 504
	dG = xl
	dH = ic
	goto v
ic:
	xg = 0
	xh = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if !(xg <= xh) {
		C = 499
		D = xg
		E = 1
		goto h
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d0 = WJ
	xi = base.B2i32(xh == 0)
	goto id
x:
	xF = 0
	*(*int32)(unsafe.Add(a, uint32(cm))) = xF
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[144])))
	cn = Fn10232(m, Xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cn
	if cn != 0 {
		goto ih
	}
	dF = 509
	dG = xF
	dH = ic
	goto v
cJ:
	m.Env.X_Py_Dealloc(m, xD)
	a = m.M
	cm = xE
	goto x
ie:
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[54])))
	ik = Fn10232(m, W2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ik
	if ik != 0 {
		goto ii
	}
	C = 507
	D = 0
	E = 1
	goto h
ig:
	xm = 0
	d1 = 1
	d2 = 504
	xn = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[93])))
	WL = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[35])))
	WM = m.Env.PyDict_SetItem(m, id, WK, WL)
	a = m.M
	if WM < xm {
		i = d2
		j = xm
		k = d1
		goto b
	}
	xo = m.G1
	ie = 0
	WN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	WO = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[50])))
	WP = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[145])))
	WQ = m.Env.PyDict_SetItem(m, WN, WO, WP)
	a = m.M
	if WQ < ie {
		i = d2
		j = ie
		k = d1
		goto b
	}
	ck = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[144])))
	WS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[52])))
	WT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	WU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[146])))
	ig = Fn10233(m, ck+829104, WR, WS, WT, WU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ig
	if ig == 0 {
		i = d2
		j = ie
		k = d1
		goto b
	}
	WV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	WW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(WW)+76)) = ih
	xp = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < xp {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = xp + 1
	ii = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xq = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < xq {
		goto K
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = xr
	if xr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
K:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cl
	xs = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[1])))
	WY = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[144])))
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	W0 = m.Env.PyDict_SetItem(m, WX, WY, WZ)
	a = m.M
	if W0 < cl {
		d = cl
		e = d2
		f = cl
		g = cl
		h = d1
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+132))
	xt = *(*int32)(unsafe.Add(a, uint32(ij)))
	if !(xt <= 1073741823) {
		cm = b + 132
		goto x
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = xu
	xv = b + 132
	if xu == 0 {
		xD = ij
		xE = xv
		goto cJ
	}
	cm = xv
	goto x
ii:
	W3 = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[147])))
	xw = Fn10234(m, ik, W4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = xw
	if xw == 0 {
		F = 507
		goto i
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+132))
	xx = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < xx {
		goto cK
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = xy
	if xy != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
cK:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = im
	xz = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[1])))
	W6 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[144])))
	W7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	W8 = m.Env.PyDict_SetItem(m, W5, W6, W7)
	a = m.M
	if !(im <= W8) {
		C = 507
		D = im
		E = 1
		goto h
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xA = *(*int32)(unsafe.Add(a, uint32(in)))
	if !(xA <= 1073741823) {
		cm = b + 140
		goto x
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = xB
	xC = b + 140
	if xB != 0 {
		cm = xC
		goto x
	}
	xD = in
	xE = xC
	goto cJ
ih:
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[148])))
	xI = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[59])))
	Xb = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	xJ = *(*int32)(unsafe.Add(a, uint32(Xb)+76))
	if xJ == 0 {
		goto ij
	}
	Xc = m.T0[xJ].(func(*base.Module, int32, int32, int32) int32)(m, cn, xI, xH)
	a = m.M
	xK = Xc
ik:
	xL = 0
	if xL <= xK {
		goto il
	}
	C = 509
	D = xL
	E = 1
	goto h
ij:
	Xd = m.Env.PyObject_SetAttr(m, cn, xI, xH)
	a = m.M
	xK = Xd
	goto ik
il:
	io = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xM = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < xM {
		goto cL
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = xN
	if xN != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cL:
	xO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = xO
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[51])))
	ip = Fn10232(m, Xf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ip
	if ip == 0 {
		s = 525
		t = xO
		goto e
	}
	Xg = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[149])))
	xP = Fn10234(m, ip, Xh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = xP
	co = 1
	xQ = 525
	if xP == 0 {
		dD = xQ
		dE = co
		goto w
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xR = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < xR {
		goto cM
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = xS
	if xS != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cM:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ir
	xT = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[1])))
	Xj = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[150])))
	Xk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Xl = m.Env.PyDict_SetItem(m, Xi, Xj, Xk)
	a = m.M
	if Xl < ir {
		l = xQ
		n = ir
		o = co
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+132))
	xU = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < xU {
		goto cN
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = xV
	if xV != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cN:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = it
	Xm = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[150])))
	cp = Fn10232(m, Xn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
	xW = 526
	if cp == it {
		i = xW
		j = it
		k = co
		goto b
	}
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[151])))
	xZ = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[59])))
	Xo = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(Xo)+76))
	if x0 == 0 {
		goto im
	}
	Xp = m.T0[x0].(func(*base.Module, int32, int32, int32) int32)(m, cp, xZ, xY)
	a = m.M
	x1 = Xp
in:
	x2 = 0
	if x1 < x2 {
		l = xW
		n = x2
		o = co
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	x3 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < x3 {
		goto cO
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = x4
	if x4 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cO:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iv
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[26])))
	cq = Fn10232(m, Xs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	if cq == iv {
		Mz = iv
		MA = co
		goto am
	}
	Xt = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[44])))
	Xu = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(Xu)+72))
	if x6 == 0 {
		goto io
	}
	Xv = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, cq, x5)
	a = m.M
	iw = Xv
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iw
	if iw != 0 {
		goto iq
	}
	F = 538
	goto i
im:
	Xq = m.Env.PyObject_SetAttr(m, cp, xZ, xY)
	a = m.M
	x1 = Xq
	goto in
io:
	Xw = m.Env.PyObject_GetAttr(m, cq, x5)
	a = m.M
	iw = Xw
	goto ip
iq:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+132))
	x7 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < x7 {
		goto cP
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = x8
	if x8 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
cP:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iy
	Xx = m.G1
	cr = 1
	Xy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Xz = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[152])))
	XA = m.Env.PyObject_RichCompare(m, Xy, Xz, int32(5))
	a = m.M
	x9 = Fn10235(m, XA)
	a = m.M
	if x9 < iy {
		Mz = iy
		MA = cr
		goto am
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ya = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ya {
		goto cQ
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = yb
	if yb != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
cQ:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iA
	if x9 == iA {
		goto ir
	}
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[28])))
	cs = Fn10232(m, XC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	if cs == 0 {
		My = iA
		goto an
	}
	XD = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[41])))
	XE = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(XE)+72))
	if yd == 0 {
		goto is
	}
	XF = m.T0[yd].(func(*base.Module, int32, int32) int32)(m, cs, yc)
	a = m.M
	iB = XF
it:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iB
	if iB == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ye = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < ye {
		goto cR
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = yf
	if yf != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cR:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iD
	XH = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[37])))
	ct = Fn10232(m, XI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	if ct == iD {
		My = iD
		goto an
	}
	XJ = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[41])))
	XK = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	yh = *(*int32)(unsafe.Add(a, uint32(XK)+72))
	if yh == 0 {
		goto iu
	}
	XL = m.T0[yh].(func(*base.Module, int32, int32) int32)(m, ct, yg)
	a = m.M
	a1 = XL
iv:
	if a1 == 0 {
		goto ao
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yi = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < yi {
		goto cS
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = yj
	if yj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
cS:
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	XN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = XN
	yl = m.Env.PyTuple_FromArray(m, b+144, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yl
	if yl != 0 {
		goto iw
	}
	x = 539
	y = yk
	z = a1
	goto f
y:
	yZ = 551
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[153])))
	aD = Fn10232(m, Yx)
	a = m.M
	if aD == 0 {
		dD = yZ
		dE = cr
		goto w
	}
	y0 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[154])))
	y2 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[59])))
	Yy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	y3 = *(*int32)(unsafe.Add(a, uint32(Yy)+76))
	if y3 == 0 {
		goto ix
	}
	Yz = m.T0[y3].(func(*base.Module, int32, int32, int32) int32)(m, aD, y2, y1)
	a = m.M
	y4 = Yz
iy:
	if y4 < 0 {
		l = yZ
		n = aD
		o = cr
		goto c
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < y5 {
		goto cT
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = y6
	if y6 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cT:
	c = m.Env.X_PyDict_NewPresized(m, int32(39))
	a = m.M
	if c != 0 {
		goto iz
	}
	C = 567
	D = 0
	E = cr
	goto h
cU:
	m.Env.X_Py_Dealloc(m, yY)
	a = m.M
	goto y
ir:
	X7 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[37])))
	aB = Fn10232(m, X8)
	a = m.M
	if aB != 0 {
		goto iA
	}
	C = 545
	D = 0
	E = cr
	goto h
is:
	XG = m.Env.PyObject_GetAttr(m, cs, yc)
	a = m.M
	iB = XG
	goto it
iu:
	XM = m.Env.PyObject_GetAttr(m, ct, yg)
	a = m.M
	a1 = XM
	goto iv
iw:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ym = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ym {
		goto cV
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = yn
	if yn != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
cV:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < yp {
		goto cW
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = yq
	if yq != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cW:
	yr = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[1])))
	XP = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[155])))
	XQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	XR = m.Env.PyDict_SetItem(m, XO, XP, XQ)
	a = m.M
	if !(0 <= XR) {
		C = 539
		D = yo
		E = 1
		goto h
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ys = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < ys {
		goto cX
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = yt
	if yt != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
cX:
	yu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yu
	iH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iH
	if iH == 0 {
		s = 541
		t = yu
		goto e
	}
	yv = 0
	d3 = 541
	yw = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[93])))
	XT = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[35])))
	XU = m.Env.PyDict_SetItem(m, iH, XS, XT)
	a = m.M
	if XU < yv {
		bm = d3
		bn = yv
		goto t
	}
	yx = m.G1
	iI = 0
	XV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	XW = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[50])))
	XX = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[156])))
	XY = m.Env.PyDict_SetItem(m, XV, XW, XX)
	a = m.M
	if XY < iI {
		bm = d3
		bn = iI
		goto t
	}
	cu = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[153])))
	X0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[52])))
	X1 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	X2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[157])))
	aA = Fn10233(m, cu+829120, XZ, X0, X1, X2)
	a = m.M
	if aA == 0 {
		bm = d3
		bn = iI
		goto t
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = iJ
	yy = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < yy {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = yy + 1
	iK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yz = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < yz {
		goto L
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = yA
	if yA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
L:
	yB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yB
	yC = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[1])))
	X5 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[153])))
	X6 = m.Env.PyDict_SetItem(m, X4, X5, aA)
	a = m.M
	if X6 < yB {
		Mu = d3
		Mv = aA
		goto ap
	}
	yD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < yD {
		goto y
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = yE
	if yE == 0 {
		yY = aA
		goto cU
	}
	goto y
iA:
	X9 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[41])))
	Ya = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	yG = *(*int32)(unsafe.Add(a, uint32(Ya)+72))
	if yG == 0 {
		goto iB
	}
	Yb = m.T0[yG].(func(*base.Module, int32, int32) int32)(m, aB, yF)
	a = m.M
	iL = Yb
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iL
	if iL != 0 {
		goto iD
	}
	x = 545
	y = 0
	z = aB
	goto f
iB:
	Yc = m.Env.PyObject_GetAttr(m, aB, yF)
	a = m.M
	iL = Yc
	goto iC
iD:
	yH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < yH {
		goto cY
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = yI
	if yI != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cY:
	yJ = 0
	yK = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[1])))
	Ye = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[158])))
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Yg = m.Env.PyDict_SetItem(m, Yd, Ye, Yf)
	a = m.M
	if !(yJ <= Yg) {
		C = 545
		D = yJ
		E = 1
		goto h
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yL = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < yL {
		goto cZ
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = yM
	if yM != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
cZ:
	yN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yN
	iN = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iN
	if iN == 0 {
		s = 547
		t = yN
		goto e
	}
	yO = 0
	d4 = 547
	yP = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[93])))
	Yi = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[35])))
	Yj = m.Env.PyDict_SetItem(m, iN, Yh, Yi)
	a = m.M
	if Yj < yO {
		bm = d4
		bn = yO
		goto t
	}
	yQ = m.G1
	iO = 0
	Yk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Yl = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[50])))
	Ym = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[156])))
	Yn = m.Env.PyDict_SetItem(m, Yk, Yl, Ym)
	a = m.M
	if Yn < iO {
		bm = d4
		bn = iO
		goto t
	}
	cv = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[153])))
	Yp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[52])))
	Yq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	Yr = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[159])))
	aC = Fn10233(m, cv+829136, Yo, Yp, Yq, Yr)
	a = m.M
	if aC == 0 {
		bm = d4
		bn = iO
		goto t
	}
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = iP
	yR = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < yR {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = yR + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yS = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < yS {
		goto M
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = yT
	if yT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
M:
	yU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yU
	yV = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[1])))
	Yu = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[153])))
	Yv = m.Env.PyDict_SetItem(m, Yt, Yu, aC)
	a = m.M
	if Yv < yU {
		Mu = d4
		Mv = aC
		goto ap
	}
	yW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < yW {
		goto y
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = yX
	if yX != 0 {
		goto y
	}
	yY = aC
	goto cU
ix:
	YA = m.Env.PyObject_SetAttr(m, aD, y2, y1)
	a = m.M
	y4 = YA
	goto iy
iz:
	YB = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[27])))
	cw = Fn10232(m, YC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	if cw == 0 {
		x = 567
		y = 0
		z = c
		goto f
	}
	YD = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[160])))
	YE = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(YE)+72))
	if y8 == 0 {
		goto iE
	}
	YF = m.T0[y8].(func(*base.Module, int32, int32) int32)(m, cw, y7)
	a = m.M
	iR = YF
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iR
	if iR == 0 {
		goto aq
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	y9 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < y9 {
		goto c0
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = za
	if za != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
c0:
	zb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = zb
	YH = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[23])))
	cx = Fn10232(m, YI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	if cx != 0 {
		goto iG
	}
	x = 567
	y = zb
	z = c
	goto f
iE:
	YG = m.Env.PyObject_GetAttr(m, cw, y7)
	a = m.M
	iR = YG
	goto iF
iG:
	YJ = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[161])))
	YK = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	zd = *(*int32)(unsafe.Add(a, uint32(YK)+72))
	if zd == 0 {
		goto iH
	}
	YL = m.T0[zd].(func(*base.Module, int32, int32) int32)(m, cx, zc)
	a = m.M
	Z = YL
iI:
	if Z == 0 {
		goto aq
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ze = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < ze {
		goto c1
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = zf
	if zf != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
c1:
	zg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = zg
	YN = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[160])))
	YO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(YO)+72))
	if zi == zg {
		goto iJ
	}
	YP = m.T0[zi].(func(*base.Module, int32, int32) int32)(m, Z, zh)
	a = m.M
	iU = YP
iK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iU
	if iU != 0 {
		goto iL
	}
	u = 567
	v = Z
	w = c
	goto g
iH:
	YM = m.Env.PyObject_GetAttr(m, cx, zc)
	a = m.M
	Z = YM
	goto iI
iJ:
	YQ = m.Env.PyObject_GetAttr(m, Z, zh)
	a = m.M
	iU = YQ
	goto iK
iL:
	zj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < zj {
		goto c2
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = zk
	if zk != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c2:
	zl = 0
	A = 567
	YR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	YS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	YT = m.Env.PyDict_SetItem(m, c, YR, YS)
	a = m.M
	if YT < zl {
		N = zl
		goto j
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	zm = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < zm {
		goto c3
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = zn
	if zn != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
c3:
	zo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = zo
	iW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	zp = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < zp {
		goto c4
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = zq
	if zq != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
c4:
	zr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = zr
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[27])))
	cy = Fn10232(m, YV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	if cy == zr {
		Ms = zo
		goto ar
	}
	YW = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[162])))
	YX = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(YX)+72))
	if zt == 0 {
		goto iM
	}
	YY = m.T0[zt].(func(*base.Module, int32, int32) int32)(m, cy, zs)
	a = m.M
	iX = YY
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iX
	if iX == 0 {
		goto as
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	zu = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < zu {
		goto c5
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = zv
	if zv != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
c5:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iZ
	Y0 = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[23])))
	cz = Fn10232(m, Y1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	if cz == iZ {
		Ms = iZ
		goto ar
	}
	Y2 = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[161])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	zx = *(*int32)(unsafe.Add(a, uint32(Y3)+72))
	if zx == 0 {
		goto iO
	}
	Y4 = m.T0[zx].(func(*base.Module, int32, int32) int32)(m, cz, zw)
	a = m.M
	aa = Y4
iP:
	if aa == 0 {
		goto as
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	zy = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < zy {
		goto c6
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = zz
	if zz != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
c6:
	zA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = zA
	Y6 = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[162])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(Y7)+72))
	if zC == zA {
		goto iQ
	}
	Y8 = m.T0[zC].(func(*base.Module, int32, int32) int32)(m, aa, zB)
	a = m.M
	i1 = Y8
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i1
	if i1 != 0 {
		goto iS
	}
	u = 568
	v = aa
	w = c
	goto g
iM:
	YZ = m.Env.PyObject_GetAttr(m, cy, zs)
	a = m.M
	iX = YZ
	goto iN
iO:
	Y5 = m.Env.PyObject_GetAttr(m, cz, zw)
	a = m.M
	aa = Y5
	goto iP
iQ:
	Y9 = m.Env.PyObject_GetAttr(m, aa, zB)
	a = m.M
	i1 = Y9
	goto iR
iS:
	zD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zD {
		goto c7
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zE
	if zE != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
c7:
	zF = 0
	Za = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Zb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Zc = m.Env.PyDict_SetItem(m, c, Za, Zb)
	a = m.M
	if Zc < zF {
		N = zF
		goto j
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	zG = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < zG {
		goto c8
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = zH
	if zH != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
c8:
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = zI
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	zJ = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < zJ {
		goto c9
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = zK
	if zK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
c9:
	zL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = zL
	Zd = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[27])))
	cA = Fn10232(m, Ze)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	if cA == zL {
		Mq = zI
		goto at
	}
	Zf = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[163])))
	Zg = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	zN = *(*int32)(unsafe.Add(a, uint32(Zg)+72))
	if zN == 0 {
		goto iT
	}
	Zh = m.T0[zN].(func(*base.Module, int32, int32) int32)(m, cA, zM)
	a = m.M
	i4 = Zh
iU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i4
	if i4 == 0 {
		goto au
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	zO = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < zO {
		goto da
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = zP
	if zP != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
da:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i6
	Zj = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[23])))
	cB = Fn10232(m, Zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	if cB == i6 {
		Mq = i6
		goto at
	}
	Zl = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[161])))
	Zm = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	zR = *(*int32)(unsafe.Add(a, uint32(Zm)+72))
	if zR == 0 {
		goto iV
	}
	Zn = m.T0[zR].(func(*base.Module, int32, int32) int32)(m, cB, zQ)
	a = m.M
	ab = Zn
iW:
	if ab == 0 {
		goto au
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	zS = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < zS {
		goto db
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = zT
	if zT != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
db:
	zU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = zU
	Zp = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[163])))
	Zq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	zW = *(*int32)(unsafe.Add(a, uint32(Zq)+72))
	if zW == zU {
		goto iX
	}
	Zr = m.T0[zW].(func(*base.Module, int32, int32) int32)(m, ab, zV)
	a = m.M
	i8 = Zr
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i8
	if i8 != 0 {
		goto iZ
	}
	u = 569
	v = ab
	w = c
	goto g
iT:
	Zi = m.Env.PyObject_GetAttr(m, cA, zM)
	a = m.M
	i4 = Zi
	goto iU
iV:
	Zo = m.Env.PyObject_GetAttr(m, cB, zQ)
	a = m.M
	ab = Zo
	goto iW
iX:
	Zs = m.Env.PyObject_GetAttr(m, ab, zV)
	a = m.M
	i8 = Zs
	goto iY
iZ:
	zX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < zX {
		goto dc
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = zY
	if zY != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dc:
	zZ = 0
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Zu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Zv = m.Env.PyDict_SetItem(m, c, Zt, Zu)
	a = m.M
	if Zv < zZ {
		N = zZ
		goto j
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	z0 = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < z0 {
		goto dd
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = z1
	if z1 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
dd:
	z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z2
	ja = *(*int32)(unsafe.Add(a, uint32(b)+140))
	z3 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < z3 {
		goto de
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = z4
	if z4 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
de:
	z5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z5
	Zw = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[27])))
	cC = Fn10232(m, Zx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	if cC == z5 {
		Mo = z2
		goto av
	}
	Zy = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[164])))
	Zz = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	z7 = *(*int32)(unsafe.Add(a, uint32(Zz)+72))
	if z7 == 0 {
		goto i0
	}
	ZA = m.T0[z7].(func(*base.Module, int32, int32) int32)(m, cC, z6)
	a = m.M
	jb = ZA
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jb
	if jb == 0 {
		goto aw
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	z8 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < z8 {
		goto df
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = z9
	if z9 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
df:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jd
	ZC = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[23])))
	cD = Fn10232(m, ZD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	if cD == jd {
		Mo = jd
		goto av
	}
	ZE = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[161])))
	ZF = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	Ab = *(*int32)(unsafe.Add(a, uint32(ZF)+72))
	if Ab == 0 {
		goto i2
	}
	ZG = m.T0[Ab].(func(*base.Module, int32, int32) int32)(m, cD, Aa)
	a = m.M
	ac = ZG
i3:
	if ac == 0 {
		goto aw
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ac = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Ac {
		goto dg
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Ad
	if Ad != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
dg:
	Ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ae
	ZI = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[164])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Ag = *(*int32)(unsafe.Add(a, uint32(ZJ)+72))
	if Ag == Ae {
		goto i4
	}
	ZK = m.T0[Ag].(func(*base.Module, int32, int32) int32)(m, ac, Af)
	a = m.M
	jf = ZK
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jf
	if jf != 0 {
		goto i6
	}
	u = 570
	v = ac
	w = c
	goto g
i0:
	ZB = m.Env.PyObject_GetAttr(m, cC, z6)
	a = m.M
	jb = ZB
	goto i1
i2:
	ZH = m.Env.PyObject_GetAttr(m, cD, Aa)
	a = m.M
	ac = ZH
	goto i3
i4:
	ZL = m.Env.PyObject_GetAttr(m, ac, Af)
	a = m.M
	jf = ZL
	goto i5
i6:
	Ah = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Ah {
		goto dh
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Ai
	if Ai != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dh:
	Aj = 0
	ZM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ZO = m.Env.PyDict_SetItem(m, c, ZM, ZN)
	a = m.M
	if ZO < Aj {
		N = Aj
		goto j
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ak = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Ak {
		goto di
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Al
	if Al != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
di:
	Am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Am
	jh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	An = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < An {
		goto dj
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = Ao
	if Ao != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
dj:
	Ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ap
	ZP = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[27])))
	cE = Fn10232(m, ZQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cE
	if cE == Ap {
		Mm = Am
		goto ax
	}
	ZR = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[165])))
	ZS = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(ZS)+72))
	if Ar == 0 {
		goto i7
	}
	ZT = m.T0[Ar].(func(*base.Module, int32, int32) int32)(m, cE, Aq)
	a = m.M
	ji = ZT
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ji
	if ji == 0 {
		goto ay
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	As = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < As {
		goto dk
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = At
	if At != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
dk:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jk
	ZV = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[23])))
	cF = Fn10232(m, ZW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if cF == jk {
		Mm = jk
		goto ax
	}
	ZX = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[161])))
	ZY = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	Av = *(*int32)(unsafe.Add(a, uint32(ZY)+72))
	if Av == 0 {
		goto i9
	}
	ZZ = m.T0[Av].(func(*base.Module, int32, int32) int32)(m, cF, Au)
	a = m.M
	ad = ZZ
ja:
	if ad == 0 {
		goto ay
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Aw = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Aw {
		goto dl
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Ax
	if Ax != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
dl:
	Ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ay
	Z1 = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[165])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(Z2)+72))
	if AA == Ay {
		goto jb
	}
	Z3 = m.T0[AA].(func(*base.Module, int32, int32) int32)(m, ad, Az)
	a = m.M
	jm = Z3
jc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jm
	if jm != 0 {
		goto jd
	}
	u = 571
	v = ad
	w = c
	goto g
i7:
	ZU = m.Env.PyObject_GetAttr(m, cE, Aq)
	a = m.M
	ji = ZU
	goto i8
i9:
	Z0 = m.Env.PyObject_GetAttr(m, cF, Au)
	a = m.M
	ad = Z0
	goto ja
jb:
	Z4 = m.Env.PyObject_GetAttr(m, ad, Az)
	a = m.M
	jm = Z4
	goto jc
jd:
	AB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < AB {
		goto dm
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = AC
	if AC != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dm:
	AD = 0
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Z6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Z7 = m.Env.PyDict_SetItem(m, c, Z5, Z6)
	a = m.M
	if Z7 < AD {
		N = AD
		goto j
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	AE = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < AE {
		goto dn
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = AF
	if AF != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
dn:
	AG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = AG
	jo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	AH = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < AH {
		goto do
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = AI
	if AI != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
do:
	AJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = AJ
	Z8 = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[27])))
	cG = Fn10232(m, Z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	if cG == AJ {
		Mk = AG
		goto az
	}
	aaa = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[166])))
	aab = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	AL = *(*int32)(unsafe.Add(a, uint32(aab)+72))
	if AL == 0 {
		goto je
	}
	aac = m.T0[AL].(func(*base.Module, int32, int32) int32)(m, cG, AK)
	a = m.M
	jp = aac
jf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jp
	if jp == 0 {
		goto aA
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	AM = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < AM {
		goto dp
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = AN
	if AN != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
dp:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jr
	aae = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[23])))
	cH = Fn10232(m, aaf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	if cH == jr {
		Mk = jr
		goto az
	}
	aag = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[161])))
	aah = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	AP = *(*int32)(unsafe.Add(a, uint32(aah)+72))
	if AP == 0 {
		goto jg
	}
	aai = m.T0[AP].(func(*base.Module, int32, int32) int32)(m, cH, AO)
	a = m.M
	ae = aai
jh:
	if ae == 0 {
		goto aA
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+140))
	AQ = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < AQ {
		goto dq
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = AR
	if AR != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
dq:
	AS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = AS
	aak = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[166])))
	aal = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	AU = *(*int32)(unsafe.Add(a, uint32(aal)+72))
	if AU == AS {
		goto ji
	}
	aam = m.T0[AU].(func(*base.Module, int32, int32) int32)(m, ae, AT)
	a = m.M
	jt = aam
jj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jt
	if jt != 0 {
		goto jk
	}
	u = 572
	v = ae
	w = c
	goto g
je:
	aad = m.Env.PyObject_GetAttr(m, cG, AK)
	a = m.M
	jp = aad
	goto jf
jg:
	aaj = m.Env.PyObject_GetAttr(m, cH, AO)
	a = m.M
	ae = aaj
	goto jh
ji:
	aan = m.Env.PyObject_GetAttr(m, ae, AT)
	a = m.M
	jt = aan
	goto jj
jk:
	AV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < AV {
		goto dr
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = AW
	if AW != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dr:
	AX = 0
	aao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aap = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aaq = m.Env.PyDict_SetItem(m, c, aao, aap)
	a = m.M
	if aaq < AX {
		N = AX
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+132))
	AY = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < AY {
		goto ds
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = AZ
	if AZ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
ds:
	A0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A0
	jv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	A1 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < A1 {
		goto dt
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = A2
	if A2 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
dt:
	A3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A3
	aar = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[27])))
	cI = Fn10232(m, aas)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	if cI == A3 {
		Mi = A0
		goto aB
	}
	aat = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[167])))
	aau = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	A5 = *(*int32)(unsafe.Add(a, uint32(aau)+72))
	if A5 == 0 {
		goto jl
	}
	aav = m.T0[A5].(func(*base.Module, int32, int32) int32)(m, cI, A4)
	a = m.M
	jw = aav
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jw
	if jw == 0 {
		goto aC
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	A6 = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < A6 {
		goto du
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = A7
	if A7 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
du:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jy
	aax = m.G1
	aay = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[23])))
	cJ = Fn10232(m, aay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	if cJ == jy {
		Mi = jy
		goto aB
	}
	aaz = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[161])))
	aaA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	A9 = *(*int32)(unsafe.Add(a, uint32(aaA)+72))
	if A9 == 0 {
		goto jn
	}
	aaB = m.T0[A9].(func(*base.Module, int32, int32) int32)(m, cJ, A8)
	a = m.M
	af = aaB
jo:
	if af == 0 {
		goto aC
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ba = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < Ba {
		goto dv
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = Bb
	if Bb != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
dv:
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Bc
	aaD = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[167])))
	aaE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(aaE)+72))
	if Be == Bc {
		goto jp
	}
	aaF = m.T0[Be].(func(*base.Module, int32, int32) int32)(m, af, Bd)
	a = m.M
	jA = aaF
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jA
	if jA != 0 {
		goto jr
	}
	u = 573
	v = af
	w = c
	goto g
jl:
	aaw = m.Env.PyObject_GetAttr(m, cI, A4)
	a = m.M
	jw = aaw
	goto jm
jn:
	aaC = m.Env.PyObject_GetAttr(m, cJ, A8)
	a = m.M
	af = aaC
	goto jo
jp:
	aaG = m.Env.PyObject_GetAttr(m, af, Bd)
	a = m.M
	jA = aaG
	goto jq
jr:
	Bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bf {
		goto dw
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Bg
	if Bg != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
dw:
	Bh = 0
	aaH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aaI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aaJ = m.Env.PyDict_SetItem(m, c, aaH, aaI)
	a = m.M
	if aaJ < Bh {
		N = Bh
		goto j
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Bi = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < Bi {
		goto dx
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = Bj
	if Bj != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
dx:
	Bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bk
	jC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Bl = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < Bl {
		goto dy
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = Bm
	if Bm != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dy:
	Bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Bn
	aaK = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[27])))
	cK = Fn10232(m, aaL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	if cK == Bn {
		Mg = Bk
		goto aD
	}
	aaM = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[168])))
	aaN = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	Bp = *(*int32)(unsafe.Add(a, uint32(aaN)+72))
	if Bp == 0 {
		goto js
	}
	aaO = m.T0[Bp].(func(*base.Module, int32, int32) int32)(m, cK, Bo)
	a = m.M
	jD = aaO
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jD
	if jD == 0 {
		goto aE
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Bq = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Bq {
		goto dz
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Br
	if Br != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
dz:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jF
	aaQ = m.G1
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ)+uint32(_consts[23])))
	cL = Fn10232(m, aaR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	if cL == jF {
		Mg = jF
		goto aD
	}
	aaS = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[161])))
	aaT = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	Bt = *(*int32)(unsafe.Add(a, uint32(aaT)+72))
	if Bt == 0 {
		goto ju
	}
	aaU = m.T0[Bt].(func(*base.Module, int32, int32) int32)(m, cL, Bs)
	a = m.M
	ag = aaU
jv:
	if ag == 0 {
		goto aE
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Bu = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Bu {
		goto dA
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Bv
	if Bv != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dA:
	Bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Bw
	aaW = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[168])))
	aaX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	By = *(*int32)(unsafe.Add(a, uint32(aaX)+72))
	if By == Bw {
		goto jw
	}
	aaY = m.T0[By].(func(*base.Module, int32, int32) int32)(m, ag, Bx)
	a = m.M
	jH = aaY
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jH
	if jH != 0 {
		goto jy
	}
	u = 574
	v = ag
	w = c
	goto g
js:
	aaP = m.Env.PyObject_GetAttr(m, cK, Bo)
	a = m.M
	jD = aaP
	goto jt
ju:
	aaV = m.Env.PyObject_GetAttr(m, cL, Bs)
	a = m.M
	ag = aaV
	goto jv
jw:
	aaZ = m.Env.PyObject_GetAttr(m, ag, Bx)
	a = m.M
	jH = aaZ
	goto jx
jy:
	Bz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Bz {
		goto dB
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = BA
	if BA != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
dB:
	BB = 0
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aa2 = m.Env.PyDict_SetItem(m, c, aa0, aa1)
	a = m.M
	if aa2 < BB {
		N = BB
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	BC = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < BC {
		goto dC
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = BD
	if BD != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dC:
	BE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BE
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	BF = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < BF {
		goto dD
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = BG
	if BG != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
dD:
	BH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = BH
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[27])))
	cM = Fn10232(m, aa4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	if cM == BH {
		Me = BE
		goto aF
	}
	aa5 = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[169])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	BJ = *(*int32)(unsafe.Add(a, uint32(aa6)+72))
	if BJ == 0 {
		goto jz
	}
	aa7 = m.T0[BJ].(func(*base.Module, int32, int32) int32)(m, cM, BI)
	a = m.M
	jK = aa7
jA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jK
	if jK == 0 {
		goto aG
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	BK = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < BK {
		goto dE
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = BL
	if BL != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
dE:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jM
	aa9 = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[23])))
	cN = Fn10232(m, aba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
	if cN == jM {
		Me = jM
		goto aF
	}
	abb = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[161])))
	abc = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	BN = *(*int32)(unsafe.Add(a, uint32(abc)+72))
	if BN == 0 {
		goto jB
	}
	abd = m.T0[BN].(func(*base.Module, int32, int32) int32)(m, cN, BM)
	a = m.M
	ah = abd
jC:
	if ah == 0 {
		goto aG
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	BO = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < BO {
		goto dF
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = BP
	if BP != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
dF:
	BQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = BQ
	abf = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[169])))
	abg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(abg)+72))
	if BS == BQ {
		goto jD
	}
	abh = m.T0[BS].(func(*base.Module, int32, int32) int32)(m, ah, BR)
	a = m.M
	jO = abh
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jO
	if jO != 0 {
		goto jF
	}
	u = 575
	v = ah
	w = c
	goto g
jz:
	aa8 = m.Env.PyObject_GetAttr(m, cM, BI)
	a = m.M
	jK = aa8
	goto jA
jB:
	abe = m.Env.PyObject_GetAttr(m, cN, BM)
	a = m.M
	ah = abe
	goto jC
jD:
	abi = m.Env.PyObject_GetAttr(m, ah, BR)
	a = m.M
	jO = abi
	goto jE
jF:
	BT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < BT {
		goto dG
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = BU
	if BU != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dG:
	BV = 0
	abj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	abk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	abl = m.Env.PyDict_SetItem(m, c, abj, abk)
	a = m.M
	if abl < BV {
		N = BV
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	BW = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < BW {
		goto dH
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = BX
	if BX != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
dH:
	BY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BY
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	BZ = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < BZ {
		goto dI
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = B0
	if B0 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
dI:
	B1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B1
	abm = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[27])))
	cO = Fn10232(m, abn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cO
	if cO == B1 {
		Mc = BY
		goto aH
	}
	abo = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[170])))
	abp = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(abp)+72))
	if B3 == 0 {
		goto jG
	}
	abq = m.T0[B3].(func(*base.Module, int32, int32) int32)(m, cO, B2)
	a = m.M
	jR = abq
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jR
	if jR == 0 {
		goto aI
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	B4 = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < B4 {
		goto dJ
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = B5
	if B5 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
dJ:
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jT
	abs = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[23])))
	cP = Fn10232(m, abt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	if cP == jT {
		Mc = jT
		goto aH
	}
	abu = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[161])))
	abv = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(abv)+72))
	if B7 == 0 {
		goto jI
	}
	abw = m.T0[B7].(func(*base.Module, int32, int32) int32)(m, cP, B6)
	a = m.M
	ai = abw
jJ:
	if ai == 0 {
		goto aI
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	B8 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < B8 {
		goto dK
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = B9
	if B9 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
dK:
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ca
	aby = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[170])))
	abz = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Cc = *(*int32)(unsafe.Add(a, uint32(abz)+72))
	if Cc == Ca {
		goto jK
	}
	abA = m.T0[Cc].(func(*base.Module, int32, int32) int32)(m, ai, Cb)
	a = m.M
	jV = abA
jL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jV
	if jV != 0 {
		goto jM
	}
	u = 576
	v = ai
	w = c
	goto g
jG:
	abr = m.Env.PyObject_GetAttr(m, cO, B2)
	a = m.M
	jR = abr
	goto jH
jI:
	abx = m.Env.PyObject_GetAttr(m, cP, B6)
	a = m.M
	ai = abx
	goto jJ
jK:
	abB = m.Env.PyObject_GetAttr(m, ai, Cb)
	a = m.M
	jV = abB
	goto jL
jM:
	Cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Cd {
		goto dL
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Ce
	if Ce != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dL:
	Cf = 0
	abC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	abD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	abE = m.Env.PyDict_SetItem(m, c, abC, abD)
	a = m.M
	if abE < Cf {
		N = Cf
		goto j
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Cg = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < Cg {
		goto dM
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = Ch
	if Ch != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
dM:
	Ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ci
	jX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Cj = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Cj {
		goto dN
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = Ck
	if Ck != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
dN:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Cl
	abF = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[27])))
	cQ = Fn10232(m, abG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	if cQ == Cl {
		Ma = Ci
		goto aJ
	}
	abH = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[171])))
	abI = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	Cn = *(*int32)(unsafe.Add(a, uint32(abI)+72))
	if Cn == 0 {
		goto jN
	}
	abJ = m.T0[Cn].(func(*base.Module, int32, int32) int32)(m, cQ, Cm)
	a = m.M
	jY = abJ
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jY
	if jY == 0 {
		goto aK
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Co = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < Co {
		goto dO
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = Cp
	if Cp != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
dO:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j0
	abL = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(abL)+uint32(_consts[23])))
	cR = Fn10232(m, abM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	if cR == j0 {
		Ma = j0
		goto aJ
	}
	abN = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[161])))
	abO = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	Cr = *(*int32)(unsafe.Add(a, uint32(abO)+72))
	if Cr == 0 {
		goto jP
	}
	abP = m.T0[Cr].(func(*base.Module, int32, int32) int32)(m, cR, Cq)
	a = m.M
	aj = abP
jQ:
	if aj == 0 {
		goto aK
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Cs = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Cs {
		goto dP
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = Ct
	if Ct != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
dP:
	Cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Cu
	abR = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(abR)+uint32(_consts[171])))
	abS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(abS)+72))
	if Cw == Cu {
		goto jR
	}
	abT = m.T0[Cw].(func(*base.Module, int32, int32) int32)(m, aj, Cv)
	a = m.M
	j2 = abT
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j2
	if j2 != 0 {
		goto jT
	}
	u = 577
	v = aj
	w = c
	goto g
jN:
	abK = m.Env.PyObject_GetAttr(m, cQ, Cm)
	a = m.M
	jY = abK
	goto jO
jP:
	abQ = m.Env.PyObject_GetAttr(m, cR, Cq)
	a = m.M
	aj = abQ
	goto jQ
jR:
	abU = m.Env.PyObject_GetAttr(m, aj, Cv)
	a = m.M
	j2 = abU
	goto jS
jT:
	Cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Cx {
		goto dQ
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Cy
	if Cy != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dQ:
	Cz = 0
	abV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	abW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	abX = m.Env.PyDict_SetItem(m, c, abV, abW)
	a = m.M
	if abX < Cz {
		N = Cz
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	CA = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < CA {
		goto dR
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = CB
	if CB != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
dR:
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = CC
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	CD = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < CD {
		goto dS
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = CE
	if CE != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
dS:
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = CF
	abY = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[27])))
	cS = Fn10232(m, abZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cS
	if cS == CF {
		L4 = CC
		goto aL
	}
	ab0 = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(ab0)+uint32(_consts[172])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	CH = *(*int32)(unsafe.Add(a, uint32(ab1)+72))
	if CH == 0 {
		goto jU
	}
	ab2 = m.T0[CH].(func(*base.Module, int32, int32) int32)(m, cS, CG)
	a = m.M
	j5 = ab2
jV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j5
	if j5 == 0 {
		goto aM
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	CI = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < CI {
		goto dT
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = CJ
	if CJ != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
dT:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j7
	ab4 = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[23])))
	cT = Fn10232(m, ab5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	if cT == j7 {
		L4 = j7
		goto aL
	}
	ab6 = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[161])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	CL = *(*int32)(unsafe.Add(a, uint32(ab7)+72))
	if CL == 0 {
		goto jW
	}
	ab8 = m.T0[CL].(func(*base.Module, int32, int32) int32)(m, cT, CK)
	a = m.M
	ak = ab8
jX:
	if ak == 0 {
		goto aM
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	CM = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < CM {
		goto dU
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = CN
	if CN != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
dU:
	CO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = CO
	aca = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[172])))
	acb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(acb)+72))
	if CQ == CO {
		goto jY
	}
	acc = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, ak, CP)
	a = m.M
	j9 = acc
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j9
	if j9 != 0 {
		goto j0
	}
	u = 579
	v = ak
	w = c
	goto g
jU:
	ab3 = m.Env.PyObject_GetAttr(m, cS, CG)
	a = m.M
	j5 = ab3
	goto jV
jW:
	ab9 = m.Env.PyObject_GetAttr(m, cT, CK)
	a = m.M
	ak = ab9
	goto jX
jY:
	acd = m.Env.PyObject_GetAttr(m, ak, CP)
	a = m.M
	j9 = acd
	goto jZ
j0:
	CR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < CR {
		goto dV
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = CS
	if CS != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dV:
	CT = 0
	ace = *(*int32)(unsafe.Add(a, uint32(b)+132))
	acf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	acg = m.Env.PyDict_SetItem(m, c, ace, acf)
	a = m.M
	if acg < CT {
		N = CT
		goto j
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+132))
	CU = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < CU {
		goto dW
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = CV
	if CV != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
dW:
	CW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = CW
	kb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	CX = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < CX {
		goto dX
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = CY
	if CY != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
dX:
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = CZ
	ach = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[27])))
	cU = Fn10232(m, aci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	if cU == CZ {
		L0 = CW
		goto aN
	}
	acj = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[173])))
	ack = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	C1 = *(*int32)(unsafe.Add(a, uint32(ack)+72))
	if C1 == 0 {
		goto j1
	}
	acl = m.T0[C1].(func(*base.Module, int32, int32) int32)(m, cU, C0)
	a = m.M
	kc = acl
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kc
	if kc == 0 {
		goto aO
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	C2 = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < C2 {
		goto dY
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = C3
	if C3 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
dY:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ke
	acn = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[23])))
	cV = Fn10232(m, aco)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cV
	if cV == ke {
		L0 = ke
		goto aN
	}
	acp = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[161])))
	acq = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	C5 = *(*int32)(unsafe.Add(a, uint32(acq)+72))
	if C5 == 0 {
		goto j3
	}
	acr = m.T0[C5].(func(*base.Module, int32, int32) int32)(m, cV, C4)
	a = m.M
	al = acr
j4:
	if al == 0 {
		goto aO
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	C6 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < C6 {
		goto dZ
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = C7
	if C7 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
dZ:
	C8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C8
	act = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[174])))
	acu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Da = *(*int32)(unsafe.Add(a, uint32(acu)+72))
	if Da == C8 {
		goto j5
	}
	acv = m.T0[Da].(func(*base.Module, int32, int32) int32)(m, al, C9)
	a = m.M
	kg = acv
j6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kg
	if kg != 0 {
		goto j7
	}
	u = 580
	v = al
	w = c
	goto g
j1:
	acm = m.Env.PyObject_GetAttr(m, cU, C0)
	a = m.M
	kc = acm
	goto j2
j3:
	acs = m.Env.PyObject_GetAttr(m, cV, C4)
	a = m.M
	al = acs
	goto j4
j5:
	acw = m.Env.PyObject_GetAttr(m, al, C9)
	a = m.M
	kg = acw
	goto j6
j7:
	Db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Db {
		goto d0
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Dc
	if Dc != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d0:
	Dd = 0
	acx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	acy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	acz = m.Env.PyDict_SetItem(m, c, acx, acy)
	a = m.M
	if acz < Dd {
		J = A
		K = Dd
		L = c
		goto k
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	De = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < De {
		goto d1
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = Df
	if Df != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
d1:
	Dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Dg
	ki = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Dh = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < Dh {
		goto d2
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = Di
	if Di != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
d2:
	Dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Dj
	acA = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[27])))
	cW = Fn10232(m, acB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	if cW == Dj {
		LY = Dg
		goto aP
	}
	acC = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(acC)+uint32(_consts[175])))
	acD = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	Dl = *(*int32)(unsafe.Add(a, uint32(acD)+72))
	if Dl == 0 {
		goto j8
	}
	acE = m.T0[Dl].(func(*base.Module, int32, int32) int32)(m, cW, Dk)
	a = m.M
	kj = acE
j9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kj
	if kj == 0 {
		goto aQ
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Dm = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < Dm {
		goto d3
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = Dn
	if Dn != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
d3:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kl
	acG = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[23])))
	cX = Fn10232(m, acH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	if cX == kl {
		LY = kl
		goto aP
	}
	acI = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[161])))
	acJ = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	Dp = *(*int32)(unsafe.Add(a, uint32(acJ)+72))
	if Dp == 0 {
		goto ka
	}
	acK = m.T0[Dp].(func(*base.Module, int32, int32) int32)(m, cX, Do)
	a = m.M
	am = acK
kb:
	if am == 0 {
		goto aQ
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Dq = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < Dq {
		goto d4
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = Dr
	if Dr != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
d4:
	Ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ds
	acM = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[175])))
	acN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Du = *(*int32)(unsafe.Add(a, uint32(acN)+72))
	if Du == Ds {
		goto kc
	}
	acO = m.T0[Du].(func(*base.Module, int32, int32) int32)(m, am, Dt)
	a = m.M
	kn = acO
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kn
	if kn != 0 {
		goto ke
	}
	u = 581
	v = am
	w = c
	goto g
j8:
	acF = m.Env.PyObject_GetAttr(m, cW, Dk)
	a = m.M
	kj = acF
	goto j9
ka:
	acL = m.Env.PyObject_GetAttr(m, cX, Do)
	a = m.M
	am = acL
	goto kb
kc:
	acP = m.Env.PyObject_GetAttr(m, am, Dt)
	a = m.M
	kn = acP
	goto kd
ke:
	Dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Dv {
		goto d5
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Dw
	if Dw != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
d5:
	Dx = 0
	acQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	acR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	acS = m.Env.PyDict_SetItem(m, c, acQ, acR)
	a = m.M
	if acS < Dx {
		J = A
		K = Dx
		L = c
		goto k
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Dy = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < Dy {
		goto d6
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = Dz
	if Dz != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
d6:
	DA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = DA
	kp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	DB = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < DB {
		goto d7
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = DC
	if DC != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
d7:
	DD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = DD
	acT = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(acT)+uint32(_consts[27])))
	cY = Fn10232(m, acU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	if cY == DD {
		LW = DA
		goto aR
	}
	acV = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(acV)+uint32(_consts[176])))
	acW = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	DF = *(*int32)(unsafe.Add(a, uint32(acW)+72))
	if DF == 0 {
		goto kf
	}
	acX = m.T0[DF].(func(*base.Module, int32, int32) int32)(m, cY, DE)
	a = m.M
	kq = acX
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kq
	if kq == 0 {
		goto aS
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	DG = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < DG {
		goto d8
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = DH
	if DH != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
d8:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ks
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[23])))
	cZ = Fn10232(m, ac0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	if cZ == ks {
		LW = ks
		goto aR
	}
	ac1 = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[161])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	DJ = *(*int32)(unsafe.Add(a, uint32(ac2)+72))
	if DJ == 0 {
		goto kh
	}
	ac3 = m.T0[DJ].(func(*base.Module, int32, int32) int32)(m, cZ, DI)
	a = m.M
	an = ac3
ki:
	if an == 0 {
		goto aS
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	DK = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < DK {
		goto d9
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = DL
	if DL != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
d9:
	DM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = DM
	ac5 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[176])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	DO = *(*int32)(unsafe.Add(a, uint32(ac6)+72))
	if DO == DM {
		goto kj
	}
	ac7 = m.T0[DO].(func(*base.Module, int32, int32) int32)(m, an, DN)
	a = m.M
	ku = ac7
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ku
	if ku != 0 {
		goto kl
	}
	u = 582
	v = an
	w = c
	goto g
kf:
	acY = m.Env.PyObject_GetAttr(m, cY, DE)
	a = m.M
	kq = acY
	goto kg
kh:
	ac4 = m.Env.PyObject_GetAttr(m, cZ, DI)
	a = m.M
	an = ac4
	goto ki
kj:
	ac8 = m.Env.PyObject_GetAttr(m, an, DN)
	a = m.M
	ku = ac8
	goto kk
kl:
	DP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < DP {
		goto ea
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = DQ
	if DQ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ea:
	DR = 0
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ada = *(*int32)(unsafe.Add(a, uint32(b)+140))
	adb = m.Env.PyDict_SetItem(m, c, ac9, ada)
	a = m.M
	if adb < DR {
		J = A
		K = DR
		L = c
		goto k
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	DS = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < DS {
		goto eb
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = DT
	if DT != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
eb:
	DU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = DU
	kw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	DV = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < DV {
		goto ec
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = DW
	if DW != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
ec:
	DX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = DX
	adc = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[27])))
	c0 = Fn10232(m, add)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c0
	if c0 == DX {
		LU = DU
		goto aT
	}
	ade = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[177])))
	adf = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	DZ = *(*int32)(unsafe.Add(a, uint32(adf)+72))
	if DZ == 0 {
		goto km
	}
	adg = m.T0[DZ].(func(*base.Module, int32, int32) int32)(m, c0, DY)
	a = m.M
	kx = adg
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kx
	if kx == 0 {
		goto aU
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+140))
	D0 = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < D0 {
		goto ed
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = D1
	if D1 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
ed:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kz
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[23])))
	c1 = Fn10232(m, adj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c1
	if c1 == kz {
		LU = kz
		goto aT
	}
	adk = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[161])))
	adl = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	D3 = *(*int32)(unsafe.Add(a, uint32(adl)+72))
	if D3 == 0 {
		goto ko
	}
	adm = m.T0[D3].(func(*base.Module, int32, int32) int32)(m, c1, D2)
	a = m.M
	ao = adm
kp:
	if ao == 0 {
		goto aU
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	D4 = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < D4 {
		goto ee
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = D5
	if D5 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
ee:
	D6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D6
	ado = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[177])))
	adp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(adp)+72))
	if D8 == D6 {
		goto kq
	}
	adq = m.T0[D8].(func(*base.Module, int32, int32) int32)(m, ao, D7)
	a = m.M
	kB = adq
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kB
	if kB != 0 {
		goto ks
	}
	u = 583
	v = ao
	w = c
	goto g
km:
	adh = m.Env.PyObject_GetAttr(m, c0, DY)
	a = m.M
	kx = adh
	goto kn
ko:
	adn = m.Env.PyObject_GetAttr(m, c1, D2)
	a = m.M
	ao = adn
	goto kp
kq:
	adr = m.Env.PyObject_GetAttr(m, ao, D7)
	a = m.M
	kB = adr
	goto kr
ks:
	D9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < D9 {
		goto ef
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Ea
	if Ea != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ef:
	Eb = 0
	ads = *(*int32)(unsafe.Add(a, uint32(b)+132))
	adt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	adu = m.Env.PyDict_SetItem(m, c, ads, adt)
	a = m.M
	if adu < Eb {
		J = A
		K = Eb
		L = c
		goto k
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ec = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < Ec {
		goto eg
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = Ed
	if Ed != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
eg:
	Ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ee
	kD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ef = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < Ef {
		goto eh
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = Eg
	if Eg != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
eh:
	Eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Eh
	adv = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(adv)+uint32(_consts[27])))
	c2 = Fn10232(m, adw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	if c2 == Eh {
		LS = Ee
		goto aV
	}
	adx = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[178])))
	ady = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	Ej = *(*int32)(unsafe.Add(a, uint32(ady)+72))
	if Ej == 0 {
		goto kt
	}
	adz = m.T0[Ej].(func(*base.Module, int32, int32) int32)(m, c2, Ei)
	a = m.M
	kE = adz
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kE
	if kE == 0 {
		goto aW
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ek = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < Ek {
		goto ei
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = El
	if El != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
ei:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kG
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[23])))
	c3 = Fn10232(m, adC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	if c3 == kG {
		LS = kG
		goto aV
	}
	adD = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[161])))
	adE = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	En = *(*int32)(unsafe.Add(a, uint32(adE)+72))
	if En == 0 {
		goto kv
	}
	adF = m.T0[En].(func(*base.Module, int32, int32) int32)(m, c3, Em)
	a = m.M
	ap = adF
kw:
	if ap == 0 {
		goto aW
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Eo = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < Eo {
		goto ej
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = Ep
	if Ep != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
ej:
	Eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Eq
	adH = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[178])))
	adI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Es = *(*int32)(unsafe.Add(a, uint32(adI)+72))
	if Es == Eq {
		goto kx
	}
	adJ = m.T0[Es].(func(*base.Module, int32, int32) int32)(m, ap, Er)
	a = m.M
	kI = adJ
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kI
	if kI != 0 {
		goto kz
	}
	u = 584
	v = ap
	w = c
	goto g
kt:
	adA = m.Env.PyObject_GetAttr(m, c2, Ei)
	a = m.M
	kE = adA
	goto ku
kv:
	adG = m.Env.PyObject_GetAttr(m, c3, Em)
	a = m.M
	ap = adG
	goto kw
kx:
	adK = m.Env.PyObject_GetAttr(m, ap, Er)
	a = m.M
	kI = adK
	goto ky
kz:
	Et = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Et {
		goto ek
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Eu
	if Eu != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ek:
	Ev = 0
	adL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	adM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	adN = m.Env.PyDict_SetItem(m, c, adL, adM)
	a = m.M
	if adN < Ev {
		J = A
		K = Ev
		L = c
		goto k
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ew = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < Ew {
		goto el
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = Ex
	if Ex != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
el:
	Ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ey
	kK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ez = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Ez {
		goto em
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = EA
	if EA != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
em:
	EB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = EB
	adO = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[27])))
	c4 = Fn10232(m, adP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	if c4 == EB {
		LQ = Ey
		goto aX
	}
	adQ = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(adQ)+uint32(_consts[179])))
	adR = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ED = *(*int32)(unsafe.Add(a, uint32(adR)+72))
	if ED == 0 {
		goto kA
	}
	adS = m.T0[ED].(func(*base.Module, int32, int32) int32)(m, c4, EC)
	a = m.M
	kL = adS
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kL
	if kL == 0 {
		goto aY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	EE = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < EE {
		goto en
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = EF
	if EF != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
en:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kN
	adU = m.G1
	adV = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[23])))
	c5 = Fn10232(m, adV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	if c5 == kN {
		LQ = kN
		goto aX
	}
	adW = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[161])))
	adX = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	EH = *(*int32)(unsafe.Add(a, uint32(adX)+72))
	if EH == 0 {
		goto kC
	}
	adY = m.T0[EH].(func(*base.Module, int32, int32) int32)(m, c5, EG)
	a = m.M
	aq = adY
kD:
	if aq == 0 {
		goto aY
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	EI = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < EI {
		goto eo
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = EJ
	if EJ != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
eo:
	EK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = EK
	ad0 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[179])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(ad1)+72))
	if EM == EK {
		goto kE
	}
	ad2 = m.T0[EM].(func(*base.Module, int32, int32) int32)(m, aq, EL)
	a = m.M
	kP = ad2
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kP
	if kP != 0 {
		goto kG
	}
	u = 585
	v = aq
	w = c
	goto g
kA:
	adT = m.Env.PyObject_GetAttr(m, c4, EC)
	a = m.M
	kL = adT
	goto kB
kC:
	adZ = m.Env.PyObject_GetAttr(m, c5, EG)
	a = m.M
	aq = adZ
	goto kD
kE:
	ad3 = m.Env.PyObject_GetAttr(m, aq, EL)
	a = m.M
	kP = ad3
	goto kF
kG:
	EN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < EN {
		goto ep
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = EO
	if EO != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ep:
	EP = 0
	ad4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ad5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ad6 = m.Env.PyDict_SetItem(m, c, ad4, ad5)
	a = m.M
	if ad6 < EP {
		J = A
		K = EP
		L = c
		goto k
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	EQ = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < EQ {
		goto eq
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = ER
	if ER != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
eq:
	ES = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ES
	kR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ET = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < ET {
		goto er
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = EU
	if EU != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ad7 = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[27])))
	c6 = Fn10232(m, ad8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	if c6 == 0 {
		x = 586
		y = ES
		z = c
		goto f
	}
	ad9 = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[180])))
	aea = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	EW = *(*int32)(unsafe.Add(a, uint32(aea)+72))
	if EW == 0 {
		goto kH
	}
	aeb = m.T0[EW].(func(*base.Module, int32, int32) int32)(m, c6, EV)
	a = m.M
	kS = aeb
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kS
	kT = 1
	if kS != 0 {
		goto kJ
	}
	EX = 0
	d = EX
	e = 586
	f = EX
	g = c
	h = kT
	goto a
kH:
	aec = m.Env.PyObject_GetAttr(m, c6, EV)
	a = m.M
	kS = aec
	goto kI
kJ:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	EY = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < EY {
		goto es
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = EZ
	if EZ != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
es:
	E0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E0
	aed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aee = m.G29
	aef = m.Env.PyDict_SetItem(m, c, aed, aee)
	a = m.M
	if aef < E0 {
		i = A
		j = c
		k = kT
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	E1 = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < E1 {
		goto et
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = E2
	if E2 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
et:
	E3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E3
	aeg = m.G1
	aeh = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[27])))
	c7 = Fn10232(m, aeh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	if c7 == 0 {
		d = 0
		e = 587
		f = E3
		g = c
		h = kT
		goto a
	}
	aei = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[181])))
	aej = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	E5 = *(*int32)(unsafe.Add(a, uint32(aej)+72))
	if E5 == 0 {
		goto kK
	}
	aek = m.T0[E5].(func(*base.Module, int32, int32) int32)(m, c7, E4)
	a = m.M
	kW = aek
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kW
	if kW != 0 {
		goto kM
	}
	x = 587
	y = 0
	z = c
	goto f
kK:
	ael = m.Env.PyObject_GetAttr(m, c7, E4)
	a = m.M
	kW = ael
	goto kL
kM:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	E6 = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < E6 {
		goto eu
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = E7
	if E7 != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
eu:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kY
	aem = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aen = m.G12
	aeo = m.Env.PyDict_SetItem(m, c, aem, aen)
	a = m.M
	if aeo < kY {
		J = A
		K = kY
		L = c
		goto k
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E8 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < E8 {
		goto ev
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = E9
	if E9 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
ev:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k0
	aep = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[27])))
	c8 = Fn10232(m, aeq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	if c8 == k0 {
		LO = k0
		goto aZ
	}
	aer = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[182])))
	aes = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	Fb = *(*int32)(unsafe.Add(a, uint32(aes)+72))
	if Fb == 0 {
		goto kN
	}
	aet = m.T0[Fb].(func(*base.Module, int32, int32) int32)(m, c8, Fa)
	a = m.M
	k1 = aet
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k1
	if k1 != 0 {
		goto kP
	}
	Fg = 1
kQ:
	Fh = 0
	d = Fh
	e = 588
	f = Fh
	g = c
	h = Fg
	goto a
kN:
	aeu = m.Env.PyObject_GetAttr(m, c8, Fa)
	a = m.M
	k1 = aeu
	goto kO
kR:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fi = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < Fi {
		goto ew
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = Fj
	if Fj != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
ew:
	Fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Fk
	aeB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aeC = m.Env.PyDict_SetItem(m, c, aeB, a2)
	a = m.M
	if Fk <= aeC {
		goto kS
	}
	d = 0
	e = A
	f = a2
	g = c
	h = O
	goto a
kP:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fc = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < Fc {
		goto ex
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = Fd
	if Fd != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
ex:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k3
	aev = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[23])))
	c9 = Fn10232(m, aew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	if c9 == k3 {
		LO = k3
		goto aZ
	}
	aex = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[183])))
	aey = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(aey)+72))
	if Ff == 0 {
		goto kT
	}
	aez = m.T0[Ff].(func(*base.Module, int32, int32) int32)(m, c9, Fe)
	a = m.M
	a2 = aez
kU:
	O = 1
	if a2 != 0 {
		goto kR
	}
	Fg = O
	goto kQ
kT:
	aeA = m.Env.PyObject_GetAttr(m, c9, Fe)
	a = m.M
	a2 = aeA
	goto kU
kS:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fl = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < Fl {
		goto ey
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = Fm
	if Fm != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	Fn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Fn {
		goto ez
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Fo
	if Fo != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ez:
	aeD = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[27])))
	aE = Fn10232(m, aeE)
	a = m.M
	if aE == 0 {
		i = 589
		j = c
		k = O
		goto b
	}
	aeF = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[174])))
	aeG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Fq = *(*int32)(unsafe.Add(a, uint32(aeG)+72))
	if Fq == 0 {
		goto kV
	}
	aeH = m.T0[Fq].(func(*base.Module, int32, int32) int32)(m, aE, Fp)
	a = m.M
	k6 = aeH
kW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k6
	if k6 != 0 {
		goto kX
	}
	d = 0
	e = 589
	f = aE
	g = c
	h = O
	goto a
kV:
	aeI = m.Env.PyObject_GetAttr(m, aE, Fp)
	a = m.M
	k6 = aeI
	goto kW
kX:
	Fr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Fr {
		goto eA
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Fs
	if Fs != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
eA:
	aeJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aeK = m.G14
	aeL = m.Env.PyDict_SetItem(m, c, aeJ, aeK)
	a = m.M
	if aeL < 0 {
		i = A
		j = c
		k = O
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ft = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < Ft {
		goto eB
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = Fu
	if Fu != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	aeM = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[27])))
	da = Fn10232(m, aeN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = da
	if da == 0 {
		i = 590
		j = c
		k = O
		goto b
	}
	aeO = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[184])))
	aeP = *(*int32)(unsafe.Add(a, uint32(da)+4))
	Fw = *(*int32)(unsafe.Add(a, uint32(aeP)+72))
	if Fw == 0 {
		goto kY
	}
	aeQ = m.T0[Fw].(func(*base.Module, int32, int32) int32)(m, da, Fv)
	a = m.M
	a3 = aeQ
kZ:
	if a3 != 0 {
		goto k0
	}
	l = 590
	n = c
	o = O
	goto c
kY:
	aeR = m.Env.PyObject_GetAttr(m, da, Fv)
	a = m.M
	a3 = aeR
	goto kZ
k0:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fx = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Fx {
		goto eC
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Fy
	if Fy != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
eC:
	Fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Fz
	aeS = m.G13
	aeT = m.Env.PyDict_SetItem(m, c, a3, aeS)
	a = m.M
	if !(Fz <= aeT) {
		d = 0
		e = A
		f = a3
		g = c
		h = O
		goto a
	}
	FA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < FA {
		goto eD
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = FB
	if FB != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
eD:
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[27])))
	aF = Fn10232(m, aeV)
	a = m.M
	if aF == 0 {
		i = 591
		j = c
		k = O
		goto b
	}
	aeW = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[185])))
	aeX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	FD = *(*int32)(unsafe.Add(a, uint32(aeX)+72))
	if FD == 0 {
		goto k1
	}
	aeY = m.T0[FD].(func(*base.Module, int32, int32) int32)(m, aF, FC)
	a = m.M
	k9 = aeY
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k9
	if k9 != 0 {
		goto k3
	}
	d = 0
	e = 591
	f = aF
	g = c
	h = O
	goto a
k1:
	aeZ = m.Env.PyObject_GetAttr(m, aF, FC)
	a = m.M
	k9 = aeZ
	goto k2
k3:
	FE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < FE {
		goto eE
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = FF
	if FF != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
eE:
	ae0 = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[23])))
	aG = Fn10232(m, ae1)
	a = m.M
	if aG == 0 {
		l = 591
		n = c
		o = O
		goto c
	}
	ae2 = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[161])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(ae3)+72))
	if FH == 0 {
		goto k4
	}
	ae4 = m.T0[FH].(func(*base.Module, int32, int32) int32)(m, aG, FG)
	a = m.M
	la = ae4
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = la
	if la != 0 {
		goto k6
	}
	u = 591
	v = aG
	w = c
	goto g
k4:
	ae5 = m.Env.PyObject_GetAttr(m, aG, FG)
	a = m.M
	la = ae5
	goto k5
k6:
	FI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < FI {
		goto eF
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = FJ
	if FJ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
eF:
	ae6 = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[185])))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ae7 = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	FL = *(*int32)(unsafe.Add(a, uint32(ae7)+72))
	if FL == 0 {
		goto k7
	}
	ae8 = m.T0[FL].(func(*base.Module, int32, int32) int32)(m, lb, FK)
	a = m.M
	a4 = ae8
k8:
	db = 1
	if a4 != 0 {
		goto k9
	}
	FM = 0
	d = FM
	e = 591
	f = FM
	g = c
	h = db
	goto a
k7:
	ae9 = m.Env.PyObject_GetAttr(m, lb, FK)
	a = m.M
	a4 = ae9
	goto k8
k9:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	FN = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < FN {
		goto eG
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = FO
	if FO != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
eG:
	FP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = FP
	afa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	afb = m.Env.PyDict_SetItem(m, c, afa, a4)
	a = m.M
	if !(FP <= afb) {
		d = 0
		e = A
		f = a4
		g = c
		h = db
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+132))
	FQ = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < FQ {
		goto eH
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = FR
	if FR != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	FS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < FS {
		goto eI
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = FT
	if FT != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
eI:
	afc = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(afc)+uint32(_consts[27])))
	aH = Fn10232(m, afd)
	a = m.M
	if aH == 0 {
		i = 592
		j = c
		k = db
		goto b
	}
	afe = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[186])))
	aff = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	FV = *(*int32)(unsafe.Add(a, uint32(aff)+72))
	if FV == 0 {
		goto la
	}
	afg = m.T0[FV].(func(*base.Module, int32, int32) int32)(m, aH, FU)
	a = m.M
	le = afg
lb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = le
	if le != 0 {
		goto lc
	}
	d = 0
	e = 592
	f = aH
	g = c
	h = db
	goto a
la:
	afh = m.Env.PyObject_GetAttr(m, aH, FU)
	a = m.M
	le = afh
	goto lb
lc:
	FW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < FW {
		goto eJ
	}
	FX = FW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = FX
	if FX != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
eJ:
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[23])))
	aI = Fn10232(m, afj)
	a = m.M
	if aI == 0 {
		l = 592
		n = c
		o = db
		goto c
	}
	afk = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[161])))
	afl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	FZ = *(*int32)(unsafe.Add(a, uint32(afl)+72))
	if FZ == 0 {
		goto ld
	}
	afm = m.T0[FZ].(func(*base.Module, int32, int32) int32)(m, aI, FY)
	a = m.M
	lf = afm
le:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lf
	if lf != 0 {
		goto lf
	}
	u = 592
	v = aI
	w = c
	goto g
ld:
	afn = m.Env.PyObject_GetAttr(m, aI, FY)
	a = m.M
	lf = afn
	goto le
lf:
	F0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < F0 {
		goto eK
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = F1
	if F1 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
eK:
	afo = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[186])))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	afp = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	F3 = *(*int32)(unsafe.Add(a, uint32(afp)+72))
	if F3 == 0 {
		goto lg
	}
	afq = m.T0[F3].(func(*base.Module, int32, int32) int32)(m, lg, F2)
	a = m.M
	a5 = afq
lh:
	dc = 1
	if a5 != 0 {
		goto li
	}
	F4 = 0
	d = F4
	e = 592
	f = F4
	g = c
	h = dc
	goto a
lg:
	afr = m.Env.PyObject_GetAttr(m, lg, F2)
	a = m.M
	a5 = afr
	goto lh
li:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	F5 = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < F5 {
		goto eL
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = F6
	if F6 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
eL:
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F7
	afs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aft = m.Env.PyDict_SetItem(m, c, afs, a5)
	a = m.M
	if !(F7 <= aft) {
		d = 0
		e = A
		f = a5
		g = c
		h = dc
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+132))
	F8 = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < F8 {
		goto eM
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = F9
	if F9 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	Ga = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ga {
		goto eN
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Gb
	if Gb != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
eN:
	afu = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[27])))
	aJ = Fn10232(m, afv)
	a = m.M
	if aJ == 0 {
		i = 593
		j = c
		k = dc
		goto b
	}
	afw = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[187])))
	afx = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Gd = *(*int32)(unsafe.Add(a, uint32(afx)+72))
	if Gd == 0 {
		goto lj
	}
	afy = m.T0[Gd].(func(*base.Module, int32, int32) int32)(m, aJ, Gc)
	a = m.M
	lj = afy
lk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lj
	if lj != 0 {
		goto ll
	}
	d = 0
	e = 593
	f = aJ
	g = c
	h = dc
	goto a
lj:
	afz = m.Env.PyObject_GetAttr(m, aJ, Gc)
	a = m.M
	lj = afz
	goto lk
ll:
	Ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Ge {
		goto eO
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Gf
	if Gf != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eO:
	afA = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[23])))
	aK = Fn10232(m, afB)
	a = m.M
	if aK == 0 {
		l = 593
		n = c
		o = dc
		goto c
	}
	afC = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[161])))
	afD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Gh = *(*int32)(unsafe.Add(a, uint32(afD)+72))
	if Gh == 0 {
		goto lm
	}
	afE = m.T0[Gh].(func(*base.Module, int32, int32) int32)(m, aK, Gg)
	a = m.M
	lk = afE
ln:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lk
	if lk != 0 {
		goto lo
	}
	u = 593
	v = aK
	w = c
	goto g
lm:
	afF = m.Env.PyObject_GetAttr(m, aK, Gg)
	a = m.M
	lk = afF
	goto ln
lo:
	Gi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Gi {
		goto eP
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Gj
	if Gj != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
eP:
	afG = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(afG)+uint32(_consts[187])))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+140))
	afH = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	Gl = *(*int32)(unsafe.Add(a, uint32(afH)+72))
	if Gl == 0 {
		goto lp
	}
	afI = m.T0[Gl].(func(*base.Module, int32, int32) int32)(m, ll, Gk)
	a = m.M
	a6 = afI
lq:
	dd = 1
	if a6 != 0 {
		goto lr
	}
	Gm = 0
	d = Gm
	e = 593
	f = Gm
	g = c
	h = dd
	goto a
lp:
	afJ = m.Env.PyObject_GetAttr(m, ll, Gk)
	a = m.M
	a6 = afJ
	goto lq
lr:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Gn = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Gn {
		goto eQ
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Go
	if Go != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eQ:
	Gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Gp
	afK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	afL = m.Env.PyDict_SetItem(m, c, afK, a6)
	a = m.M
	if !(Gp <= afL) {
		d = 0
		e = A
		f = a6
		g = c
		h = dd
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Gq = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < Gq {
		goto eR
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = Gr
	if Gr != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	Gs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Gs {
		goto eS
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Gt
	if Gt != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
eS:
	afM = m.G1
	afN = *(*int32)(unsafe.Add(a, uint32(afM)+uint32(_consts[27])))
	aL = Fn10232(m, afN)
	a = m.M
	if aL == 0 {
		i = 594
		j = c
		k = dd
		goto b
	}
	afO = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[188])))
	afP = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Gv = *(*int32)(unsafe.Add(a, uint32(afP)+72))
	if Gv == 0 {
		goto ls
	}
	afQ = m.T0[Gv].(func(*base.Module, int32, int32) int32)(m, aL, Gu)
	a = m.M
	lo = afQ
lt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lo
	if lo != 0 {
		goto lu
	}
	d = 0
	e = 594
	f = aL
	g = c
	h = dd
	goto a
ls:
	afR = m.Env.PyObject_GetAttr(m, aL, Gu)
	a = m.M
	lo = afR
	goto lt
lu:
	Gw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Gw {
		goto eT
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Gx
	if Gx != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
eT:
	afS = m.G1
	afT = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[23])))
	aM = Fn10232(m, afT)
	a = m.M
	if aM == 0 {
		l = 594
		n = c
		o = dd
		goto c
	}
	afU = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[161])))
	afV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Gz = *(*int32)(unsafe.Add(a, uint32(afV)+72))
	if Gz == 0 {
		goto lv
	}
	afW = m.T0[Gz].(func(*base.Module, int32, int32) int32)(m, aM, Gy)
	a = m.M
	lp = afW
lw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lp
	if lp != 0 {
		goto lx
	}
	u = 594
	v = aM
	w = c
	goto g
lv:
	afX = m.Env.PyObject_GetAttr(m, aM, Gy)
	a = m.M
	lp = afX
	goto lw
lx:
	GA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < GA {
		goto eU
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = GB
	if GB != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
eU:
	afY = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(afY)+uint32(_consts[188])))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	afZ = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	GD = *(*int32)(unsafe.Add(a, uint32(afZ)+72))
	if GD == 0 {
		goto ly
	}
	af0 = m.T0[GD].(func(*base.Module, int32, int32) int32)(m, lq, GC)
	a = m.M
	a7 = af0
lz:
	a8 = 1
	if a7 != 0 {
		goto lA
	}
	GE = 0
	d = GE
	e = 594
	f = GE
	g = c
	h = a8
	goto a
ly:
	af1 = m.Env.PyObject_GetAttr(m, lq, GC)
	a = m.M
	a7 = af1
	goto lz
lA:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	GF = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < GF {
		goto eV
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = GG
	if GG != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
eV:
	GH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = GH
	af2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	af3 = m.Env.PyDict_SetItem(m, c, af2, a7)
	a = m.M
	if !(GH <= af3) {
		d = 0
		e = A
		f = a7
		g = c
		h = a8
		goto a
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+132))
	GI = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < GI {
		goto eW
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = GJ
	if GJ != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	GK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < GK {
		goto eX
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = GL
	if GL != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
eX:
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[27])))
	aN = Fn10232(m, af5)
	a = m.M
	if aN == 0 {
		i = 595
		j = c
		k = a8
		goto b
	}
	af6 = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[189])))
	af7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	GN = *(*int32)(unsafe.Add(a, uint32(af7)+72))
	if GN == 0 {
		goto lB
	}
	af8 = m.T0[GN].(func(*base.Module, int32, int32) int32)(m, aN, GM)
	a = m.M
	lt = af8
lC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lt
	if lt != 0 {
		goto lD
	}
	d = 0
	e = 595
	f = aN
	g = c
	h = a8
	goto a
lB:
	af9 = m.Env.PyObject_GetAttr(m, aN, GM)
	a = m.M
	lt = af9
	goto lC
lD:
	GO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < GO {
		goto eY
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = GP
	if GP != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
eY:
	aga = *(*int32)(unsafe.Add(a, uint32(b)+132))
	agb = m.G9
	agc = m.Env.PyDict_SetItem(m, c, aga, agb)
	a = m.M
	if agc < 0 {
		i = A
		j = c
		k = a8
		goto b
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	GQ = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < GQ {
		goto eZ
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = GR
	if GR != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
eZ:
	GS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = GS
	agd = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[27])))
	de = Fn10232(m, age)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	if de == GS {
		goto a0
	}
	agf = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[190])))
	agg = *(*int32)(unsafe.Add(a, uint32(de)+4))
	GU = *(*int32)(unsafe.Add(a, uint32(agg)+72))
	if GU == 0 {
		goto lE
	}
	agh = m.T0[GU].(func(*base.Module, int32, int32) int32)(m, de, GT)
	a = m.M
	ar = agh
lF:
	if ar == 0 {
		goto a0
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	GV = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < GV {
		goto e0
	}
	GW = GV + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = GW
	if GW != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	agj = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[23])))
	df = Fn10232(m, agk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	if df != 0 {
		goto lG
	}
	d = 0
	e = 596
	f = ar
	g = c
	h = a8
	goto a
lE:
	agi = m.Env.PyObject_GetAttr(m, de, GT)
	a = m.M
	ar = agi
	goto lF
lG:
	agl = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[191])))
	agm = *(*int32)(unsafe.Add(a, uint32(df)+4))
	GY = *(*int32)(unsafe.Add(a, uint32(agm)+72))
	if GY == 0 {
		goto lH
	}
	agn = m.T0[GY].(func(*base.Module, int32, int32) int32)(m, df, GX)
	a = m.M
	lw = agn
lI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lw
	if lw != 0 {
		goto lJ
	}
	u = 596
	v = ar
	w = c
	goto g
lH:
	ago = m.Env.PyObject_GetAttr(m, df, GX)
	a = m.M
	lw = ago
	goto lI
lJ:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	GZ = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < GZ {
		goto e1
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = G2
	if G2 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
e1:
	Ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ha
	agp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	agq = m.Env.PyDict_SetItem(m, c, ar, agp)
	a = m.M
	if agq < Ha {
		J = A
		K = ar
		L = c
		goto k
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Hb {
		goto e2
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Hc
	if Hc != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
e2:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Hd = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < Hd {
		goto e3
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = He
	if He != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
e3:
	Hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Hf
	agr = m.G1
	ags = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[27])))
	dg = Fn10232(m, ags)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	if dg == 0 {
		x = 597
		y = Hf
		z = c
		goto f
	}
	agt = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[192])))
	agu = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	Hh = *(*int32)(unsafe.Add(a, uint32(agu)+72))
	if Hh == 0 {
		goto lK
	}
	agv = m.T0[Hh].(func(*base.Module, int32, int32) int32)(m, dg, Hg)
	a = m.M
	as = agv
lL:
	if as != 0 {
		goto lM
	}
	Hn = 0
	Ho = 1
lN:
	d = 0
	e = 597
	f = Hn
	g = c
	h = Ho
	goto a
lK:
	agw = m.Env.PyObject_GetAttr(m, dg, Hg)
	a = m.M
	as = agw
	goto lL
lO:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Hp = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < Hp {
		goto e4
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = Hq
	if Hq != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
e4:
	Hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Hr
	agD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	agE = m.Env.PyDict_SetItem(m, c, as, agD)
	a = m.M
	if Hr <= agE {
		goto lP
	}
	d = 0
	e = A
	f = as
	g = c
	h = d5
	goto a
lM:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Hi = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Hi {
		goto e5
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Hj
	if Hj != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
e5:
	Hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Hk
	agx = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(agx)+uint32(_consts[23])))
	dh = Fn10232(m, agy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	if dh == 0 {
		T = Hk
		aX = 597
		U = as
		V = c
		aY = 1
		goto p
	}
	agz = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[192])))
	agA = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	Hm = *(*int32)(unsafe.Add(a, uint32(agA)+72))
	if Hm == 0 {
		goto lQ
	}
	agB = m.T0[Hm].(func(*base.Module, int32, int32) int32)(m, dh, Hl)
	a = m.M
	lA = agB
lR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lA
	d5 = 1
	if lA != 0 {
		goto lO
	}
	Hn = as
	Ho = d5
	goto lN
lQ:
	agC = m.Env.PyObject_GetAttr(m, dh, Hl)
	a = m.M
	lA = agC
	goto lR
lP:
	Hs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Hs {
		goto e6
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Ht
	if Ht != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
e6:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Hu = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Hu {
		goto e7
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = Hv
	if Hv != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
e7:
	Hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Hw
	agF = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[27])))
	di = Fn10232(m, agG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	if di == Hw {
		goto a1
	}
	agH = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[193])))
	agI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	Hy = *(*int32)(unsafe.Add(a, uint32(agI)+72))
	if Hy == 0 {
		goto lS
	}
	agJ = m.T0[Hy].(func(*base.Module, int32, int32) int32)(m, di, Hx)
	a = m.M
	at = agJ
lT:
	if at == 0 {
		goto a1
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Hz = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < Hz {
		goto e8
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = HA
	if HA != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	agL = m.G1
	agM = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[23])))
	dj = Fn10232(m, agM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dj
	if dj != 0 {
		goto lU
	}
	d = 0
	e = 598
	f = at
	g = c
	h = d5
	goto a
lS:
	agK = m.Env.PyObject_GetAttr(m, di, Hx)
	a = m.M
	at = agK
	goto lT
lU:
	agN = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(agN)+uint32(_consts[193])))
	agO = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	HC = *(*int32)(unsafe.Add(a, uint32(agO)+72))
	if HC == 0 {
		goto lV
	}
	agP = m.T0[HC].(func(*base.Module, int32, int32) int32)(m, dj, HB)
	a = m.M
	lE = agP
lW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lE
	if lE != 0 {
		goto lX
	}
	u = 598
	v = at
	w = c
	goto g
lV:
	agQ = m.Env.PyObject_GetAttr(m, dj, HB)
	a = m.M
	lE = agQ
	goto lW
lX:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	HD = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < HD {
		goto e9
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = HE
	if HE != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
e9:
	HF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = HF
	agR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	agS = m.Env.PyDict_SetItem(m, c, at, agR)
	a = m.M
	if agS < HF {
		J = A
		K = at
		L = c
		goto k
	}
	HG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < HG {
		goto fa
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = HH
	if HH != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
fa:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	HI = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < HI {
		goto fb
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = HJ
	if HJ != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
fb:
	HK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = HK
	agT = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[27])))
	dk = Fn10232(m, agU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dk
	if dk == 0 {
		x = 599
		y = HK
		z = c
		goto f
	}
	agV = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[194])))
	agW = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	HM = *(*int32)(unsafe.Add(a, uint32(agW)+72))
	if HM == 0 {
		goto lY
	}
	agX = m.T0[HM].(func(*base.Module, int32, int32) int32)(m, dk, HL)
	a = m.M
	au = agX
lZ:
	if au != 0 {
		goto l0
	}
	HS = 0
	HT = 1
l1:
	d = 0
	e = 599
	f = HS
	g = c
	h = HT
	goto a
lY:
	agY = m.Env.PyObject_GetAttr(m, dk, HL)
	a = m.M
	au = agY
	goto lZ
l2:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	HU = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < HU {
		goto fc
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = HV
	if HV != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
fc:
	HW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = HW
	ag5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ag6 = m.Env.PyDict_SetItem(m, c, au, ag5)
	a = m.M
	if HW <= ag6 {
		goto l3
	}
	d = 0
	e = A
	f = au
	g = c
	h = d6
	goto a
l0:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	HN = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < HN {
		goto fd
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = HO
	if HO != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
fd:
	HP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = HP
	agZ = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[23])))
	dl = Fn10232(m, ag0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dl
	if dl == 0 {
		T = HP
		aX = 599
		U = au
		V = c
		aY = 1
		goto p
	}
	ag1 = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[194])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	HR = *(*int32)(unsafe.Add(a, uint32(ag2)+72))
	if HR == 0 {
		goto l4
	}
	ag3 = m.T0[HR].(func(*base.Module, int32, int32) int32)(m, dl, HQ)
	a = m.M
	lI = ag3
l5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lI
	d6 = 1
	if lI != 0 {
		goto l2
	}
	HS = au
	HT = d6
	goto l1
l4:
	ag4 = m.Env.PyObject_GetAttr(m, dl, HQ)
	a = m.M
	lI = ag4
	goto l5
l3:
	HX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < HX {
		goto fe
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = HY
	if HY != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fe:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	HZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < HZ {
		goto ff
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = H0
	if H0 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
ff:
	H1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H1
	ag7 = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[27])))
	dm = Fn10232(m, ag8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dm
	if dm == H1 {
		goto a2
	}
	ag9 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[195])))
	aha = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	H3 = *(*int32)(unsafe.Add(a, uint32(aha)+72))
	if H3 == 0 {
		goto l6
	}
	ahb = m.T0[H3].(func(*base.Module, int32, int32) int32)(m, dm, H2)
	a = m.M
	W = ahb
l7:
	if W == 0 {
		goto a2
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	H4 = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < H4 {
		goto fg
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = H5
	if H5 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[23])))
	dn = Fn10232(m, ahe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	if dn != 0 {
		goto l8
	}
	d = 0
	e = 600
	f = W
	g = c
	h = d6
	goto a
l6:
	ahc = m.Env.PyObject_GetAttr(m, dm, H2)
	a = m.M
	W = ahc
	goto l7
l8:
	ahf = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[161])))
	ahg = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	H7 = *(*int32)(unsafe.Add(a, uint32(ahg)+72))
	if H7 == 0 {
		goto l9
	}
	ahh = m.T0[H7].(func(*base.Module, int32, int32) int32)(m, dn, H6)
	a = m.M
	lM = ahh
ma:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lM
	if lM != 0 {
		goto mb
	}
	u = 600
	v = W
	w = c
	goto g
l9:
	ahi = m.Env.PyObject_GetAttr(m, dn, H6)
	a = m.M
	lM = ahi
	goto ma
mb:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	H8 = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < H8 {
		goto fh
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = H9
	if H9 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
fh:
	Ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ia
	ahj = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[195])))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ahk = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	Ic = *(*int32)(unsafe.Add(a, uint32(ahk)+72))
	if Ic == Ia {
		goto mc
	}
	ahl = m.T0[Ic].(func(*base.Module, int32, int32) int32)(m, lO, Ib)
	a = m.M
	lP = ahl
md:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lP
	d7 = 1
	if lP != 0 {
		goto me
	}
	d = 0
	e = 600
	f = W
	g = c
	h = d7
	goto a
mc:
	ahm = m.Env.PyObject_GetAttr(m, lO, Ib)
	a = m.M
	lP = ahm
	goto md
me:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Id = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < Id {
		goto fi
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = Ie
	if Ie != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
fi:
	If = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = If
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aho = m.Env.PyDict_SetItem(m, c, W, ahn)
	a = m.M
	if !(If <= aho) {
		d = 0
		e = A
		f = W
		g = c
		h = d7
		goto a
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Ig {
		goto fj
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Ih
	if Ih != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
fj:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ii = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < Ii {
		goto fk
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = Ij
	if Ij != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
fk:
	Ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ik
	ahp = m.G1
	ahq = *(*int32)(unsafe.Add(a, uint32(ahp)+uint32(_consts[27])))
	do = Fn10232(m, ahq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	if do == Ik {
		goto a3
	}
	ahr = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[196])))
	ahs = *(*int32)(unsafe.Add(a, uint32(do)+4))
	Im = *(*int32)(unsafe.Add(a, uint32(ahs)+72))
	if Im == 0 {
		goto mf
	}
	aht = m.T0[Im].(func(*base.Module, int32, int32) int32)(m, do, Il)
	a = m.M
	X = aht
mg:
	if X == 0 {
		goto a3
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	In = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < In {
		goto fl
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = Io
	if Io != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[23])))
	dp = Fn10232(m, ahw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	if dp != 0 {
		goto mh
	}
	d = 0
	e = 601
	f = X
	g = c
	h = d7
	goto a
mf:
	ahu = m.Env.PyObject_GetAttr(m, do, Il)
	a = m.M
	X = ahu
	goto mg
mh:
	ahx = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[161])))
	ahy = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	Iq = *(*int32)(unsafe.Add(a, uint32(ahy)+72))
	if Iq == 0 {
		goto mi
	}
	ahz = m.T0[Iq].(func(*base.Module, int32, int32) int32)(m, dp, Ip)
	a = m.M
	lT = ahz
mj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lT
	if lT != 0 {
		goto mk
	}
	u = 601
	v = X
	w = c
	goto g
mi:
	ahA = m.Env.PyObject_GetAttr(m, dp, Ip)
	a = m.M
	lT = ahA
	goto mj
mk:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ir = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Ir {
		goto fm
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = Is
	if Is != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
fm:
	It = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = It
	ahB = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[196])))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ahC = *(*int32)(unsafe.Add(a, uint32(lV)+4))
	Iv = *(*int32)(unsafe.Add(a, uint32(ahC)+72))
	if Iv == It {
		goto ml
	}
	ahD = m.T0[Iv].(func(*base.Module, int32, int32) int32)(m, lV, Iu)
	a = m.M
	lW = ahD
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lW
	aO = 1
	if lW != 0 {
		goto mn
	}
	d = 0
	e = 601
	f = X
	g = c
	h = aO
	goto a
ml:
	ahE = m.Env.PyObject_GetAttr(m, lV, Iu)
	a = m.M
	lW = ahE
	goto mm
mn:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Iw = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < Iw {
		goto fn
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = Ix
	if Ix != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
fn:
	Iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Iy
	ahF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ahG = m.Env.PyDict_SetItem(m, c, X, ahF)
	a = m.M
	if !(Iy <= ahG) {
		d = 0
		e = A
		f = X
		g = c
		h = aO
		goto a
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Iz {
		goto fo
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = IA
	if IA != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
fo:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	IB = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < IB {
		goto fp
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = IC
	if IC != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ahH = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(ahH)+uint32(_consts[27])))
	dq = Fn10232(m, ahI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	if dq == 0 {
		i = 602
		j = c
		k = aO
		goto b
	}
	ahJ = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(ahJ)+uint32(_consts[197])))
	ahK = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	IE = *(*int32)(unsafe.Add(a, uint32(ahK)+72))
	if IE == 0 {
		goto mo
	}
	ahL = m.T0[IE].(func(*base.Module, int32, int32) int32)(m, dq, ID)
	a = m.M
	a9 = ahL
mp:
	if a9 != 0 {
		goto mq
	}
	l = 602
	n = c
	o = aO
	goto c
mo:
	ahM = m.Env.PyObject_GetAttr(m, dq, ID)
	a = m.M
	a9 = ahM
	goto mp
mq:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	IF = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < IF {
		goto fq
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = IG
	if IG != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
fq:
	IH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = IH
	ahN = m.G8
	ahO = m.Env.PyDict_SetItem(m, c, a9, ahN)
	a = m.M
	if !(IH <= ahO) {
		d = 0
		e = A
		f = a9
		g = c
		h = aO
		goto a
	}
	II = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < II {
		goto fr
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = IJ
	if IJ != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
fr:
	ahP = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[27])))
	aP = Fn10232(m, ahQ)
	a = m.M
	if aP == 0 {
		i = 604
		j = c
		k = aO
		goto b
	}
	ahR = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(ahR)+uint32(_consts[198])))
	ahS = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	IL = *(*int32)(unsafe.Add(a, uint32(ahS)+72))
	if IL == 0 {
		goto mr
	}
	ahT = m.T0[IL].(func(*base.Module, int32, int32) int32)(m, aP, IK)
	a = m.M
	l1 = ahT
ms:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	if l1 != 0 {
		goto mt
	}
	d = 0
	e = 604
	f = aP
	g = c
	h = aO
	goto a
mr:
	ahU = m.Env.PyObject_GetAttr(m, aP, IK)
	a = m.M
	l1 = ahU
	goto ms
mt:
	IM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < IM {
		goto fs
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = IN
	if IN != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
fs:
	ahV = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(ahV)+uint32(_consts[25])))
	aQ = Fn10232(m, ahW)
	a = m.M
	if aQ == 0 {
		l = 604
		n = c
		o = aO
		goto c
	}
	ahX = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[198])))
	ahY = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	IP = *(*int32)(unsafe.Add(a, uint32(ahY)+72))
	if IP == 0 {
		goto mu
	}
	ahZ = m.T0[IP].(func(*base.Module, int32, int32) int32)(m, aQ, IO)
	a = m.M
	l2 = ahZ
mv:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	if l2 != 0 {
		goto mw
	}
	u = 604
	v = aQ
	w = c
	goto g
mu:
	ah0 = m.Env.PyObject_GetAttr(m, aQ, IO)
	a = m.M
	l2 = ah0
	goto mv
mw:
	IQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < IQ {
		goto ft
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = IR
	if IR != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ft:
	IS = 0
	ah1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ah2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ah3 = m.Env.PyDict_SetItem(m, c, ah1, ah2)
	a = m.M
	if ah3 < IS {
		J = A
		K = IS
		L = c
		goto k
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	IT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < IT {
		goto fu
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = IU
	if IU != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
fu:
	IV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = IV
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	IW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < IW {
		goto fv
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = IX
	if IX != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
fv:
	IY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = IY
	ah4 = m.G1
	ah5 = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[27])))
	dr = Fn10232(m, ah5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dr
	if dr == IY {
		LN = IV
		goto a4
	}
	ah6 = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[199])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	I0 = *(*int32)(unsafe.Add(a, uint32(ah7)+72))
	if I0 == 0 {
		goto mx
	}
	ah8 = m.T0[I0].(func(*base.Module, int32, int32) int32)(m, dr, IZ)
	a = m.M
	l5 = ah8
my:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l5
	if l5 != 0 {
		goto mz
	}
	I5 = 1
mA:
	I6 = 0
	d = I6
	e = 605
	f = I6
	g = c
	h = I5
	goto a
mx:
	ah9 = m.Env.PyObject_GetAttr(m, dr, IZ)
	a = m.M
	l5 = ah9
	goto my
mB:
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	I7 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < I7 {
		goto fw
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = I8
	if I8 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
fw:
	I9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I9
	aig = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aih = m.Env.PyDict_SetItem(m, c, aig, ba)
	a = m.M
	if I9 <= aih {
		goto mC
	}
	d = 0
	e = A
	f = ba
	g = c
	h = dt
	goto a
mz:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	I1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < I1 {
		goto fx
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = I2
	if I2 != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
fx:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l7
	aia = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[25])))
	ds = Fn10232(m, aib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	if ds == l7 {
		LN = l7
		goto a4
	}
	aic = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[199])))
	aid = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	I4 = *(*int32)(unsafe.Add(a, uint32(aid)+72))
	if I4 == 0 {
		goto mD
	}
	aie = m.T0[I4].(func(*base.Module, int32, int32) int32)(m, ds, I3)
	a = m.M
	ba = aie
mE:
	dt = 1
	if ba != 0 {
		goto mB
	}
	I5 = dt
	goto mA
mD:
	aif = m.Env.PyObject_GetAttr(m, ds, I3)
	a = m.M
	ba = aif
	goto mE
mC:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Ja = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < Ja {
		goto fy
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = Jb
	if Jb != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	Jc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Jc {
		goto fz
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Jd
	if Jd != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
fz:
	aii = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[27])))
	aR = Fn10232(m, aij)
	a = m.M
	if aR == 0 {
		i = 606
		j = c
		k = dt
		goto b
	}
	aik = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(aik)+uint32(_consts[200])))
	ail = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Jf = *(*int32)(unsafe.Add(a, uint32(ail)+72))
	if Jf == 0 {
		goto mF
	}
	aim = m.T0[Jf].(func(*base.Module, int32, int32) int32)(m, aR, Je)
	a = m.M
	ma = aim
mG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ma
	if ma != 0 {
		goto mH
	}
	d = 0
	e = 606
	f = aR
	g = c
	h = dt
	goto a
mF:
	ain = m.Env.PyObject_GetAttr(m, aR, Je)
	a = m.M
	ma = ain
	goto mG
mH:
	Jg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Jg {
		goto fA
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Jh
	if Jh != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fA:
	aio = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[24])))
	aS = Fn10232(m, aip)
	a = m.M
	if aS == 0 {
		l = 606
		n = c
		o = dt
		goto c
	}
	aiq = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[201])))
	air = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Jj = *(*int32)(unsafe.Add(a, uint32(air)+72))
	if Jj == 0 {
		goto mI
	}
	ais = m.T0[Jj].(func(*base.Module, int32, int32) int32)(m, aS, Ji)
	a = m.M
	mb = ais
mJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mb
	if mb != 0 {
		goto mK
	}
	u = 606
	v = aS
	w = c
	goto g
mI:
	ait = m.Env.PyObject_GetAttr(m, aS, Ji)
	a = m.M
	mb = ait
	goto mJ
mK:
	Jk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Jk {
		goto fB
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Jl
	if Jl != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
fB:
	Jm = 0
	aiu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aiv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aiw = m.Env.PyDict_SetItem(m, c, aiu, aiv)
	a = m.M
	if aiw < Jm {
		J = A
		K = Jm
		L = c
		goto k
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Jn = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < Jn {
		goto fC
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = Jo
	if Jo != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
fC:
	Jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Jp
	md = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Jq = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < Jq {
		goto fD
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = Jr
	if Jr != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
fD:
	Js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Js
	aix = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[27])))
	du = Fn10232(m, aiy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = du
	if du == Js {
		LM = Jp
		goto a5
	}
	aiz = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[202])))
	aiA = *(*int32)(unsafe.Add(a, uint32(du)+4))
	Ju = *(*int32)(unsafe.Add(a, uint32(aiA)+72))
	if Ju == 0 {
		goto mL
	}
	aiB = m.T0[Ju].(func(*base.Module, int32, int32) int32)(m, du, Jt)
	a = m.M
	me = aiB
mM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = me
	if me != 0 {
		goto mN
	}
	Jz = 1
mO:
	JA = 0
	d = JA
	e = 607
	f = JA
	g = c
	h = Jz
	goto a
mL:
	aiC = m.Env.PyObject_GetAttr(m, du, Jt)
	a = m.M
	me = aiC
	goto mM
mP:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	JB = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < JB {
		goto fE
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = JC
	if JC != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
fE:
	JD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = JD
	aiJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aiK = m.Env.PyDict_SetItem(m, c, aiJ, bb)
	a = m.M
	if JD <= aiK {
		goto mQ
	}
	d = 0
	e = A
	f = bb
	g = c
	h = bj
	goto a
mN:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Jv = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < Jv {
		goto fF
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = Jw
	if Jw != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
fF:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mg
	aiD = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[24])))
	dv = Fn10232(m, aiE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	if dv == mg {
		LM = mg
		goto a5
	}
	aiF = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[203])))
	aiG = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	Jy = *(*int32)(unsafe.Add(a, uint32(aiG)+72))
	if Jy == 0 {
		goto mR
	}
	aiH = m.T0[Jy].(func(*base.Module, int32, int32) int32)(m, dv, Jx)
	a = m.M
	bb = aiH
mS:
	bj = 1
	if bb != 0 {
		goto mP
	}
	Jz = bj
	goto mO
mR:
	aiI = m.Env.PyObject_GetAttr(m, dv, Jx)
	a = m.M
	bb = aiI
	goto mS
mQ:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	JE = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < JE {
		goto fG
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = JF
	if JF != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
fG:
	JG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = JG
	JH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < JH {
		goto fH
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = JI
	if JI != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
fH:
	JJ = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[1])))
	aiM = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[204])))
	aiN = m.Env.PyDict_SetItem(m, aiL, aiM, c)
	a = m.M
	if !(0 <= aiN) {
		d = 0
		e = 566
		f = JG
		g = c
		h = bj
		goto a
	}
	JK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < JK {
		goto fI
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = JL
	if JL != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fI:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		av = 0
		goto r
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dw
	aiO = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[204])))
	d8 = Fn10232(m, aiP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	if d8 == dw {
		av = dw
		goto r
	}
	aiQ = m.G5
	if d8 == aiQ {
		JM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = JM + 16104
		aiR = m.G4
		aiS = *(*int32)(unsafe.Add(a, uint32(aiR)))
		aiT = m.Env.PyErr_Format(m, aiS, JM+102649, b+16)
		a = m.M
		av = dw
		goto r
	}
	aiU = m.G1
	aiV = *(*int32)(unsafe.Add(a, uint32(aiU)+uint32(_consts[205])))
	JN = Fn10236(m, d8, aiV, b+128, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = JN
	if JN == 0 {
		av = dw
		goto r
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	JO = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < JO {
		goto fJ
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = JP
	if JP != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
fJ:
	JQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = JQ
	bc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = JQ
	aiW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aiX = *(*int32)(unsafe.Add(a, uint32(b)+128))
mT:
	aiY = Fn10237(m, bc, aiX, b+136, b+140, b+132, aiW)
	a = m.M
	switch aiY + 1 {
	case 0:
		av = bc
		goto r
	case 1:
		goto mU
	default:
	}
	JR = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[20])))
	aiZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[20]))) = aiZ
	JS = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < JS {
		goto fK
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = JT
	if JT != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
fK:
	JU = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[21])))
	ai0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[21]))) = ai0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	JV = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < JV {
		goto fL
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = JW
	if JW != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
fL:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	JX = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai1
	ai2 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[206])))
	ai3 = Fn10238(m, ai2, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai3
	ai4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10223(m, ai4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dx
	JY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if JY == dx {
		av = bc
		goto r
	}
	ai5 = m.G1
	ai6 = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[21])))
	ai7 = m.Env.PyDict_SetItem(m, Y, JY, ai6)
	a = m.M
	if ai7 != 0 {
		av = bc
		goto r
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	JZ = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < JZ {
		goto fM
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = J0
	if J0 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto mT
mU:
	J1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < J1 {
		goto fN
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = J2
	if J2 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
fN:
	J3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[20])))
	ai8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[20]))) = ai8
	J4 = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < J4 {
		goto fO
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = J5
	if J5 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
fO:
	J6 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[21])))
	ai9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[21]))) = ai9
	J7 = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < J7 {
		goto fP
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = J8
	if J8 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
fP:
	J9 = 0
	Ka = 1
	Kb = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[1])))
	ajb = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[207])))
	ajc = m.Env.PyDict_SetItem(m, aja, ajb, Y)
	a = m.M
	if !(J9 <= ajc) {
		d = 0
		e = 613
		f = J9
		g = Y
		h = Ka
		goto a
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Kc {
		goto fQ
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Kd
	if Kd != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
fQ:
	ajd = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[204])))
	dy = Fn10232(m, aje)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dy
	if dy == 0 {
		mX = 618
		mY = 0
		mZ = Ka
		goto F
	}
	ajf = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[205])))
	ajg = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Kf = *(*int32)(unsafe.Add(a, uint32(ajg)+72))
	if Kf == 0 {
		goto mV
	}
	ajh = m.T0[Kf].(func(*base.Module, int32, int32) int32)(m, dy, Ke)
	a = m.M
	mp = ajh
mW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mp
	mq = 618
	mr = 1
	if mp != 0 {
		goto mX
	}
	dF = mq
	dG = 0
	dH = mr
	goto v
mV:
	aji = m.Env.PyObject_GetAttr(m, dy, Ke)
	a = m.M
	mp = aji
	goto mW
mX:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Kg = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Kg {
		goto fR
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = Kh
	if Kh != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
fR:
	Ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ki
	mt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ajj = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	ajk = m.G28
	if ajj != ajk {
		dA = Ki
		d9 = -2147483648
		ea = b + 148
		goto N
	}
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(mt)+12))
	Kj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Kj {
		goto mY
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = Kj + 1
mY:
	Kk = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < Kk {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(mu))) = Kk + 1
mZ:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mu
	mw = 1
	mx = b + 144
	Kl = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < Kl {
		dA = dz
		d9 = mw
		ea = mx
		goto N
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = Km
	if Km != 0 {
		dA = dz
		d9 = mw
		ea = mx
		goto N
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
	dA = dz
	d9 = mw
	ea = mx
N:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dA
	ajl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	P = Fn10238(m, ajl, ea, d9)
	a = m.M
	Fn10223(m, dA)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Kn = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < Kn {
		goto fS
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = Ko
	if Ko != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
fS:
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mz
	if P == 0 {
		Kp = 0
		T = mz
		aX = mq
		U = Kp
		V = Kp
		aY = mr
		goto p
	}
	ajm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ajn = m.G12
	if ajm != ajn {
		goto fT
	}
	ajo = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, P)
	a = m.M
	if ajo == 0 {
		goto fT
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Kq {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Kq + 1
m0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	goto a7
fT:
	Kr = m.Env.PySequence_List(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Kr
	if Kr != 0 {
		goto a7
	}
	T = mz
	aX = mq
	U = 0
	V = P
	aY = mr
	goto p
gE:
	*(*int32)(unsafe.Add(a, uint32(B))) = Ku + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	mA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Kv = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < Kv {
		goto G
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = Kw
	if Kw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
	goto G
O:
	LA = 1
	d = 0
	e = LA
	f = mS
	g = aV
	h = LA
	goto a
m1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KN
	Ly = m.G1
	if aT != 0 {
		goto m2
	}
	Lz = 21592
m3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ly + Lz
	akb = m.G35
	akc = *(*int32)(unsafe.Add(a, uint32(akb)))
	akd = m.Env.PyErr_Format(m, akc, Ly+44210, b+64)
	a = m.M
	d = 0
	e = ec
	f = aT
	g = B
	h = mH
	goto a
a9:
	Ln = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Ln {
		goto fU
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Lo
	if Lo != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
fU:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV != 0 {
		goto m4
	}
	Lp = 1
	mR = 0
	d = mR
	e = Lp
	f = mR
	g = mR
	h = Lp
	goto a
z:
	KS = 1
	KT = 618
	KU = m.G1
	ajy = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[1])))
	ajz = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[208])))
	ajA = m.Env.PyDict_SetItem(m, ajy, ajz, aU)
	a = m.M
	if 0 <= ajA {
		goto m5
	}
	d = 0
	e = KT
	f = aU
	g = B
	h = KS
	goto a
gI:
	mH = 1
	ec = 618
	I = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if I != 0 {
		goto m6
	}
	KJ = 0
	d = KJ
	e = ec
	f = KJ
	g = B
	h = mH
	goto a
P:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	KH = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < KH {
		goto fV
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = KI
	if KI != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aU = mF
	goto z
gJ:
	KD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(KD)))
	KE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < KE {
		KF = KD
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = KE + 1
	ajt = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	KF = ajt
m7:
	mE = *(*int32)(unsafe.Add(a, uint32(KF)+4))
	KG = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < KG {
		goto m8
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = KG + 1
m8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mE
	mF = mD
	goto P
gH:
	KA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if KA != 2 {
		dC = KA
		goto gK
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	KB = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < KB {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = KB + 1
m9:
	mC = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mC
	KC = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < KC {
		mF = eb
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(mC))) = KC + 1
	mF = eb
	goto P
m6:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	KK = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < KK {
		goto fW
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = KL
	if KL != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
fW:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mJ
	aju = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(aju)+112))
	aT = m.T0[mK].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aT == mJ {
		KN = mJ
		goto na
	}
	KM = m.T0[mK].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = KM
	if KM != 0 {
		goto nb
	}
	KN = 1
na:
	KO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < KO {
		goto fX
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = KP
	if KP != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
fX:
	ajv = Fn10239(m)
	a = m.M
	if ajv == 0 {
		goto m1
	}
	d = 0
	e = ec
	f = aT
	g = B
	h = mH
	goto a
nb:
	ajw = m.T0[mK].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ajx = Fn10240(m, ajw)
	a = m.M
	if !(0 <= ajx) {
		d = I
		e = ec
		f = aT
		g = B
		h = 1
		goto a
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < KQ {
		aU = aT
		goto z
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = KR
	if KR != 0 {
		aU = aT
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aU = aT
	goto z
m5:
	KV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < KV {
		goto fY
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = KW
	if KW != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fY:
	KX = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[1])))
	ajC = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[209])))
	ajD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ajE = m.Env.PyDict_SetItem(m, ajB, ajC, ajD)
	a = m.M
	if ajE < 0 {
		l = KT
		n = B
		o = KS
		goto c
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	KY = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < KY {
		goto fZ
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = KZ
	if KZ != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
fZ:
	K0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K0
	ajF = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[37])))
	K1 = Fn10232(m, ajG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K1
	if K1 == 0 {
		x = 619
		y = K0
		z = B
		goto f
	}
	ajH = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[208])))
	dB = Fn10232(m, ajI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	bl = 1
	ed = 619
	if dB == 0 {
		i = ed
		j = B
		k = bl
		goto b
	}
	ajJ = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(ajJ)+uint32(_consts[18])))
	ajK = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	K3 = *(*int32)(unsafe.Add(a, uint32(ajK)+72))
	if K3 == 0 {
		goto nc
	}
	ajL = m.T0[K3].(func(*base.Module, int32, int32) int32)(m, dB, K2)
	a = m.M
	bd = ajL
nd:
	if bd == 0 {
		i = ed
		j = B
		k = bl
		goto b
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	K4 = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < K4 {
		goto f0
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = K5
	if K5 != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ajN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K6 = Fn10241(m, ajN, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K6
	if K6 != 0 {
		goto ne
	}
	d = 0
	e = ed
	f = bd
	g = B
	h = bl
	goto a
nc:
	ajM = m.Env.PyObject_GetAttr(m, dB, K2)
	a = m.M
	bd = ajM
	goto nd
ne:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K7 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < K7 {
		goto f1
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = K8
	if K8 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	K9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < K9 {
		goto f2
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = La
	if La != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
f2:
	Lb = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[1])))
	ajP = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[210])))
	ajQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ajR = m.Env.PyDict_SetItem(m, ajO, ajP, ajQ)
	a = m.M
	if ajR < 0 {
		i = ed
		j = B
		k = bl
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Lc = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Lc {
		goto f3
	}
	Ld = Lc + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Ld
	if Ld != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ajS = m.G5
	if ee == ajS {
		goto f4
	}
	ajT = m.G1
	ajU = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[209])))
	Le = Fn10232(m, ajU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Le
	Lf = 620
	if Le == 0 {
		i = Lf
		j = B
		k = bl
		goto b
	}
	ajV = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[204])))
	be = Fn10232(m, ajW)
	a = m.M
	if be == 0 {
		l = Lf
		n = B
		o = bl
		goto c
	}
	ajX = m.G1
	ajY = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[210])))
	mO = Fn10232(m, ajY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mO
	if mO != 0 {
		goto nf
	}
	u = 620
	v = be
	w = B
	goto g
f4:
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aj1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if Lm < aj1 {
		mB = Lm
		goto gF
	}
	goto a9
nf:
	ajZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aj0 = m.Env.PyObject_SetItem(m, be, mO, ajZ)
	a = m.M
	if !(0 <= aj0) {
		d = 0
		e = 620
		f = be
		g = B
		h = 1
		goto a
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Lg {
		goto f5
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Lh
	if Lh != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
f5:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Li = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Li {
		goto f6
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = Lj
	if Lj != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Lk = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < Lk {
		goto f7
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Ll
	if Ll != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto f4
m4:
	Lq = 0
	Lr = m.G1
	aj2 = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[211])))
	aj3 = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[212])))
	aj4 = m.Env.PyDict_SetItem(m, aV, aj2, aj3)
	a = m.M
	if aj4 < Lq {
		mS = Lq
		goto O
	}
	Ls = 0
	Lt = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[213])))
	aj6 = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[214])))
	aj7 = m.Env.PyDict_SetItem(m, aV, aj5, aj6)
	a = m.M
	if aj7 < Ls {
		mS = Ls
		goto O
	}
	Lu = 0
	Lv = m.G1
	aj8 = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[1])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[215])))
	aka = m.Env.PyDict_SetItem(m, aj8, aj9, aV)
	a = m.M
	if aka < Lu {
		mS = Lu
		goto O
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Lw {
		goto o
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = Lx
	if Lx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto o
m2:
	Lz = 102944
	goto m3
gL:
	mT = 0
	LC = 618
	if dC < mT {
		J = LC
		K = mT
		L = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dC
	LD = 1
	LE = m.G1
	if dC == LD {
		goto ng
	}
	LF = 21592
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LE + LF
	aki = m.G35
	akj = *(*int32)(unsafe.Add(a, uint32(aki)))
	akk = m.Env.PyErr_Format(m, akj, LE+44210, b+48)
	a = m.M
	d = 0
	e = LC
	f = mT
	g = B
	h = LD
	goto a
ng:
	LF = 102944
	goto nh
gD:
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = LL
	if LL != 0 {
		d = 0
		e = mW
		f = av
		g = Y
		h = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
	d = 0
	e = mW
	f = av
	g = Y
	h = bj
	goto a
gb:
	aku = m.Env.PyErr_Occurred(m)
	a = m.M
	if aku != 0 {
		goto o
	}
	akv = m.G1
	akw = m.G3
	akx = *(*int32)(unsafe.Add(a, uint32(akw)))
	m.Env.PyErr_SetString(m, akx, akv+13817)
	a = m.M
	goto o
gd:
	Na = 0
	goto ge
}
func Fn12331(m *base.Module) int32 {
	a := m.M
	var bk, mN, b, fs, mO, mP, bd, mQ, cb, mR, ft, mS, mT, dz, mU, mV int32
	var mW, dA, fu, bl, mX, mY, cc, dB, mZ, fv, fw, dC, dD, cd, dE, bm int32
	var fx, be, fy, fz, h, fA, dF, fB, fC, e, C, fD, bf, m0, dG, aZ int32
	var m1, fE, dH, fF, dI, fG, m2, ce, ap, aq, fH, fI, m3, m4, fJ, ar int32
	var fK, fL, fM, fN, fO, m5, m6, X, fP, dJ, fQ, fR, fS, fT, dK, m7 int32
	var m8, aR, fU, m9, na, aA, fV, fW, fX, fY, fZ, f0, f1, nb, f2, f3 int32
	var a0, nc, f4, f5, nd, ne, f6, nf, ng, nh, ni, f7, Y, nj, f8, f9 int32
	var a1, ga, gb, gc, cf, nk, gd, a2, nl, cg, dL, ge, gf, gg, gh, bg int32
	var bn, gi, gj, gk, ae, gl, gm, gn, gp, gq, gr, gs, ch, nm, dM, a3 int32
	var nn, gt, dN, gu, dO, gv, no, ci, cj, ck, gw, np, nq, gx, gy, gz int32
	var cl, dP, gA, nr, gB, dQ, a4, cm, aS, af, ns, nt, gC, nu, dR, gD int32
	var dS, gE, dT, gF, dU, gG, dV, gH, nv, nw, nx, gI, dW, gJ, gK, gL int32
	var ny, nz, cn, gM, gN, gO, gP, dX, ag, gQ, gR, gS, gT, nA, nB, ah int32
	var gU, gV, gW, gX, nC, nD, nE, nF, gY, gZ, nG, nH, nI, dY, dZ, g0 int32
	var g1, co, cp, g2, a5, bh, cq, nJ, g3, d0, d1, d2, bo, aB, g4, g5 int32
	var g6, g7, nK, nL, nM, nN, nO, d3, g8, g9, nP, d4, ha, hb, d5, cr int32
	var hc, d6, a6, a7, ai, aj, ak, cs, hd, he, hf, ct, hg, hh, hi, hj int32
	var hk, cu, hl, hm, d7, hn, nQ, D, nR, a8, nS, al, nT, nU, nV, bp int32
	var d8, d9, ho, hp, ea, eb, hq, ec, nW, ed, hr, nX, hs, ee, ht, ef int32
	var eg, hu, hv, eh, hw, nY, ab, cv, nZ, n0, hx, cw, hy, hz, hA, hB int32
	var cx, hC, hD, hE, hF, hG, hH, hI, cy, hJ, hK, hL, hM, bq, hN, hO int32
	var k, l, n, br, n1, n2, n3, n4, E, cz, bs, bt, bu, bv, bw, am int32
	var hP, n5, ei, n6, bx, hQ, hR, n7, n8, n9, hS, ej, aC, hT, oa, ob int32
	var hU, hV, hW, hX, ek, hY, oc, hZ, od, el, cA, cB, h0, cC, by, aT int32
	var as, aD, at, aE, aF, aG, aH, aI, aU, oe, of, h1, og, em, h2, en int32
	var h3, h4, eo, cD, ep, h5, oh, oi, oj, h6, h7, cE, ok, ol, h8, om int32
	var on, oo, eq, op, oq, h9, or, os, ot, ia, bz, bA, er, c, bB, ib int32
	var ic, id, ie, ou, es, ov, bC, ig, ih, ow, ox, oy, ii, aJ, oz, ij int32
	var oA, ik, oB, oC, an, et, il, im, in, oD, oE, au, io, eu, ip, iq int32
	var ir, ev, oF, oG, oH, oI, is, it, iu, iv, iw, ix, iy, oJ, ew, oK int32
	var bD, iz, iA, oL, oM, oN, iB, ex, a9, oO, iC, oP, iD, oQ, oR, aK int32
	var iE, iF, iG, oS, oT, bE, bF, iH, iI, ey, ez, iJ, iK, ba, aV, cF int32
	var cG, oU, iL, iM, iN, iO, av, aw, iP, oV, oW, iQ, iR, iS, cH, oX int32
	var iT, oY, eA, cI, cJ, cK, iU, f, cL, bG, t, u, v, w, x, y int32
	var aL, oZ, o0, iV, o1, eB, iW, eC, iX, iY, eD, cM, eE, iZ, o2, o3 int32
	var o4, i0, i1, z, cN, i2, o5, o6, i3, i4, cO, i5, o7, eF, eG, i6 int32
	var o8, i7, eH, i8, i9, bH, o9, pa, pb, pc, eI, ja, jb, pd, pe, pf int32
	var cP, jc, eJ, jd, eK, je, jf, eL, jg, eM, eN, jh, ji, Z, jj, jk int32
	var jl, pg, ph, cQ, bi, jm, pi, pj, bI, pk, pl, jn, jo, i, d, jp int32
	var jq, g, jr, js, jt, ju, jv, bJ, pm, jw, pn, po, eO, pp, jx, aM int32
	var pq, pr, ps, pt, pu, cR, jy, jz, pv, jA, pw, cS, eP, jB, jC, jD int32
	var jE, bK, jF, eQ, eR, eS, px, py, jG, jH, pz, eT, pA, jI, aN, pB int32
	var pC, pD, pE, pF, cT, jJ, jK, pG, pH, pI, pJ, pK, jL, pL, pM, pN int32
	var pO, pP, jM, pQ, pR, pS, pT, aO, pU, pV, pW, pX, pY, cU, jN, jO int32
	var eU, eV, aW, jP, pZ, p0, jQ, eW, p1, p2, jR, jS, jT, p3, p4, bL int32
	var jU, jV, jW, jX, eX, p5, p6, jY, jZ, j0, p7, p8, bM, j1, j2, j3 int32
	var j4, j5, p9, qa, j6, j7, j8, eY, qb, j9, eZ, cV, A, ac, U, ax int32
	var aX, qc, qd, ka, qe, e0, kb, e1, kc, kd, e2, e3, ke, kf, qf, qg int32
	var qh, kg, kh, V, bN, ki, kj, kk, qi, e4, qj, bO, kl, km, qk, ql int32
	var qm, kn, aP, qn, ko, qo, kp, qp, qq, ao, kq, kr, ks, kt, qr, qs int32
	var aa, ku, e5, kv, kw, kx, ky, kz, kA, qt, e6, qu, bP, kB, kC, qv int32
	var qw, qx, kD, e7, bb, qy, kE, qz, kF, qA, qB, ad, kG, kH, kI, kJ int32
	var kK, kL, qC, aY, kM, qD, qE, W, kN, kO, kP, kQ, kR, kS, e8, kT int32
	var kU, kV, qF, e9, qG, bQ, kW, kX, qH, qI, qJ, kY, aQ, qK, kZ, qL int32
	var k0, qM, qN, o, k1, k2, k3, k4, qO, k5, qP, qQ, qR, qS, bR, fa int32
	var k6, k7, qT, k8, qU, qV, qW, qX, qY, k9, qZ, la, q0, bS, lb, q1 int32
	var lc, cW, ld, le, lf, lg, q2, fb, q3, bT, lh, li, q4, q5, q6, lj int32
	var fc, lk, bc, q7, ll, q8, lm, q9, ra, bj, ln, lo, lp, lq, lr, rb int32
	var rc, cX, ls, lt, lu, lv, lw, lx, ly, j, rd, re, rf, rg, lz, lA int32
	var lB, lC, lD, lE, lF, fd, lG, ay, rh, ri, rj, rk, lH, lI, lJ, lK int32
	var lL, lM, rl, cY, cZ, c0, lN, lO, lP, lQ, c1, c2, c3, lR, lS, bU int32
	var bV, c4, c5, c6, c7, c8, c9, fe, ff, lT, lU, rm, rn, ro, rp, rq int32
	var da, db, dc, dd, de, df, dg, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var lV, lW, lX, lY, lZ, l0, l1, l2, l3, l4, dh, di, fp, fq, fr, l5 int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, az, l6, B int32
	var p, q, F, r, G, H, I, s, J, K, L, N, O, P, Q, R int32
	var S, T, dw, l7, l8, dx, l9, ma, mb, mc, dy, md, me, mf, mg, mh int32
	var mi, mj, mk, ml, mm, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var rr, rs, b9, ca float64
	_, _, _, _ = ni, pc, pf, rq
	bk = 0
	mN = m.G0
	b = mN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	fs = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[217])))
	bd = Fn12215(m, mP, b+56, 1)
	a = m.M
	if bd == bk {
		l6 = bk
		goto aJ
	}
	mQ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	mR = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if ft == 0 {
		goto cb
	}
	mS = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, bd, cb)
	a = m.M
	dz = mS
cc:
	if dz != 0 {
		bm = dz
		goto cd
	}
	mU = m.G4
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_ExceptionMatches(m, mV)
	a = m.M
	if mW == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	dA = 0
	fu = m.Env.PyModule_GetName(m, bd)
	a = m.M
	if fu == dA {
		goto aL
	}
	bl = m.Env.PyUnicode_FromString(m, fu)
	a = m.M
	if bl == 0 {
		goto aL
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[218])))
	cc = m.Env.PyUnicode_Concat(m, bl, mY)
	a = m.M
	if cc == 0 {
		fv = bl
		goto aM
	}
	dB = m.Env.PyUnicode_Concat(m, cc, cb)
	a = m.M
	if dB != 0 {
		goto ce
	}
	dC = cc
	dD = bl
	cd = dA
	dE = 0
aN:
	Fn12205(m, dE)
	a = m.M
	Fn12205(m, dC)
	a = m.M
	Fn12205(m, dD)
	a = m.M
	if cd == 0 {
		goto aK
	}
	bm = cd
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	fx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fx {
		h = bm
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fx + 1
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fy {
		h = be
		goto A
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fz
	if fz != 0 {
		h = be
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = be
A:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fA
	dF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fB = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aO:
	e = m.Env.PySet_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e != 0 {
		goto cf
	}
	C = 0
	p = fA
	q = C
	F = 129
	r = C
	G = h
	H = C
	I = C
	s = C
	J = C
	K = C
	L = C
	N = C
	O = C
	P = C
	Q = C
	R = C
	S = C
	T = C
c:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dw == 0 {
		goto B
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < l7 {
		goto B
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = l8
	if l8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
B:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx == 0 {
		goto C
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < l9 {
		goto C
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ma
	if ma != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
C:
	if r == 0 {
		goto D
	}
	mb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mb {
		goto D
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mc
	if mc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dy == 0 {
		goto E
	}
	md = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < md {
		goto E
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = me
	if me != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
E:
	if q == 0 {
		goto F
	}
	mf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mf {
		goto F
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mg
	if mg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if s == 0 {
		goto G
	}
	mh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mh {
		goto G
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mi
	if mi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	if p == 0 {
		goto H
	}
	mj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mj {
		goto H
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mk
	if mk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ml = m.G1
	Fn12224(m, ml+19631, F, ml+2271)
	a = m.M
	mm = 0
	bW = G
	bX = H
	bY = I
	bZ = J
	b0 = K
	b1 = L
	b2 = N
	b3 = O
	b4 = P
	b5 = Q
	b6 = R
	b7 = S
	b8 = T
cg:
	if bW == 0 {
		goto I
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mn {
		goto I
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mo
	if mo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if bY == 0 {
		goto J
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mp {
		goto J
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mq
	if mq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
J:
	if b8 == 0 {
		goto K
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mr {
		goto K
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ms
	if ms != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	if b7 == 0 {
		goto L
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mt {
		goto L
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mu
	if mu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
L:
	if b6 == 0 {
		goto M
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mv {
		goto M
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mw
	if mw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
M:
	if b5 == 0 {
		goto N
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mx {
		goto N
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = my
	if my != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
N:
	if bX == 0 {
		goto O
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mz {
		goto O
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mA
	if mA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
O:
	if b4 == 0 {
		goto P
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mB {
		goto P
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = mC
	if mC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
P:
	if b3 == 0 {
		goto Q
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mD {
		goto Q
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = mE
	if mE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Q:
	if b2 == 0 {
		goto R
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mF {
		goto R
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mG
	if mG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	if b1 == 0 {
		goto S
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mH {
		goto S
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mI
	if mI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
S:
	if b0 == 0 {
		goto T
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < mJ {
		goto T
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mK
	if mK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
T:
	if bZ == 0 {
		goto U
	}
	mL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mL {
		goto U
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mM
	if mM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
U:
	m.G0 = b + 80
	return mm
aJ:
	B = 0
	p = l6
	q = B
	F = 127
	r = B
	G = B
	H = B
	I = B
	s = B
	J = B
	K = B
	L = B
	N = B
	O = B
	P = B
	Q = B
	R = B
	S = B
	T = B
	goto c
cb:
	mT = m.Env.PyObject_GetAttr(m, bd, cb)
	a = m.M
	dz = mT
	goto cc
ch:
	hP = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[219])))
	ei = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[220])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, n5, ei, n6)
	a = m.M
	if bx == 0 {
		goto ci
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hQ {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hQ + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	aC = bx
ck:
	hT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	oa = m.G12
	if hT == oa {
		goto cl
	}
	ob = m.G29
	if hT != ob {
		goto cm
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	hU = 0
	hV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hV {
		cC = hU
		by = hU
		goto V
	}
	hW = hV + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hW
	hX = 0
	el = hW
	cA = hX
	cB = hX
cn:
	if 1073741823 < el {
		cC = cA
		by = cB
		goto V
	}
	h0 = el + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h0
	if h0 != 0 {
		cC = cA
		by = cB
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cC = cA
	by = cB
V:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	as = aT
	aD = aT
	at = cC
	aE = aT
	aF = aT
	aG = aT
	aH = aT
	aI = aT
l:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if by != 0 {
		goto co
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	of = m.G12
	h1 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if oe != of {
		goto cp
	}
	if h1 <= at {
		goto m
	}
	og = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	em = *(*int32)(unsafe.Add(a, uint32(og+at<<2)))
	h2 = *(*int32)(unsafe.Add(a, uint32(em)))
	if h2 < 1073741824 {
		h4 = h2
		eo = em
		goto aP
	}
	cD = em
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	c = cD
	bB = at + 1
cq:
	if as == 0 {
		goto W
	}
	ib = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ib {
		goto W
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ic
	if ic != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	ie = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[219])))
	es = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[221])))
	ov = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ou, es, ov)
	a = m.M
	if bC == id {
		goto cr
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ig {
		aJ = bC
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ig + 1
	aJ = bC
aR:
	oz = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[222])))
	oA = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if ik == 0 {
		goto cs
	}
	oB = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, aJ, ij)
	a = m.M
	an = oB
ct:
	et = 151
	if an != 0 {
		goto cu
	}
	fg = 0
	fh = et
	fi = aJ
	fj = aD
	fk = aE
	fl = aF
	fm = aG
	fn = aH
	fo = aI
aS:
	lV = fg
	lW = fh
	lX = fi
	lY = 0
	lZ = fj
	l0 = fk
	l1 = fl
	l2 = fm
	l3 = fn
	l4 = fo
cv:
	dj = lV
	dk = 0
	dl = lW
	dm = lX
	dn = lY
	do = lZ
	dp = l0
	dq = l1
	dr = l2
	ds = l3
	dt = l4
X:
	p = dj
	q = dk
	F = dl
	r = dm
	G = h
	H = c
	I = e
	s = dn
	J = do
	K = dq
	L = dp
	N = dr
	O = ds
	P = dt
	Q = E
	R = k
	S = l
	T = n
	goto c
h:
	am = 0
	p = bs
	q = am
	F = bt
	r = am
	G = h
	H = am
	I = e
	s = am
	J = am
	K = am
	L = am
	N = am
	O = am
	P = am
	Q = am
	R = bu
	S = bv
	T = bw
	goto c
i:
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[223])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[224])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[219])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[225])))
	E = Fn12216(m, br+860140, n1, n2, n3, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	cz = 0
	if E != 0 {
		goto ch
	}
	bs = cz
	bt = 143
	bu = k
	bv = l
	bw = n
	goto h
n:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cs == 0 {
		goto Y
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hd {
		goto Y
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = he
	if he != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
Y:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hf
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ct == hf {
		goto Z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hg {
		goto Z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hh
	if hh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Z:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hi
	if a6 == hi {
		goto aa
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hj {
		goto aa
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hk
	if hk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu == 0 {
		goto ab
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hl {
		goto ab
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hm
	if hm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ab:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	hn = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	if hn == d7 {
		D = d7
		goto cw
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	D = nQ
cw:
	nR = m.G3
	a8 = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = m.G63
	if D == a8 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(nS)))
	if D == al {
		goto ac
	}
	nT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+84))
	if -1 < nU {
		goto aT
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if nV&64 == 0 {
		goto aT
	}
	if a8 == 0 {
		goto cx
	}
	bp = 1
	if D == a8 {
		ab = bp
		goto d
	}
	if D == al {
		ab = bp
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if d8 != 0 {
		goto cy
	}
	d9 = D
cz:
	if d9 == 0 {
		goto cA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d9)+128))
	if ho != a8 {
		d9 = ho
		goto cz
	}
	ab = bp
d:
	cv = ab
ad:
	hx = cv
cB:
	if hx == 0 {
		goto cC
	}
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = hy
	if cw == hy {
		goto ae
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hz {
		goto ae
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hA
	if hA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ae:
	hB = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = ce
	if cx == 0 {
		goto af
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hC {
		goto af
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hD
	if hD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
af:
	if ap == 0 {
		goto ag
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hE {
		goto ag
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hF
	if hF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	if aq == 0 {
		k = ai
		l = aj
		n = ak
		goto i
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hG {
		k = ai
		l = aj
		n = ak
		goto i
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hH
	if hH != 0 {
		k = ai
		l = aj
		n = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	k = ai
	l = aj
	n = ak
	goto i
aU:
	d6 = 0
	a6 = hc
	a7 = 134
	ai = d6
	aj = d6
	ak = d6
	goto n
o:
	Fn12205(m, ap)
	a = m.M
	Fn12205(m, ce)
	a = m.M
	Fn12205(m, aq)
	a = m.M
	k = cr
	l = ae
	n = X
	goto i
cD:
	Fn12205(m, d0)
	a = m.M
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	Fn12205(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	Fn12205(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d5
	Fn12332(m, ch, cj, ci, ck)
	a = m.M
	cr = a5
	goto o
aV:
	a6 = ha
	a7 = 135
	ai = hb
	aj = ae
	ak = X
	goto n
f:
	cq = 0
	Fn12205(m, cq)
	a = m.M
	Fn12205(m, cq)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12205(m, nJ)
	a = m.M
	g3 = m.G1
	Fn12224(m, g3+19631, bh, g3+2271)
	a = m.M
	Fn12323(m, ch, b+68, b+76, b+72)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	bo = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if bo == cq {
		goto ah
	}
	aB = Fn12218(m, Y, bo)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g4 {
		goto aW
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g5
	if g5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	g6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g6 {
		goto aX
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g7
	if g7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aX:
	if aB == 0 {
		goto ah
	}
	nK = m.G23
	if aB == nK {
		goto aY
	}
	nL = m.G24
	if aB == nL {
		goto aY
	}
	nM = m.G5
	if aB != nM {
		goto cE
	}
aY:
	nN = m.G23
	d3 = base.B2i32(aB == nN)
cF:
	g8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g8 {
		goto aZ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g9
	if g9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if d3 < 0 {
		goto ah
	}
	if d3 != 0 {
		goto cD
	}
	nP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn12248(m, nP, d0, d1, d2)
	a = m.M
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
ah:
	Fn12332(m, ch, cj, ci, ck)
	a = m.M
	ha = cq
	hb = a5
	goto aV
p:
	g2 = 0
	a6 = co
	a7 = cp
	ai = g2
	aj = g2
	ak = X
	goto n
ai:
	nj = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[226])))
	a1 = m.Env.X_PyType_Lookup(m, f8, f9)
	a = m.M
	if a1 == 0 {
		goto cG
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+136))
	if gb != 0 {
		goto cH
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gc {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gc + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	gd = ga
	a2 = a1
cJ:
	nl = m.G28
	if gd == nl {
		goto cK
	}
	bg = 0
	bn = a2
	gi = -2147483648
	gj = fD
cL:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	ae = Fn12232(m, bn, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if bg == gk {
		goto aj
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		goto aj
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		goto a0
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a0:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gq
	if ae == gq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ch = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+92))
	dM = nm
cM:
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if a3 == 0 {
		goto cN
	}
	nn = m.G5
	if a3 != nn {
		goto cO
	}
cN:
	gt = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if gt != 0 {
		dM = gt
		goto cM
	}
	dN = 0
	ci = dN
	cj = dN
	ck = dN
cP:
	gw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	np = m.G12
	if gw == np {
		goto cQ
	}
	nq = m.G29
	if gw != nq {
		goto cR
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	gx = 0
	gy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gy {
		dQ = gx
		a4 = ae
		cm = gx
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy + 1
	gz = 0
	dQ = gz
	a4 = ae
	cm = gz
a2:
	aS = dQ
	af = 0
a3:
	if cm != 0 {
		goto cS
	}
	ns = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	nt = m.G12
	gC = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if ns != nt {
		goto cT
	}
	if gC <= aS {
		goto a4
	}
	nu = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(nu+aS<<2)))
	gD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gD < 1073741824 {
		dT = dR
		gF = gD
		goto a5
	}
	dU = dR
a6:
	dX = aS + 1
	ag = dU
cU:
	if af == 0 {
		goto al
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto al
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	gS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gS {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gS + 1
cV:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gT
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = m.Env.PyObject_VectorcallMethod(m, nB, b+56, int32(-2147483647), gT)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gU {
		goto a7
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gV
	if gV != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	if ah != 0 {
		goto cW
	}
	a5 = ag
	bh = 137
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	nf = m.G1
	ng = m.G3
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, nf+94289, b)
	a = m.M
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f7
	l6 = f7
	goto aJ
aM:
	fw = 0
	dC = fw
	dD = fv
	cd = dA
	dE = fw
	goto aN
aL:
	fv = 0
	goto aM
ce:
	mZ = m.Env.PyImport_GetModule(m, dB)
	a = m.M
	dC = cc
	dD = bl
	cd = mZ
	dE = dB
	goto aN
cf:
	fD = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	dG = m0
cX:
	aZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if aZ == 0 {
		goto cY
	}
	m1 = m.G5
	if aZ != m1 {
		goto cZ
	}
cY:
	fE = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if fE != 0 {
		dG = fE
		goto cX
	}
	dH = 0
	ce = dH
	ap = dH
	aq = dH
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	fH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fH {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fH + 1
c1:
	fI = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	fJ = 0
	ar = m.Env.PyObject_VectorcallMethod(m, m4, b+56, int32(-2147483646), fJ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto a8
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a8:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM
	if ar == fM {
		hc = fJ
		goto aU
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fN + 1
c2:
	fO = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	X = m.Env.PyObject_VectorcallMethod(m, m6, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fP < 1073741824 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
am:
	if X != 0 {
		goto c4
	}
	hc = 0
	goto aU
cZ:
	fF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fF {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fF + 1
c5:
	dI = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fG {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fG + 1
c6:
	m2 = m.Env.PyException_GetTraceback(m, aZ)
	a = m.M
	ce = aZ
	ap = dI
	aq = m2
	goto c0
c3:
	dJ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fR = dJ
c8:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto am
c7:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fQ {
		goto am
	}
	fR = fQ
	goto c8
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fT + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	dK = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m8
	aR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	if aR == 0 {
		f0 = X
		goto da
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fU + 1
db:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[235])))
	aA = m.Env.PyObject_VectorcallMethod(m, na, b+56, int32(-2147483646), aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fV {
		goto a9
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fW
	if fW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a9:
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fX {
		goto ba
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fY
	if fY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ba:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fZ
	if aA != 0 {
		goto dc
	}
	f0 = fZ
da:
	f1 = 0
	a6 = f0
	a7 = 135
	ai = f1
	aj = f1
	ak = X
	goto n
dc:
	nb = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[236])))
	a0 = m.Env.X_PyType_Lookup(m, f2, f3)
	a = m.M
	if a0 == 0 {
		goto dd
	}
	nc = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nc)+136))
	if f4 != 0 {
		goto de
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f5 {
		Y = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = f5 + 1
	Y = a0
	goto ai
bb:
	co = 0
	cp = 135
	goto p
de:
	f6 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, a0, aA, f2)
	a = m.M
	if f6 != 0 {
		Y = f6
		goto ai
	}
	goto bb
dd:
	nd = m.G4
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetObject(m, ne, f3)
	a = m.M
	goto bb
ak:
	dY = 0
	dZ = 135
	g0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g0 {
		co = dY
		cp = dZ
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g1
	if g1 != 0 {
		co = dY
		cp = dZ
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	co = dY
	cp = dZ
	goto p
cG:
	nH = m.G4
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetObject(m, nI, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto ak
cH:
	cf = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, a1, aA, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	if cf == 0 {
		goto ak
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	gd = nk
	a2 = cf
	goto cJ
cK:
	cg = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ge {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ge + 1
df:
	gf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gf {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gf + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	gg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gg {
		goto bc
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bc:
	bg = dL
	bn = cg
	gi = 1
	gj = b + 56
	goto cL
cO:
	gu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gu {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gu + 1
dh:
	dO = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gv {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = gv + 1
di:
	no = m.Env.PyException_GetTraceback(m, a3)
	a = m.M
	ci = a3
	cj = dO
	ck = no
	goto cP
cR:
	cl = m.Env.PyObject_GetIter(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	dP = 0
	gA = 136
	if cl == dP {
		a5 = dP
		bh = gA
		goto f
	}
	nr = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nr)+112))
	if gB == 0 {
		a5 = dP
		bh = gA
		goto f
	}
	dQ = -1
	a4 = cl
	cm = gB
	goto a2
dj:
	a5 = ah
	bh = 139
	goto f
an:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gJ {
		goto bd
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = gK
	if gK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bd:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	Fn12205(m, cj)
	a = m.M
	Fn12205(m, ci)
	a = m.M
	Fn12205(m, ck)
	a = m.M
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[237])))
	cn = Fn12218(m, Y, nz)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gM {
		goto be
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN
	if gN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	if cn == 0 {
		ha = gL
		hb = af
		goto aV
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gO {
		cr = af
		goto o
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gP
	if gP != 0 {
		cr = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	cr = af
	goto o
a4:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gI
	goto an
cS:
	gG = m.T0[cm].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	if gG != 0 {
		dX = aS
		ag = gG
		goto cU
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == dV {
		goto an
	}
	nv = m.G30
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = Fn12247(m, gH, nw)
	a = m.M
	if nx != 0 {
		goto dk
	}
	a5 = af
	bh = 136
	goto f
a5:
	*(*int32)(unsafe.Add(a, uint32(dT))) = gF + 1
	dU = dT
	goto a6
cT:
	if gC <= aS {
		goto a4
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a4+16+aS<<2)))
	gE = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gE {
		dU = dS
		goto a6
	}
	dT = dS
	gF = gE
	goto a5
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
cW:
	gW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gW {
		goto bf
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gX
	if gX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	nC = m.G23
	if ah == nC {
		goto bg
	}
	nD = m.G24
	if ah == nD {
		goto bg
	}
	nE = m.G5
	if ah != nE {
		goto dl
	}
bg:
	nF = m.G23
	gZ = base.B2i32(ah == nF)
dm:
	if gZ == 0 {
		aS = dX
		af = ah
		goto a3
	}
	nG = m.Env.PySet_Add(m, e, ah)
	a = m.M
	if nG != -1 {
		aS = dX
		af = ah
		goto a3
	}
	goto dj
dl:
	gY = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if 0 <= gY {
		gZ = gY
		goto dm
	}
	a5 = ah
	bh = 138
	goto f
cE:
	nO = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	d3 = nO
	goto cF
cC:
	hI = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = ce
	if cy == 0 {
		goto ao
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hJ {
		goto ao
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hK
	if hK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ao:
	if ap == 0 {
		goto ap
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hL {
		goto ap
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hM
	if hM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	bq = 0
	if aq == bq {
		bs = bq
		bt = a7
		bu = ai
		bv = aj
		bw = ak
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hN {
		bs = bq
		bt = a7
		bu = ai
		bv = aj
		bw = ak
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hO
	if hO != 0 {
		bs = bq
		bt = a7
		bu = ai
		bv = aj
		bw = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bs = bq
	bt = a7
	bu = ai
	bv = aj
	bw = ak
	goto h
aT:
	nZ = m.Env.PyErr_GivenExceptionMatches(m, D, a8)
	a = m.M
	if nZ != 0 {
		goto ac
	}
	n0 = m.Env.PyErr_GivenExceptionMatches(m, D, al)
	a = m.M
	hx = n0
	goto cB
cx:
	hs = 1
	if D == al {
		ab = hs
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if ee == 0 {
		goto dn
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if 1 <= ht {
		goto do
	}
	cv = 0
	goto ad
cA:
	nW = m.G20
	if a8 == nW {
		ab = bp
		goto d
	}
	ed = D
dp:
	if ed == 0 {
		goto dq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if hr != al {
		ed = hr
		goto dp
	}
	ab = bp
	goto d
cy:
	hp = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if !(1 <= hp) {
		cv = 0
		goto ad
	}
	ea = d8 + 16
	eb = hp + -1
dr:
	hq = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = base.B2i32(hq == a8) | base.B2i32(hq == al)
	if ec != 0 {
		ab = ec
		goto d
	}
	if eb != 0 {
		ea = ea + 4
		eb = eb + -1
		goto dr
	}
	ab = ec
	goto d
dq:
	nX = m.G20
	cv = base.B2i32(al == nX)
	goto ad
dn:
	eh = D
ds:
	if eh == 0 {
		goto dt
	}
	hw = *(*int32)(unsafe.Add(a, uint32(eh)+128))
	if hw != al {
		eh = hw
		goto ds
	}
	ab = hs
	goto d
do:
	ef = ee + 16
	eg = ht + -1
du:
	hu = *(*int32)(unsafe.Add(a, uint32(ef)))
	hv = base.B2i32(hu == al)
	if hu == al {
		ab = hv
		goto d
	}
	if eg != 0 {
		ef = ef + 4
		eg = eg + -1
		goto du
	}
	ab = hv
	goto d
dt:
	nY = m.G20
	ab = base.B2i32(al == nY)
	goto d
q:
	az = 0
	p = du
	q = az
	F = dv
	r = az
	G = h
	H = az
	I = e
	s = az
	J = az
	K = az
	L = az
	N = az
	O = az
	P = az
	Q = E
	R = k
	S = l
	T = n
	goto c
ci:
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR == 0 {
		goto bh
	}
	n7 = m.G17
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, hR, n8)
	a = m.M
	if n9 != 0 {
		goto dv
	}
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	du = hS
	dv = 150
	goto q
bh:
	ej = Fn12231(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	if ej != 0 {
		aC = ej
		goto ck
	}
	du = cz
	dv = 150
	goto q
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
cm:
	ek = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	hY = 150
	if ek == 0 {
		du = cz
		dv = hY
		goto q
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(oc)+112))
	if hZ == 0 {
		du = cz
		dv = hY
		goto q
	}
	od = *(*int32)(unsafe.Add(a, uint32(aC)))
	el = od
	cA = -1
	cB = hZ
	goto cn
aq:
	l5 = 0
	dj = fp
	dk = l5
	dl = fq
	dm = l5
	dn = fr
	do = aD
	dp = aE
	dq = aF
	dr = aG
	ds = aH
	dt = aI
	goto X
r:
	fp = dh
	fq = di
	fr = 0
	goto aq
bi:
	dh = 0
	di = 151
	goto r
bj:
	dh = ev
	di = 154
	goto r
bk:
	fp = 0
	fq = 154
	fr = av
	goto aq
s:
	lV = 0
	lW = 154
	lX = da
	lY = av
	lZ = db
	l0 = dc
	l1 = dd
	l2 = de
	l3 = df
	l4 = dg
	goto cv
ar:
	lT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lT {
		goto bl
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lU
	if lU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	rm = Fn12343(m)
	a = m.M
	if rm != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	rn = m.G1
	ro = m.G35
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_Format(m, rp, rn+44210, b+48)
	a = m.M
dw:
	dj = 0
	dk = bi
	dl = 154
	dm = f
	dn = 0
	do = t
	dp = u
	dq = v
	dr = w
	ds = x
	dt = y
	goto X
t:
	p = c4
	q = 0
	F = c5
	r = f
	G = h
	H = c
	I = e
	s = c6
	J = c7
	K = c9
	L = c8
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
as:
	c4 = 0
	c5 = 155
	c6 = av
	c7 = t
	c8 = u
	c9 = v
	goto t
j:
	c4 = bU
	c5 = bV
	c6 = 0
	c7 = t
	c8 = u
	c9 = v
	goto t
bm:
	c4 = 0
	c5 = 163
	c6 = av
	c7 = t
	c8 = u
	c9 = v
	goto t
bn:
	lS = 0
	p = lS
	q = lS
	F = lR
	r = f
	G = h
	H = c
	I = e
	s = av
	J = A
	K = U
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
bo:
	lR = 164
	goto bn
u:
	p = c1
	q = 0
	F = c2
	r = f
	G = h
	H = c
	I = e
	s = c3
	J = W
	K = aa
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
bp:
	lQ = 0
	c1 = lQ
	c2 = 167
	c3 = lQ
	goto u
bq:
	c1 = lO
	c2 = lP
	c3 = W
	goto u
v:
	lN = 0
	p = cY
	q = lN
	F = cZ
	r = f
	G = h
	H = c
	I = e
	s = lN
	J = c0
	K = aa
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
dx:
	cY = fd
	cZ = 174
	c0 = j
	goto v
k:
	er = 0
	p = bz
	q = er
	F = bA
	r = er
	G = h
	H = as
	I = e
	s = er
	J = aD
	K = aF
	L = aE
	N = aG
	O = aH
	P = aI
	Q = E
	R = k
	S = l
	T = n
	goto c
m:
	h6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h6 {
		goto br
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h7
	if h7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
br:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[238])))
	h8 = Fn12333(m, ol, e)
	a = m.M
	if cE <= h8 {
		goto dy
	}
	bz = cE
	bA = 176
	goto k
co:
	ep = m.T0[by].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	if ep != 0 {
		c = ep
		bB = at
		goto cq
	}
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto m
	}
	oh = m.G30
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = Fn12247(m, h5, oi)
	a = m.M
	if oj != 0 {
		goto dz
	}
	bz = 0
	bA = 150
	goto k
aP:
	*(*int32)(unsafe.Add(a, uint32(eo))) = h4 + 1
	cD = eo
	goto aQ
cp:
	if h1 <= at {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(aU+at<<2+16)))
	h3 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < h3 {
		cD = en
		goto aQ
	}
	h4 = h3
	eo = en
	goto aP
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
dy:
	if h8 == 0 {
		goto dA
	}
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[238])))
	oo = Fn12334(m, e, on)
	a = m.M
	if oo == -1 {
		bz = cE
		bA = 179
		goto k
	}
dA:
	eq = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[239])))
	h9 = Fn12333(m, oq, e)
	a = m.M
	if !(eq <= h9) {
		bz = eq
		bA = 180
		goto k
	}
	if h9 == 0 {
		goto dB
	}
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[239])))
	ot = Fn12334(m, e, os)
	a = m.M
	if ot == -1 {
		bz = eq
		bA = 183
		goto k
	}
dB:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
dC:
	mm = e
	bW = h
	bX = as
	bY = e
	bZ = aD
	b0 = aF
	b1 = aE
	b2 = aG
	b3 = aH
	b4 = aI
	b5 = E
	b6 = k
	b7 = l
	b8 = n
	goto cg
cr:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto dD
	}
	ow = m.G17
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, ih, ox)
	a = m.M
	if oy == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ii = Fn12231(m, es)
	a = m.M
	if ii == 0 {
		goto bi
	}
	aJ = ii
	goto aR
cs:
	oC = m.Env.PyObject_GetAttr(m, aJ, ij)
	a = m.M
	an = oC
	goto ct
cu:
	il = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < il {
		goto bs
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = im
	if im != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bs:
	in = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < in {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = in + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	au = m.Env.PyObject_VectorcallMethod(m, oE, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if io < 1073741824 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
at:
	ev = 0
	if au == ev {
		dh = ev
		di = et
		goto r
	}
	oF = m.G23
	if au == oF {
		goto bt
	}
	oG = m.G24
	if au == oG {
		goto bt
	}
	oH = m.G5
	if au != oH {
		goto dG
	}
bt:
	oI = m.G23
	iu = base.B2i32(au == oI)
dH:
	iv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iv {
		goto bu
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iw
	if iw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bu:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ix
	if iu == ix {
		as = c
		at = bB
		goto l
	}
	iy = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[219])))
	ew = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[221])))
	oK = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, ew, oK)
	a = m.M
	if bD == 0 {
		goto dI
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iz {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = iz + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	a9 = bD
dK:
	oO = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[241])))
	oP = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(oP)+72))
	if iD == 0 {
		goto dL
	}
	oQ = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, a9, iC)
	a = m.M
	aK = oQ
dM:
	if aK == 0 {
		goto bj
	}
	iE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iE {
		goto bv
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iF
	if iF != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bv:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iG
	oS = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oT = m.G28
	if oS == oT {
		goto dN
	}
	ba = aK
	aV = iG
	cF = -2147483647
	cG = fD
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	oU = Fn12232(m, ba, cG, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oU
	if aV == 0 {
		goto av
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iL {
		goto av
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iM
	if iM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
av:
	iN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iN {
		goto bw
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iO
	if iO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bw:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == av {
		goto bk
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oV = m.G12
	if iP == oV {
		goto dO
	}
	oW = m.G29
	if iP != oW {
		goto dP
	}
dO:
	iQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if iQ <= 1073741823 {
		goto dQ
	}
	f = aw
	cL = 0
	bG = 0
aw:
	t = aD
	u = aE
	v = aF
	w = aG
	x = aH
	y = aI
	aL = cL
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bG != 0 {
		goto dR
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o0 = m.G12
	iV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if oZ != o0 {
		goto dS
	}
	if iV <= aL {
		goto w
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(o1+aL<<2)))
	iW = *(*int32)(unsafe.Add(a, uint32(eB)))
	if iW < 1073741824 {
		iY = iW
		eD = eB
		goto bx
	}
	cM = eB
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	z = cM
	cN = aL + 1
dT:
	i2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o5 = m.G29
	if i2 == o5 {
		goto dU
	}
	o6 = m.G12
	if i2 != o6 {
		goto dV
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if i3 != 3 {
		bH = i3
		goto bz
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < i5 {
		eF = i4
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = i5 + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eF = o7
dW:
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < i6 {
		i7 = eF
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = i6 + 1
	o8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i7 = o8
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if i8 <= 1073741823 {
		jf = i8
		eL = eH
		jg = cO
		goto bA
	}
	eM = eH
	eN = cO
bB:
	jh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jh {
		goto bC
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ji
	if ji != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	i = eM
	d = eN
ay:
	if y == 0 {
		goto az
	}
	jp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jp {
		goto az
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jq
	if jq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto aA
	}
	jr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jr {
		goto aA
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = js
	if js != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	if w == jt {
		goto aB
	}
	ju = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ju {
		goto aB
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jv
	if jv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pm = m.G22
	if bJ != pm {
		goto dY
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = m.G22
	if jw != pn {
		goto dZ
	}
	rr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	rs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(rr, rs) != 0 {
		goto b
	}
a:
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p9 = m.G12
	if j5 == p9 {
		goto d0
	}
	qa = m.G29
	if j5 != qa {
		goto d1
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	j6 = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j7 {
		eZ = j6
		cV = j6
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j7 + 1
	j8 = 0
	eZ = j8
	cV = j8
bD:
	A = t
	ac = u
	U = v
	ax = eZ
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cV != 0 {
		goto d2
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	qd = m.G12
	ka = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if qc != qd {
		goto d3
	}
	if ka <= ax {
		goto y
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(qe+ax<<2)))
	kb = *(*int32)(unsafe.Add(a, uint32(e0)))
	if kb < 1073741824 {
		kd = kb
		e2 = e0
		goto bE
	}
	e3 = e0
bF:
	V = e3
	bN = ax + 1
d4:
	if ac == 0 {
		goto aC
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ki {
		goto aC
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kj
	if kj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	kk = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[219])))
	e4 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[221])))
	qj = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, qi, e4, qj)
	a = m.M
	if bO == 0 {
		goto d5
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kl {
		aP = bO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = kl + 1
	aP = bO
bG:
	qn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[222])))
	qo = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if kp == 0 {
		goto d6
	}
	qp = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, aP, ko)
	a = m.M
	ao = qp
d7:
	kq = 164
	if ao != 0 {
		goto d8
	}
	p = 0
	q = aP
	F = kq
	r = f
	G = h
	H = c
	I = e
	s = av
	J = A
	K = U
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
dF:
	eu = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eu
	if eu == 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iq = eu
ea:
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ir
	if ir != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto at
d9:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ip {
		goto at
	}
	iq = ip
	goto ea
dG:
	is = 0
	it = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if is <= it {
		iu = it
		goto dH
	}
	fp = 0
	fq = et
	fr = is
	goto aq
dI:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto bH
	}
	oL = m.G17
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, iA, oM)
	a = m.M
	if oN != 0 {
		goto eb
	}
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iB
	dh = iB
	di = 154
	goto r
bH:
	ex = Fn12231(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	if ex == 0 {
		goto bj
	}
	a9 = ex
	goto dK
eb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bH
dL:
	oR = m.Env.PyObject_GetAttr(m, a9, iC)
	a = m.M
	aK = oR
	goto dM
dN:
	bE = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iH {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iH + 1
ec:
	iI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iI {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iI + 1
ed:
	ey = 2
	ez = b + 56
	iJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iJ {
		ba = bE
		aV = bF
		cF = ey
		cG = ez
		goto au
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iK
	if iK != 0 {
		ba = bE
		aV = bF
		cF = ey
		cG = ez
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ba = bE
	aV = bF
	cF = ey
	cG = ez
	goto au
bI:
	if 1073741823 < eA {
		f = cI
		cL = cJ
		bG = cK
		goto aw
	}
	iU = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iU
	if iU != 0 {
		f = cI
		cL = cJ
		bG = cK
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = cI
	cL = cJ
	bG = cK
	goto aw
dP:
	cH = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if cH == 0 {
		goto bk
	}
	oX = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(oX)+112))
	if iT == 0 {
		da = cH
		db = aD
		dc = aE
		dd = aF
		de = aG
		df = aH
		dg = aI
		goto s
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aw)))
	eA = oY
	cI = cH
	cJ = -1
	cK = iT
	goto bI
dQ:
	iR = iQ + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iR
	iS = 0
	eA = iR
	cI = aw
	cJ = iS
	cK = iS
	goto bI
w:
	i0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i0 {
		as = c
		aD = t
		at = bB
		aE = u
		aF = v
		aG = w
		aH = x
		aI = y
		goto l
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i1
	if i1 != 0 {
		as = c
		aD = t
		at = bB
		aE = u
		aF = v
		aG = w
		aH = x
		aI = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	as = c
	aD = t
	at = bB
	aE = u
	aF = v
	aG = w
	aH = x
	aI = y
	goto l
dR:
	eE = m.T0[bG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	if eE != 0 {
		z = eE
		cN = aL
		goto dT
	}
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ == 0 {
		goto w
	}
	o2 = m.G30
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = Fn12247(m, iZ, o3)
	a = m.M
	if o4 == 0 {
		da = f
		db = t
		dc = u
		dd = v
		de = w
		df = x
		dg = y
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
bx:
	*(*int32)(unsafe.Add(a, uint32(eD))) = iY + 1
	cM = eD
	goto by
dS:
	if iV <= aL {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f+16+aL<<2)))
	iX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iX {
		cM = eC
		goto by
	}
	iY = iX
	eD = eC
	goto bx
dV:
	Z = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if Z == 0 {
		da = f
		db = t
		dc = u
		dd = v
		de = w
		df = x
		dg = y
		goto s
	}
	jj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jj {
		goto bJ
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jk
	if jk != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bJ:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jl
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(ph)+112))
	bi = m.T0[cQ].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if bi != 0 {
		goto ee
	}
	fe = jl
	ff = pg + 21592
	goto ar
bA:
	*(*int32)(unsafe.Add(a, uint32(eL))) = jf + 1
	eM = eL
	eN = jg
	goto bB
ef:
	cP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jc {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = jc + 1
eg:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	jd = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < jd {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jd + 1
eh:
	eK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	je = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741824 <= je {
		eM = eK
		eN = cP
		goto bB
	}
	jf = je
	eL = eK
	jg = cP
	goto bA
bz:
	if bH < 4 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	o9 = m.G1
	pa = m.G35
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = m.Env.PyErr_Format(m, pb, o9+102482, b+16)
	a = m.M
	da = f
	db = t
	dc = u
	dd = v
	de = w
	df = x
	dg = y
	goto s
dU:
	i9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if i9 == 3 {
		goto ef
	}
	bH = i9
	goto bz
ei:
	eI = 0
	if !(eI <= bH) {
		fg = eI
		fh = 154
		fi = f
		fj = t
		fk = u
		fl = v
		fm = w
		fn = x
		fo = y
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	ja = m.G1
	if bH == 1 {
		goto ej
	}
	jb = 21592
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ja + jb
	pd = m.G35
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, ja+44210, b+32)
	a = m.M
	fg = eI
	fh = 154
	fi = f
	fj = t
	fk = u
	fl = v
	fm = w
	fn = x
	fo = y
	goto aS
ej:
	jb = 102944
	goto ek
ee:
	jm = m.T0[cQ].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jm
	pi = m.G1
	if jm == 0 {
		fe = 1
		ff = pi + 102944
		goto ar
	}
	pj = m.G1
	bI = m.T0[cQ].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if bI == 0 {
		fe = 2
		ff = pj + 21592
		goto ar
	}
	pk = m.T0[cQ].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	pl = Fn12335(m, pk)
	a = m.M
	if !(0 <= pl) {
		dj = Z
		dk = bi
		dl = 154
		dm = f
		dn = bI
		do = t
		dp = u
		dq = v
		dr = w
		ds = x
		dt = y
		goto X
	}
	jn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jn {
		i = bI
		d = bi
		goto ay
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jo
	if jo != 0 {
		i = bI
		d = bi
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	i = bI
	d = bi
	goto ay
b:
	eW = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[242])))
	jR = m.Env.PySequence_Contains(m, g, p2)
	a = m.M
	if eW <= jR {
		goto el
	}
	bU = eW
	bV = 158
	goto j
bK:
	if jQ == 0 {
		goto a
	}
	goto b
em:
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pZ-p0 == 0 {
		goto b
	}
	goto a
e:
	jP = 0
	if jP <= aW {
		jQ = aW
		goto bK
	}
	bU = jP
	bV = 155
	goto j
aD:
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	aW = eV
	goto e
g:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aO == 0 {
		goto as
	}
	pU = m.G23
	if aO == pU {
		goto bL
	}
	pV = m.G24
	if aO == pV {
		goto bL
	}
	pW = m.G5
	if aO != pW {
		goto en
	}
bL:
	pX = m.G23
	cU = base.B2i32(aO == pX)
eo:
	jN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jN {
		aW = cU
		goto e
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jO
	if jO != 0 {
		aW = cU
		goto e
	}
	eU = aO
	eV = cU
	goto aD
dY:
	pv = m.G25
	if bJ != pv {
		goto ep
	}
	if d == c {
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pw = m.G25
	if jA != pw {
		goto eq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cS != eP {
		goto er
	}
	bK = int32(uint32(cS) >> 3)
es:
	if bK == 0 {
		goto b
	}
	if bK == 1 {
		goto em
	}
	jF = bK << 2
	eQ = c + 8 + jF
	eR = bK
	eS = d + jF + 8
et:
	px = *(*int32)(unsafe.Add(a, uint32(eS)))
	py = *(*int32)(unsafe.Add(a, uint32(eQ)))
	jG = px - py
	if uint32(eR) < 2 {
		goto eu
	}
	jH = -4
	if jG == 0 {
		eQ = eQ + jH
		eR = eR + -1
		eS = eS + jH
		goto et
	}
eu:
	if jG == 0 {
		goto b
	}
	goto a
dZ:
	po = m.G25
	if jw != po {
		goto g
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eO) {
		goto ev
	}
	pp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(b9, base.F64_convert_i32_s(pp*(1-eO&3))) != 0 {
		goto b
	}
	goto a
ev:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b9)<<1) {
		goto a
	}
	jx = eO & 3
	if base.F64_ge(b9, float64(0)) == 0 {
		goto ew
	}
	if 1 < uint32(jx) {
		goto a
	}
	if base.F64_lt(b9, float64(1.073741824e+09)) != 0 {
		goto a
	}
ex:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM == 0 {
		goto as
	}
	pq = m.G23
	if aM == pq {
		goto bM
	}
	pr = m.G24
	if aM == pr {
		goto bM
	}
	ps = m.G5
	if aM != ps {
		goto ey
	}
bM:
	pt = m.G23
	cR = base.B2i32(aM == pt)
ez:
	jy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jy {
		aW = cR
		goto e
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jz
	if jz == 0 {
		eU = aM
		eV = cR
		goto aD
	}
	aW = cR
	goto e
ew:
	if jx == 0 {
		goto a
	}
	if base.F64_gt(b9, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ex
ey:
	pu = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	cR = pu
	goto ez
ep:
	pG = m.G11
	if bJ != pG {
		goto eA
	}
	if d == c {
		goto b
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pI = m.G11
	if pH != pI {
		goto g
	}
	pJ = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if pJ != 0 {
		goto b
	}
	goto a
eq:
	pz = m.G22
	if jA != pz {
		goto g
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(eT) {
		goto eB
	}
	pA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(ca, base.F64_convert_i32_s(pA*(1-eT&3))) != 0 {
		goto a
	}
	goto b
er:
	jB = 3
	jC = cS & jB
	if jC != eP&jB {
		goto a
	}
	jD = 3
	jE = int32(uint32(cS) >> (uint(jD) % 32))
	if base.B2i32(jE-int32(uint32(eP)>>(uint(jD)%32)) != 0)&base.B2i32(jC != 1) != 0 {
		goto a
	}
	bK = jE
	goto es
eB:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ca)<<1) {
		goto a
	}
	jI = eT & 3
	if base.F64_ge(ca, float64(0)) == 0 {
		goto eC
	}
	if 1 < uint32(jI) {
		goto a
	}
	if base.F64_lt(ca, float64(1.073741824e+09)) != 0 {
		goto a
	}
eD:
	aN = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aN == 0 {
		goto as
	}
	pB = m.G23
	if aN == pB {
		goto bN
	}
	pC = m.G24
	if aN == pC {
		goto bN
	}
	pD = m.G5
	if aN != pD {
		goto eE
	}
bN:
	pE = m.G23
	cT = base.B2i32(aN == pE)
eF:
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jJ {
		aW = cT
		goto e
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jK
	if jK == 0 {
		eU = aN
		eV = cT
		goto aD
	}
	aW = cT
	goto e
eC:
	if jI == 0 {
		goto a
	}
	if base.F64_gt(ca, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto eD
eE:
	pF = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	cT = pF
	goto eF
eA:
	pK = m.G10
	if bJ != pK {
		goto eG
	}
	if d == c {
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pL = m.G10
	if jL != pL {
		goto eH
	}
	pM = Fn12336(m, d, c)
	a = m.M
	if pM != 0 {
		goto b
	}
	goto a
eG:
	pP = m.G26
	if bJ != pP {
		goto g
	}
	if d == c {
		goto b
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pQ = m.G26
	if jM != pQ {
		goto eI
	}
	pR = Fn12338(m, d, c)
	a = m.M
	if pR != 0 {
		goto b
	}
	goto a
eH:
	pN = m.G26
	if jL != pN {
		goto g
	}
	pO = Fn12337(m, d, c)
	a = m.M
	if pO != 0 {
		goto b
	}
	goto a
eI:
	pS = m.G10
	if jM != pS {
		goto g
	}
	pT = Fn12339(m, d, c)
	a = m.M
	jQ = pT
	goto bK
en:
	pY = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	cU = pY
	goto eo
el:
	if jR != 1 {
		goto bO
	}
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jS {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jS + 1
eJ:
	jT = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bL = m.Env.PyObject_VectorcallMethod(m, p4, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	jU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jU {
		goto bP
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jV
	if jV != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bP:
	if bL != 0 {
		goto eK
	}
	bU = eW
	bV = 159
	goto j
bO:
	eX = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[244])))
	jY = m.Env.PySequence_Contains(m, g, p6)
	a = m.M
	if eX <= jY {
		goto eL
	}
	bU = eX
	bV = 160
	goto j
eK:
	jW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jW {
		goto bQ
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jX
	if jX != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto bO
eL:
	if jY != 1 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jZ {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jZ + 1
eM:
	j0 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bM = m.Env.PyObject_VectorcallMethod(m, p8, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	j1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j1 {
		goto bR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j2
	if j2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bR:
	if bM == 0 {
		bU = eX
		bV = 161
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j3 {
		goto bS
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j4
	if j4 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto a
d1:
	eY = m.Env.PyObject_GetIter(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	if eY == 0 {
		goto bm
	}
	qb = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(qb)+112))
	if j9 == 0 {
		goto bm
	}
	eZ = -1
	cV = j9
	goto bD
y:
	kg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kg {
		t = A
		u = ac
		v = U
		w = i
		x = g
		y = d
		aL = cN
		goto ax
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kh
	if kh != 0 {
		t = A
		u = ac
		v = U
		w = i
		x = g
		y = d
		aL = cN
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	t = A
	u = ac
	v = U
	w = i
	x = g
	y = d
	aL = cN
	goto ax
d2:
	ke = m.T0[cV].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	if ke != 0 {
		V = ke
		bN = ax
		goto d4
	}
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto y
	}
	qf = m.G30
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn12247(m, kf, qg)
	a = m.M
	if qh != 0 {
		goto eN
	}
	c4 = 0
	c5 = 163
	c6 = av
	c7 = A
	c8 = ac
	c9 = U
	goto t
bE:
	*(*int32)(unsafe.Add(a, uint32(e2))) = kd + 1
	e3 = e2
	goto bF
d3:
	if ka <= ax {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aX+ax<<2+16)))
	kc = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kc {
		e3 = e1
		goto bF
	}
	kd = kc
	e2 = e1
	goto bE
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
d5:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km == 0 {
		goto eO
	}
	qk = m.G17
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, km, ql)
	a = m.M
	if qm == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	kn = Fn12231(m, e4)
	a = m.M
	if kn == 0 {
		goto bo
	}
	aP = kn
	goto bG
d6:
	qq = m.Env.PyObject_GetAttr(m, aP, ko)
	a = m.M
	ao = qq
	goto d7
d8:
	kr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kr {
		goto bT
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ks
	if ks != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bT:
	kt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kt {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = kt + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	aa = m.Env.PyObject_VectorcallMethod(m, qs, b+56, int32(-2147483645), int32(0))
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ku < 1073741824 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
aE:
	if aa == 0 {
		lR = kq
		goto bn
	}
	if U == 0 {
		goto aF
	}
	ky = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ky {
		goto aF
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kz
	if kz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aF:
	kA = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[219])))
	e6 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[221])))
	qu = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qt, e6, qu)
	a = m.M
	if bP == 0 {
		goto eR
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kB {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kB + 1
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	bb = bP
eT:
	qy = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[222])))
	qz = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if kF == 0 {
		goto eU
	}
	qA = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, bb, kE)
	a = m.M
	ad = qA
eV:
	kG = 166
	if ad != 0 {
		goto eW
	}
	kH = kG
eX:
	kI = 0
	p = kI
	q = kI
	F = kH
	r = f
	G = h
	H = c
	I = e
	s = av
	J = A
	K = aa
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
eQ:
	e5 = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 == 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kw = e5
eZ:
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kx
	if kx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto aE
eY:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kv {
		goto aE
	}
	kw = kv
	goto eZ
eW:
	kJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kJ {
		goto bU
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kK
	if kK != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bU:
	kL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kL {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = kL + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	qC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	if aY == 0 {
		e8 = ad
		goto e1
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kM {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = kM + 1
e2:
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[247])))
	W = m.Env.PyObject_VectorcallMethod(m, qE, b+56, int32(-2147483646), aY)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kN {
		goto bV
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kO
	if kO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bV:
	kP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kP {
		goto bW
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kQ
	if kQ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kR {
		goto bX
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kS
	if kS != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bX:
	if W != 0 {
		goto e3
	}
	e8 = 0
e1:
	p = e8
	q = e8
	F = kG
	r = f
	G = h
	H = c
	I = e
	s = av
	J = A
	K = aa
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
eR:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto bY
	}
	qv = m.G17
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, kC, qw)
	a = m.M
	if qx != 0 {
		goto e4
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	cY = kD
	cZ = 166
	c0 = A
	goto v
bY:
	e7 = Fn12231(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	if e7 != 0 {
		bb = e7
		goto eT
	}
	kH = 166
	goto eX
e4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
eU:
	qB = m.Env.PyObject_GetAttr(m, bb, kE)
	a = m.M
	ad = qB
	goto eV
e3:
	if A == 0 {
		goto aG
	}
	kT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kT {
		goto aG
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kU
	if kU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	kV = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[219])))
	e9 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[221])))
	qG = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, qF, e9, qG)
	a = m.M
	if bQ == 0 {
		goto e5
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kW {
		aQ = bQ
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kW + 1
	aQ = bQ
bZ:
	qK = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[248])))
	qL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(qL)+72))
	if k0 == 0 {
		goto e6
	}
	qM = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, aQ, kZ)
	a = m.M
	o = qM
e7:
	k1 = 167
	if o != 0 {
		goto e8
	}
	c1 = 0
	c2 = k1
	c3 = aQ
	goto u
e5:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX == 0 {
		goto e9
	}
	qH = m.G17
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	qJ = m.Env.PyErr_GivenExceptionMatches(m, kX, qI)
	a = m.M
	if qJ == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e9:
	kY = Fn12231(m, e9)
	a = m.M
	if kY == 0 {
		goto bp
	}
	aQ = kY
	goto bZ
e6:
	qN = m.Env.PyObject_GetAttr(m, aQ, kZ)
	a = m.M
	o = qN
	goto e7
e8:
	k2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < k2 {
		goto b0
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k3
	if k3 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b0:
	k4 = 0
	qO = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[249])))
	if o == k5 {
		cW = k4
		goto aH
	}
	qP = m.G5
	if o == qP {
		goto b1
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qR = m.G11
	if qQ != qR {
		goto fa
	}
	qS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if qS != 1 {
		goto b1
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fa = bR & 32
	k6 = int32(uint32(bR)>>2) & 7
	if k6 == 1 {
		goto fb
	}
	if k6 != 2 {
		goto fc
	}
	if fa == 0 {
		goto fd
	}
	if bR&64 != 0 {
		goto fe
	}
	k7 = 28
ff:
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(o+k7))))
	bS = qT
z:
	if bS == 47 {
		cW = k4
		goto aH
	}
b1:
	cW = 1
aH:
	ld = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ld {
		goto b2
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = le
	if le != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b2:
	if cW != 0 {
		goto fg
	}
	j = W
aI:
	rd = m.G23
	if j == rd {
		goto b3
	}
	re = m.G24
	if j == re {
		goto b3
	}
	rf = m.G5
	if j != rf {
		goto fh
	}
b3:
	rg = m.G23
	lB = base.B2i32(j == rg)
fi:
	if lB == 0 {
		A = j
		ac = V
		U = aa
		ax = bN
		goto x
	}
	lC = m.Env.PySet_Contains(m, e, j)
	a = m.M
	if -1 < lC {
		lF = lC
		goto fj
	}
	lD = 0
	lE = Fn12341(m, e, j)
	a = m.M
	if lE < lD {
		lH = lD
		goto b4
	}
	lF = lE
fj:
	if lF == 1 {
		A = j
		ac = V
		U = aa
		ax = bN
		goto x
	}
	fd = 0
	lG = 173
	ay = Fn12342(m, aa)
	a = m.M
	if ay == fd {
		cY = fd
		cZ = lG
		c0 = j
		goto v
	}
	rh = m.G23
	if ay == rh {
		goto b5
	}
	ri = m.G24
	if ay == ri {
		goto b5
	}
	rj = m.G5
	if ay != rj {
		goto fk
	}
b5:
	rk = m.G23
	lK = base.B2i32(ay == rk)
fl:
	lL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lL {
		goto b6
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lM
	if lM != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b6:
	if lK == 0 {
		A = j
		ac = V
		U = aa
		ax = bN
		goto x
	}
	rl = m.Env.PySet_Add(m, e, j)
	a = m.M
	if rl != -1 {
		A = j
		ac = V
		U = aa
		ax = bN
		goto x
	}
	goto dx
fa:
	lb = 0
	q1 = m.Env.PyObject_RichCompare(m, o, k5, int32(3))
	a = m.M
	lc = Fn12340(m, q1)
	a = m.M
	if lb <= lc {
		cW = lc
		goto aH
	}
	p = lb
	q = o
	F = k1
	r = f
	G = h
	H = c
	I = e
	s = 0
	J = W
	K = aa
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
fc:
	if fa == 0 {
		goto fm
	}
	if bR&64 != 0 {
		goto fn
	}
	k9 = 28
fo:
	la = o + k9
fp:
	q0 = *(*int32)(unsafe.Add(a, uint32(la)))
	bS = q0
	goto z
fd:
	qX = *(*int32)(unsafe.Add(a, uint32(o)+28))
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(qX))))
	bS = qY
	goto z
fb:
	if fa == 0 {
		goto fq
	}
	if bR&64 != 0 {
		goto fr
	}
	k8 = 28
fs:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(o+k8))))
	bS = qU
	goto z
fe:
	k7 = 20
	goto ff
fq:
	qV = *(*int32)(unsafe.Add(a, uint32(o)+28))
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(qV))))
	bS = qW
	goto z
fr:
	k8 = 20
	goto fs
fm:
	qZ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	la = qZ
	goto fp
fn:
	k9 = 20
	goto fo
fg:
	lf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lf {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = lf + 1
ft:
	lg = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[219])))
	fb = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[221])))
	q3 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, q2, fb, q3)
	a = m.M
	if bT == 0 {
		goto fu
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lh {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = lh + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bc = bT
fw:
	q7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[248])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if lm == 0 {
		goto fx
	}
	q9 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, bc, ll)
	a = m.M
	bj = q9
fy:
	ln = 168
	if bj != 0 {
		goto fz
	}
	lO = 0
	lP = ln
	goto bq
fu:
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li == 0 {
		goto b7
	}
	q4 = m.G17
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_GivenExceptionMatches(m, li, q5)
	a = m.M
	if q6 != 0 {
		goto fA
	}
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lj
	lk = lj
fB:
	lO = lk
	lP = 168
	goto bq
b7:
	fc = Fn12231(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fc
	if fc != 0 {
		bc = fc
		goto fw
	}
	lk = 0
	goto fB
fA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
fx:
	ra = m.Env.PyObject_GetAttr(m, bc, ll)
	a = m.M
	bj = ra
	goto fy
fz:
	lo = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lo {
		goto b8
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lp
	if lp != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b8:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	lr = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	cX = m.Env.PyObject_VectorcallMethod(m, rc, b+56, int32(-2147483645), lq)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ls {
		goto b9
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lt
	if lt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b9:
	lu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lu {
		goto ca
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lv
	if lv != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ca:
	if cX == 0 {
		lw = 0
		c1 = lw
		c2 = ln
		c3 = lw
		goto u
	}
	lx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lx {
		j = cX
		goto aI
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ly
	if ly != 0 {
		j = cX
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = cX
	goto aI
fk:
	lI = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if 0 <= lI {
		lK = lI
		goto fl
	}
	lJ = 0
	p = lJ
	q = ay
	F = lG
	r = f
	G = h
	H = c
	I = e
	s = lJ
	J = j
	K = aa
	L = V
	N = i
	O = g
	P = d
	Q = E
	R = k
	S = l
	T = n
	goto c
b4:
	cY = lH
	cZ = 170
	c0 = j
	goto v
fh:
	lz = 0
	lA = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if lA < lz {
		lH = lz
		goto b4
	}
	lB = lA
	goto fi
}
