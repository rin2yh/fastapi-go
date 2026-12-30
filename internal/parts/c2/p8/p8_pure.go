//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p7"
	"unsafe"
)

func Fn3684(m *base.Module, l0 int32) int32 {
	a := m.M
	var K6, g, K7, jD, K8, K9, La, jE, jF, it, iN, jG, jH, jI, jJ, jK int32
	var jL, iO, Lb, Lc, Ld, Le, iP, jM, iQ, jN, Lf, jO, iR, Lg, jP, Lh int32
	var jQ, jR, jS, jT, jU, jV, jW, iS, u, ia, jX, jY, iT, Li, Lj, eU int32
	var iu, cm, Lk, Ll, jZ, j0, Lm, j1, j2, iU, ib, Ln, Lo, iV, iv, iW int32
	var iX, iw, ix, iY, iy, iZ, i0, Lp, Lq, j3, j4, iz, Lr, iA, j5, j6 int32
	var Ls, j7, j8, Lt, j9, ka, Lu, kb, kc, kd, i1, ke, kf, Lv, Lw, Lx int32
	var kg, Ly, kh, Lz, LA, ki, ic, kj, kk, kl, km, LB, LC, kn, LD, LE int32
	var LF, LG, i2, LH, LI, LJ, LK, i3, LL, LM, ko, LN, LO, I, i4, LP int32
	var LQ, LR, kp, LS, kq, LT, kr, cn, ks, LU, kt, eV, LV, LW, LX, ku int32
	var kv, kw, kx, ky, LY, i5, kz, LZ, co, kA, L0, kB, eW, L3, L5, L7 int32
	var kC, kD, kE, kF, kG, Ma, i6, kH, Mb, cp, kI, Mc, kJ, eX, Md, Me int32
	var Mf, kK, kL, kM, kN, i7, Mg, i8, Mh, Mi, cq, kO, Mj, kP, eY, Mk int32
	var Ml, Mm, kQ, kR, kS, kT, iB, Mn, Mo, t, Mp, Mq, y, kU, kV, iC int32
	var kW, eZ, kX, Mr, Ms, Mt, kY, kZ, e0, Mu, Mv, Mw, k0, k1, k2, k3 int32
	var Mx, My, id, iD, k4, k5, k6, k7, k8, k9, i9, Mz, la, MA, MB, lb int32
	var MC, MD, z, ME, MF, MG, MH, lc, ld, le, lf, lg, ie, MI, MJ, e1 int32
	var lh, MK, ML, MM, li, lj, ig, MN, MO, MP, ja, MQ, r, ih, lk, ll int32
	var lm, ln, A, lo, e2, lp, MR, MS, MT, lq, lr, e3, ls, MU, MV, MW int32
	var lt, lu, e4, lv, MX, MY, MZ, lw, lx, e5, ly, M0, M1, M2, lz, lA int32
	var e6, M3, M4, M5, lB, lC, lD, lE, jb, M6, M7, lF, M8, cr, lG, M9 int32
	var lH, e7, Na, Nb, Nc, lI, lJ, lK, lL, iE, Nd, Ne, Nf, v, jc, lM int32
	var lN, e8, lO, e9, lP, Ng, Nh, Ni, lQ, lR, fa, lS, Nj, Nk, Nl, lT int32
	var lU, fb, Nm, Nn, No, lV, lW, lX, lY, jd, Np, Nq, B, lZ, l1, iF int32
	var l2, fc, l3, Nr, Ns, Nt, l4, l5, fd, Nu, Nv, Nw, l6, l7, l8, l9 int32
	var iG, Nx, Ny, Nz, NA, C, ma, mb, iH, mc, fe, md, NB, NC, ND, me int32
	var mf, ff, NE, NF, NG, mg, mh, mi, mj, je, NH, NI, mk, NJ, fg, jf int32
	var NK, ml, mm, ii, NL, NM, NN, NO, NP, w, jg, mn, mo, fh, mp, fi int32
	var mq, NQ, NR, NS, mr, ms, fj, mt, NT, NU, NV, mu, mv, fk, NW, NX int32
	var NY, mw, mx, my, mz, cs, NZ, N0, N1, N2, N3, N4, N5, s, ij, mA int32
	var mB, mC, mD, D, mE, fl, mF, N6, N7, N8, mG, mH, fm, mI, N9, Oa int32
	var Ob, mJ, mK, fn, mL, Oc, Od, Oe, mM, mN, fo, mO, Of, Og, Oh, mP int32
	var mQ, fp, Oi, Oj, Ok, mR, mS, mT, mU, x, Ol, Om, On, Oo, Op, Oq int32
	var Or, Os, Ot, Ou, Ov, Ow, fq, E, Ox, Oy, Oz, OA, OB, OC, OD, OE int32
	var OF, OG, jh, mV, fr, OH, OI, OJ, mW, mX, mY, mZ, m0, ji, OK, OL int32
	var m1, OM, ct, m2, ON, m3, fs, OO, OP, OQ, m4, m5, m6, m7, jj, OR int32
	var OS, m8, OT, ft, m9, OU, na, nb, jk, OV, OW, nc, OX, fu, jl, OY int32
	var nd, ne, jm, OZ, O0, nf, O1, cu, ng, O2, nh, fv, O3, O4, O5, ni int32
	var nj, nk, nl, jn, O6, O7, nm, O8, fw, jo, O9, nn, no, jp, Pa, Pb int32
	var np, Pc, cv, nq, Pd, nr, fx, Pe, Pf, Pg, ns, nt, nu, nv, K, Ph int32
	var Pi, Pj, Pk, Pl, fy, fz, Pm, Pn, Po, jq, nw, fA, Pp, Pq, Pr, nx int32
	var ny, nz, nA, nB, Ps, Pt, L, Pu, nC, Pv, nD, Pw, Px, cw, nE, nF int32
	var nG, nH, Py, Pz, PA, nI, nJ, PB, PC, N, PD, nK, PE, nL, PF, PG int32
	var cx, nM, nN, jr, nO, PH, PI, PJ, nP, nQ, iI, PK, PL, PM, PN, F int32
	var nR, nS, iJ, nT, fB, nU, PO, PP, PQ, nV, nW, fC, PR, PS, PT, nX int32
	var nY, nZ, n0, iK, PU, PV, PW, PX, G, n1, n2, iL, n3, fD, n4, PY int32
	var PZ, P0, n5, n6, fE, P1, P2, P3, n7, n8, n9, oa, js, P4, P5, ob int32
	var P6, fF, jt, P7, oc, od, ju, P8, P9, oe, Qa, cy, of, Qb, og, fG int32
	var Qc, Qd, Qe, oh, oi, oj, ok, Qf, Qg, fH, ol, om, Qh, Qi, Qj, on int32
	var oo, jv, Qk, Ql, Qm, Qn, b, op, h, Qo, Qp, O, Qq, oq, Qr, or int32
	var Qs, Qt, cz, os, ot, Qu, Qv, fI, ou, ov, ow, Qw, Qx, Qy, ox, oy int32
	var oz, Qz, QA, P, QB, oA, QC, oB, QD, QE, cA, oC, oD, QF, QG, fJ int32
	var oE, oF, oG, QH, QI, QJ, oH, oI, oJ, QK, QL, Q, QM, oK, QN, oL int32
	var QO, QP, cB, oM, oN, QQ, QR, fK, oO, oP, oQ, QS, QT, QU, oR, oS int32
	var oT, QV, QW, R, QX, oU, QY, oV, QZ, Q0, cC, oW, oX, Q1, Q2, fL int32
	var oY, oZ, o0, Q3, Q4, Q5, o1, o2, o3, Q6, Q7, S, Q8, o4, Q9, o5 int32
	var Ra, Rb, cD, o6, o7, Rc, Rd, fM, o8, o9, pa, Re, Rf, Rg, pb, pc int32
	var pd, Rh, Ri, T, Rj, pe, Rk, pf, Rl, Rm, cE, pg, ph, Rn, Ro, fN int32
	var pi, pj, pk, Rp, Rq, Rr, pl, pm, pn, Rs, Rt, U, Ru, po, Rv, pp int32
	var Rw, Rx, cF, pq, pr, Ry, Rz, fO, ps, pt, pu, RA, RB, RC, pv, pw int32
	var px, RD, RE, V, RF, py, RG, pz, RH, RI, cG, pA, pB, RJ, RK, fP int32
	var pC, pD, pE, RL, RM, RN, pF, pG, pH, RO, RP, W, RQ, pI, RR, pJ int32
	var RS, RT, cH, pK, pL, RU, RV, fQ, pM, pN, pO, RW, RX, RY, pP, pQ int32
	var pR, RZ, R0, X, R1, pS, R2, pT, R3, R4, cI, pU, pV, R5, R6, fR int32
	var pW, pX, pY, R7, R8, R9, pZ, p0, p1, Sa, Sb, Y, Sc, p2, Sd, p3 int32
	var Se, Sf, cJ, p4, p5, Sg, Sh, fS, p6, p7, p8, Si, Sj, Sk, p9, qa int32
	var qb, Sl, Sm, Z, Sn, qc, So, qd, Sp, Sq, cK, qe, qf, Sr, Ss, fT int32
	var qg, qh, qi, St, Su, Sv, qj, qk, ql, Sw, Sx, aa, Sy, qm, Sz, qn int32
	var SA, SB, cL, qo, qp, SC, SD, fU, qq, qr, qs, SE, SF, SG, qt, qu int32
	var qv, SH, SI, ab, SJ, qw, SK, qx, SL, SM, cM, qy, qz, SN, SO, fV int32
	var qA, qB, qC, SP, SQ, SR, qD, qE, qF, SS, ST, ac, SU, qG, SV, qH int32
	var SW, SX, cN, qI, qJ, SY, SZ, fW, qK, qL, qM, S0, S1, S2, qN, qO int32
	var qP, S3, S4, ad, S5, qQ, S6, qR, S7, S8, cO, qS, qT, S9, Ta, fX int32
	var qU, qV, qW, Tb, Tc, Td, qX, qY, qZ, Te, Tf, ae, Tg, q0, Th, q1 int32
	var Ti, Tj, cP, q2, q3, Tk, Tl, fY, q4, q5, q6, Tm, Tn, To, q7, q8 int32
	var q9, Tp, Tq, af, Tr, ra, Ts, rb, Tt, Tu, cQ, rc, rd, Tv, Tw, fZ int32
	var re, rf, rg, Tx, Ty, Tz, rh, ri, rj, TA, TB, ag, TC, rk, TD, rl int32
	var TE, TF, cR, rm, rn, TG, TH, f0, ro, rp, rq, TI, TJ, TK, rr, rs int32
	var rt, TL, TM, ah, TN, ru, TO, rv, TP, TQ, cS, rw, rx, TR, TS, f1 int32
	var ry, rz, rA, TT, TU, TV, rB, rC, rD, TW, TX, ai, TY, rE, TZ, rF int32
	var T1, T2, cT, rG, rH, T3, T4, f2, rI, rJ, rK, T5, T6, T7, rL, rM int32
	var rN, T8, T9, aj, Ua, rO, Ub, rP, Uc, Ud, cU, rQ, rR, Ue, Uf, f3 int32
	var rS, rT, rU, Ug, Uh, Ui, rV, rW, rX, Uj, Uk, ak, Ul, rY, Um, rZ int32
	var Un, Uo, cV, r0, r1, Up, Uq, f4, r2, r3, r4, Ur, Us, Ut, r5, r6 int32
	var r7, Uu, Uv, al, Uw, r8, Ux, r9, Uy, Uz, cW, sa, sb, UA, UB, f5 int32
	var sc, sd, se, UC, UD, UE, sf, sg, sh, UF, UG, am, UH, si, UI, sj int32
	var UJ, UK, cX, sk, sl, UL, UM, f6, sm, sn, so, UN, UO, UP, sp, sq int32
	var sr, UQ, UR, an, US, ss, UT, st, UU, UV, cY, su, sv, UW, UX, f7 int32
	var sw, sx, sy, UY, UZ, U0, sz, sA, sB, U1, U2, ao, U3, sC, U4, sD int32
	var U5, U6, cZ, sE, sF, U7, U8, f8, sG, sH, sI, U9, Va, Vb, sJ, sK int32
	var sL, Vc, Vd, ap, Ve, sM, Vf, sN, Vg, Vh, c0, sO, sP, Vi, Vj, f9 int32
	var sQ, sR, sS, Vk, Vl, Vm, sT, sU, sV, Vn, Vo, aq, Vp, sW, Vq, sX int32
	var Vr, Vs, c1, sY, sZ, Vt, Vu, ga, s0, s1, s2, Vv, Vw, Vx, s3, s4 int32
	var s5, Vy, Vz, ar, VA, s6, VB, s7, VC, VD, c2, s8, s9, VE, VF, gb int32
	var ta, tb, tc, VG, VH, VI, td, te, tf, VJ, VK, as, VL, tg, VM, th int32
	var VN, VO, c3, ti, tj, VP, VQ, gc, tk, tl, tm, VR, VS, VT, tn, to int32
	var tp, VU, VV, at, VW, tq, VX, tr, VY, VZ, c4, ts, tt, V0, V1, gd int32
	var tu, tv, tw, V2, V3, V4, tx, ty, tz, V5, V6, au, V7, tA, V8, tB int32
	var V9, Wa, c5, tC, tD, Wb, Wc, ge, tE, tF, tG, Wd, We, Wf, tH, tI int32
	var tJ, Wg, Wh, av, Wi, tK, Wj, tL, Wk, Wl, c6, tM, tN, Wm, Wn, gf int32
	var tO, tP, tQ, Wo, Wp, Wq, tR, tS, tT, Wr, Ws, aw, Wt, tU, Wu, tV int32
	var Wv, Ww, c7, tW, tX, Wx, Wy, gg, tY, tZ, t0, Wz, WA, WB, t1, t2 int32
	var t3, WC, WD, ax, WE, t4, WF, t5, WG, WH, c8, t6, t7, WI, WJ, gh int32
	var t8, t9, ua, WK, WL, WM, ub, uc, ud, WN, WO, ay, WP, ue, WQ, uf int32
	var WR, WS, c9, ug, uh, WT, WU, gi, ui, uj, uk, WV, WW, WX, ul, um int32
	var un, WY, WZ, az, W0, uo, W1, up, W2, W3, da, uq, ur, W4, W5, gj int32
	var us, ut, uu, W6, W7, W8, uv, uw, ux, W9, Xa, aA, Xb, uy, Xc, uz int32
	var Xd, Xe, db, uA, uB, Xf, Xg, gk, uC, uD, uE, Xh, Xi, Xj, uF, uG int32
	var uH, Xk, Xl, aB, Xm, uI, Xn, uJ, Xo, Xp, dc, uK, uL, Xq, Xr, gl int32
	var uM, uN, uO, Xs, Xt, Xu, uP, uQ, uR, Xv, Xw, aC, Xx, uS, Xy, uT int32
	var Xz, XA, dd, uU, uV, XB, XC, gm, uW, uX, uY, XD, XE, XF, uZ, u0 int32
	var u1, XG, XH, aD, XI, u2, XJ, u3, XK, XL, de, u4, u5, XM, XN, gn int32
	var u6, u7, u8, XO, XP, XQ, u9, va, vb, XR, XS, aE, XT, vc, XU, vd int32
	var XV, XW, df, ve, vf, XX, XY, gp, vg, vh, vi, XZ, X0, X1, vj, vk int32
	var vl, X2, X3, aF, X4, vm, X5, vn, X6, X7, dg, vo, vp, X8, X9, gq int32
	var vq, vr, vs, Ya, Yb, Yc, vt, vu, vv, Yd, Ye, aG, Yf, vw, Yg, vx int32
	var Yh, Yi, dh, vy, vz, Yj, Yk, gr, vA, vB, vC, Yl, Ym, Yn, vD, vE int32
	var vF, Yo, Yp, aH, Yq, vG, Yr, vH, Ys, Yt, di, vI, vJ, Yu, Yv, gs int32
	var vK, vL, vM, Yw, Yx, Yy, vN, vO, vP, Yz, YA, aI, YB, vQ, YC, vR int32
	var YD, YE, dj, vS, vT, YF, YG, gt, vU, vV, vW, YH, YI, YJ, vX, vY int32
	var vZ, YK, YL, aJ, YM, v0, YN, v1, YO, YP, dk, v2, v3, YQ, YR, gu int32
	var v4, v5, v6, YS, YT, YU, v7, v8, v9, YV, YW, aK, YX, wa, YY, wb int32
	var YZ, Y0, dl, wc, wd, Y1, Y2, gv, we, wf, wg, Y3, Y4, Y5, wh, wi int32
	var wj, Y6, Y7, aL, Y8, wk, Y9, wl, Za, Zb, dm, wm, wn, Zc, Zd, gw int32
	var wo, wp, wq, Ze, Zf, Zg, wr, ws, wt, Zh, Zi, aM, Zj, wu, Zk, wv int32
	var Zl, Zm, dn, ww, wx, Zn, Zo, gx, wy, wz, wA, Zp, Zq, Zr, wB, wC int32
	var wD, Zs, Zt, aN, Zu, wE, Zv, wF, Zw, Zx, do, wG, wH, Zy, Zz, gy int32
	var wI, wJ, wK, ZA, ZB, ZC, wL, wM, wN, ZD, ZE, aO, ZF, wO, ZG, wP int32
	var ZH, ZI, dp, wQ, wR, ZJ, ZK, gz, wS, wT, wU, ZL, ZM, ZN, wV, wW int32
	var wX, ZO, ZP, aP, ZQ, wY, ZR, wZ, ZS, ZT, dq, w0, w1, ZU, ZV, gA int32
	var w2, w3, w4, ZW, ZX, ZY, w5, w6, w7, ZZ, Z0, aQ, Z1, w8, Z2, w9 int32
	var Z3, Z4, dr, xa, xb, Z5, Z6, gB, xc, xd, xe, Z7, Z8, Z9, xf, xg int32
	var xh, aaa, aab, aR, aac, xi, aad, xj, aae, aaf, ds, xk, xl, aag, aah, gC int32
	var xm, xn, xo, aai, aaj, aak, xp, xq, xr, aal, aam, aS, aan, xs, aao, xt int32
	var aap, aaq, dt, xu, xv, aar, aas, gD, xw, xx, xy, aat, aau, aav, xz, xA int32
	var xB, aaw, aax, aT, aay, xC, aaz, xD, aaA, aaB, du, xE, xF, aaC, aaD, gE int32
	var xG, xH, xI, aaE, aaF, aaG, xJ, xK, xL, aaH, aaI, aU, aaJ, xM, aaK, xN int32
	var aaL, aaM, dv, xO, xP, aaN, aaO, gF, xQ, xR, xS, aaP, aaQ, aaR, xT, xU int32
	var xV, aaS, aaT, aV, aaU, xW, aaV, xX, aaW, aaX, dw, xY, xZ, aaY, aaZ, gG int32
	var x0, x1, x2, aa0, aa1, aa2, x3, x4, x5, aa3, aa4, aW, aa5, x6, aa6, x7 int32
	var aa7, aa8, dx, x8, x9, aa9, aba, gH, ya, yb, yc, abb, abc, abd, yd, ye int32
	var yf, abe, abf, aX, abg, yg, abh, yh, abi, abj, dy, yi, yj, abk, abl, gI int32
	var yk, yl, ym, abm, abn, abo, yn, yo, yp, abp, abq, aY, abr, yq, abs, yr int32
	var abt, abu, dz, ys, yt, abv, abw, gJ, yu, yv, yw, abx, aby, abz, yx, yy int32
	var yz, abA, abB, aZ, abC, yA, abD, yB, abE, abF, dA, yC, yD, abG, abH, gK int32
	var yE, yF, yG, abI, abJ, abK, yH, yI, yJ, abL, abM, a0, abN, yK, abO, yL int32
	var abP, abQ, dB, yM, yN, abR, abS, gL, yO, yP, yQ, abT, abU, abV, yR, yS int32
	var yT, abW, abX, a1, abY, yU, abZ, yV, ab0, ab1, dC, yW, yX, ab2, ab3, gM int32
	var yY, yZ, y0, ab4, ab5, ab6, y1, y2, y3, ab7, ab8, a2, ab9, y4, aca, y5 int32
	var acb, acc, dD, y6, y7, acd, ace, gN, y8, y9, za, acf, acg, ach, zb, zc int32
	var zd, aci, acj, a3, ack, ze, acl, zf, acm, acn, dE, zg, zh, aco, acp, gO int32
	var zi, zj, zk, acq, acr, acs, zl, zm, zn, act, acu, a4, acv, zo, acw, zp int32
	var acx, acy, dF, zq, zr, acz, acA, gP, zs, zt, zu, acB, acC, acD, zv, zw int32
	var zx, acE, acF, a5, acG, zy, acH, zz, acI, acJ, dG, zA, zB, acK, acL, gQ int32
	var zC, zD, zE, acM, acN, acO, zF, zG, zH, acP, acQ, a6, acR, zI, acS, zJ int32
	var acT, acU, dH, zK, zL, acV, acW, gR, zM, zN, zO, acX, acY, acZ, zP, zQ int32
	var zR, ac0, ac1, a7, ac2, zS, ac3, zT, ac4, ac5, dI, zU, zV, ac6, ac7, gS int32
	var zW, zX, zY, ac8, ac9, ada, zZ, z0, z1, adb, adc, a8, add, z2, ade, z3 int32
	var adf, adg, dJ, z4, z5, adh, adi, gT, z6, z7, z8, adj, adk, adl, z9, Aa int32
	var Ab, adm, adn, a9, ado, Ac, adp, Ad, adq, adr, dK, Ae, Af, ads, adt, gU int32
	var Ag, Ah, Ai, adu, adv, adw, Aj, Ak, Al, adx, ady, ba, adz, Am, adA, An int32
	var adB, adC, dL, Ao, Ap, adD, adE, gV, Aq, Ar, As, adF, adG, adH, At, Au int32
	var Av, adI, adJ, bb, adK, Aw, adL, Ax, adM, adN, dM, Ay, Az, adO, adP, gW int32
	var AA, AB, AC, adQ, adR, adS, AD, AE, AF, adT, adU, bc, adV, AG, adW, AH int32
	var adX, adY, dN, AI, AJ, adZ, ad0, gX, AK, AL, AM, ad1, ad2, ad3, AN, AO int32
	var AP, ad4, ad5, bd, ad6, AQ, ad7, AR, ad8, ad9, dO, AS, AT, aea, aeb, gY int32
	var AU, AV, AW, aec, aed, aee, AX, AY, AZ, aef, aeg, be, aeh, A0, aei, A1 int32
	var aej, aek, dP, A2, A3, ael, aem, gZ, A4, A5, A6, aen, aeo, aep, A7, A8 int32
	var A9, aeq, aer, bf, aes, Ba, aet, Bb, aeu, aev, dQ, Bc, Bd, aew, aex, g0 int32
	var Be, Bf, Bg, aey, aez, aeA, Bh, Bi, Bj, aeB, aeC, bg, aeD, Bk, aeE, Bl int32
	var aeF, aeG, dR, Bm, Bn, aeH, aeI, g1, Bo, Bp, Bq, aeJ, aeK, aeL, Br, Bs int32
	var Bt, aeM, aeN, bh, aeO, Bu, aeP, Bv, aeQ, aeR, dS, Bw, Bx, aeS, aeT, g2 int32
	var By, Bz, BA, aeU, aeV, aeW, BB, BC, BD, aeX, aeY, bi, aeZ, BE, ae0, BF int32
	var ae1, ae2, dT, BG, BH, ae3, ae4, g3, BI, BJ, BK, ae5, ae6, ae7, BL, BM int32
	var BN, ae8, ae9, bj, afa, BO, afb, BP, afc, afd, dU, BQ, BR, afe, aff, g4 int32
	var BS, BT, BU, afg, afh, afi, BV, BW, BX, afj, afk, bk, afl, BY, afm, BZ int32
	var afn, afo, dV, B0, B1, afp, afq, g5, B2, B3, B4, afr, afs, aft, B5, B6 int32
	var B7, afu, afv, bl, afw, B8, afx, B9, afy, afz, dW, Ca, Cb, afA, afB, g6 int32
	var Cc, Cd, Ce, afC, afD, afE, Cf, Cg, Ch, afF, afG, bm, afH, Ci, afI, Cj int32
	var afJ, afK, dX, Ck, Cl, afL, afM, g7, Cm, Cn, Co, afN, afO, afP, Cp, Cq int32
	var Cr, afQ, afR, bn, afS, Cs, afT, Ct, afU, afV, dY, Cu, Cv, afW, afX, g8 int32
	var Cw, Cx, Cy, afY, afZ, af0, Cz, CA, CB, af1, af2, bo, af3, CC, af4, CD int32
	var af5, af6, dZ, CE, CF, af7, af8, g9, CG, CH, CI, af9, aga, agb, CJ, CK int32
	var CL, agc, agd, bp, age, CM, agf, CN, agg, agh, d0, CO, CP, agi, agj, ha int32
	var CQ, CR, CS, agk, agl, agm, CT, CU, CV, agn, ago, bq, agp, CW, agq, CX int32
	var agr, ags, d1, CY, CZ, agt, agu, hb, C0, C1, C2, agv, agw, agx, C3, C4 int32
	var agy, agz, br, agA, C5, agB, C6, agC, agD, d2, C7, C8, agE, agF, hc, C9 int32
	var Da, agG, agH, agI, Db, Dc, agJ, agK, bs, agL, Dd, agM, De, agN, agO, d3 int32
	var Df, Dg, agP, agQ, hd, Dh, Di, agR, agS, agT, Dj, Dk, agU, agV, bt, agW int32
	var Dl, agX, Dm, agY, agZ, d4, Dn, Do, ag0, ag1, he, Dp, Dq, ag2, ag3, ag4 int32
	var Dr, Ds, ag5, ag6, bu, ag7, Dt, ag8, Du, ag9, aha, d5, Dv, Dw, ahb, ahc int32
	var hf, Dx, Dy, ahd, ahe, ahf, Dz, DA, ahg, ahh, bv, ahi, DB, ahj, DC, ahk int32
	var ahl, d6, DD, DE, ahm, ahn, hg, DF, DG, aho, ahp, ahq, DH, DI, ahr, ahs int32
	var bw, aht, DJ, ahu, DK, ahv, ahw, d7, DL, DM, ahx, ahy, hh, DN, DO, ahz int32
	var ahA, ahB, DP, DQ, ahC, ahD, bx, ahE, DR, ahF, DS, ahG, ahH, d8, DT, DU int32
	var ahI, ahJ, hi, DV, DW, ahK, ahL, ahM, DX, DY, ahN, ahO, by, ahP, DZ, ahQ int32
	var D0, ahR, ahS, d9, D1, D2, ahT, ahU, hj, D3, D4, ahV, ahW, ahX, D5, D6 int32
	var ahY, ahZ, bz, ah0, D7, ah1, D8, ah2, ah3, ea, D9, Ea, ah4, ah5, hk, Eb int32
	var Ec, ah6, ah7, ah8, Ed, Ee, ah9, aia, bA, aib, Ef, aic, Eg, aid, aie, eb int32
	var Eh, Ei, aif, aig, hl, Ej, Ek, aih, aii, aij, El, Em, aik, ail, bB, aim int32
	var En, ain, Eo, aio, aip, ec, Ep, Eq, aiq, air, hm, Er, Es, ais, ait, aiu int32
	var Et, Eu, aiv, aiw, bC, aix, Ev, aiy, Ew, aiz, aiA, ed, Ex, Ey, aiB, aiC int32
	var hn, Ez, EA, aiD, aiE, aiF, EB, EC, aiG, aiH, bD, aiI, ED, aiJ, EE, aiK int32
	var aiL, ee, EF, EG, aiM, aiN, ho, EH, EI, aiO, aiP, aiQ, EJ, EK, aiR, aiS int32
	var bE, aiT, EL, aiU, EM, aiV, aiW, ef, EN, EO, aiX, aiY, hp, EP, EQ, aiZ int32
	var ai0, ai1, ER, ES, ai2, ai3, bF, ai4, ET, ai5, EU, ai6, ai7, eg, EV, EW int32
	var ai8, ai9, hq, EX, EY, aja, ajb, ajc, EZ, E0, ajd, aje, bG, ajf, E1, ajg int32
	var E2, ajh, aji, eh, E3, E4, ajj, ajk, hr, E5, E6, ajl, ajm, ajn, E7, E8 int32
	var ajo, ajp, bH, ajq, E9, ajr, Fa, ajs, ajt, ei, Fb, Fc, aju, ajv, hs, Fd int32
	var Fe, ajw, ajx, ajy, Ff, Fg, ajz, ajA, bI, ajB, Fh, ajC, Fi, ajD, ajE, ej int32
	var Fj, Fk, ajF, ajG, ht, Fl, Fm, ajH, ajI, ajJ, Fn, Fo, ajK, ajL, bJ, ajM int32
	var Fp, ajN, Fq, ajO, ajP, ek, Fr, Fs, ajQ, ajR, hu, Ft, Fu, ajS, ajT, ajU int32
	var Fv, Fw, ajV, ajW, bK, ajX, Fx, ajY, Fy, ajZ, aj0, el, Fz, FA, aj1, aj2 int32
	var hv, FB, FC, aj3, aj4, aj5, FD, FE, aj6, aj7, bL, aj8, FF, aj9, FG, aka int32
	var akb, em, FH, FI, akc, akd, hw, FJ, FK, ake, akf, akg, FL, FM, akh, aki int32
	var bM, akj, FN, akk, FO, akl, akm, en, FP, FQ, akn, ako, hx, FR, FS, akp int32
	var akq, akr, FT, FU, aks, akt, bN, aku, FV, akv, FW, akw, akx, eo, FX, FY int32
	var aky, akz, hy, FZ, F0, akA, akB, akC, F1, F2, akD, akE, bO, akF, F3, akG int32
	var F4, akH, akI, ep, F5, F6, akJ, akK, hz, F7, F8, akL, akM, akN, F9, Ga int32
	var akO, akP, bP, akQ, Gb, akR, Gc, akS, akT, eq, Gd, Ge, akU, akV, hA, Gf int32
	var Gg, akW, akX, akY, Gh, Gi, akZ, ak0, bQ, ak1, Gj, ak2, Gk, ak3, ak4, er int32
	var Gl, Gm, ak5, ak6, hB, Gn, Go, ak7, ak8, ak9, Gp, Gq, ala, alb, bR, alc int32
	var Gr, ald, Gs, ale, alf, es, Gt, Gu, alg, alh, hC, Gv, Gw, ali, alj, alk int32
	var Gx, Gy, all, alm, bS, aln, Gz, alo, GA, alp, alq, et, GB, GC, alr, als int32
	var hD, GD, GE, alt, alu, alv, GF, GG, alw, alx, bT, aly, GH, alz, GI, alA int32
	var alB, eu, GJ, GK, alC, alD, hE, GL, GM, alE, alF, alG, GN, GO, alH, alI int32
	var bU, alJ, GP, alK, GQ, alL, alM, ev, GR, GS, alN, alO, hF, GT, GU, alP int32
	var alQ, alR, GV, GW, alS, alT, bV, alU, GX, alV, GY, alW, alX, ew, GZ, G2 int32
	var alY, alZ, hG, G4, Ha, al0, al1, al2, Hb, Hc, al3, al4, bW, al5, Hd, al6 int32
	var He, al7, al8, ex, Hf, Hg, al9, ama, hH, Hh, Hi, amb, amc, amd, Hj, Hk int32
	var ame, amf, bX, amg, Hl, amh, Hm, ami, amj, ey, Hn, Ho, amk, aml, hI, Hp int32
	var Hq, amm, amn, amo, Hr, Hs, amp, amq, bY, amr, Ht, ams, Hu, amt, amu, ez int32
	var Hv, Hw, amv, amw, hJ, Hx, Hy, amx, amy, amz, Hz, HA, amA, amB, bZ, amC int32
	var HB, amD, HC, amE, amF, eA, HD, HE, amG, amH, hK, HF, HG, amI, amJ, amK int32
	var HH, HI, amL, amM, b0, amN, HJ, amO, HK, amP, amQ, eB, HL, HM, amR, amS int32
	var hL, HN, HO, amT, amU, amV, HP, HQ, amW, amX, b1, amY, HR, amZ, HS, am0 int32
	var am1, eC, HT, HU, am2, am3, hM, HV, HW, am4, am5, am6, HX, HY, am7, am8 int32
	var b2, am9, HZ, ana, H0, anb, anc, eD, H1, H2, and, ane, hN, H3, H4, anf int32
	var ang, anh, H5, H6, ani, anj, b3, ank, H7, anl, H8, anm, ann, eE, H9, Ia int32
	var ano, anp, hO, Ib, Ic, anq, anr, ans, Id, Ie, ant, anu, b4, anv, If, anw int32
	var Ig, anx, anz, eF, Ih, Ii, anA, anB, hP, Ij, Ik, anC, anD, anE, Il, Im int32
	var anF, anG, b5, anH, In, anI, Io, anJ, anK, eG, Ip, Iq, anL, anM, hQ, Ir int32
	var Is, anN, anO, anP, It, Iu, anQ, anR, b6, anS, Iv, anT, Iw, anU, anV, eH int32
	var Ix, Iy, anW, anX, hR, Iz, IA, anY, anZ, an0, IB, IC, an1, an2, b7, an3 int32
	var ID, an4, IE, an5, an6, eI, IF, IG, an7, an8, hS, IH, II, an9, aoa, aob int32
	var IJ, IK, aoc, aod, b8, aoe, IL, aof, IM, aog, aoh, eJ, IN, IO, aoi, aoj int32
	var hT, IP, IQ, aok, aol, aom, IR, IS, aon, aoo, b9, aop, IT, aoq, IU, aor int32
	var aos, eK, IV, IW, aot, aou, hU, IX, IY, aov, aow, aox, IZ, I0, aoy, aoz int32
	var ca, aoA, I1, aoB, I2, aoC, aoD, eL, I3, I4, aoE, aoF, hV, I5, I6, aoG int32
	var aoH, aoI, I7, I8, I9, aoJ, aoK, aoL, Ja, aoM, aoN, aoO, Jb, aoP, aoQ, aoR int32
	var Jc, aoS, aoT, aoU, Jd, aoV, aoW, aoX, Je, aoY, aoZ, ao0, Jf, ao1, ao2, ao3 int32
	var ao4, ao5, cb, ao6, Jg, ao7, Jh, ao8, ao9, eM, Ji, Jj, apa, apb, hW, Jk int32
	var Jl, apc, apd, ape, Jm, Jn, apf, apg, cc, aph, Jo, api, Jp, apj, apk, eN int32
	var Jq, Jr, apl, apm, hX, Js, Jt, apn, apo, app, Ju, Jv, apq, apr, cd, aps int32
	var Jw, apt, Jx, apu, apv, eO, Jy, Jz, apw, apx, hY, JA, JB, apy, apz, apA int32
	var JC, JD, apB, apC, ce, apD, JE, apE, JF, apF, apG, eP, JG, JH, apH, apI int32
	var hZ, JI, JJ, apJ, apK, apL, JK, JL, apM, apN, cf, apO, JM, apP, JN, apQ int32
	var apR, eQ, JO, JP, apS, apT, h0, JQ, JR, apU, apV, apW, JS, JT, apX, apY int32
	var cg, apZ, JU, ap0, JV, ap1, ap2, eR, JW, JX, ap3, ap4, h1, JY, JZ, ap5 int32
	var ap6, ap7, J0, J1, ap8, ap9, ch, aqa, J2, aqb, J3, aqc, aqd, eS, J4, J5 int32
	var aqe, aqf, h2, J6, J7, aqg, aqh, aqi, J8, J9, Ka, aqj, aqk, aql, aqm, aqn int32
	var ci, aqo, Kb, aqp, Kc, aqq, aqr, eT, Kd, Ke, aqs, aqt, h3, Kf, Kg, aqu int32
	var aqv, aqw, Kh, Ki, Kj, Kk, aqx, aqy, aqz, Kl, Km, J, aqA, aqB, aqC, aqD int32
	var aqE, aqF, Kn, aqG, aqH, aqI, Ko, Kp, aqJ, aqK, h4, aqL, aqM, ik, h5, Kq int32
	var Kr, Ks, Kt, Ku, Kv, aqN, aqO, aqP, Kw, Kx, H, Ky, aqQ, aqR, aqS, Kz int32
	var aqT, aqU, aqV, il, aqW, aqX, aqY, aqZ, cj, aq0, im, KA, KB, aq1, aq2, aq3 int32
	var KC, KD, ck, KE, aq4, aq5, aq6, in, aq7, aq8, aq9, ara, cl, arb, io, KF int32
	var KG, arc, ard, are, KH, KI, h6, KJ, KK, arf, arg, arh, KL, KM, p, q int32
	var KN, k, l, KO, n, o, KP, c, d, e, f, KQ, KR, h7, h8, h9 int32
	var KS, KT, ip, iq, ir, is, jw, KU, KV, KW, jx, jy, KX, KY, ari, arj int32
	var ark, jz, jA, KZ, K0, i, j, arl, K1, arm, arn, jB, K2, iM, aro, K3 int32
	var K4, arp, arq, arr, ars, art, aru, K5, jC int32
	var arv, arw, arx, ary, arz, arA, arB, arC, arD int64
	_, _, _ = Lf, aq0, arb
	K6 = m.G0
	g = K6 - 256
	m.G0 = g
	K7 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[0])))
	if jD == 0 {
		goto h2
	}
	if jD != l0 {
		goto h3
	}
	jC = 0
m:
	m.G0 = g + 256
	return jC
h2:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jE {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jE + 1
h4:
	jF = m.G1
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[0]))) = l0
	it = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1]))) = it
	iN = 0
	if it != 0 {
		goto h5
	}
	i = iN
	j = 1
b:
	arl = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[0])))
	if K1 == 0 {
		goto h6
	}
	arm = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[1])))
	if i^1|base.B2i32(arn == 0) != 0 {
		iM = K1
		goto h7
	}
	jB = m.G1
	Fn3695(m, jB+72206, j, jB+4120)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[0])))
	if K2 == 0 {
		goto g
	}
	iM = K2
h7:
	aro = m.G1
	*(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[0]))) = 0
	K3 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < K3 {
		goto g
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = K4
	if K4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
g:
	art = m.G1
	aru = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[0])))
	if aru != 0 {
		goto h8
	}
	K5 = -1
h9:
	jC = K5
	goto m
h3:
	K8 = m.G1
	K9 = m.G6
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	m.Env.PyErr_SetString(m, La, K8+121518)
	a = m.M
	jC = -1
	goto m
h5:
	jG = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < jG {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = jG + 1
ia:
	jH = m.G1
	jI = m.Env.PyImport_AddModuleRef(m, jH+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[2]))) = jI
	if jI == 0 {
		i = iN
		j = 1
		goto b
	}
	jJ = m.G1
	jK = m.Env.PyImport_AddModuleRef(m, jJ+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[3]))) = jK
	if jK == 0 {
		i = iN
		j = 1
		goto b
	}
	jL = 0
	iO = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[0])))
	Lc = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[2])))
	Ld = m.Env.PyObject_SetAttrString(m, Lb, iO+93996, Lc)
	a = m.M
	if !(jL <= Ld) {
		i = jL
		j = 1
		goto b
	}
	Le = m.G7
	iP = *(*int32)(unsafe.Add(a, uint32(Le)))
	if iP&-65536 == 51314688 {
		goto ib
	}
	jM = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(iP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(iP)>>(uint(jM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	iQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = iQ + 72211
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = iQ + 53884
	jN = g + 48
	Lf = m.Env.PyOS_snprintf(m, jN, int32(200), iQ+71310, g+jM)
	a = m.M
	jO = 1
	iR = 0
	Lg = m.Env.PyErr_WarnEx(m, iR, jN, jO)
	a = m.M
	if Lg < iR {
		i = iR
		j = jO
		goto b
	}
ib:
	jP = 0
	Lh = m.G1
	jQ = m.Env.PyTuple_New(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[4]))) = jQ
	if jQ == 0 {
		i = jP
		j = 1
		goto b
	}
	jR = 0
	jS = m.G1
	jT = m.Env.PyBytes_FromStringAndSize(m, jS+122704, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[5]))) = jT
	if jT == 0 {
		i = jR
		j = 1
		goto b
	}
	jU = 0
	jV = m.G1
	jW = m.Env.PyUnicode_FromStringAndSize(m, jV+122704, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[6]))) = jW
	if jW == 0 {
		i = jU
		j = 1
		goto b
	}
	iS = 0
	u = m.Env.PyBytes_FromStringAndSize(m, iS, int32(3392))
	a = m.M
	if u == iS {
		i = iS
		j = 1
		goto b
	}
	ia = u + 16
	jX = 0
	jY = jX
	iT = jX
ic:
	Li = m.G1
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(Li+281328+iT))))
	eU = jY
	iu = Lj | 65280
	cm = iT + 1
id:
	if iu&1 == 0 {
		goto ie
	}
	Lk = m.G1
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(Lk+281328+cm))))
	*(*uint8)(unsafe.Add(a, uint32(ia+eU))) = uint8(Ll)
	jZ = 1
	iw = eU + jZ
	ix = cm + jZ
ig:
	if 3392 <= uint32(iw) {
		goto ih
	}
	if iu&512 == 0 {
		jY = iw
		iT = ix
		goto ic
	}
	eU = iw
	iu = int32(uint32(iu) >> 1)
	cm = ix
	goto id
ih:
	if ix != 2146 {
		goto ii
	}
	iY = 0
	iy = iY
	iZ = iY
	i0 = iY
ij:
	Lp = m.G1
	Lq = int32(*(*uint8)(unsafe.Add(a, uint32(Lp+280304+iy))))
	j3 = Lq & 127
	j4 = 0
	iz = m.Env.PyUnicode_DecodeUTF8(m, ia+iZ, j3, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iz
	if iz == j4 {
		iA = iz
		goto n
	}
	if uint32(i0) < 28 {
		iA = iz
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	Lr = *(*int32)(unsafe.Add(a, uint32(g)+48))
	iA = Lr
n:
	if iA != 0 {
		goto ik
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j5 {
		goto o
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j6
	if j6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	i = 0
	j = 1
	goto b
ie:
	j0 = cm + 2
	Lm = m.G1
	j1 = Lm + 281328 + cm
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(j1))))
	iU = j2 & 255
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(j1+1))))
	if j2 <= -1 {
		goto il
	}
	iV = j0
	iv = ib
	iW = iU
p:
	iX = iv + 3
	if iX == 0 {
		goto im
	}
	base.MemoryCopy(m, ia+eU, ia+(eU-(iW+iv))+-3, iX)
im:
	iw = iX + eU
	ix = iV
	goto ig
il:
	if !(base.I32_extend8_s(ib) < 0) {
		iV = j0
		iv = ib & 31
		iW = ib<<2&384 + iU
		goto p
	}
	Ln = m.G1
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(Ln+281328+cm+2))))
	iV = cm + 3
	iv = Lo
	iW = ib<<7&16256 + iU
	goto p
ii:
	ari = m.G1
	arj = m.G6
	ark = *(*int32)(unsafe.Add(a, uint32(arj)))
	m.Env.PyErr_SetString(m, ark, ari+70322)
	a = m.M
	jz = 1
	jA = 0
	KZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < KZ {
		i = jA
		j = jz
		goto b
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = K0
	if K0 != 0 {
		i = jA
		j = jz
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = jA
	j = jz
	goto b
in:
	Lt = m.G1
	j9 = ia + j7
	ka = m.Env.PyBytes_FromStringAndSize(m, j9, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[7]))) = ka
	if ka == 0 {
		goto q
	}
	Lu = m.G1
	kb = m.Env.PyBytes_FromStringAndSize(m, j9+14, int32(211))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[8]))) = kb
	if kb == 0 {
		goto q
	}
	kc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kc {
		goto r
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kd
	if kd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	i1 = 112
io:
	ke = 1
	kf = 0
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv+928452+i1)))
	Lx = m.Env.PyObject_Hash(m, Lw)
	a = m.M
	if Lx == -1 {
		i = kf
		j = ke
		goto b
	}
	kg = i1 + 4
	if kg != 1136 {
		i1 = kg
		goto io
	}
	Ly = m.G1
	kh = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[9]))) = kh
	if kh == 0 {
		i = kf
		j = ke
		goto b
	}
	Lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Lz != 0 {
		goto f
	}
	LA = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = LA
	ki = 1
	ic = m.Env.PyTuple_Pack(m, ki, g)
	a = m.M
	if ic == 0 {
		goto ip
	}
	kj = m.G1
	kk = Fn3685(m, 0, kj+783216, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[10]))) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < kl {
		kn = kk
		goto iq
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = km
	if km != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
ir:
	LB = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[10])))
	kn = LC
iq:
	if kn != 0 {
		goto s
	}
ip:
	LD = m.Env.PyErr_Occurred(m)
	a = m.M
	if LD == 0 {
		goto s
	}
	i = ki
	j = 1
	goto b
ik:
	Ls = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ls+928452+iy+112))) = iA
	j7 = iZ + j3
	j8 = i0 + 1
	if j8 != 254 {
		iy = iy + 4
		iZ = j7
		i0 = j8
		goto ij
	}
	goto in
q:
	jx = 1
	jy = 0
	KX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < KX {
		i = jy
		j = jx
		goto b
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = KY
	if KY != 0 {
		i = jy
		j = jx
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = jy
	j = jx
	goto b
f:
	KW = 1
	i = KW
	j = KW
	goto b
s:
	LE = m.Env.PyErr_Occurred(m)
	a = m.M
	if LE != 0 {
		goto f
	}
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[11])))
	if LG == 0 {
		goto is
	}
	i2 = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	LI = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[12])))
	LJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[13])))
	LK = m.Env.PyObject_SetAttr(m, LH, LI, LJ)
	a = m.M
	if LK < 0 {
		goto f
	}
is:
	i3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if i3 == 0 {
		goto f
	}
	LL = m.G1
	LM = m.Env.PyDict_GetItemString(m, i3, LL+72211)
	a = m.M
	if LM != 0 {
		goto it
	}
	ko = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[0])))
	LO = m.Env.PyDict_SetItemString(m, i3, ko+72211, LN)
	a = m.M
	if LO < 0 {
		goto f
	}
it:
	I = m.G1
	i4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = i4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = i4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16]))) = i4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17]))) = I + 929560
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))) = I + 929472
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19]))) = I + 929420
	LP = Fn3686(m)
	a = m.M
	if LP < 0 {
		goto f
	}
	LQ = Fn3687(m)
	a = m.M
	if LQ < 0 {
		goto f
	}
	LR = Fn3688(m)
	a = m.M
	if LR < 0 {
		goto f
	}
	kp = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = LS
	kq = 1
	LT = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[21])))
	kr = 0
	cn = Fn3689(m, LT, g+48, kq, kr, kr)
	a = m.M
	if cn == 0 {
		i = kq
		j = 1
		goto b
	}
	ks = 1
	LU = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[20])))
	eV = Fn3690(m, cn, kt)
	a = m.M
	if eV == 0 {
		n = cn
		o = ks
		goto d
	}
	LV = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[1])))
	LX = m.Env.PyDict_SetItem(m, LW, kt, eV)
	a = m.M
	if 0 <= LX {
		goto iu
	}
	c = cn
	d = ks
	e = eV
	f = 0
a:
	KQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < KQ {
		goto t
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = KR
	if KR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if e == 0 {
		ip = d
		iq = f
		goto i
	}
	h7 = d
	h8 = e
	h9 = f
j:
	KS = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < KS {
		ip = h7
		iq = h9
		goto i
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = KT
	if KT != 0 {
		ip = h7
		iq = h9
		goto i
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	ip = h7
	iq = h9
i:
	if iq == 0 {
		goto iv
	}
	ir = ip
	is = iq
u:
	jw = 1
	KU = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < KU {
		i = jw
		j = ir
		goto b
	}
	KV = KU + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = KV
	if KV != 0 {
		i = jw
		j = ir
		goto b
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	i = jw
	j = ir
	goto b
iv:
	i = 1
	j = ip
	goto b
d:
	KP = 0
	c = n
	d = o
	e = KP
	f = KP
	goto a
iu:
	ku = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ku {
		goto v
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kv
	if kv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
v:
	kw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kw {
		goto w
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kx
	if kx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
w:
	ky = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = LY
	i5 = 0
	kz = 1
	LZ = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[23])))
	co = Fn3689(m, LZ, g+48, kz, i5, i5)
	a = m.M
	if co == 0 {
		i = kz
		j = 2
		goto b
	}
	kA = 2
	L0 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[22])))
	eW = Fn3690(m, co, kB)
	a = m.M
	if eW == 0 {
		c = co
		d = kA
		e = 0
		f = i5
		goto a
	}
	L3 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[1])))
	L7 = m.Env.PyDict_SetItem(m, L5, kB, eW)
	a = m.M
	if !(0 <= L7) {
		c = co
		d = kA
		e = eW
		f = 0
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < kC {
		goto x
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = kD
	if kD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
x:
	kE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kE {
		goto y
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kF
	if kF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
y:
	kG = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Ma
	i6 = 0
	kH = 1
	Mb = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[25])))
	cp = Fn3689(m, Mb, g+48, kH, i6, i6)
	a = m.M
	if cp == 0 {
		i = kH
		j = 3
		goto b
	}
	kI = 3
	Mc = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[24])))
	eX = Fn3690(m, cp, kJ)
	a = m.M
	if eX == 0 {
		c = cp
		d = kI
		e = 0
		f = i6
		goto a
	}
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[1])))
	Mf = m.Env.PyDict_SetItem(m, Me, kJ, eX)
	a = m.M
	if !(0 <= Mf) {
		c = cp
		d = kI
		e = eX
		f = 0
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kK {
		goto z
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = kL
	if kL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
z:
	kM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kM {
		goto A
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kN
	if kN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	i7 = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Mg
	i8 = 1
	Mh = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[27])))
	Mi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[28])))
	cq = Fn3689(m, Mh, g+48, i8, Mi, i8)
	a = m.M
	if cq == 0 {
		i = i8
		j = 5
		goto b
	}
	kO = 5
	Mj = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[26])))
	eY = Fn3690(m, cq, kP)
	a = m.M
	if eY == 0 {
		n = cq
		o = kO
		goto d
	}
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[1])))
	Mm = m.Env.PyDict_SetItem(m, Ml, kP, eY)
	a = m.M
	if !(0 <= Mm) {
		c = cq
		d = kO
		e = eY
		f = 0
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kQ {
		goto B
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = kR
	if kR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
B:
	kS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kS {
		goto C
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kT
	if kT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
C:
	iB = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Mn
	Mo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Mo
	t = 1
	Mp = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[31])))
	Mq = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[32])))
	y = Fn3689(m, Mp, g+48, 2, Mq, t)
	a = m.M
	if y == 0 {
		i = t
		j = 6
		goto b
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[30])))
	iC = 6
	kW = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[29])))
	eZ = Fn3690(m, y, kW)
	a = m.M
	if eZ == 0 {
		n = y
		o = iC
		goto d
	}
	kX = 0
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[1])))
	Mt = m.Env.PyDict_SetItem(m, Ms, kW, eZ)
	a = m.M
	if Mt < kX {
		c = y
		d = iC
		e = eZ
		f = kX
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kY {
		goto D
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kZ
	if kZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
D:
	e0 = Fn3690(m, y, kV)
	a = m.M
	if e0 == 0 {
		n = y
		o = iC
		goto d
	}
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[1])))
	Mw = m.Env.PyDict_SetItem(m, Mv, kV, e0)
	a = m.M
	if !(0 <= Mw) {
		c = y
		d = iC
		e = e0
		f = 0
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < k0 {
		goto E
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = k1
	if k1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
E:
	k2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k2 {
		goto F
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k3
	if k3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[30])))
	id = Fn3691(m, My)
	a = m.M
	if id == 0 {
		i = t
		j = 8
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	iD = Fn3692(m, id, g+52, -2147483648)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < k4 {
		goto G
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = k5
	if k5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
G:
	if iD == 0 {
		i = t
		j = 8
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < k6 {
		goto H
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = k7
	if k7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
H:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[30])))
	i9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[0])))
	Mz = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	la = *(*int32)(unsafe.Add(a, uint32(Mz)+76))
	if la == 0 {
		goto iw
	}
	MA = m.T0[la].(func(*base.Module, int32, int32, int32) int32)(m, i9, k9, 0)
	a = m.M
	lb = MA
ix:
	if 0 <= lb {
		goto iy
	}
	i = t
	j = 9
	goto b
iw:
	MB = m.Env.PyObject_SetAttr(m, i9, k9, int32(0))
	a = m.M
	lb = MB
	goto ix
iy:
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[22])))
	z = Fn3691(m, MD)
	a = m.M
	if z == 0 {
		i = t
		j = 11
		goto b
	}
	ME = m.G22
	if z == ME {
		goto I
	}
	MF = m.G21
	if z == MF {
		goto I
	}
	MG = m.G5
	if z != MG {
		goto iz
	}
I:
	MH = m.G22
	le = base.B2i32(z == MH)
iA:
	lf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lf {
		goto J
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lg
	if lg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if le == 0 {
		goto h
	}
	ie = 0
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[33])))
	e1 = Fn3689(m, MJ, ie, ie, ie, ie)
	a = m.M
	if e1 != 0 {
		goto iB
	}
	i = t
	j = 14
	goto b
iz:
	lc = 0
	ld = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if lc <= ld {
		le = ld
		goto iA
	}
	c = z
	d = 11
	e = 0
	f = lc
	goto a
c:
	KO = 0
	c = k
	d = l
	e = KO
	f = KO
	goto a
e:
	KN = 0
	c = p
	d = q
	e = KN
	f = KN
	goto a
K:
	p = J
	q = 425
	goto e
L:
	p = H
	q = 430
	goto e
M:
	h7 = 460
	h8 = ck
	h9 = 0
	goto j
N:
	c = fy
	d = 54
	e = 0
	f = fA
	goto a
O:
	c = fq
	d = 36
	e = 0
	f = fr
	goto a
h:
	Qf = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[29])))
	fH = Fn3691(m, Qg)
	a = m.M
	if fH != 0 {
		goto iC
	}
	i = t
	j = 73
	goto b
iB:
	lh = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[1])))
	ML = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[33])))
	MM = m.Env.PyDict_SetItem(m, MK, ML, e1)
	a = m.M
	if !(0 <= MM) {
		c = e1
		d = 14
		e = 0
		f = ie
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < li {
		goto P
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = lj
	if lj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
P:
	ig = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = MN
	MO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = MO
	MP = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = MP
	arv = *(*int64)(unsafe.Add(a, uint32(ig)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = arv
	ja = 0
	MQ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[38])))
	r = Fn3689(m, MQ, g+48, 5, ja, ja)
	a = m.M
	if r == 0 {
		i = t
		j = 15
		goto b
	}
	ih = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[39])))
	ll = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[37])))
	lm = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[36])))
	ln = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[35])))
	A = 15
	lo = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[34])))
	e2 = Fn3690(m, r, lo)
	a = m.M
	if e2 == 0 {
		c = r
		d = A
		e = 0
		f = ja
		goto a
	}
	lp = 0
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[1])))
	MT = m.Env.PyDict_SetItem(m, MS, lo, e2)
	a = m.M
	if !(lp <= MT) {
		c = r
		d = A
		e = lp
		f = e2
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lq {
		goto Q
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lr
	if lr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
Q:
	e3 = Fn3690(m, r, ln)
	a = m.M
	if e3 == 0 {
		n = r
		o = A
		goto d
	}
	ls = 0
	MU = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[1])))
	MW = m.Env.PyDict_SetItem(m, MV, ln, e3)
	a = m.M
	if MW < ls {
		c = r
		d = A
		e = ls
		f = e3
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lt {
		goto R
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = lu
	if lu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
R:
	e4 = Fn3690(m, r, lm)
	a = m.M
	if e4 == 0 {
		n = r
		o = A
		goto d
	}
	lv = 0
	MX = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[1])))
	MZ = m.Env.PyDict_SetItem(m, MY, lm, e4)
	a = m.M
	if MZ < lv {
		c = r
		d = A
		e = lv
		f = e4
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lw {
		goto S
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = lx
	if lx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
S:
	e5 = Fn3690(m, r, ll)
	a = m.M
	if e5 == 0 {
		n = r
		o = A
		goto d
	}
	ly = 0
	M0 = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[1])))
	M2 = m.Env.PyDict_SetItem(m, M1, ll, e5)
	a = m.M
	if M2 < ly {
		c = r
		d = A
		e = ly
		f = e5
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lz {
		goto T
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lA
	if lA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
T:
	e6 = Fn3690(m, r, lk)
	a = m.M
	if e6 == 0 {
		n = r
		o = A
		goto d
	}
	M3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[1])))
	M5 = m.Env.PyDict_SetItem(m, M4, lk, e6)
	a = m.M
	if !(0 <= M5) {
		c = r
		d = A
		e = 0
		f = e6
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lB {
		goto U
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lC
	if lC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
U:
	lD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lD {
		goto V
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lE
	if lE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	jb = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = M6
	M7 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[41])))
	lF = 1
	M8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[42])))
	cr = Fn3689(m, M7, g+48, lF, M8, lF)
	a = m.M
	if cr == 0 {
		i = 1
		j = 23
		goto b
	}
	lG = 23
	M9 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[40])))
	e7 = Fn3690(m, cr, lH)
	a = m.M
	if e7 == 0 {
		n = cr
		o = lG
		goto d
	}
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[1])))
	Nc = m.Env.PyDict_SetItem(m, Nb, lH, e7)
	a = m.M
	if !(0 <= Nc) {
		c = cr
		d = lG
		e = 0
		f = e7
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lI {
		goto W
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = lJ
	if lJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
W:
	lK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lK {
		goto X
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lL
	if lL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	iE = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Nd
	arw = *(*int64)(unsafe.Add(a, uint32(iE)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = arw
	Ne = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[45])))
	Nf = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[46])))
	v = Fn3689(m, Ne, g+48, 3, Nf, 1)
	a = m.M
	if v == 0 {
		i = 1
		j = 24
		goto b
	}
	jc = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[47])))
	lN = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[44])))
	e8 = 24
	lO = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[43])))
	e9 = Fn3690(m, v, lO)
	a = m.M
	if e9 == 0 {
		n = v
		o = e8
		goto d
	}
	lP = 0
	Ng = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[1])))
	Ni = m.Env.PyDict_SetItem(m, Nh, lO, e9)
	a = m.M
	if Ni < lP {
		c = v
		d = e8
		e = lP
		f = e9
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lQ {
		goto Y
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = lR
	if lR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
Y:
	fa = Fn3690(m, v, lN)
	a = m.M
	if fa == 0 {
		n = v
		o = e8
		goto d
	}
	lS = 0
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[1])))
	Nl = m.Env.PyDict_SetItem(m, Nk, lN, fa)
	a = m.M
	if Nl < lS {
		c = v
		d = e8
		e = lS
		f = fa
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lT {
		goto Z
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lU
	if lU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
Z:
	fb = Fn3690(m, v, lM)
	a = m.M
	if fb == 0 {
		n = v
		o = e8
		goto d
	}
	Nm = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[1])))
	No = m.Env.PyDict_SetItem(m, Nn, lM, fb)
	a = m.M
	if !(0 <= No) {
		c = v
		d = e8
		e = 0
		f = fb
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lV {
		goto aa
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = lW
	if lW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aa:
	lX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lX {
		goto ab
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lY
	if lY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	jd = m.G1
	arx = *(*int64)(unsafe.Add(a, uint32(jd)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = arx
	Np = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[49])))
	Nq = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[50])))
	B = Fn3689(m, Np, g+48, 2, Nq, 1)
	a = m.M
	if B == 0 {
		i = 1
		j = 25
		goto b
	}
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[51])))
	iF = 25
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[48])))
	fc = Fn3690(m, B, l2)
	a = m.M
	if fc == 0 {
		n = B
		o = iF
		goto d
	}
	l3 = 0
	Nr = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[1])))
	Nt = m.Env.PyDict_SetItem(m, Ns, l2, fc)
	a = m.M
	if Nt < l3 {
		c = B
		d = iF
		e = l3
		f = fc
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < l4 {
		goto ac
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = l5
	if l5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ac:
	fd = Fn3690(m, B, l1)
	a = m.M
	if fd == 0 {
		n = B
		o = iF
		goto d
	}
	Nu = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[1])))
	Nw = m.Env.PyDict_SetItem(m, Nv, l1, fd)
	a = m.M
	if !(0 <= Nw) {
		c = B
		d = iF
		e = 0
		f = fd
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < l6 {
		goto ad
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = l7
	if l7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ad:
	l8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < l8 {
		goto ae
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = l9
	if l9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	iG = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Nx
	Ny = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ny
	Nz = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[54])))
	NA = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[55])))
	C = Fn3689(m, Nz, g+48, 2, NA, 1)
	a = m.M
	if C == 0 {
		i = 1
		j = 26
		goto b
	}
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[53])))
	iH = 26
	mc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[52])))
	fe = Fn3690(m, C, mc)
	a = m.M
	if fe == 0 {
		n = C
		o = iH
		goto d
	}
	md = 0
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[1])))
	ND = m.Env.PyDict_SetItem(m, NC, mc, fe)
	a = m.M
	if ND < md {
		c = C
		d = iH
		e = md
		f = fe
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < me {
		goto af
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = mf
	if mf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
af:
	ff = Fn3690(m, C, mb)
	a = m.M
	if ff == 0 {
		n = C
		o = iH
		goto d
	}
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[1])))
	NG = m.Env.PyDict_SetItem(m, NF, mb, ff)
	a = m.M
	if !(0 <= NG) {
		c = C
		d = iH
		e = 0
		f = ff
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mg {
		goto ag
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = mh
	if mh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
ag:
	mi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mi {
		goto ah
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mj
	if mj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	je = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = NH
	NI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[57])))
	mk = 1
	NJ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[58])))
	fg = Fn3689(m, NI, g+48, mk, NJ, mk)
	a = m.M
	if fg == 0 {
		i = 1
		j = 27
		goto b
	}
	jf = 0
	NK = Fn3693(m, fg)
	a = m.M
	if !(jf <= NK) {
		c = fg
		d = 27
		e = 0
		f = jf
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < ml {
		goto ai
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mm
	if mm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
ai:
	ii = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = NL
	NM = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = NM
	NN = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = NN
	NO = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[62])))
	NP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[63])))
	w = Fn3689(m, NO, g+48, 3, NP, 1)
	a = m.M
	if w == 0 {
		i = 1
		j = 28
		goto b
	}
	jg = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[61])))
	mo = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[60])))
	fh = 28
	mp = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[59])))
	fi = Fn3690(m, w, mp)
	a = m.M
	if fi == 0 {
		c = w
		d = fh
		e = 0
		f = jf
		goto a
	}
	mq = 0
	NQ = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[1])))
	NS = m.Env.PyDict_SetItem(m, NR, mp, fi)
	a = m.M
	if !(mq <= NS) {
		c = w
		d = fh
		e = mq
		f = fi
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mr {
		goto aj
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = ms
	if ms != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
aj:
	fj = Fn3690(m, w, mo)
	a = m.M
	if fj == 0 {
		n = w
		o = fh
		goto d
	}
	mt = 0
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[1])))
	NV = m.Env.PyDict_SetItem(m, NU, mo, fj)
	a = m.M
	if NV < mt {
		c = w
		d = fh
		e = mt
		f = fj
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < mu {
		goto ak
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = mv
	if mv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ak:
	fk = Fn3690(m, w, mn)
	a = m.M
	if fk == 0 {
		n = w
		o = fh
		goto d
	}
	NW = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[1])))
	NY = m.Env.PyDict_SetItem(m, NX, mn, fk)
	a = m.M
	if !(0 <= NY) {
		c = w
		d = fh
		e = 0
		f = fk
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mw {
		goto al
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = mx
	if mx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
al:
	my = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < my {
		goto am
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mz
	if mz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	cs = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = NZ
	N0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = N2
	N3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = N3
	N4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[69])))
	N5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[70])))
	s = Fn3689(m, N4, g+48, 5, N5, 1)
	a = m.M
	if s == 0 {
		i = 1
		j = 29
		goto b
	}
	ij = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[68])))
	mB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[67])))
	mC = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[66])))
	mD = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[65])))
	D = 29
	mE = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[64])))
	fl = Fn3690(m, s, mE)
	a = m.M
	if fl == 0 {
		n = s
		o = D
		goto d
	}
	mF = 0
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[1])))
	N8 = m.Env.PyDict_SetItem(m, N7, mE, fl)
	a = m.M
	if N8 < mF {
		c = s
		d = D
		e = mF
		f = fl
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mG {
		goto an
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mH
	if mH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
an:
	fm = Fn3690(m, s, mD)
	a = m.M
	if fm == 0 {
		n = s
		o = D
		goto d
	}
	mI = 0
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[1])))
	Ob = m.Env.PyDict_SetItem(m, Oa, mD, fm)
	a = m.M
	if Ob < mI {
		c = s
		d = D
		e = mI
		f = fm
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < mJ {
		goto ao
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = mK
	if mK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ao:
	fn = Fn3690(m, s, mC)
	a = m.M
	if fn == 0 {
		n = s
		o = D
		goto d
	}
	mL = 0
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[1])))
	Oe = m.Env.PyDict_SetItem(m, Od, mC, fn)
	a = m.M
	if Oe < mL {
		c = s
		d = D
		e = mL
		f = fn
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mM {
		goto ap
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mN
	if mN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ap:
	fo = Fn3690(m, s, mB)
	a = m.M
	if fo == 0 {
		n = s
		o = D
		goto d
	}
	mO = 0
	Of = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[1])))
	Oh = m.Env.PyDict_SetItem(m, Og, mB, fo)
	a = m.M
	if Oh < mO {
		c = s
		d = D
		e = mO
		f = fo
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mP {
		goto aq
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mQ
	if mQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aq:
	fp = Fn3690(m, s, mA)
	a = m.M
	if fp == 0 {
		n = s
		o = D
		goto d
	}
	Oi = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[1])))
	Ok = m.Env.PyDict_SetItem(m, Oj, mA, fp)
	a = m.M
	if !(0 <= Ok) {
		c = s
		d = D
		e = 0
		f = fp
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mR {
		goto ar
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mS
	if mS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ar:
	mT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mT {
		goto as
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mU
	if mU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	x = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Ol
	Om = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Om
	On = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = On
	Oo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = Oo
	Op = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = Op
	Oq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Oq
	Or = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Or
	Os = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Os
	Ot = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Ot
	Ou = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = Ou
	Ov = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	Ow = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	fq = Fn3689(m, Ov, g+48, 10, Ow, 1)
	a = m.M
	if fq == 0 {
		i = 1
		j = 36
		goto b
	}
	E = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Ox
	Oy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Oy
	Oz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Oz
	OA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = OB
	OC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = OC
	OD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = OD
	OE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = OE
	OF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = OF
	OG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = OG
	jh = 0
iD:
	mV = *(*int32)(unsafe.Add(a, uint32(g+48+jh)))
	fr = Fn3690(m, fq, mV)
	a = m.M
	if fr == 0 {
		goto O
	}
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[1])))
	OJ = m.Env.PyDict_SetItem(m, OI, mV, fr)
	a = m.M
	if OJ < 0 {
		goto O
	}
	mW = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mW {
		goto at
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mX
	if mX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
at:
	mY = jh + 4
	if mY != 40 {
		jh = mY
		goto iD
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mZ {
		goto au
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = m0
	if m0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
au:
	ji = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[84])))
	m1 = 1
	OM = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[85])))
	ct = Fn3689(m, OL, g+48, m1, OM, m1)
	a = m.M
	if ct == 0 {
		i = 1
		j = 48
		goto b
	}
	m2 = 48
	ON = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[83])))
	fs = Fn3690(m, ct, m3)
	a = m.M
	if fs == 0 {
		n = ct
		o = m2
		goto d
	}
	OO = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[1])))
	OQ = m.Env.PyDict_SetItem(m, OP, m3, fs)
	a = m.M
	if !(0 <= OQ) {
		c = ct
		d = m2
		e = 0
		f = fs
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < m4 {
		goto av
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = m5
	if m5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
av:
	m6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m6 {
		goto aw
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = m7
	if m7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aw:
	jj = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OR
	OS = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[86])))
	m8 = 1
	OT = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[87])))
	ft = Fn3689(m, OS, g+48, m8, OT, m8)
	a = m.M
	if ft == 0 {
		i = 1
		j = 49
		goto b
	}
	m9 = 0
	OU = Fn3693(m, ft)
	a = m.M
	if !(m9 <= OU) {
		c = ft
		d = 49
		e = 0
		f = m9
		goto a
	}
	na = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < na {
		goto ax
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = nb
	if nb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ax:
	jk = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OV
	OW = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[88])))
	nc = 1
	OX = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[89])))
	fu = Fn3689(m, OW, g+48, nc, OX, nc)
	a = m.M
	if fu == 0 {
		i = 1
		j = 50
		goto b
	}
	jl = 0
	OY = Fn3693(m, fu)
	a = m.M
	if !(jl <= OY) {
		c = fu
		d = 50
		e = 0
		f = jl
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < nd {
		goto ay
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ne
	if ne != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
ay:
	jm = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OZ
	O0 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[91])))
	nf = 1
	O1 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[92])))
	cu = Fn3689(m, O0, g+48, nf, O1, nf)
	a = m.M
	if cu == 0 {
		i = 1
		j = 51
		goto b
	}
	ng = 51
	O2 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[90])))
	fv = Fn3690(m, cu, nh)
	a = m.M
	if fv == 0 {
		c = cu
		d = ng
		e = 0
		f = jl
		goto a
	}
	O3 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[1])))
	O5 = m.Env.PyDict_SetItem(m, O4, nh, fv)
	a = m.M
	if !(0 <= O5) {
		c = cu
		d = ng
		e = 0
		f = fv
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ni {
		goto az
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = nj
	if nj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
az:
	nk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nk {
		goto aA
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nl
	if nl != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aA:
	jn = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = O6
	O7 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[93])))
	nm = 1
	O8 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[94])))
	fw = Fn3689(m, O7, g+48, nm, O8, nm)
	a = m.M
	if fw == 0 {
		i = 1
		j = 52
		goto b
	}
	jo = 0
	O9 = Fn3693(m, fw)
	a = m.M
	if !(jo <= O9) {
		c = fw
		d = 52
		e = 0
		f = jo
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nn {
		goto aB
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = no
	if no != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
aB:
	jp = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Pa
	Pb = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[96])))
	np = 1
	Pc = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[97])))
	cv = Fn3689(m, Pb, g+48, np, Pc, np)
	a = m.M
	if cv == 0 {
		i = 1
		j = 53
		goto b
	}
	nq = 53
	Pd = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[95])))
	fx = Fn3690(m, cv, nr)
	a = m.M
	if fx == 0 {
		c = cv
		d = nq
		e = 0
		f = jo
		goto a
	}
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[1])))
	Pg = m.Env.PyDict_SetItem(m, Pf, nr, fx)
	a = m.M
	if !(0 <= Pg) {
		c = cv
		d = nq
		e = 0
		f = fx
		goto a
	}
	ns = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ns {
		goto aC
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = nt
	if nt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
aC:
	nu = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nu {
		goto aD
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nv
	if nv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aD:
	K = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Ph
	ary = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = ary
	arz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = arz
	arA = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = arA
	Pi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Pi
	Pj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Pj
	Pk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	Pl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	fy = Fn3689(m, Pk, g+48, 9, Pl, 1)
	a = m.M
	if fy == 0 {
		i = 1
		j = 54
		goto b
	}
	fz = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Pm
	arB = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = arB
	arC = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = arC
	arD = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = arD
	Pn = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Pn
	Po = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Po
	jq = 0
iE:
	nw = *(*int32)(unsafe.Add(a, uint32(g+48+jq)))
	fA = Fn3690(m, fy, nw)
	a = m.M
	if fA == 0 {
		goto N
	}
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[1])))
	Pr = m.Env.PyDict_SetItem(m, Pq, nw, fA)
	a = m.M
	if Pr < 0 {
		goto N
	}
	nx = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < nx {
		goto aE
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = ny
	if ny != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
aE:
	nz = jq + 4
	if nz != 36 {
		jq = nz
		goto iE
	}
	nA = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nA {
		goto aF
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = nB
	if nB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
aF:
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[33])))
	L = Fn3691(m, Pt)
	a = m.M
	if L == 0 {
		i = 1
		j = 66
		goto b
	}
	Pu = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[105])))
	Pv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(Pv)+72))
	if nD == 0 {
		goto iF
	}
	Pw = m.T0[nD].(func(*base.Module, int32, int32) int32)(m, L, nC)
	a = m.M
	cw = Pw
iG:
	if cw != 0 {
		goto iH
	}
	nE = 0
	c = L
	d = 66
	e = nE
	f = nE
	goto a
iF:
	Px = m.Env.PyObject_GetAttr(m, L, nC)
	a = m.M
	cw = Px
	goto iG
iH:
	nF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nF {
		goto aG
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nG
	if nG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	nH = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	Pz = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[105])))
	PA = m.Env.PyDict_SetItem(m, Py, Pz, cw)
	a = m.M
	if !(0 <= PA) {
		ir = 66
		is = cw
		goto u
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nI {
		goto aH
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nJ
	if nJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aH:
	PB = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[33])))
	N = Fn3691(m, PC)
	a = m.M
	if N == 0 {
		i = 1
		j = 67
		goto b
	}
	PD = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[106])))
	PE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(PE)+72))
	if nL == 0 {
		goto iI
	}
	PF = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, N, nK)
	a = m.M
	cx = PF
iJ:
	if cx != 0 {
		goto iK
	}
	ir = 67
	is = N
	goto u
iI:
	PG = m.Env.PyObject_GetAttr(m, N, nK)
	a = m.M
	cx = PG
	goto iJ
iK:
	nM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nM {
		goto aI
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nN
	if nN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	jr = 0
	nO = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	PI = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[106])))
	PJ = m.Env.PyDict_SetItem(m, PH, PI, cx)
	a = m.M
	if !(jr <= PJ) {
		c = cx
		d = 67
		e = 0
		f = jr
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < nP {
		goto aJ
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = nQ
	if nQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aJ:
	iI = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = PL
	PM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[109])))
	PN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[110])))
	F = Fn3689(m, PM, g+48, 2, PN, 1)
	a = m.M
	if F == 0 {
		i = 1
		j = 68
		goto b
	}
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[108])))
	iJ = 68
	nT = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[107])))
	fB = Fn3690(m, F, nT)
	a = m.M
	if fB == 0 {
		c = F
		d = iJ
		e = 0
		f = jr
		goto a
	}
	nU = 0
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[1])))
	PQ = m.Env.PyDict_SetItem(m, PP, nT, fB)
	a = m.M
	if !(nU <= PQ) {
		c = F
		d = iJ
		e = nU
		f = fB
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nV {
		goto aK
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nW
	if nW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
aK:
	fC = Fn3690(m, F, nS)
	a = m.M
	if fC == 0 {
		n = F
		o = iJ
		goto d
	}
	PR = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[1])))
	PT = m.Env.PyDict_SetItem(m, PS, nS, fC)
	a = m.M
	if !(0 <= PT) {
		c = F
		d = iJ
		e = 0
		f = fC
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < nX {
		goto aL
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = nY
	if nY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
aL:
	nZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nZ {
		goto aM
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = n0
	if n0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aM:
	iK = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = PU
	PV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = PV
	PW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[113])))
	PX = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[114])))
	G = Fn3689(m, PW, g+48, 2, PX, 1)
	a = m.M
	if G == 0 {
		i = 1
		j = 69
		goto b
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[112])))
	iL = 69
	n3 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[111])))
	fD = Fn3690(m, G, n3)
	a = m.M
	if fD == 0 {
		n = G
		o = iL
		goto d
	}
	n4 = 0
	PY = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[1])))
	P0 = m.Env.PyDict_SetItem(m, PZ, n3, fD)
	a = m.M
	if P0 < n4 {
		c = G
		d = iL
		e = n4
		f = fD
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < n5 {
		goto aN
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = n6
	if n6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
aN:
	fE = Fn3690(m, G, n2)
	a = m.M
	if fE == 0 {
		n = G
		o = iL
		goto d
	}
	P1 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[1])))
	P3 = m.Env.PyDict_SetItem(m, P2, n2, fE)
	a = m.M
	if !(0 <= P3) {
		c = G
		d = iL
		e = 0
		f = fE
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < n7 {
		goto aO
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = n8
	if n8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
aO:
	n9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < n9 {
		goto aP
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oa
	if oa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	js = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = P4
	P5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[115])))
	ob = 1
	P6 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[116])))
	fF = Fn3689(m, P5, g+48, ob, P6, ob)
	a = m.M
	if fF == 0 {
		i = 1
		j = 70
		goto b
	}
	jt = 0
	P7 = Fn3693(m, fF)
	a = m.M
	if !(jt <= P7) {
		c = fF
		d = 70
		e = 0
		f = jt
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < oc {
		goto aQ
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = od
	if od != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
aQ:
	ju = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = P8
	P9 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[118])))
	oe = 1
	Qa = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[119])))
	cy = Fn3689(m, P9, g+48, oe, Qa, oe)
	a = m.M
	if cy == 0 {
		i = 1
		j = 71
		goto b
	}
	of = 71
	Qb = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[117])))
	fG = Fn3690(m, cy, og)
	a = m.M
	if fG == 0 {
		c = cy
		d = of
		e = 0
		f = jt
		goto a
	}
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[1])))
	Qe = m.Env.PyDict_SetItem(m, Qd, og, fG)
	a = m.M
	if !(0 <= Qe) {
		c = cy
		d = of
		e = 0
		f = fG
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < oh {
		goto aR
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = oi
	if oi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
aR:
	oj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oj {
		goto h
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ok
	if ok != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto h
iC:
	ol = 0
	om = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	Qi = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[120])))
	Qj = m.Env.PyDict_SetItem(m, Qh, Qi, fH)
	a = m.M
	if !(ol <= Qj) {
		c = fH
		d = 73
		e = 0
		f = ol
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < on {
		goto aS
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = oo
	if oo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aS:
	jv = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	Ql = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[121])))
	Qm = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[122])))
	Qn = m.Env.PyDict_SetItem(m, Qk, Ql, Qm)
	a = m.M
	if !(0 <= Qn) {
		i = t
		j = 74
		goto b
	}
	b = m.Env.X_PyDict_NewPresized(m, int32(153))
	a = m.M
	if b == 0 {
		i = t
		j = 253
		goto b
	}
	op = 0
	h = 253
	Qo = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[123])))
	O = Fn3691(m, Qp)
	a = m.M
	if O == 0 {
		c = b
		d = h
		e = op
		f = 0
		goto a
	}
	Qq = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[124])))
	Qr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	or = *(*int32)(unsafe.Add(a, uint32(Qr)+72))
	if or == 0 {
		goto iL
	}
	Qs = m.T0[or].(func(*base.Module, int32, int32) int32)(m, O, oq)
	a = m.M
	cz = Qs
iM:
	if cz == 0 {
		c = b
		d = h
		e = op
		f = O
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < os {
		goto aT
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ot
	if ot != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cz
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Qv
	fI = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fI != 0 {
		goto iN
	}
	c = b
	d = h
	e = cz
	f = 0
	goto a
iL:
	Qt = m.Env.PyObject_GetAttr(m, O, oq)
	a = m.M
	cz = Qt
	goto iM
iN:
	ou = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ou {
		goto aU
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ov
	if ov != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aU:
	ow = 0
	Qw = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(Qw)+uint32(_consts[40])))
	Qy = m.Env.PyDict_SetItem(m, b, Qx, fI)
	a = m.M
	if Qy < ow {
		c = b
		d = h
		e = ow
		f = fI
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ox {
		goto aV
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = oy
	if oy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
aV:
	oz = 0
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[123])))
	P = Fn3691(m, QA)
	a = m.M
	if P == 0 {
		c = b
		d = 255
		e = oz
		f = 0
		goto a
	}
	QB = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[124])))
	QC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(QC)+72))
	if oB == 0 {
		goto iO
	}
	QD = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, P, oA)
	a = m.M
	cA = QD
iP:
	if cA != 0 {
		goto iQ
	}
	c = b
	d = 255
	e = oz
	f = P
	goto a
iO:
	QE = m.Env.PyObject_GetAttr(m, P, oA)
	a = m.M
	cA = QE
	goto iP
iQ:
	oC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oC {
		goto aW
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = oD
	if oD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cA
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = QG
	fJ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fJ == 0 {
		c = b
		d = 255
		e = cA
		f = 0
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oE {
		goto aX
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = oF
	if oF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aX:
	oG = 0
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[79])))
	QJ = m.Env.PyDict_SetItem(m, b, QI, fJ)
	a = m.M
	if QJ < oG {
		c = b
		d = h
		e = oG
		f = fJ
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < oH {
		goto aY
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = oI
	if oI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
aY:
	oJ = 0
	QK = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[123])))
	Q = Fn3691(m, QL)
	a = m.M
	if Q == 0 {
		c = b
		d = 256
		e = oJ
		f = 0
		goto a
	}
	QM = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[124])))
	QN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(QN)+72))
	if oL == 0 {
		goto iR
	}
	QO = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, Q, oK)
	a = m.M
	cB = QO
iS:
	if cB != 0 {
		goto iT
	}
	c = b
	d = 256
	e = oJ
	f = Q
	goto a
iR:
	QP = m.Env.PyObject_GetAttr(m, Q, oK)
	a = m.M
	cB = QP
	goto iS
iT:
	oM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oM {
		goto aZ
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oN
	if oN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cB
	QQ = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = QR
	fK = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fK == 0 {
		c = b
		d = 256
		e = cB
		f = 0
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < oO {
		goto a0
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = oP
	if oP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a0:
	oQ = 0
	QS = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[80])))
	QU = m.Env.PyDict_SetItem(m, b, QT, fK)
	a = m.M
	if QU < oQ {
		c = b
		d = h
		e = oQ
		f = fK
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < oR {
		goto a1
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = oS
	if oS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
a1:
	oT = 0
	QV = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[123])))
	R = Fn3691(m, QW)
	a = m.M
	if R == 0 {
		c = b
		d = 257
		e = oT
		f = 0
		goto a
	}
	QX = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[124])))
	QY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(QY)+72))
	if oV == 0 {
		goto iU
	}
	QZ = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, R, oU)
	a = m.M
	cC = QZ
iV:
	if cC != 0 {
		goto iW
	}
	c = b
	d = 257
	e = oT
	f = R
	goto a
iU:
	Q0 = m.Env.PyObject_GetAttr(m, R, oU)
	a = m.M
	cC = Q0
	goto iV
iW:
	oW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < oW {
		goto a2
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oX
	if oX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cC
	Q1 = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Q2
	fL = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fL == 0 {
		c = b
		d = 257
		e = cC
		f = 0
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < oY {
		goto a3
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = oZ
	if oZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
a3:
	o0 = 0
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[71])))
	Q5 = m.Env.PyDict_SetItem(m, b, Q4, fL)
	a = m.M
	if Q5 < o0 {
		c = b
		d = h
		e = o0
		f = fL
		goto a
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < o1 {
		goto a4
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = o2
	if o2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
a4:
	o3 = 0
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[123])))
	S = Fn3691(m, Q7)
	a = m.M
	if S == 0 {
		c = b
		d = 258
		e = o3
		f = 0
		goto a
	}
	Q8 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[124])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(Q9)+72))
	if o5 == 0 {
		goto iX
	}
	Ra = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, S, o4)
	a = m.M
	cD = Ra
iY:
	if cD != 0 {
		goto iZ
	}
	c = b
	d = 258
	e = o3
	f = S
	goto a
iX:
	Rb = m.Env.PyObject_GetAttr(m, S, o4)
	a = m.M
	cD = Rb
	goto iY
iZ:
	o6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < o6 {
		goto a5
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = o7
	if o7 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cD
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Rd
	fM = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fM == 0 {
		c = b
		d = 258
		e = cD
		f = 0
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < o8 {
		goto a6
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = o9
	if o9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a6:
	pa = 0
	Re = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[72])))
	Rg = m.Env.PyDict_SetItem(m, b, Rf, fM)
	a = m.M
	if Rg < pa {
		c = b
		d = h
		e = pa
		f = fM
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < pb {
		goto a7
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = pc
	if pc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
a7:
	pd = 0
	Rh = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[123])))
	T = Fn3691(m, Ri)
	a = m.M
	if T == 0 {
		c = b
		d = 259
		e = pd
		f = 0
		goto a
	}
	Rj = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[124])))
	Rk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(Rk)+72))
	if pf == 0 {
		goto i0
	}
	Rl = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, T, pe)
	a = m.M
	cE = Rl
i1:
	if cE != 0 {
		goto i2
	}
	c = b
	d = 259
	e = pd
	f = T
	goto a
i0:
	Rm = m.Env.PyObject_GetAttr(m, T, pe)
	a = m.M
	cE = Rm
	goto i1
i2:
	pg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pg {
		goto a8
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ph
	if ph != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cE
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ro
	fN = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fN == 0 {
		c = b
		d = 259
		e = cE
		f = 0
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pi {
		goto a9
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pj
	if pj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a9:
	pk = 0
	Rp = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[75])))
	Rr = m.Env.PyDict_SetItem(m, b, Rq, fN)
	a = m.M
	if Rr < pk {
		c = b
		d = h
		e = pk
		f = fN
		goto a
	}
	pl = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pl {
		goto ba
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pm
	if pm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
ba:
	pn = 0
	Rs = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[123])))
	U = Fn3691(m, Rt)
	a = m.M
	if U == 0 {
		c = b
		d = 260
		e = pn
		f = 0
		goto a
	}
	Ru = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[124])))
	Rv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Rv)+72))
	if pp == 0 {
		goto i3
	}
	Rw = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, U, po)
	a = m.M
	cF = Rw
i4:
	if cF != 0 {
		goto i5
	}
	c = b
	d = 260
	e = pn
	f = U
	goto a
i3:
	Rx = m.Env.PyObject_GetAttr(m, U, po)
	a = m.M
	cF = Rx
	goto i4
i5:
	pq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pq {
		goto bb
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pr
	if pr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cF
	Ry = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Rz
	fO = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fO == 0 {
		c = b
		d = 260
		e = cF
		f = 0
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ps {
		goto bc
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pt
	if pt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bc:
	pu = 0
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[78])))
	RC = m.Env.PyDict_SetItem(m, b, RB, fO)
	a = m.M
	if RC < pu {
		c = b
		d = h
		e = pu
		f = fO
		goto a
	}
	pv = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < pv {
		goto bd
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = pw
	if pw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bd:
	px = 0
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[123])))
	V = Fn3691(m, RE)
	a = m.M
	if V == 0 {
		c = b
		d = 261
		e = px
		f = 0
		goto a
	}
	RF = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[124])))
	RG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(RG)+72))
	if pz == 0 {
		goto i6
	}
	RH = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, V, py)
	a = m.M
	cG = RH
i7:
	if cG != 0 {
		goto i8
	}
	c = b
	d = 261
	e = px
	f = V
	goto a
i6:
	RI = m.Env.PyObject_GetAttr(m, V, py)
	a = m.M
	cG = RI
	goto i7
i8:
	pA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pA {
		goto be
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pB
	if pB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cG
	RJ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = RK
	fP = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fP == 0 {
		c = b
		d = 261
		e = cG
		f = 0
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < pC {
		goto bf
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = pD
	if pD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bf:
	pE = 0
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[76])))
	RN = m.Env.PyDict_SetItem(m, b, RM, fP)
	a = m.M
	if RN < pE {
		c = b
		d = h
		e = pE
		f = fP
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < pF {
		goto bg
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = pG
	if pG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bg:
	pH = 0
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[123])))
	W = Fn3691(m, RP)
	a = m.M
	if W == 0 {
		c = b
		d = 262
		e = pH
		f = 0
		goto a
	}
	RQ = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[124])))
	RR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(RR)+72))
	if pJ == 0 {
		goto i9
	}
	RS = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, W, pI)
	a = m.M
	cH = RS
ja:
	if cH != 0 {
		goto jb
	}
	c = b
	d = 262
	e = pH
	f = W
	goto a
i9:
	RT = m.Env.PyObject_GetAttr(m, W, pI)
	a = m.M
	cH = RT
	goto ja
jb:
	pK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pK {
		goto bh
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pL
	if pL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cH
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = RV
	fQ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fQ == 0 {
		c = b
		d = 262
		e = cH
		f = 0
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < pM {
		goto bi
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = pN
	if pN != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bi:
	pO = 0
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[73])))
	RY = m.Env.PyDict_SetItem(m, b, RX, fQ)
	a = m.M
	if RY < pO {
		c = b
		d = h
		e = pO
		f = fQ
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < pP {
		goto bj
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = pQ
	if pQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bj:
	pR = 0
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[123])))
	X = Fn3691(m, R0)
	a = m.M
	if X == 0 {
		c = b
		d = 263
		e = pR
		f = 0
		goto a
	}
	R1 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[124])))
	R2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(R2)+72))
	if pT == 0 {
		goto jc
	}
	R3 = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, X, pS)
	a = m.M
	cI = R3
jd:
	if cI != 0 {
		goto je
	}
	c = b
	d = 263
	e = pR
	f = X
	goto a
jc:
	R4 = m.Env.PyObject_GetAttr(m, X, pS)
	a = m.M
	cI = R4
	goto jd
je:
	pU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pU {
		goto bk
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pV
	if pV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cI
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = R6
	fR = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fR == 0 {
		c = b
		d = 263
		e = cI
		f = 0
		goto a
	}
	pW = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < pW {
		goto bl
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = pX
	if pX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bl:
	pY = 0
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[77])))
	R9 = m.Env.PyDict_SetItem(m, b, R8, fR)
	a = m.M
	if R9 < pY {
		c = b
		d = h
		e = pY
		f = fR
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < pZ {
		goto bm
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = p0
	if p0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bm:
	p1 = 0
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[123])))
	Y = Fn3691(m, Sb)
	a = m.M
	if Y == 0 {
		c = b
		d = 264
		e = p1
		f = 0
		goto a
	}
	Sc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[124])))
	Sd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Sd)+72))
	if p3 == 0 {
		goto jf
	}
	Se = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, Y, p2)
	a = m.M
	cJ = Se
jg:
	if cJ != 0 {
		goto jh
	}
	c = b
	d = 264
	e = p1
	f = Y
	goto a
jf:
	Sf = m.Env.PyObject_GetAttr(m, Y, p2)
	a = m.M
	cJ = Sf
	goto jg
jh:
	p4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < p4 {
		goto bn
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = p5
	if p5 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cJ
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Sh
	fS = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fS == 0 {
		c = b
		d = 264
		e = cJ
		f = 0
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < p6 {
		goto bo
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = p7
	if p7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bo:
	p8 = 0
	Si = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[74])))
	Sk = m.Env.PyDict_SetItem(m, b, Sj, fS)
	a = m.M
	if Sk < p8 {
		c = b
		d = h
		e = p8
		f = fS
		goto a
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < p9 {
		goto bp
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = qa
	if qa != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
bp:
	qb = 0
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[123])))
	Z = Fn3691(m, Sm)
	a = m.M
	if Z == 0 {
		c = b
		d = 266
		e = qb
		f = 0
		goto a
	}
	Sn = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[124])))
	So = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(So)+72))
	if qd == 0 {
		goto ji
	}
	Sp = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, Z, qc)
	a = m.M
	cK = Sp
jj:
	if cK != 0 {
		goto jk
	}
	c = b
	d = 266
	e = qb
	f = Z
	goto a
ji:
	Sq = m.Env.PyObject_GetAttr(m, Z, qc)
	a = m.M
	cK = Sq
	goto jj
jk:
	qe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qe {
		goto bq
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qf
	if qf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cK
	Sr = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ss
	fT = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fT == 0 {
		c = b
		d = 266
		e = cK
		f = 0
		goto a
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qg {
		goto br
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qh
	if qh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
br:
	qi = 0
	St = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[83])))
	Sv = m.Env.PyDict_SetItem(m, b, Su, fT)
	a = m.M
	if Sv < qi {
		c = b
		d = h
		e = qi
		f = fT
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qj {
		goto bs
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = qk
	if qk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bs:
	ql = 0
	Sw = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[123])))
	aa = Fn3691(m, Sx)
	a = m.M
	if aa == 0 {
		c = b
		d = 268
		e = ql
		f = 0
		goto a
	}
	Sy = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[124])))
	Sz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(Sz)+72))
	if qn == 0 {
		goto jl
	}
	SA = m.T0[qn].(func(*base.Module, int32, int32) int32)(m, aa, qm)
	a = m.M
	cL = SA
jm:
	if cL != 0 {
		goto jn
	}
	c = b
	d = 268
	e = ql
	f = aa
	goto a
jl:
	SB = m.Env.PyObject_GetAttr(m, aa, qm)
	a = m.M
	cL = SB
	goto jm
jn:
	qo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < qo {
		goto bt
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = qp
	if qp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cL
	SC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = SD
	fU = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fU == 0 {
		c = b
		d = 268
		e = cL
		f = 0
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < qq {
		goto bu
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = qr
	if qr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bu:
	qs = 0
	SE = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[67])))
	SG = m.Env.PyDict_SetItem(m, b, SF, fU)
	a = m.M
	if SG < qs {
		c = b
		d = h
		e = qs
		f = fU
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < qt {
		goto bv
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = qu
	if qu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bv:
	qv = 0
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[123])))
	ab = Fn3691(m, SI)
	a = m.M
	if ab == 0 {
		c = b
		d = 269
		e = qv
		f = 0
		goto a
	}
	SJ = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[124])))
	SK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(SK)+72))
	if qx == 0 {
		goto jo
	}
	SL = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, ab, qw)
	a = m.M
	cM = SL
jp:
	if cM != 0 {
		goto jq
	}
	c = b
	d = 269
	e = qv
	f = ab
	goto a
jo:
	SM = m.Env.PyObject_GetAttr(m, ab, qw)
	a = m.M
	cM = SM
	goto jp
jq:
	qy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qy {
		goto bw
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qz
	if qz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cM
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = SO
	fV = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fV == 0 {
		c = b
		d = 269
		e = cM
		f = 0
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < qA {
		goto bx
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = qB
	if qB != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bx:
	qC = 0
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[68])))
	SR = m.Env.PyDict_SetItem(m, b, SQ, fV)
	a = m.M
	if SR < qC {
		c = b
		d = h
		e = qC
		f = fV
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < qD {
		goto by
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = qE
	if qE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
by:
	qF = 0
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[123])))
	ac = Fn3691(m, ST)
	a = m.M
	if ac == 0 {
		c = b
		d = 270
		e = qF
		f = 0
		goto a
	}
	SU = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[124])))
	SV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(SV)+72))
	if qH == 0 {
		goto jr
	}
	SW = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, ac, qG)
	a = m.M
	cN = SW
js:
	if cN != 0 {
		goto jt
	}
	c = b
	d = 270
	e = qF
	f = ac
	goto a
jr:
	SX = m.Env.PyObject_GetAttr(m, ac, qG)
	a = m.M
	cN = SX
	goto js
jt:
	qI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qI {
		goto bz
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qJ
	if qJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cN
	SY = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = SZ
	fW = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fW == 0 {
		c = b
		d = 270
		e = cN
		f = 0
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < qK {
		goto bA
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = qL
	if qL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bA:
	qM = 0
	S0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[64])))
	S2 = m.Env.PyDict_SetItem(m, b, S1, fW)
	a = m.M
	if S2 < qM {
		c = b
		d = h
		e = qM
		f = fW
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < qN {
		goto bB
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = qO
	if qO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
bB:
	qP = 0
	S3 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[123])))
	ad = Fn3691(m, S4)
	a = m.M
	if ad == 0 {
		c = b
		d = 271
		e = qP
		f = 0
		goto a
	}
	S5 = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[124])))
	S6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(S6)+72))
	if qR == 0 {
		goto ju
	}
	S7 = m.T0[qR].(func(*base.Module, int32, int32) int32)(m, ad, qQ)
	a = m.M
	cO = S7
jv:
	if cO != 0 {
		goto jw
	}
	c = b
	d = 271
	e = qP
	f = ad
	goto a
ju:
	S8 = m.Env.PyObject_GetAttr(m, ad, qQ)
	a = m.M
	cO = S8
	goto jv
jw:
	qS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qS {
		goto bC
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qT
	if qT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cO
	S9 = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ta
	fX = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fX == 0 {
		c = b
		d = 271
		e = cO
		f = 0
		goto a
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < qU {
		goto bD
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = qV
	if qV != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bD:
	qW = 0
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[65])))
	Td = m.Env.PyDict_SetItem(m, b, Tc, fX)
	a = m.M
	if Td < qW {
		c = b
		d = h
		e = qW
		f = fX
		goto a
	}
	qX = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < qX {
		goto bE
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = qY
	if qY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bE:
	qZ = 0
	Te = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[123])))
	ae = Fn3691(m, Tf)
	a = m.M
	if ae == 0 {
		c = b
		d = 272
		e = qZ
		f = 0
		goto a
	}
	Tg = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[124])))
	Th = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(Th)+72))
	if q1 == 0 {
		goto jx
	}
	Ti = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, ae, q0)
	a = m.M
	cP = Ti
jy:
	if cP != 0 {
		goto jz
	}
	c = b
	d = 272
	e = qZ
	f = ae
	goto a
jx:
	Tj = m.Env.PyObject_GetAttr(m, ae, q0)
	a = m.M
	cP = Tj
	goto jy
jz:
	q2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < q2 {
		goto bF
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = q3
	if q3 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cP
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Tl
	fY = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fY == 0 {
		c = b
		d = 272
		e = cP
		f = 0
		goto a
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < q4 {
		goto bG
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = q5
	if q5 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bG:
	q6 = 0
	Tm = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[66])))
	To = m.Env.PyDict_SetItem(m, b, Tn, fY)
	a = m.M
	if To < q6 {
		c = b
		d = h
		e = q6
		f = fY
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < q7 {
		goto bH
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = q8
	if q8 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
bH:
	q9 = 0
	Tp = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[123])))
	af = Fn3691(m, Tq)
	a = m.M
	if af == 0 {
		c = b
		d = 274
		e = q9
		f = 0
		goto a
	}
	Tr = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[124])))
	Ts = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(Ts)+72))
	if rb == 0 {
		goto jA
	}
	Tt = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, af, ra)
	a = m.M
	cQ = Tt
jB:
	if cQ != 0 {
		goto jC
	}
	c = b
	d = 274
	e = q9
	f = af
	goto a
jA:
	Tu = m.Env.PyObject_GetAttr(m, af, ra)
	a = m.M
	cQ = Tu
	goto jB
jC:
	rc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rc {
		goto bI
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rd
	if rd != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cQ
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Tw
	fZ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if fZ == 0 {
		c = b
		d = 274
		e = cQ
		f = 0
		goto a
	}
	re = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < re {
		goto bJ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = rf
	if rf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bJ:
	rg = 0
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[52])))
	Tz = m.Env.PyDict_SetItem(m, b, Ty, fZ)
	a = m.M
	if Tz < rg {
		c = b
		d = h
		e = rg
		f = fZ
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < rh {
		goto bK
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ri
	if ri != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bK:
	rj = 0
	TA = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[123])))
	ag = Fn3691(m, TB)
	a = m.M
	if ag == 0 {
		c = b
		d = 275
		e = rj
		f = 0
		goto a
	}
	TC = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[124])))
	TD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(TD)+72))
	if rl == 0 {
		goto jD
	}
	TE = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, ag, rk)
	a = m.M
	cR = TE
jE:
	if cR != 0 {
		goto jF
	}
	c = b
	d = 275
	e = rj
	f = ag
	goto a
jD:
	TF = m.Env.PyObject_GetAttr(m, ag, rk)
	a = m.M
	cR = TF
	goto jE
jF:
	rm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < rm {
		goto bL
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = rn
	if rn != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cR
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = TH
	f0 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f0 == 0 {
		c = b
		d = 275
		e = cR
		f = 0
		goto a
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ro {
		goto bM
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = rp
	if rp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bM:
	rq = 0
	TI = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[53])))
	TK = m.Env.PyDict_SetItem(m, b, TJ, f0)
	a = m.M
	if TK < rq {
		c = b
		d = h
		e = rq
		f = f0
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < rr {
		goto bN
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = rs
	if rs != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bN:
	rt = 0
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[123])))
	ah = Fn3691(m, TM)
	a = m.M
	if ah == 0 {
		c = b
		d = 277
		e = rt
		f = 0
		goto a
	}
	TN = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[124])))
	TO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(TO)+72))
	if rv == 0 {
		goto jG
	}
	TP = m.T0[rv].(func(*base.Module, int32, int32) int32)(m, ah, ru)
	a = m.M
	cS = TP
jH:
	if cS != 0 {
		goto jI
	}
	c = b
	d = 277
	e = rt
	f = ah
	goto a
jG:
	TQ = m.Env.PyObject_GetAttr(m, ah, ru)
	a = m.M
	cS = TQ
	goto jH
jI:
	rw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < rw {
		goto bO
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = rx
	if rx != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cS
	TR = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = TS
	f1 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f1 == 0 {
		c = b
		d = 277
		e = cS
		f = 0
		goto a
	}
	ry = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ry {
		goto bP
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = rz
	if rz != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bP:
	rA = 0
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[95])))
	TV = m.Env.PyDict_SetItem(m, b, TU, f1)
	a = m.M
	if TV < rA {
		c = b
		d = h
		e = rA
		f = f1
		goto a
	}
	rB = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rB {
		goto bQ
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = rC
	if rC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
bQ:
	rD = 0
	TW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[123])))
	ai = Fn3691(m, TX)
	a = m.M
	if ai == 0 {
		c = b
		d = 279
		e = rD
		f = 0
		goto a
	}
	TY = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[124])))
	TZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(TZ)+72))
	if rF == 0 {
		goto jJ
	}
	T1 = m.T0[rF].(func(*base.Module, int32, int32) int32)(m, ai, rE)
	a = m.M
	cT = T1
jK:
	if cT != 0 {
		goto jL
	}
	c = b
	d = 279
	e = rD
	f = ai
	goto a
jJ:
	T2 = m.Env.PyObject_GetAttr(m, ai, rE)
	a = m.M
	cT = T2
	goto jK
jL:
	rG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rG {
		goto bR
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rH
	if rH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cT
	T3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = T4
	f2 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f2 == 0 {
		c = b
		d = 279
		e = cT
		f = 0
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < rI {
		goto bS
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = rJ
	if rJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bS:
	rK = 0
	T5 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[126])))
	T7 = m.Env.PyDict_SetItem(m, b, T6, f2)
	a = m.M
	if T7 < rK {
		c = b
		d = h
		e = rK
		f = f2
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < rL {
		goto bT
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = rM
	if rM != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bT:
	rN = 0
	T8 = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[123])))
	aj = Fn3691(m, T9)
	a = m.M
	if aj == 0 {
		c = b
		d = 280
		e = rN
		f = 0
		goto a
	}
	Ua = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[124])))
	Ub = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Ub)+72))
	if rP == 0 {
		goto jM
	}
	Uc = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, aj, rO)
	a = m.M
	cU = Uc
jN:
	if cU != 0 {
		goto jO
	}
	c = b
	d = 280
	e = rN
	f = aj
	goto a
jM:
	Ud = m.Env.PyObject_GetAttr(m, aj, rO)
	a = m.M
	cU = Ud
	goto jN
jO:
	rQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rQ {
		goto bU
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = rR
	if rR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cU
	Ue = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Uf
	f3 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f3 == 0 {
		c = b
		d = 280
		e = cU
		f = 0
		goto a
	}
	rS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < rS {
		goto bV
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = rT
	if rT != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bV:
	rU = 0
	Ug = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[127])))
	Ui = m.Env.PyDict_SetItem(m, b, Uh, f3)
	a = m.M
	if Ui < rU {
		c = b
		d = h
		e = rU
		f = f3
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rV {
		goto bW
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = rW
	if rW != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bW:
	rX = 0
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[123])))
	ak = Fn3691(m, Uk)
	a = m.M
	if ak == 0 {
		c = b
		d = 281
		e = rX
		f = 0
		goto a
	}
	Ul = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[124])))
	Um = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(Um)+72))
	if rZ == 0 {
		goto jP
	}
	Un = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, ak, rY)
	a = m.M
	cV = Un
jQ:
	if cV != 0 {
		goto jR
	}
	c = b
	d = 281
	e = rX
	f = ak
	goto a
jP:
	Uo = m.Env.PyObject_GetAttr(m, ak, rY)
	a = m.M
	cV = Uo
	goto jQ
jR:
	r0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < r0 {
		goto bX
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = r1
	if r1 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cV
	Up = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Uq
	f4 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f4 == 0 {
		c = b
		d = 281
		e = cV
		f = 0
		goto a
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < r2 {
		goto bY
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = r3
	if r3 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bY:
	r4 = 0
	Ur = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[128])))
	Ut = m.Env.PyDict_SetItem(m, b, Us, f4)
	a = m.M
	if Ut < r4 {
		c = b
		d = h
		e = r4
		f = f4
		goto a
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < r5 {
		goto bZ
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = r6
	if r6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bZ:
	r7 = 0
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[123])))
	al = Fn3691(m, Uv)
	a = m.M
	if al == 0 {
		c = b
		d = 282
		e = r7
		f = 0
		goto a
	}
	Uw = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[124])))
	Ux = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(Ux)+72))
	if r9 == 0 {
		goto jS
	}
	Uy = m.T0[r9].(func(*base.Module, int32, int32) int32)(m, al, r8)
	a = m.M
	cW = Uy
jT:
	if cW != 0 {
		goto jU
	}
	c = b
	d = 282
	e = r7
	f = al
	goto a
jS:
	Uz = m.Env.PyObject_GetAttr(m, al, r8)
	a = m.M
	cW = Uz
	goto jT
jU:
	sa = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < sa {
		goto b0
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = sb
	if sb != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cW
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = UB
	f5 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f5 == 0 {
		c = b
		d = 282
		e = cW
		f = 0
		goto a
	}
	sc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sc {
		goto b1
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sd
	if sd != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
b1:
	se = 0
	UC = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[129])))
	UE = m.Env.PyDict_SetItem(m, b, UD, f5)
	a = m.M
	if UE < se {
		c = b
		d = h
		e = se
		f = f5
		goto a
	}
	sf = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < sf {
		goto b2
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = sg
	if sg != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
b2:
	sh = 0
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[123])))
	am = Fn3691(m, UG)
	a = m.M
	if am == 0 {
		c = b
		d = 283
		e = sh
		f = 0
		goto a
	}
	UH = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[124])))
	UI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(UI)+72))
	if sj == 0 {
		goto jV
	}
	UJ = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, am, si)
	a = m.M
	cX = UJ
jW:
	if cX != 0 {
		goto jX
	}
	c = b
	d = 283
	e = sh
	f = am
	goto a
jV:
	UK = m.Env.PyObject_GetAttr(m, am, si)
	a = m.M
	cX = UK
	goto jW
jX:
	sk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < sk {
		goto b3
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sl
	if sl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cX
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = UM
	f6 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f6 == 0 {
		c = b
		d = 283
		e = cX
		f = 0
		goto a
	}
	sm = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < sm {
		goto b4
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = sn
	if sn != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b4:
	so = 0
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[130])))
	UP = m.Env.PyDict_SetItem(m, b, UO, f6)
	a = m.M
	if UP < so {
		c = b
		d = h
		e = so
		f = f6
		goto a
	}
	sp = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < sp {
		goto b5
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = sq
	if sq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
b5:
	sr = 0
	UQ = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[123])))
	an = Fn3691(m, UR)
	a = m.M
	if an == 0 {
		c = b
		d = 284
		e = sr
		f = 0
		goto a
	}
	US = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[124])))
	UT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	st = *(*int32)(unsafe.Add(a, uint32(UT)+72))
	if st == 0 {
		goto jY
	}
	UU = m.T0[st].(func(*base.Module, int32, int32) int32)(m, an, ss)
	a = m.M
	cY = UU
jZ:
	if cY != 0 {
		goto j0
	}
	c = b
	d = 284
	e = sr
	f = an
	goto a
jY:
	UV = m.Env.PyObject_GetAttr(m, an, ss)
	a = m.M
	cY = UV
	goto jZ
j0:
	su = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < su {
		goto b6
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = sv
	if sv != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cY
	UW = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = UX
	f7 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f7 == 0 {
		c = b
		d = 284
		e = cY
		f = 0
		goto a
	}
	sw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < sw {
		goto b7
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = sx
	if sx != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
b7:
	sy = 0
	UY = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[131])))
	U0 = m.Env.PyDict_SetItem(m, b, UZ, f7)
	a = m.M
	if U0 < sy {
		c = b
		d = h
		e = sy
		f = f7
		goto a
	}
	sz = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < sz {
		goto b8
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = sA
	if sA != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
b8:
	sB = 0
	U1 = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[123])))
	ao = Fn3691(m, U2)
	a = m.M
	if ao == 0 {
		c = b
		d = 285
		e = sB
		f = 0
		goto a
	}
	U3 = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[124])))
	U4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(U4)+72))
	if sD == 0 {
		goto j1
	}
	U5 = m.T0[sD].(func(*base.Module, int32, int32) int32)(m, ao, sC)
	a = m.M
	cZ = U5
j2:
	if cZ != 0 {
		goto j3
	}
	c = b
	d = 285
	e = sB
	f = ao
	goto a
j1:
	U6 = m.Env.PyObject_GetAttr(m, ao, sC)
	a = m.M
	cZ = U6
	goto j2
j3:
	sE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sE {
		goto b9
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = sF
	if sF != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cZ
	U7 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = U8
	f8 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f8 == 0 {
		c = b
		d = 285
		e = cZ
		f = 0
		goto a
	}
	sG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < sG {
		goto ca
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = sH
	if sH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ca:
	sI = 0
	U9 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[132])))
	Vb = m.Env.PyDict_SetItem(m, b, Va, f8)
	a = m.M
	if Vb < sI {
		c = b
		d = h
		e = sI
		f = f8
		goto a
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < sJ {
		goto cb
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = sK
	if sK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
cb:
	sL = 0
	Vc = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[123])))
	ap = Fn3691(m, Vd)
	a = m.M
	if ap == 0 {
		c = b
		d = 287
		e = sL
		f = 0
		goto a
	}
	Ve = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[124])))
	Vf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(Vf)+72))
	if sN == 0 {
		goto j4
	}
	Vg = m.T0[sN].(func(*base.Module, int32, int32) int32)(m, ap, sM)
	a = m.M
	c0 = Vg
j5:
	if c0 != 0 {
		goto j6
	}
	c = b
	d = 287
	e = sL
	f = ap
	goto a
j4:
	Vh = m.Env.PyObject_GetAttr(m, ap, sM)
	a = m.M
	c0 = Vh
	goto j5
j6:
	sO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sO {
		goto cc
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sP
	if sP != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c0
	Vi = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Vj
	f9 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if f9 == 0 {
		c = b
		d = 287
		e = c0
		f = 0
		goto a
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sQ {
		goto cd
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = sR
	if sR != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cd:
	sS = 0
	Vk = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[59])))
	Vm = m.Env.PyDict_SetItem(m, b, Vl, f9)
	a = m.M
	if Vm < sS {
		c = b
		d = h
		e = sS
		f = f9
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < sT {
		goto ce
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = sU
	if sU != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ce:
	sV = 0
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[123])))
	aq = Fn3691(m, Vo)
	a = m.M
	if aq == 0 {
		c = b
		d = 288
		e = sV
		f = 0
		goto a
	}
	Vp = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[124])))
	Vq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(Vq)+72))
	if sX == 0 {
		goto j7
	}
	Vr = m.T0[sX].(func(*base.Module, int32, int32) int32)(m, aq, sW)
	a = m.M
	c1 = Vr
j8:
	if c1 != 0 {
		goto j9
	}
	c = b
	d = 288
	e = sV
	f = aq
	goto a
j7:
	Vs = m.Env.PyObject_GetAttr(m, aq, sW)
	a = m.M
	c1 = Vs
	goto j8
j9:
	sY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sY {
		goto cf
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sZ
	if sZ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c1
	Vt = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Vu
	ga = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if ga == 0 {
		c = b
		d = 288
		e = c1
		f = 0
		goto a
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < s0 {
		goto cg
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = s1
	if s1 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cg:
	s2 = 0
	Vv = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[61])))
	Vx = m.Env.PyDict_SetItem(m, b, Vw, ga)
	a = m.M
	if Vx < s2 {
		c = b
		d = h
		e = s2
		f = ga
		goto a
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < s3 {
		goto ch
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = s4
	if s4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
ch:
	s5 = 0
	Vy = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[123])))
	ar = Fn3691(m, Vz)
	a = m.M
	if ar == 0 {
		c = b
		d = 289
		e = s5
		f = 0
		goto a
	}
	VA = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[124])))
	VB = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(VB)+72))
	if s7 == 0 {
		goto ka
	}
	VC = m.T0[s7].(func(*base.Module, int32, int32) int32)(m, ar, s6)
	a = m.M
	c2 = VC
kb:
	if c2 != 0 {
		goto kc
	}
	c = b
	d = 289
	e = s5
	f = ar
	goto a
ka:
	VD = m.Env.PyObject_GetAttr(m, ar, s6)
	a = m.M
	c2 = VD
	goto kb
kc:
	s8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < s8 {
		goto ci
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = s9
	if s9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c2
	VE = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = VF
	gb = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gb == 0 {
		c = b
		d = 289
		e = c2
		f = 0
		goto a
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ta {
		goto cj
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = tb
	if tb != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cj:
	tc = 0
	VG = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[60])))
	VI = m.Env.PyDict_SetItem(m, b, VH, gb)
	a = m.M
	if VI < tc {
		c = b
		d = h
		e = tc
		f = gb
		goto a
	}
	td = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < td {
		goto ck
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = te
	if te != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
ck:
	tf = 0
	VJ = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[123])))
	as = Fn3691(m, VK)
	a = m.M
	if as == 0 {
		c = b
		d = 291
		e = tf
		f = 0
		goto a
	}
	VL = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[124])))
	VM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	th = *(*int32)(unsafe.Add(a, uint32(VM)+72))
	if th == 0 {
		goto kd
	}
	VN = m.T0[th].(func(*base.Module, int32, int32) int32)(m, as, tg)
	a = m.M
	c3 = VN
ke:
	if c3 != 0 {
		goto kf
	}
	c = b
	d = 291
	e = tf
	f = as
	goto a
kd:
	VO = m.Env.PyObject_GetAttr(m, as, tg)
	a = m.M
	c3 = VO
	goto ke
kf:
	ti = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ti {
		goto cl
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = tj
	if tj != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c3
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = VQ
	gc = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gc == 0 {
		c = b
		d = 291
		e = c3
		f = 0
		goto a
	}
	tk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < tk {
		goto cm
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = tl
	if tl != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
cm:
	tm = 0
	VR = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[43])))
	VT = m.Env.PyDict_SetItem(m, b, VS, gc)
	a = m.M
	if VT < tm {
		c = b
		d = h
		e = tm
		f = gc
		goto a
	}
	tn = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tn {
		goto cn
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = to
	if to != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
cn:
	tp = 0
	VU = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[123])))
	at = Fn3691(m, VV)
	a = m.M
	if at == 0 {
		c = b
		d = 292
		e = tp
		f = 0
		goto a
	}
	VW = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[124])))
	VX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(VX)+72))
	if tr == 0 {
		goto kg
	}
	VY = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, at, tq)
	a = m.M
	c4 = VY
kh:
	if c4 != 0 {
		goto ki
	}
	c = b
	d = 292
	e = tp
	f = at
	goto a
kg:
	VZ = m.Env.PyObject_GetAttr(m, at, tq)
	a = m.M
	c4 = VZ
	goto kh
ki:
	ts = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ts {
		goto co
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = tt
	if tt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c4
	V0 = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = V1
	gd = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gd == 0 {
		c = b
		d = 292
		e = c4
		f = 0
		goto a
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < tu {
		goto cp
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = tv
	if tv != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cp:
	tw = 0
	V2 = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[44])))
	V4 = m.Env.PyDict_SetItem(m, b, V3, gd)
	a = m.M
	if V4 < tw {
		c = b
		d = h
		e = tw
		f = gd
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < tx {
		goto cq
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ty
	if ty != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
cq:
	tz = 0
	V5 = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[123])))
	au = Fn3691(m, V6)
	a = m.M
	if au == 0 {
		c = b
		d = 293
		e = tz
		f = 0
		goto a
	}
	V7 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[124])))
	V8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(V8)+72))
	if tB == 0 {
		goto kj
	}
	V9 = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, au, tA)
	a = m.M
	c5 = V9
kk:
	if c5 != 0 {
		goto kl
	}
	c = b
	d = 293
	e = tz
	f = au
	goto a
kj:
	Wa = m.Env.PyObject_GetAttr(m, au, tA)
	a = m.M
	c5 = Wa
	goto kk
kl:
	tC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < tC {
		goto cr
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = tD
	if tD != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c5
	Wb = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Wc
	ge = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if ge == 0 {
		c = b
		d = 293
		e = c5
		f = 0
		goto a
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < tE {
		goto cs
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = tF
	if tF != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cs:
	tG = 0
	Wd = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[47])))
	Wf = m.Env.PyDict_SetItem(m, b, We, ge)
	a = m.M
	if Wf < tG {
		c = b
		d = h
		e = tG
		f = ge
		goto a
	}
	tH = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < tH {
		goto ct
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = tI
	if tI != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ct:
	tJ = 0
	Wg = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[123])))
	av = Fn3691(m, Wh)
	a = m.M
	if av == 0 {
		c = b
		d = 295
		e = tJ
		f = 0
		goto a
	}
	Wi = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[124])))
	Wj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(Wj)+72))
	if tL == 0 {
		goto km
	}
	Wk = m.T0[tL].(func(*base.Module, int32, int32) int32)(m, av, tK)
	a = m.M
	c6 = Wk
kn:
	if c6 != 0 {
		goto ko
	}
	c = b
	d = 295
	e = tJ
	f = av
	goto a
km:
	Wl = m.Env.PyObject_GetAttr(m, av, tK)
	a = m.M
	c6 = Wl
	goto kn
ko:
	tM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < tM {
		goto cu
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = tN
	if tN != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c6
	Wm = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Wn
	gf = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gf == 0 {
		c = b
		d = 295
		e = c6
		f = 0
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tO {
		goto cv
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = tP
	if tP != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cv:
	tQ = 0
	Wo = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[133])))
	Wq = m.Env.PyDict_SetItem(m, b, Wp, gf)
	a = m.M
	if Wq < tQ {
		c = b
		d = h
		e = tQ
		f = gf
		goto a
	}
	tR = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < tR {
		goto cw
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = tS
	if tS != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
cw:
	tT = 0
	Wr = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[123])))
	aw = Fn3691(m, Ws)
	a = m.M
	if aw == 0 {
		c = b
		d = 296
		e = tT
		f = 0
		goto a
	}
	Wt = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[124])))
	Wu = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	tV = *(*int32)(unsafe.Add(a, uint32(Wu)+72))
	if tV == 0 {
		goto kp
	}
	Wv = m.T0[tV].(func(*base.Module, int32, int32) int32)(m, aw, tU)
	a = m.M
	c7 = Wv
kq:
	if c7 != 0 {
		goto kr
	}
	c = b
	d = 296
	e = tT
	f = aw
	goto a
kp:
	Ww = m.Env.PyObject_GetAttr(m, aw, tU)
	a = m.M
	c7 = Ww
	goto kq
kr:
	tW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < tW {
		goto cx
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = tX
	if tX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c7
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Wy
	gg = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gg == 0 {
		c = b
		d = 296
		e = c7
		f = 0
		goto a
	}
	tY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < tY {
		goto cy
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = tZ
	if tZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
cy:
	t0 = 0
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[134])))
	WB = m.Env.PyDict_SetItem(m, b, WA, gg)
	a = m.M
	if WB < t0 {
		c = b
		d = h
		e = t0
		f = gg
		goto a
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < t1 {
		goto cz
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = t2
	if t2 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cz:
	t3 = 0
	WC = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[123])))
	ax = Fn3691(m, WD)
	a = m.M
	if ax == 0 {
		c = b
		d = 298
		e = t3
		f = 0
		goto a
	}
	WE = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[124])))
	WF = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(WF)+72))
	if t5 == 0 {
		goto ks
	}
	WG = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, ax, t4)
	a = m.M
	c8 = WG
kt:
	if c8 != 0 {
		goto ku
	}
	c = b
	d = 298
	e = t3
	f = ax
	goto a
ks:
	WH = m.Env.PyObject_GetAttr(m, ax, t4)
	a = m.M
	c8 = WH
	goto kt
ku:
	t6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < t6 {
		goto cA
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = t7
	if t7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c8
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = WJ
	gh = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gh == 0 {
		c = b
		d = 298
		e = c8
		f = 0
		goto a
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < t8 {
		goto cB
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = t9
	if t9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cB:
	ua = 0
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[135])))
	WM = m.Env.PyDict_SetItem(m, b, WL, gh)
	a = m.M
	if WM < ua {
		c = b
		d = h
		e = ua
		f = gh
		goto a
	}
	ub = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < ub {
		goto cC
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = uc
	if uc != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cC:
	ud = 0
	WN = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[123])))
	ay = Fn3691(m, WO)
	a = m.M
	if ay == 0 {
		c = b
		d = 299
		e = ud
		f = 0
		goto a
	}
	WP = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[124])))
	WQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(WQ)+72))
	if uf == 0 {
		goto kv
	}
	WR = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, ay, ue)
	a = m.M
	c9 = WR
kw:
	if c9 != 0 {
		goto kx
	}
	c = b
	d = 299
	e = ud
	f = ay
	goto a
kv:
	WS = m.Env.PyObject_GetAttr(m, ay, ue)
	a = m.M
	c9 = WS
	goto kw
kx:
	ug = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ug {
		goto cD
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = uh
	if uh != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c9
	WT = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = WU
	gi = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gi == 0 {
		c = b
		d = 299
		e = c9
		f = 0
		goto a
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ui {
		goto cE
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uj
	if uj != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cE:
	uk = 0
	WV = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[136])))
	WX = m.Env.PyDict_SetItem(m, b, WW, gi)
	a = m.M
	if WX < uk {
		c = b
		d = h
		e = uk
		f = gi
		goto a
	}
	ul = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ul {
		goto cF
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = um
	if um != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
cF:
	un = 0
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[123])))
	az = Fn3691(m, WZ)
	a = m.M
	if az == 0 {
		c = b
		d = 300
		e = un
		f = 0
		goto a
	}
	W0 = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[124])))
	W1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	up = *(*int32)(unsafe.Add(a, uint32(W1)+72))
	if up == 0 {
		goto ky
	}
	W2 = m.T0[up].(func(*base.Module, int32, int32) int32)(m, az, uo)
	a = m.M
	da = W2
kz:
	if da != 0 {
		goto kA
	}
	c = b
	d = 300
	e = un
	f = az
	goto a
ky:
	W3 = m.Env.PyObject_GetAttr(m, az, uo)
	a = m.M
	da = W3
	goto kz
kA:
	uq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uq {
		goto cG
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ur
	if ur != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = da
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = W5
	gj = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gj == 0 {
		c = b
		d = 300
		e = da
		f = 0
		goto a
	}
	us = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < us {
		goto cH
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ut
	if ut != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cH:
	uu = 0
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[137])))
	W8 = m.Env.PyDict_SetItem(m, b, W7, gj)
	a = m.M
	if W8 < uu {
		c = b
		d = h
		e = uu
		f = gj
		goto a
	}
	uv = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < uv {
		goto cI
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = uw
	if uw != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cI:
	ux = 0
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[123])))
	aA = Fn3691(m, Xa)
	a = m.M
	if aA == 0 {
		c = b
		d = 301
		e = ux
		f = 0
		goto a
	}
	Xb = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[124])))
	Xc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(Xc)+72))
	if uz == 0 {
		goto kB
	}
	Xd = m.T0[uz].(func(*base.Module, int32, int32) int32)(m, aA, uy)
	a = m.M
	db = Xd
kC:
	if db != 0 {
		goto kD
	}
	c = b
	d = 301
	e = ux
	f = aA
	goto a
kB:
	Xe = m.Env.PyObject_GetAttr(m, aA, uy)
	a = m.M
	db = Xe
	goto kC
kD:
	uA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < uA {
		goto cJ
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = uB
	if uB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = db
	Xf = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Xg
	gk = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gk == 0 {
		c = b
		d = 301
		e = db
		f = 0
		goto a
	}
	uC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < uC {
		goto cK
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = uD
	if uD != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cK:
	uE = 0
	Xh = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[138])))
	Xj = m.Env.PyDict_SetItem(m, b, Xi, gk)
	a = m.M
	if Xj < uE {
		c = b
		d = h
		e = uE
		f = gk
		goto a
	}
	uF = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < uF {
		goto cL
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = uG
	if uG != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cL:
	uH = 0
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[123])))
	aB = Fn3691(m, Xl)
	a = m.M
	if aB == 0 {
		c = b
		d = 302
		e = uH
		f = 0
		goto a
	}
	Xm = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[124])))
	Xn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Xn)+72))
	if uJ == 0 {
		goto kE
	}
	Xo = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, aB, uI)
	a = m.M
	dc = Xo
kF:
	if dc != 0 {
		goto kG
	}
	c = b
	d = 302
	e = uH
	f = aB
	goto a
kE:
	Xp = m.Env.PyObject_GetAttr(m, aB, uI)
	a = m.M
	dc = Xp
	goto kF
kG:
	uK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < uK {
		goto cM
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = uL
	if uL != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dc
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Xr
	gl = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gl == 0 {
		c = b
		d = 302
		e = dc
		f = 0
		goto a
	}
	uM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < uM {
		goto cN
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = uN
	if uN != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cN:
	uO = 0
	Xs = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[139])))
	Xu = m.Env.PyDict_SetItem(m, b, Xt, gl)
	a = m.M
	if Xu < uO {
		c = b
		d = h
		e = uO
		f = gl
		goto a
	}
	uP = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < uP {
		goto cO
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = uQ
	if uQ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
cO:
	uR = 0
	Xv = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[123])))
	aC = Fn3691(m, Xw)
	a = m.M
	if aC == 0 {
		c = b
		d = 303
		e = uR
		f = 0
		goto a
	}
	Xx = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[124])))
	Xy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(Xy)+72))
	if uT == 0 {
		goto kH
	}
	Xz = m.T0[uT].(func(*base.Module, int32, int32) int32)(m, aC, uS)
	a = m.M
	dd = Xz
kI:
	if dd != 0 {
		goto kJ
	}
	c = b
	d = 303
	e = uR
	f = aC
	goto a
kH:
	XA = m.Env.PyObject_GetAttr(m, aC, uS)
	a = m.M
	dd = XA
	goto kI
kJ:
	uU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < uU {
		goto cP
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = uV
	if uV != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dd
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = XC
	gm = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gm == 0 {
		c = b
		d = 303
		e = dd
		f = 0
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < uW {
		goto cQ
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = uX
	if uX != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cQ:
	uY = 0
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[140])))
	XF = m.Env.PyDict_SetItem(m, b, XE, gm)
	a = m.M
	if XF < uY {
		c = b
		d = h
		e = uY
		f = gm
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < uZ {
		goto cR
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = u0
	if u0 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cR:
	u1 = 0
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[123])))
	aD = Fn3691(m, XH)
	a = m.M
	if aD == 0 {
		c = b
		d = 304
		e = u1
		f = 0
		goto a
	}
	XI = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[124])))
	XJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(XJ)+72))
	if u3 == 0 {
		goto kK
	}
	XK = m.T0[u3].(func(*base.Module, int32, int32) int32)(m, aD, u2)
	a = m.M
	de = XK
kL:
	if de != 0 {
		goto kM
	}
	c = b
	d = 304
	e = u1
	f = aD
	goto a
kK:
	XL = m.Env.PyObject_GetAttr(m, aD, u2)
	a = m.M
	de = XL
	goto kL
kM:
	u4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < u4 {
		goto cS
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = u5
	if u5 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = de
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = XN
	gn = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gn == 0 {
		c = b
		d = 304
		e = de
		f = 0
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < u6 {
		goto cT
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = u7
	if u7 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cT:
	u8 = 0
	XO = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[141])))
	XQ = m.Env.PyDict_SetItem(m, b, XP, gn)
	a = m.M
	if XQ < u8 {
		c = b
		d = h
		e = u8
		f = gn
		goto a
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < u9 {
		goto cU
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = va
	if va != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cU:
	vb = 0
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[123])))
	aE = Fn3691(m, XS)
	a = m.M
	if aE == 0 {
		c = b
		d = 305
		e = vb
		f = 0
		goto a
	}
	XT = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[124])))
	XU = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	vd = *(*int32)(unsafe.Add(a, uint32(XU)+72))
	if vd == 0 {
		goto kN
	}
	XV = m.T0[vd].(func(*base.Module, int32, int32) int32)(m, aE, vc)
	a = m.M
	df = XV
kO:
	if df != 0 {
		goto kP
	}
	c = b
	d = 305
	e = vb
	f = aE
	goto a
kN:
	XW = m.Env.PyObject_GetAttr(m, aE, vc)
	a = m.M
	df = XW
	goto kO
kP:
	ve = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ve {
		goto cV
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = vf
	if vf != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = df
	XX = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(XX)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = XY
	gp = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gp == 0 {
		c = b
		d = 305
		e = df
		f = 0
		goto a
	}
	vg = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < vg {
		goto cW
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = vh
	if vh != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cW:
	vi = 0
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[142])))
	X1 = m.Env.PyDict_SetItem(m, b, X0, gp)
	a = m.M
	if X1 < vi {
		c = b
		d = h
		e = vi
		f = gp
		goto a
	}
	vj = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < vj {
		goto cX
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = vk
	if vk != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cX:
	vl = 0
	X2 = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[123])))
	aF = Fn3691(m, X3)
	a = m.M
	if aF == 0 {
		c = b
		d = 306
		e = vl
		f = 0
		goto a
	}
	X4 = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[124])))
	X5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(X5)+72))
	if vn == 0 {
		goto kQ
	}
	X6 = m.T0[vn].(func(*base.Module, int32, int32) int32)(m, aF, vm)
	a = m.M
	dg = X6
kR:
	if dg != 0 {
		goto kS
	}
	c = b
	d = 306
	e = vl
	f = aF
	goto a
kQ:
	X7 = m.Env.PyObject_GetAttr(m, aF, vm)
	a = m.M
	dg = X7
	goto kR
kS:
	vo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < vo {
		goto cY
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vp
	if vp != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dg
	X8 = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X9
	gq = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gq == 0 {
		c = b
		d = 306
		e = dg
		f = 0
		goto a
	}
	vq = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < vq {
		goto cZ
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = vr
	if vr != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cZ:
	vs = 0
	Ya = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[143])))
	Yc = m.Env.PyDict_SetItem(m, b, Yb, gq)
	a = m.M
	if Yc < vs {
		c = b
		d = h
		e = vs
		f = gq
		goto a
	}
	vt = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < vt {
		goto c0
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = vu
	if vu != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
c0:
	vv = 0
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[123])))
	aG = Fn3691(m, Ye)
	a = m.M
	if aG == 0 {
		c = b
		d = 307
		e = vv
		f = 0
		goto a
	}
	Yf = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[124])))
	Yg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vx = *(*int32)(unsafe.Add(a, uint32(Yg)+72))
	if vx == 0 {
		goto kT
	}
	Yh = m.T0[vx].(func(*base.Module, int32, int32) int32)(m, aG, vw)
	a = m.M
	dh = Yh
kU:
	if dh != 0 {
		goto kV
	}
	c = b
	d = 307
	e = vv
	f = aG
	goto a
kT:
	Yi = m.Env.PyObject_GetAttr(m, aG, vw)
	a = m.M
	dh = Yi
	goto kU
kV:
	vy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < vy {
		goto c1
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = vz
	if vz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dh
	Yj = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Yk
	gr = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gr == 0 {
		c = b
		d = 307
		e = dh
		f = 0
		goto a
	}
	vA = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < vA {
		goto c2
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = vB
	if vB != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
c2:
	vC = 0
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[144])))
	Yn = m.Env.PyDict_SetItem(m, b, Ym, gr)
	a = m.M
	if Yn < vC {
		c = b
		d = h
		e = vC
		f = gr
		goto a
	}
	vD = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < vD {
		goto c3
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = vE
	if vE != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
c3:
	vF = 0
	Yo = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[123])))
	aH = Fn3691(m, Yp)
	a = m.M
	if aH == 0 {
		c = b
		d = 308
		e = vF
		f = 0
		goto a
	}
	Yq = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[124])))
	Yr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(Yr)+72))
	if vH == 0 {
		goto kW
	}
	Ys = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, aH, vG)
	a = m.M
	di = Ys
kX:
	if di != 0 {
		goto kY
	}
	c = b
	d = 308
	e = vF
	f = aH
	goto a
kW:
	Yt = m.Env.PyObject_GetAttr(m, aH, vG)
	a = m.M
	di = Yt
	goto kX
kY:
	vI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < vI {
		goto c4
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = vJ
	if vJ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = di
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Yv
	gs = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gs == 0 {
		c = b
		d = 308
		e = di
		f = 0
		goto a
	}
	vK = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < vK {
		goto c5
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = vL
	if vL != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
c5:
	vM = 0
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[145])))
	Yy = m.Env.PyDict_SetItem(m, b, Yx, gs)
	a = m.M
	if Yy < vM {
		c = b
		d = h
		e = vM
		f = gs
		goto a
	}
	vN = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < vN {
		goto c6
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = vO
	if vO != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
c6:
	vP = 0
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[123])))
	aI = Fn3691(m, YA)
	a = m.M
	if aI == 0 {
		c = b
		d = 309
		e = vP
		f = 0
		goto a
	}
	YB = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[124])))
	YC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	vR = *(*int32)(unsafe.Add(a, uint32(YC)+72))
	if vR == 0 {
		goto kZ
	}
	YD = m.T0[vR].(func(*base.Module, int32, int32) int32)(m, aI, vQ)
	a = m.M
	dj = YD
k0:
	if dj != 0 {
		goto k1
	}
	c = b
	d = 309
	e = vP
	f = aI
	goto a
kZ:
	YE = m.Env.PyObject_GetAttr(m, aI, vQ)
	a = m.M
	dj = YE
	goto k0
k1:
	vS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < vS {
		goto c7
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = vT
	if vT != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dj
	YF = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = YG
	gt = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gt == 0 {
		c = b
		d = 309
		e = dj
		f = 0
		goto a
	}
	vU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < vU {
		goto c8
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = vV
	if vV != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
c8:
	vW = 0
	YH = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[146])))
	YJ = m.Env.PyDict_SetItem(m, b, YI, gt)
	a = m.M
	if !(vW <= YJ) {
		c = b
		d = h
		e = vW
		f = gt
		goto a
	}
	vX = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < vX {
		goto c9
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = vY
	if vY != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
c9:
	vZ = 0
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[123])))
	aJ = Fn3691(m, YL)
	a = m.M
	if aJ == 0 {
		c = b
		d = 310
		e = vZ
		f = 0
		goto a
	}
	YM = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[124])))
	YN = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	v1 = *(*int32)(unsafe.Add(a, uint32(YN)+72))
	if v1 == 0 {
		goto k2
	}
	YO = m.T0[v1].(func(*base.Module, int32, int32) int32)(m, aJ, v0)
	a = m.M
	dk = YO
k3:
	if dk != 0 {
		goto k4
	}
	c = b
	d = 310
	e = vZ
	f = aJ
	goto a
k2:
	YP = m.Env.PyObject_GetAttr(m, aJ, v0)
	a = m.M
	dk = YP
	goto k3
k4:
	v2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < v2 {
		goto da
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = v3
	if v3 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dk
	YQ = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = YR
	gu = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gu == 0 {
		c = b
		d = 310
		e = dk
		f = 0
		goto a
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < v4 {
		goto db
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = v5
	if v5 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
db:
	v6 = 0
	YS = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[147])))
	YU = m.Env.PyDict_SetItem(m, b, YT, gu)
	a = m.M
	if !(v6 <= YU) {
		c = b
		d = h
		e = v6
		f = gu
		goto a
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < v7 {
		goto dc
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = v8
	if v8 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
dc:
	v9 = 0
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[123])))
	aK = Fn3691(m, YW)
	a = m.M
	if aK == 0 {
		c = b
		d = 311
		e = v9
		f = 0
		goto a
	}
	YX = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[124])))
	YY = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(YY)+72))
	if wb == 0 {
		goto k5
	}
	YZ = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, aK, wa)
	a = m.M
	dl = YZ
k6:
	if dl != 0 {
		goto k7
	}
	c = b
	d = 311
	e = v9
	f = aK
	goto a
k5:
	Y0 = m.Env.PyObject_GetAttr(m, aK, wa)
	a = m.M
	dl = Y0
	goto k6
k7:
	wc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wc {
		goto dd
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = wd
	if wd != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dl
	Y1 = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Y2
	gv = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gv == 0 {
		c = b
		d = 311
		e = dl
		f = 0
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < we {
		goto de
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = wf
	if wf != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
de:
	wg = 0
	Y3 = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[148])))
	Y5 = m.Env.PyDict_SetItem(m, b, Y4, gv)
	a = m.M
	if !(wg <= Y5) {
		c = b
		d = h
		e = wg
		f = gv
		goto a
	}
	wh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < wh {
		goto df
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = wi
	if wi != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
df:
	wj = 0
	Y6 = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[123])))
	aL = Fn3691(m, Y7)
	a = m.M
	if aL == 0 {
		c = b
		d = 312
		e = wj
		f = 0
		goto a
	}
	Y8 = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[124])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(Y9)+72))
	if wl == 0 {
		goto k8
	}
	Za = m.T0[wl].(func(*base.Module, int32, int32) int32)(m, aL, wk)
	a = m.M
	dm = Za
k9:
	if dm != 0 {
		goto la
	}
	c = b
	d = 312
	e = wj
	f = aL
	goto a
k8:
	Zb = m.Env.PyObject_GetAttr(m, aL, wk)
	a = m.M
	dm = Zb
	goto k9
la:
	wm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < wm {
		goto dg
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = wn
	if wn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dm
	Zc = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Zd
	gw = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gw == 0 {
		c = b
		d = 312
		e = dm
		f = 0
		goto a
	}
	wo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < wo {
		goto dh
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = wp
	if wp != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
dh:
	wq = 0
	Ze = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[149])))
	Zg = m.Env.PyDict_SetItem(m, b, Zf, gw)
	a = m.M
	if !(wq <= Zg) {
		c = b
		d = h
		e = wq
		f = gw
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < wr {
		goto di
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ws
	if ws != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
di:
	wt = 0
	Zh = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[123])))
	aM = Fn3691(m, Zi)
	a = m.M
	if aM == 0 {
		c = b
		d = 313
		e = wt
		f = 0
		goto a
	}
	Zj = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[124])))
	Zk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(Zk)+72))
	if wv == 0 {
		goto lb
	}
	Zl = m.T0[wv].(func(*base.Module, int32, int32) int32)(m, aM, wu)
	a = m.M
	dn = Zl
lc:
	if dn != 0 {
		goto ld
	}
	c = b
	d = 313
	e = wt
	f = aM
	goto a
lb:
	Zm = m.Env.PyObject_GetAttr(m, aM, wu)
	a = m.M
	dn = Zm
	goto lc
ld:
	ww = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ww {
		goto dj
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wx
	if wx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dn
	Zn = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Zo
	gx = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gx == 0 {
		c = b
		d = 313
		e = dn
		f = 0
		goto a
	}
	wy = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < wy {
		goto dk
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = wz
	if wz != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dk:
	wA = 0
	Zp = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[150])))
	Zr = m.Env.PyDict_SetItem(m, b, Zq, gx)
	a = m.M
	if !(wA <= Zr) {
		c = b
		d = h
		e = wA
		f = gx
		goto a
	}
	wB = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < wB {
		goto dl
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = wC
	if wC != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
dl:
	wD = 0
	Zs = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[123])))
	aN = Fn3691(m, Zt)
	a = m.M
	if aN == 0 {
		c = b
		d = 314
		e = wD
		f = 0
		goto a
	}
	Zu = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[124])))
	Zv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(Zv)+72))
	if wF == 0 {
		goto le
	}
	Zw = m.T0[wF].(func(*base.Module, int32, int32) int32)(m, aN, wE)
	a = m.M
	do = Zw
lf:
	if do != 0 {
		goto lg
	}
	c = b
	d = 314
	e = wD
	f = aN
	goto a
le:
	Zx = m.Env.PyObject_GetAttr(m, aN, wE)
	a = m.M
	do = Zx
	goto lf
lg:
	wG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < wG {
		goto dm
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = wH
	if wH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = do
	Zy = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Zz
	gy = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gy == 0 {
		c = b
		d = 314
		e = do
		f = 0
		goto a
	}
	wI = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < wI {
		goto dn
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = wJ
	if wJ != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dn:
	wK = 0
	ZA = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[151])))
	ZC = m.Env.PyDict_SetItem(m, b, ZB, gy)
	a = m.M
	if !(wK <= ZC) {
		c = b
		d = h
		e = wK
		f = gy
		goto a
	}
	wL = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < wL {
		goto do
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = wM
	if wM != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
do:
	wN = 0
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[123])))
	aO = Fn3691(m, ZE)
	a = m.M
	if aO == 0 {
		c = b
		d = 315
		e = wN
		f = 0
		goto a
	}
	ZF = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[124])))
	ZG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(ZG)+72))
	if wP == 0 {
		goto lh
	}
	ZH = m.T0[wP].(func(*base.Module, int32, int32) int32)(m, aO, wO)
	a = m.M
	dp = ZH
li:
	if dp != 0 {
		goto lj
	}
	c = b
	d = 315
	e = wN
	f = aO
	goto a
lh:
	ZI = m.Env.PyObject_GetAttr(m, aO, wO)
	a = m.M
	dp = ZI
	goto li
lj:
	wQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < wQ {
		goto dp
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = wR
	if wR != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dp
	ZJ = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ZK
	gz = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gz == 0 {
		c = b
		d = 315
		e = dp
		f = 0
		goto a
	}
	wS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < wS {
		goto dq
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = wT
	if wT != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
dq:
	wU = 0
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[152])))
	ZN = m.Env.PyDict_SetItem(m, b, ZM, gz)
	a = m.M
	if !(wU <= ZN) {
		c = b
		d = h
		e = wU
		f = gz
		goto a
	}
	wV = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < wV {
		goto dr
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = wW
	if wW != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
dr:
	wX = 0
	ZO = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[123])))
	aP = Fn3691(m, ZP)
	a = m.M
	if aP == 0 {
		c = b
		d = 316
		e = wX
		f = 0
		goto a
	}
	ZQ = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[124])))
	ZR = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(ZR)+72))
	if wZ == 0 {
		goto lk
	}
	ZS = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, aP, wY)
	a = m.M
	dq = ZS
ll:
	if dq != 0 {
		goto lm
	}
	c = b
	d = 316
	e = wX
	f = aP
	goto a
lk:
	ZT = m.Env.PyObject_GetAttr(m, aP, wY)
	a = m.M
	dq = ZT
	goto ll
lm:
	w0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < w0 {
		goto ds
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = w1
	if w1 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dq
	ZU = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ZV
	gA = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gA == 0 {
		c = b
		d = 316
		e = dq
		f = 0
		goto a
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < w2 {
		goto dt
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = w3
	if w3 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
dt:
	w4 = 0
	ZW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[153])))
	ZY = m.Env.PyDict_SetItem(m, b, ZX, gA)
	a = m.M
	if !(w4 <= ZY) {
		c = b
		d = h
		e = w4
		f = gA
		goto a
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < w5 {
		goto du
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = w6
	if w6 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
du:
	w7 = 0
	ZZ = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[123])))
	aQ = Fn3691(m, Z0)
	a = m.M
	if aQ == 0 {
		c = b
		d = 317
		e = w7
		f = 0
		goto a
	}
	Z1 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[124])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(Z2)+72))
	if w9 == 0 {
		goto ln
	}
	Z3 = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, aQ, w8)
	a = m.M
	dr = Z3
lo:
	if dr != 0 {
		goto lp
	}
	c = b
	d = 317
	e = w7
	f = aQ
	goto a
ln:
	Z4 = m.Env.PyObject_GetAttr(m, aQ, w8)
	a = m.M
	dr = Z4
	goto lo
lp:
	xa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < xa {
		goto dv
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = xb
	if xb != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dr
	Z5 = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Z6
	gB = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gB == 0 {
		c = b
		d = 317
		e = dr
		f = 0
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < xc {
		goto dw
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = xd
	if xd != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dw:
	xe = 0
	Z7 = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[154])))
	Z9 = m.Env.PyDict_SetItem(m, b, Z8, gB)
	a = m.M
	if !(xe <= Z9) {
		c = b
		d = h
		e = xe
		f = gB
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < xf {
		goto dx
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = xg
	if xg != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
dx:
	xh = 0
	aaa = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[123])))
	aR = Fn3691(m, aab)
	a = m.M
	if aR == 0 {
		c = b
		d = 318
		e = xh
		f = 0
		goto a
	}
	aac = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[124])))
	aad = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(aad)+72))
	if xj == 0 {
		goto lq
	}
	aae = m.T0[xj].(func(*base.Module, int32, int32) int32)(m, aR, xi)
	a = m.M
	ds = aae
lr:
	if ds != 0 {
		goto ls
	}
	c = b
	d = 318
	e = xh
	f = aR
	goto a
lq:
	aaf = m.Env.PyObject_GetAttr(m, aR, xi)
	a = m.M
	ds = aaf
	goto lr
ls:
	xk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < xk {
		goto dy
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = xl
	if xl != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ds
	aag = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aah
	gC = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gC == 0 {
		c = b
		d = 318
		e = ds
		f = 0
		goto a
	}
	xm = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < xm {
		goto dz
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = xn
	if xn != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dz:
	xo = 0
	aai = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[155])))
	aak = m.Env.PyDict_SetItem(m, b, aaj, gC)
	a = m.M
	if !(xo <= aak) {
		c = b
		d = h
		e = xo
		f = gC
		goto a
	}
	xp = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < xp {
		goto dA
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = xq
	if xq != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
dA:
	xr = 0
	aal = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[123])))
	aS = Fn3691(m, aam)
	a = m.M
	if aS == 0 {
		c = b
		d = 319
		e = xr
		f = 0
		goto a
	}
	aan = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[124])))
	aao = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	xt = *(*int32)(unsafe.Add(a, uint32(aao)+72))
	if xt == 0 {
		goto lt
	}
	aap = m.T0[xt].(func(*base.Module, int32, int32) int32)(m, aS, xs)
	a = m.M
	dt = aap
lu:
	if dt != 0 {
		goto lv
	}
	c = b
	d = 319
	e = xr
	f = aS
	goto a
lt:
	aaq = m.Env.PyObject_GetAttr(m, aS, xs)
	a = m.M
	dt = aaq
	goto lu
lv:
	xu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < xu {
		goto dB
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = xv
	if xv != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dt
	aar = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aas
	gD = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gD == 0 {
		c = b
		d = 319
		e = dt
		f = 0
		goto a
	}
	xw = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < xw {
		goto dC
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = xx
	if xx != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
dC:
	xy = 0
	aat = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[156])))
	aav = m.Env.PyDict_SetItem(m, b, aau, gD)
	a = m.M
	if !(xy <= aav) {
		c = b
		d = h
		e = xy
		f = gD
		goto a
	}
	xz = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < xz {
		goto dD
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = xA
	if xA != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
dD:
	xB = 0
	aaw = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[123])))
	aT = Fn3691(m, aax)
	a = m.M
	if aT == 0 {
		c = b
		d = 320
		e = xB
		f = 0
		goto a
	}
	aay = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[124])))
	aaz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(aaz)+72))
	if xD == 0 {
		goto lw
	}
	aaA = m.T0[xD].(func(*base.Module, int32, int32) int32)(m, aT, xC)
	a = m.M
	du = aaA
lx:
	if du != 0 {
		goto ly
	}
	c = b
	d = 320
	e = xB
	f = aT
	goto a
lw:
	aaB = m.Env.PyObject_GetAttr(m, aT, xC)
	a = m.M
	du = aaB
	goto lx
ly:
	xE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xE {
		goto dE
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xF
	if xF != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dE:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = du
	aaC = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aaD
	gE = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gE == 0 {
		c = b
		d = 320
		e = du
		f = 0
		goto a
	}
	xG = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < xG {
		goto dF
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = xH
	if xH != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dF:
	xI = 0
	aaE = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[157])))
	aaG = m.Env.PyDict_SetItem(m, b, aaF, gE)
	a = m.M
	if !(xI <= aaG) {
		c = b
		d = h
		e = xI
		f = gE
		goto a
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < xJ {
		goto dG
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = xK
	if xK != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
dG:
	xL = 0
	aaH = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[123])))
	aU = Fn3691(m, aaI)
	a = m.M
	if aU == 0 {
		c = b
		d = 321
		e = xL
		f = 0
		goto a
	}
	aaJ = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[124])))
	aaK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(aaK)+72))
	if xN == 0 {
		goto lz
	}
	aaL = m.T0[xN].(func(*base.Module, int32, int32) int32)(m, aU, xM)
	a = m.M
	dv = aaL
lA:
	if dv != 0 {
		goto lB
	}
	c = b
	d = 321
	e = xL
	f = aU
	goto a
lz:
	aaM = m.Env.PyObject_GetAttr(m, aU, xM)
	a = m.M
	dv = aaM
	goto lA
lB:
	xO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < xO {
		goto dH
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = xP
	if xP != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dv
	aaN = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aaO
	gF = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gF == 0 {
		c = b
		d = 321
		e = dv
		f = 0
		goto a
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < xQ {
		goto dI
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = xR
	if xR != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dI:
	xS = 0
	aaP = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[158])))
	aaR = m.Env.PyDict_SetItem(m, b, aaQ, gF)
	a = m.M
	if !(xS <= aaR) {
		c = b
		d = h
		e = xS
		f = gF
		goto a
	}
	xT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < xT {
		goto dJ
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = xU
	if xU != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
dJ:
	xV = 0
	aaS = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[123])))
	aV = Fn3691(m, aaT)
	a = m.M
	if aV == 0 {
		c = b
		d = 322
		e = xV
		f = 0
		goto a
	}
	aaU = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[124])))
	aaV = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(aaV)+72))
	if xX == 0 {
		goto lC
	}
	aaW = m.T0[xX].(func(*base.Module, int32, int32) int32)(m, aV, xW)
	a = m.M
	dw = aaW
lD:
	if dw != 0 {
		goto lE
	}
	c = b
	d = 322
	e = xV
	f = aV
	goto a
lC:
	aaX = m.Env.PyObject_GetAttr(m, aV, xW)
	a = m.M
	dw = aaX
	goto lD
lE:
	xY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < xY {
		goto dK
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = xZ
	if xZ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dw
	aaY = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aaZ
	gG = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gG == 0 {
		c = b
		d = 322
		e = dw
		f = 0
		goto a
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < x0 {
		goto dL
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = x1
	if x1 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dL:
	x2 = 0
	aa0 = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[159])))
	aa2 = m.Env.PyDict_SetItem(m, b, aa1, gG)
	a = m.M
	if !(x2 <= aa2) {
		c = b
		d = h
		e = x2
		f = gG
		goto a
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < x3 {
		goto dM
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = x4
	if x4 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
dM:
	x5 = 0
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[123])))
	aW = Fn3691(m, aa4)
	a = m.M
	if aW == 0 {
		c = b
		d = 324
		e = x5
		f = 0
		goto a
	}
	aa5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[124])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(aa6)+72))
	if x7 == 0 {
		goto lF
	}
	aa7 = m.T0[x7].(func(*base.Module, int32, int32) int32)(m, aW, x6)
	a = m.M
	dx = aa7
lG:
	if dx != 0 {
		goto lH
	}
	c = b
	d = 324
	e = x5
	f = aW
	goto a
lF:
	aa8 = m.Env.PyObject_GetAttr(m, aW, x6)
	a = m.M
	dx = aa8
	goto lG
lH:
	x8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < x8 {
		goto dN
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = x9
	if x9 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dx
	aa9 = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aba
	gH = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gH == 0 {
		c = b
		d = 324
		e = dx
		f = 0
		goto a
	}
	ya = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ya {
		goto dO
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = yb
	if yb != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dO:
	yc = 0
	abb = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[117])))
	abd = m.Env.PyDict_SetItem(m, b, abc, gH)
	a = m.M
	if !(yc <= abd) {
		c = b
		d = h
		e = yc
		f = gH
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < yd {
		goto dP
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = ye
	if ye != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
dP:
	yf = 0
	abe = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[123])))
	aX = Fn3691(m, abf)
	a = m.M
	if aX == 0 {
		c = b
		d = 326
		e = yf
		f = 0
		goto a
	}
	abg = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[124])))
	abh = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	yh = *(*int32)(unsafe.Add(a, uint32(abh)+72))
	if yh == 0 {
		goto lI
	}
	abi = m.T0[yh].(func(*base.Module, int32, int32) int32)(m, aX, yg)
	a = m.M
	dy = abi
lJ:
	if dy != 0 {
		goto lK
	}
	c = b
	d = 326
	e = yf
	f = aX
	goto a
lI:
	abj = m.Env.PyObject_GetAttr(m, aX, yg)
	a = m.M
	dy = abj
	goto lJ
lK:
	yi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < yi {
		goto dQ
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = yj
	if yj != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dQ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dy
	abk = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abl
	gI = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gI == 0 {
		c = b
		d = 326
		e = dy
		f = 0
		goto a
	}
	yk = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < yk {
		goto dR
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = yl
	if yl != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dR:
	ym = 0
	abm = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[160])))
	abo = m.Env.PyDict_SetItem(m, b, abn, gI)
	a = m.M
	if !(ym <= abo) {
		c = b
		d = h
		e = ym
		f = gI
		goto a
	}
	yn = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < yn {
		goto dS
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = yo
	if yo != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
dS:
	yp = 0
	abp = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[123])))
	aY = Fn3691(m, abq)
	a = m.M
	if aY == 0 {
		c = b
		d = 327
		e = yp
		f = 0
		goto a
	}
	abr = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[124])))
	abs = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(abs)+72))
	if yr == 0 {
		goto lL
	}
	abt = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, aY, yq)
	a = m.M
	dz = abt
lM:
	if dz != 0 {
		goto lN
	}
	c = b
	d = 327
	e = yp
	f = aY
	goto a
lL:
	abu = m.Env.PyObject_GetAttr(m, aY, yq)
	a = m.M
	dz = abu
	goto lM
lN:
	ys = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ys {
		goto dT
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = yt
	if yt != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dz
	abv = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abw
	gJ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gJ == 0 {
		c = b
		d = 327
		e = dz
		f = 0
		goto a
	}
	yu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < yu {
		goto dU
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = yv
	if yv != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dU:
	yw = 0
	abx = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[161])))
	abz = m.Env.PyDict_SetItem(m, b, aby, gJ)
	a = m.M
	if !(yw <= abz) {
		c = b
		d = h
		e = yw
		f = gJ
		goto a
	}
	yx = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < yx {
		goto dV
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = yy
	if yy != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
dV:
	yz = 0
	abA = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[123])))
	aZ = Fn3691(m, abB)
	a = m.M
	if aZ == 0 {
		c = b
		d = 328
		e = yz
		f = 0
		goto a
	}
	abC = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[124])))
	abD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yB = *(*int32)(unsafe.Add(a, uint32(abD)+72))
	if yB == 0 {
		goto lO
	}
	abE = m.T0[yB].(func(*base.Module, int32, int32) int32)(m, aZ, yA)
	a = m.M
	dA = abE
lP:
	if dA != 0 {
		goto lQ
	}
	c = b
	d = 328
	e = yz
	f = aZ
	goto a
lO:
	abF = m.Env.PyObject_GetAttr(m, aZ, yA)
	a = m.M
	dA = abF
	goto lP
lQ:
	yC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < yC {
		goto dW
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = yD
	if yD != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dA
	abG = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abH
	gK = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gK == 0 {
		c = b
		d = 328
		e = dA
		f = 0
		goto a
	}
	yE = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < yE {
		goto dX
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = yF
	if yF != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dX:
	yG = 0
	abI = m.G1
	abJ = *(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[162])))
	abK = m.Env.PyDict_SetItem(m, b, abJ, gK)
	a = m.M
	if !(yG <= abK) {
		c = b
		d = h
		e = yG
		f = gK
		goto a
	}
	yH = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < yH {
		goto dY
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = yI
	if yI != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
dY:
	yJ = 0
	abL = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(abL)+uint32(_consts[123])))
	a0 = Fn3691(m, abM)
	a = m.M
	if a0 == 0 {
		c = b
		d = 329
		e = yJ
		f = 0
		goto a
	}
	abN = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[124])))
	abO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	yL = *(*int32)(unsafe.Add(a, uint32(abO)+72))
	if yL == 0 {
		goto lR
	}
	abP = m.T0[yL].(func(*base.Module, int32, int32) int32)(m, a0, yK)
	a = m.M
	dB = abP
lS:
	if dB != 0 {
		goto lT
	}
	c = b
	d = 329
	e = yJ
	f = a0
	goto a
lR:
	abQ = m.Env.PyObject_GetAttr(m, a0, yK)
	a = m.M
	dB = abQ
	goto lS
lT:
	yM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < yM {
		goto dZ
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = yN
	if yN != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dB
	abR = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(abR)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abS
	gL = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gL == 0 {
		c = b
		d = 329
		e = dB
		f = 0
		goto a
	}
	yO = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < yO {
		goto d0
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = yP
	if yP != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d0:
	yQ = 0
	abT = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[163])))
	abV = m.Env.PyDict_SetItem(m, b, abU, gL)
	a = m.M
	if !(yQ <= abV) {
		c = b
		d = h
		e = yQ
		f = gL
		goto a
	}
	yR = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < yR {
		goto d1
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = yS
	if yS != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
d1:
	yT = 0
	abW = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[123])))
	a1 = Fn3691(m, abX)
	a = m.M
	if a1 == 0 {
		c = b
		d = 330
		e = yT
		f = 0
		goto a
	}
	abY = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[124])))
	abZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	yV = *(*int32)(unsafe.Add(a, uint32(abZ)+72))
	if yV == 0 {
		goto lU
	}
	ab0 = m.T0[yV].(func(*base.Module, int32, int32) int32)(m, a1, yU)
	a = m.M
	dC = ab0
lV:
	if dC != 0 {
		goto lW
	}
	c = b
	d = 330
	e = yT
	f = a1
	goto a
lU:
	ab1 = m.Env.PyObject_GetAttr(m, a1, yU)
	a = m.M
	dC = ab1
	goto lV
lW:
	yW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < yW {
		goto d2
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = yX
	if yX != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dC
	ab2 = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(ab2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ab3
	gM = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gM == 0 {
		c = b
		d = 330
		e = dC
		f = 0
		goto a
	}
	yY = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < yY {
		goto d3
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = yZ
	if yZ != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
d3:
	y0 = 0
	ab4 = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[164])))
	ab6 = m.Env.PyDict_SetItem(m, b, ab5, gM)
	a = m.M
	if !(y0 <= ab6) {
		c = b
		d = h
		e = y0
		f = gM
		goto a
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < y1 {
		goto d4
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = y2
	if y2 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
d4:
	y3 = 0
	ab7 = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[123])))
	a2 = Fn3691(m, ab8)
	a = m.M
	if a2 == 0 {
		c = b
		d = 331
		e = y3
		f = 0
		goto a
	}
	ab9 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[124])))
	aca = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(aca)+72))
	if y5 == 0 {
		goto lX
	}
	acb = m.T0[y5].(func(*base.Module, int32, int32) int32)(m, a2, y4)
	a = m.M
	dD = acb
lY:
	if dD != 0 {
		goto lZ
	}
	c = b
	d = 331
	e = y3
	f = a2
	goto a
lX:
	acc = m.Env.PyObject_GetAttr(m, a2, y4)
	a = m.M
	dD = acc
	goto lY
lZ:
	y6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < y6 {
		goto d5
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = y7
	if y7 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dD
	acd = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ace
	gN = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gN == 0 {
		c = b
		d = 331
		e = dD
		f = 0
		goto a
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < y8 {
		goto d6
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = y9
	if y9 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
d6:
	za = 0
	acf = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[165])))
	ach = m.Env.PyDict_SetItem(m, b, acg, gN)
	a = m.M
	if !(za <= ach) {
		c = b
		d = h
		e = za
		f = gN
		goto a
	}
	zb = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < zb {
		goto d7
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = zc
	if zc != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
d7:
	zd = 0
	aci = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[123])))
	a3 = Fn3691(m, acj)
	a = m.M
	if a3 == 0 {
		c = b
		d = 332
		e = zd
		f = 0
		goto a
	}
	ack = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[124])))
	acl = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	zf = *(*int32)(unsafe.Add(a, uint32(acl)+72))
	if zf == 0 {
		goto l0
	}
	acm = m.T0[zf].(func(*base.Module, int32, int32) int32)(m, a3, ze)
	a = m.M
	dE = acm
l1:
	if dE != 0 {
		goto l2
	}
	c = b
	d = 332
	e = zd
	f = a3
	goto a
l0:
	acn = m.Env.PyObject_GetAttr(m, a3, ze)
	a = m.M
	dE = acn
	goto l1
l2:
	zg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < zg {
		goto d8
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = zh
	if zh != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dE
	aco = m.G1
	acp = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acp
	gO = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gO == 0 {
		c = b
		d = 332
		e = dE
		f = 0
		goto a
	}
	zi = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < zi {
		goto d9
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = zj
	if zj != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
d9:
	zk = 0
	acq = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[166])))
	acs = m.Env.PyDict_SetItem(m, b, acr, gO)
	a = m.M
	if !(zk <= acs) {
		c = b
		d = h
		e = zk
		f = gO
		goto a
	}
	zl = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < zl {
		goto ea
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = zm
	if zm != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ea:
	zn = 0
	act = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[123])))
	a4 = Fn3691(m, acu)
	a = m.M
	if a4 == 0 {
		c = b
		d = 333
		e = zn
		f = 0
		goto a
	}
	acv = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[124])))
	acw = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(acw)+72))
	if zp == 0 {
		goto l3
	}
	acx = m.T0[zp].(func(*base.Module, int32, int32) int32)(m, a4, zo)
	a = m.M
	dF = acx
l4:
	if dF != 0 {
		goto l5
	}
	c = b
	d = 333
	e = zn
	f = a4
	goto a
l3:
	acy = m.Env.PyObject_GetAttr(m, a4, zo)
	a = m.M
	dF = acy
	goto l4
l5:
	zq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < zq {
		goto eb
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = zr
	if zr != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dF
	acz = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(acz)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acA
	gP = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gP == 0 {
		c = b
		d = 333
		e = dF
		f = 0
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < zs {
		goto ec
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = zt
	if zt != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
ec:
	zu = 0
	acB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[167])))
	acD = m.Env.PyDict_SetItem(m, b, acC, gP)
	a = m.M
	if !(zu <= acD) {
		c = b
		d = h
		e = zu
		f = gP
		goto a
	}
	zv = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < zv {
		goto ed
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = zw
	if zw != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
ed:
	zx = 0
	acE = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[123])))
	a5 = Fn3691(m, acF)
	a = m.M
	if a5 == 0 {
		c = b
		d = 334
		e = zx
		f = 0
		goto a
	}
	acG = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[124])))
	acH = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zz = *(*int32)(unsafe.Add(a, uint32(acH)+72))
	if zz == 0 {
		goto l6
	}
	acI = m.T0[zz].(func(*base.Module, int32, int32) int32)(m, a5, zy)
	a = m.M
	dG = acI
l7:
	if dG != 0 {
		goto l8
	}
	c = b
	d = 334
	e = zx
	f = a5
	goto a
l6:
	acJ = m.Env.PyObject_GetAttr(m, a5, zy)
	a = m.M
	dG = acJ
	goto l7
l8:
	zA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < zA {
		goto ee
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = zB
	if zB != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dG
	acK = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(acK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acL
	gQ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gQ == 0 {
		c = b
		d = 334
		e = dG
		f = 0
		goto a
	}
	zC = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < zC {
		goto ef
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = zD
	if zD != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
ef:
	zE = 0
	acM = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[168])))
	acO = m.Env.PyDict_SetItem(m, b, acN, gQ)
	a = m.M
	if !(zE <= acO) {
		c = b
		d = h
		e = zE
		f = gQ
		goto a
	}
	zF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < zF {
		goto eg
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = zG
	if zG != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
eg:
	zH = 0
	acP = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[123])))
	a6 = Fn3691(m, acQ)
	a = m.M
	if a6 == 0 {
		c = b
		d = 335
		e = zH
		f = 0
		goto a
	}
	acR = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(acR)+uint32(_consts[124])))
	acS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	zJ = *(*int32)(unsafe.Add(a, uint32(acS)+72))
	if zJ == 0 {
		goto l9
	}
	acT = m.T0[zJ].(func(*base.Module, int32, int32) int32)(m, a6, zI)
	a = m.M
	dH = acT
ma:
	if dH != 0 {
		goto mb
	}
	c = b
	d = 335
	e = zH
	f = a6
	goto a
l9:
	acU = m.Env.PyObject_GetAttr(m, a6, zI)
	a = m.M
	dH = acU
	goto ma
mb:
	zK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < zK {
		goto eh
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = zL
	if zL != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
eh:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dH
	acV = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(acV)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acW
	gR = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gR == 0 {
		c = b
		d = 335
		e = dH
		f = 0
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < zM {
		goto ei
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = zN
	if zN != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ei:
	zO = 0
	acX = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[169])))
	acZ = m.Env.PyDict_SetItem(m, b, acY, gR)
	a = m.M
	if !(zO <= acZ) {
		c = b
		d = h
		e = zO
		f = gR
		goto a
	}
	zP = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < zP {
		goto ej
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = zQ
	if zQ != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
ej:
	zR = 0
	ac0 = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[123])))
	a7 = Fn3691(m, ac1)
	a = m.M
	if a7 == 0 {
		c = b
		d = 336
		e = zR
		f = 0
		goto a
	}
	ac2 = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[124])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	zT = *(*int32)(unsafe.Add(a, uint32(ac3)+72))
	if zT == 0 {
		goto mc
	}
	ac4 = m.T0[zT].(func(*base.Module, int32, int32) int32)(m, a7, zS)
	a = m.M
	dI = ac4
md:
	if dI != 0 {
		goto me
	}
	c = b
	d = 336
	e = zR
	f = a7
	goto a
mc:
	ac5 = m.Env.PyObject_GetAttr(m, a7, zS)
	a = m.M
	dI = ac5
	goto md
me:
	zU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < zU {
		goto ek
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = zV
	if zV != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dI
	ac6 = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ac7
	gS = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gS == 0 {
		c = b
		d = 336
		e = dI
		f = 0
		goto a
	}
	zW = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < zW {
		goto el
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = zX
	if zX != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
el:
	zY = 0
	ac8 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[170])))
	ada = m.Env.PyDict_SetItem(m, b, ac9, gS)
	a = m.M
	if !(zY <= ada) {
		c = b
		d = h
		e = zY
		f = gS
		goto a
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < zZ {
		goto em
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = z0
	if z0 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
em:
	z1 = 0
	adb = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[123])))
	a8 = Fn3691(m, adc)
	a = m.M
	if a8 == 0 {
		c = b
		d = 337
		e = z1
		f = 0
		goto a
	}
	add = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[124])))
	ade = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(ade)+72))
	if z3 == 0 {
		goto mf
	}
	adf = m.T0[z3].(func(*base.Module, int32, int32) int32)(m, a8, z2)
	a = m.M
	dJ = adf
mg:
	if dJ != 0 {
		goto mh
	}
	c = b
	d = 337
	e = z1
	f = a8
	goto a
mf:
	adg = m.Env.PyObject_GetAttr(m, a8, z2)
	a = m.M
	dJ = adg
	goto mg
mh:
	z4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < z4 {
		goto en
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = z5
	if z5 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dJ
	adh = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adi
	gT = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gT == 0 {
		c = b
		d = 337
		e = dJ
		f = 0
		goto a
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < z6 {
		goto eo
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = z7
	if z7 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
eo:
	z8 = 0
	adj = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[171])))
	adl = m.Env.PyDict_SetItem(m, b, adk, gT)
	a = m.M
	if !(z8 <= adl) {
		c = b
		d = h
		e = z8
		f = gT
		goto a
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < z9 {
		goto ep
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = Aa
	if Aa != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
ep:
	Ab = 0
	adm = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[123])))
	a9 = Fn3691(m, adn)
	a = m.M
	if a9 == 0 {
		c = b
		d = 338
		e = Ab
		f = 0
		goto a
	}
	ado = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[124])))
	adp = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Ad = *(*int32)(unsafe.Add(a, uint32(adp)+72))
	if Ad == 0 {
		goto mi
	}
	adq = m.T0[Ad].(func(*base.Module, int32, int32) int32)(m, a9, Ac)
	a = m.M
	dK = adq
mj:
	if dK != 0 {
		goto mk
	}
	c = b
	d = 338
	e = Ab
	f = a9
	goto a
mi:
	adr = m.Env.PyObject_GetAttr(m, a9, Ac)
	a = m.M
	dK = adr
	goto mj
mk:
	Ae = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Ae {
		goto eq
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Af
	if Af != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dK
	ads = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adt
	gU = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gU == 0 {
		c = b
		d = 338
		e = dK
		f = 0
		goto a
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Ag {
		goto er
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Ah
	if Ah != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
er:
	Ai = 0
	adu = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[172])))
	adw = m.Env.PyDict_SetItem(m, b, adv, gU)
	a = m.M
	if !(Ai <= adw) {
		c = b
		d = h
		e = Ai
		f = gU
		goto a
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Aj {
		goto es
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Ak
	if Ak != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
es:
	Al = 0
	adx = m.G1
	ady = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[123])))
	ba = Fn3691(m, ady)
	a = m.M
	if ba == 0 {
		c = b
		d = 339
		e = Al
		f = 0
		goto a
	}
	adz = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(adz)+uint32(_consts[124])))
	adA = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	An = *(*int32)(unsafe.Add(a, uint32(adA)+72))
	if An == 0 {
		goto ml
	}
	adB = m.T0[An].(func(*base.Module, int32, int32) int32)(m, ba, Am)
	a = m.M
	dL = adB
mm:
	if dL != 0 {
		goto mn
	}
	c = b
	d = 339
	e = Al
	f = ba
	goto a
ml:
	adC = m.Env.PyObject_GetAttr(m, ba, Am)
	a = m.M
	dL = adC
	goto mm
mn:
	Ao = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Ao {
		goto et
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Ap
	if Ap != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dL
	adD = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adE
	gV = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gV == 0 {
		c = b
		d = 339
		e = dL
		f = 0
		goto a
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Aq {
		goto eu
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Ar
	if Ar != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eu:
	As = 0
	adF = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[173])))
	adH = m.Env.PyDict_SetItem(m, b, adG, gV)
	a = m.M
	if !(As <= adH) {
		c = b
		d = h
		e = As
		f = gV
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < At {
		goto ev
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = Au
	if Au != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ev:
	Av = 0
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[123])))
	bb = Fn3691(m, adJ)
	a = m.M
	if bb == 0 {
		c = b
		d = 340
		e = Av
		f = 0
		goto a
	}
	adK = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(adK)+uint32(_consts[124])))
	adL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Ax = *(*int32)(unsafe.Add(a, uint32(adL)+72))
	if Ax == 0 {
		goto mo
	}
	adM = m.T0[Ax].(func(*base.Module, int32, int32) int32)(m, bb, Aw)
	a = m.M
	dM = adM
mp:
	if dM != 0 {
		goto mq
	}
	c = b
	d = 340
	e = Av
	f = bb
	goto a
mo:
	adN = m.Env.PyObject_GetAttr(m, bb, Aw)
	a = m.M
	dM = adN
	goto mp
mq:
	Ay = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ay {
		goto ew
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Az
	if Az != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dM
	adO = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adP
	gW = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gW == 0 {
		c = b
		d = 340
		e = dM
		f = 0
		goto a
	}
	AA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < AA {
		goto ex
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = AB
	if AB != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ex:
	AC = 0
	adQ = m.G1
	adR = *(*int32)(unsafe.Add(a, uint32(adQ)+uint32(_consts[174])))
	adS = m.Env.PyDict_SetItem(m, b, adR, gW)
	a = m.M
	if !(AC <= adS) {
		c = b
		d = h
		e = AC
		f = gW
		goto a
	}
	AD = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < AD {
		goto ey
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = AE
	if AE != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
ey:
	AF = 0
	adT = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[123])))
	bc = Fn3691(m, adU)
	a = m.M
	if bc == 0 {
		c = b
		d = 341
		e = AF
		f = 0
		goto a
	}
	adV = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[124])))
	adW = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	AH = *(*int32)(unsafe.Add(a, uint32(adW)+72))
	if AH == 0 {
		goto mr
	}
	adX = m.T0[AH].(func(*base.Module, int32, int32) int32)(m, bc, AG)
	a = m.M
	dN = adX
ms:
	if dN != 0 {
		goto mt
	}
	c = b
	d = 341
	e = AF
	f = bc
	goto a
mr:
	adY = m.Env.PyObject_GetAttr(m, bc, AG)
	a = m.M
	dN = adY
	goto ms
mt:
	AI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < AI {
		goto ez
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = AJ
	if AJ != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dN
	adZ = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ad0
	gX = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gX == 0 {
		c = b
		d = 341
		e = dN
		f = 0
		goto a
	}
	AK = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < AK {
		goto eA
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = AL
	if AL != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
eA:
	AM = 0
	ad1 = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[175])))
	ad3 = m.Env.PyDict_SetItem(m, b, ad2, gX)
	a = m.M
	if !(AM <= ad3) {
		c = b
		d = h
		e = AM
		f = gX
		goto a
	}
	AN = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < AN {
		goto eB
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = AO
	if AO != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
eB:
	AP = 0
	ad4 = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[123])))
	bd = Fn3691(m, ad5)
	a = m.M
	if bd == 0 {
		c = b
		d = 342
		e = AP
		f = 0
		goto a
	}
	ad6 = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[124])))
	ad7 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	AR = *(*int32)(unsafe.Add(a, uint32(ad7)+72))
	if AR == 0 {
		goto mu
	}
	ad8 = m.T0[AR].(func(*base.Module, int32, int32) int32)(m, bd, AQ)
	a = m.M
	dO = ad8
mv:
	if dO != 0 {
		goto mw
	}
	c = b
	d = 342
	e = AP
	f = bd
	goto a
mu:
	ad9 = m.Env.PyObject_GetAttr(m, bd, AQ)
	a = m.M
	dO = ad9
	goto mv
mw:
	AS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < AS {
		goto eC
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = AT
	if AT != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dO
	aea = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aeb
	gY = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gY == 0 {
		c = b
		d = 342
		e = dO
		f = 0
		goto a
	}
	AU = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < AU {
		goto eD
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = AV
	if AV != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
eD:
	AW = 0
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[176])))
	aee = m.Env.PyDict_SetItem(m, b, aed, gY)
	a = m.M
	if !(AW <= aee) {
		c = b
		d = h
		e = AW
		f = gY
		goto a
	}
	AX = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < AX {
		goto eE
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = AY
	if AY != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
eE:
	AZ = 0
	aef = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[123])))
	be = Fn3691(m, aeg)
	a = m.M
	if be == 0 {
		c = b
		d = 343
		e = AZ
		f = 0
		goto a
	}
	aeh = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[124])))
	aei = *(*int32)(unsafe.Add(a, uint32(be)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(aei)+72))
	if A1 == 0 {
		goto mx
	}
	aej = m.T0[A1].(func(*base.Module, int32, int32) int32)(m, be, A0)
	a = m.M
	dP = aej
my:
	if dP != 0 {
		goto mz
	}
	c = b
	d = 343
	e = AZ
	f = be
	goto a
mx:
	aek = m.Env.PyObject_GetAttr(m, be, A0)
	a = m.M
	dP = aek
	goto my
mz:
	A2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < A2 {
		goto eF
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = A3
	if A3 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dP
	ael = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(ael)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aem
	gZ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if gZ == 0 {
		c = b
		d = 343
		e = dP
		f = 0
		goto a
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < A4 {
		goto eG
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = A5
	if A5 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eG:
	A6 = 0
	aen = m.G1
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)+uint32(_consts[177])))
	aep = m.Env.PyDict_SetItem(m, b, aeo, gZ)
	a = m.M
	if !(A6 <= aep) {
		c = b
		d = h
		e = A6
		f = gZ
		goto a
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < A7 {
		goto eH
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = A8
	if A8 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
eH:
	A9 = 0
	aeq = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[123])))
	bf = Fn3691(m, aer)
	a = m.M
	if bf == 0 {
		c = b
		d = 344
		e = A9
		f = 0
		goto a
	}
	aes = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(aes)+uint32(_consts[124])))
	aet = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Bb = *(*int32)(unsafe.Add(a, uint32(aet)+72))
	if Bb == 0 {
		goto mA
	}
	aeu = m.T0[Bb].(func(*base.Module, int32, int32) int32)(m, bf, Ba)
	a = m.M
	dQ = aeu
mB:
	if dQ != 0 {
		goto mC
	}
	c = b
	d = 344
	e = A9
	f = bf
	goto a
mA:
	aev = m.Env.PyObject_GetAttr(m, bf, Ba)
	a = m.M
	dQ = aev
	goto mB
mC:
	Bc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Bc {
		goto eI
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Bd
	if Bd != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eI:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dQ
	aew = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aex
	g0 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g0 == 0 {
		c = b
		d = 344
		e = dQ
		f = 0
		goto a
	}
	Be = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Be {
		goto eJ
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Bf
	if Bf != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eJ:
	Bg = 0
	aey = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(aey)+uint32(_consts[178])))
	aeA = m.Env.PyDict_SetItem(m, b, aez, g0)
	a = m.M
	if !(Bg <= aeA) {
		c = b
		d = h
		e = Bg
		f = g0
		goto a
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Bh {
		goto eK
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = Bi
	if Bi != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
eK:
	Bj = 0
	aeB = m.G1
	aeC = *(*int32)(unsafe.Add(a, uint32(aeB)+uint32(_consts[123])))
	bg = Fn3691(m, aeC)
	a = m.M
	if bg == 0 {
		c = b
		d = 345
		e = Bj
		f = 0
		goto a
	}
	aeD = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[124])))
	aeE = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(aeE)+72))
	if Bl == 0 {
		goto mD
	}
	aeF = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, bg, Bk)
	a = m.M
	dR = aeF
mE:
	if dR != 0 {
		goto mF
	}
	c = b
	d = 345
	e = Bj
	f = bg
	goto a
mD:
	aeG = m.Env.PyObject_GetAttr(m, bg, Bk)
	a = m.M
	dR = aeG
	goto mE
mF:
	Bm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Bm {
		goto eL
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Bn
	if Bn != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dR
	aeH = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aeI
	g1 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g1 == 0 {
		c = b
		d = 345
		e = dR
		f = 0
		goto a
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Bo {
		goto eM
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Bp
	if Bp != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
eM:
	Bq = 0
	aeJ = m.G1
	aeK = *(*int32)(unsafe.Add(a, uint32(aeJ)+uint32(_consts[179])))
	aeL = m.Env.PyDict_SetItem(m, b, aeK, g1)
	a = m.M
	if !(Bq <= aeL) {
		c = b
		d = h
		e = Bq
		f = g1
		goto a
	}
	Br = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Br {
		goto eN
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Bs
	if Bs != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
eN:
	Bt = 0
	aeM = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[123])))
	bh = Fn3691(m, aeN)
	a = m.M
	if bh == 0 {
		c = b
		d = 346
		e = Bt
		f = 0
		goto a
	}
	aeO = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[124])))
	aeP = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Bv = *(*int32)(unsafe.Add(a, uint32(aeP)+72))
	if Bv == 0 {
		goto mG
	}
	aeQ = m.T0[Bv].(func(*base.Module, int32, int32) int32)(m, bh, Bu)
	a = m.M
	dS = aeQ
mH:
	if dS != 0 {
		goto mI
	}
	c = b
	d = 346
	e = Bt
	f = bh
	goto a
mG:
	aeR = m.Env.PyObject_GetAttr(m, bh, Bu)
	a = m.M
	dS = aeR
	goto mH
mI:
	Bw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Bw {
		goto eO
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Bx
	if Bx != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
eO:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dS
	aeS = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aeT
	g2 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g2 == 0 {
		c = b
		d = 346
		e = dS
		f = 0
		goto a
	}
	By = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < By {
		goto eP
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Bz
	if Bz != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
eP:
	BA = 0
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[180])))
	aeW = m.Env.PyDict_SetItem(m, b, aeV, g2)
	a = m.M
	if !(BA <= aeW) {
		c = b
		d = h
		e = BA
		f = g2
		goto a
	}
	BB = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < BB {
		goto eQ
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = BC
	if BC != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
eQ:
	BD = 0
	aeX = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[123])))
	bi = Fn3691(m, aeY)
	a = m.M
	if bi == 0 {
		c = b
		d = 347
		e = BD
		f = 0
		goto a
	}
	aeZ = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[124])))
	ae0 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	BF = *(*int32)(unsafe.Add(a, uint32(ae0)+72))
	if BF == 0 {
		goto mJ
	}
	ae1 = m.T0[BF].(func(*base.Module, int32, int32) int32)(m, bi, BE)
	a = m.M
	dT = ae1
mK:
	if dT != 0 {
		goto mL
	}
	c = b
	d = 347
	e = BD
	f = bi
	goto a
mJ:
	ae2 = m.Env.PyObject_GetAttr(m, bi, BE)
	a = m.M
	dT = ae2
	goto mK
mL:
	BG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < BG {
		goto eR
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = BH
	if BH != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dT
	ae3 = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ae4
	g3 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g3 == 0 {
		c = b
		d = 347
		e = dT
		f = 0
		goto a
	}
	BI = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < BI {
		goto eS
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = BJ
	if BJ != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
eS:
	BK = 0
	ae5 = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[181])))
	ae7 = m.Env.PyDict_SetItem(m, b, ae6, g3)
	a = m.M
	if !(BK <= ae7) {
		c = b
		d = h
		e = BK
		f = g3
		goto a
	}
	BL = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < BL {
		goto eT
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = BM
	if BM != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
eT:
	BN = 0
	ae8 = m.G1
	ae9 = *(*int32)(unsafe.Add(a, uint32(ae8)+uint32(_consts[123])))
	bj = Fn3691(m, ae9)
	a = m.M
	if bj == 0 {
		c = b
		d = 348
		e = BN
		f = 0
		goto a
	}
	afa = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(afa)+uint32(_consts[124])))
	afb = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(afb)+72))
	if BP == 0 {
		goto mM
	}
	afc = m.T0[BP].(func(*base.Module, int32, int32) int32)(m, bj, BO)
	a = m.M
	dU = afc
mN:
	if dU != 0 {
		goto mO
	}
	c = b
	d = 348
	e = BN
	f = bj
	goto a
mM:
	afd = m.Env.PyObject_GetAttr(m, bj, BO)
	a = m.M
	dU = afd
	goto mN
mO:
	BQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < BQ {
		goto eU
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = BR
	if BR != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dU
	afe = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aff
	g4 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g4 == 0 {
		c = b
		d = 348
		e = dU
		f = 0
		goto a
	}
	BS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < BS {
		goto eV
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = BT
	if BT != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
eV:
	BU = 0
	afg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[182])))
	afi = m.Env.PyDict_SetItem(m, b, afh, g4)
	a = m.M
	if !(BU <= afi) {
		c = b
		d = h
		e = BU
		f = g4
		goto a
	}
	BV = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < BV {
		goto eW
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = BW
	if BW != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
eW:
	BX = 0
	afj = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(afj)+uint32(_consts[123])))
	bk = Fn3691(m, afk)
	a = m.M
	if bk == 0 {
		c = b
		d = 349
		e = BX
		f = 0
		goto a
	}
	afl = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[124])))
	afm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(afm)+72))
	if BZ == 0 {
		goto mP
	}
	afn = m.T0[BZ].(func(*base.Module, int32, int32) int32)(m, bk, BY)
	a = m.M
	dV = afn
mQ:
	if dV != 0 {
		goto mR
	}
	c = b
	d = 349
	e = BX
	f = bk
	goto a
mP:
	afo = m.Env.PyObject_GetAttr(m, bk, BY)
	a = m.M
	dV = afo
	goto mQ
mR:
	B0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < B0 {
		goto eX
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = B1
	if B1 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
eX:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dV
	afp = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afq
	g5 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g5 == 0 {
		c = b
		d = 349
		e = dV
		f = 0
		goto a
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < B2 {
		goto eY
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = B3
	if B3 != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
eY:
	B4 = 0
	afr = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[183])))
	aft = m.Env.PyDict_SetItem(m, b, afs, g5)
	a = m.M
	if !(B4 <= aft) {
		c = b
		d = h
		e = B4
		f = g5
		goto a
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < B5 {
		goto eZ
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = B6
	if B6 != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
eZ:
	B7 = 0
	afu = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[123])))
	bl = Fn3691(m, afv)
	a = m.M
	if bl == 0 {
		c = b
		d = 350
		e = B7
		f = 0
		goto a
	}
	afw = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[124])))
	afx = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B9 = *(*int32)(unsafe.Add(a, uint32(afx)+72))
	if B9 == 0 {
		goto mS
	}
	afy = m.T0[B9].(func(*base.Module, int32, int32) int32)(m, bl, B8)
	a = m.M
	dW = afy
mT:
	if dW != 0 {
		goto mU
	}
	c = b
	d = 350
	e = B7
	f = bl
	goto a
mS:
	afz = m.Env.PyObject_GetAttr(m, bl, B8)
	a = m.M
	dW = afz
	goto mT
mU:
	Ca = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ca {
		goto e0
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Cb
	if Cb != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
e0:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dW
	afA = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afB
	g6 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g6 == 0 {
		c = b
		d = 350
		e = dW
		f = 0
		goto a
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Cc {
		goto e1
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Cd
	if Cd != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
e1:
	Ce = 0
	afC = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[184])))
	afE = m.Env.PyDict_SetItem(m, b, afD, g6)
	a = m.M
	if !(Ce <= afE) {
		c = b
		d = h
		e = Ce
		f = g6
		goto a
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Cf {
		goto e2
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Cg
	if Cg != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
e2:
	Ch = 0
	afF = m.G1
	afG = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[123])))
	bm = Fn3691(m, afG)
	a = m.M
	if bm == 0 {
		c = b
		d = 351
		e = Ch
		f = 0
		goto a
	}
	afH = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[124])))
	afI = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Cj = *(*int32)(unsafe.Add(a, uint32(afI)+72))
	if Cj == 0 {
		goto mV
	}
	afJ = m.T0[Cj].(func(*base.Module, int32, int32) int32)(m, bm, Ci)
	a = m.M
	dX = afJ
mW:
	if dX != 0 {
		goto mX
	}
	c = b
	d = 351
	e = Ch
	f = bm
	goto a
mV:
	afK = m.Env.PyObject_GetAttr(m, bm, Ci)
	a = m.M
	dX = afK
	goto mW
mX:
	Ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Ck {
		goto e3
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Cl
	if Cl != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
e3:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dX
	afL = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(afL)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afM
	g7 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g7 == 0 {
		c = b
		d = 351
		e = dX
		f = 0
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Cm {
		goto e4
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Cn
	if Cn != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
e4:
	Co = 0
	afN = m.G1
	afO = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[185])))
	afP = m.Env.PyDict_SetItem(m, b, afO, g7)
	a = m.M
	if !(Co <= afP) {
		c = b
		d = h
		e = Co
		f = g7
		goto a
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Cp {
		goto e5
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Cq
	if Cq != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
e5:
	Cr = 0
	afQ = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[123])))
	bn = Fn3691(m, afR)
	a = m.M
	if bn == 0 {
		c = b
		d = 352
		e = Cr
		f = 0
		goto a
	}
	afS = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[124])))
	afT = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Ct = *(*int32)(unsafe.Add(a, uint32(afT)+72))
	if Ct == 0 {
		goto mY
	}
	afU = m.T0[Ct].(func(*base.Module, int32, int32) int32)(m, bn, Cs)
	a = m.M
	dY = afU
mZ:
	if dY != 0 {
		goto m0
	}
	c = b
	d = 352
	e = Cr
	f = bn
	goto a
mY:
	afV = m.Env.PyObject_GetAttr(m, bn, Cs)
	a = m.M
	dY = afV
	goto mZ
m0:
	Cu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Cu {
		goto e6
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Cv
	if Cv != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
e6:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dY
	afW = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afX
	g8 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g8 == 0 {
		c = b
		d = 352
		e = dY
		f = 0
		goto a
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Cw {
		goto e7
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Cx
	if Cx != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
e7:
	Cy = 0
	afY = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(afY)+uint32(_consts[186])))
	af0 = m.Env.PyDict_SetItem(m, b, afZ, g8)
	a = m.M
	if !(Cy <= af0) {
		c = b
		d = h
		e = Cy
		f = g8
		goto a
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Cz {
		goto e8
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = CA
	if CA != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
e8:
	CB = 0
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[123])))
	bo = Fn3691(m, af2)
	a = m.M
	if bo == 0 {
		c = b
		d = 353
		e = CB
		f = 0
		goto a
	}
	af3 = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[124])))
	af4 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	CD = *(*int32)(unsafe.Add(a, uint32(af4)+72))
	if CD == 0 {
		goto m1
	}
	af5 = m.T0[CD].(func(*base.Module, int32, int32) int32)(m, bo, CC)
	a = m.M
	dZ = af5
m2:
	if dZ != 0 {
		goto m3
	}
	c = b
	d = 353
	e = CB
	f = bo
	goto a
m1:
	af6 = m.Env.PyObject_GetAttr(m, bo, CC)
	a = m.M
	dZ = af6
	goto m2
m3:
	CE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < CE {
		goto e9
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = CF
	if CF != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
e9:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dZ
	af7 = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = af8
	g9 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if g9 == 0 {
		c = b
		d = 353
		e = dZ
		f = 0
		goto a
	}
	CG = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CG {
		goto fa
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CH
	if CH != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fa:
	CI = 0
	af9 = m.G1
	aga = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[187])))
	agb = m.Env.PyDict_SetItem(m, b, aga, g9)
	a = m.M
	if !(CI <= agb) {
		c = b
		d = h
		e = CI
		f = g9
		goto a
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < CJ {
		goto fb
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = CK
	if CK != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
fb:
	CL = 0
	agc = m.G1
	agd = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[123])))
	bp = Fn3691(m, agd)
	a = m.M
	if bp == 0 {
		c = b
		d = 354
		e = CL
		f = 0
		goto a
	}
	age = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(age)+uint32(_consts[124])))
	agf = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	CN = *(*int32)(unsafe.Add(a, uint32(agf)+72))
	if CN == 0 {
		goto m4
	}
	agg = m.T0[CN].(func(*base.Module, int32, int32) int32)(m, bp, CM)
	a = m.M
	d0 = agg
m5:
	if d0 != 0 {
		goto m6
	}
	c = b
	d = 354
	e = CL
	f = bp
	goto a
m4:
	agh = m.Env.PyObject_GetAttr(m, bp, CM)
	a = m.M
	d0 = agh
	goto m5
m6:
	CO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < CO {
		goto fc
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = CP
	if CP != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
fc:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d0
	agi = m.G1
	agj = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agj
	ha = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if ha == 0 {
		c = b
		d = 354
		e = d0
		f = 0
		goto a
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < CQ {
		goto fd
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = CR
	if CR != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
fd:
	CS = 0
	agk = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[188])))
	agm = m.Env.PyDict_SetItem(m, b, agl, ha)
	a = m.M
	if !(CS <= agm) {
		c = b
		d = h
		e = CS
		f = ha
		goto a
	}
	CT = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < CT {
		goto fe
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = CU
	if CU != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
fe:
	CV = 0
	agn = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[123])))
	bq = Fn3691(m, ago)
	a = m.M
	if bq == 0 {
		c = b
		d = 355
		e = CV
		f = 0
		goto a
	}
	agp = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(agp)+uint32(_consts[124])))
	agq = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	CX = *(*int32)(unsafe.Add(a, uint32(agq)+72))
	if CX == 0 {
		goto m7
	}
	agr = m.T0[CX].(func(*base.Module, int32, int32) int32)(m, bq, CW)
	a = m.M
	d1 = agr
m8:
	if d1 != 0 {
		goto m9
	}
	c = b
	d = 355
	e = CV
	f = bq
	goto a
m7:
	ags = m.Env.PyObject_GetAttr(m, bq, CW)
	a = m.M
	d1 = ags
	goto m8
m9:
	CY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < CY {
		goto ff
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = CZ
	if CZ != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ff:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d1
	agt = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agu
	hb = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hb == 0 {
		c = b
		d = 355
		e = d1
		f = 0
		goto a
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < C0 {
		goto fg
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = C1
	if C1 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
fg:
	C2 = 0
	agv = m.G1
	agw = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[189])))
	agx = m.Env.PyDict_SetItem(m, b, agw, hb)
	a = m.M
	if !(C2 <= agx) {
		c = b
		d = h
		e = C2
		f = hb
		goto a
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < C3 {
		goto fh
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = C4
	if C4 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
fh:
	agy = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[123])))
	br = Fn3691(m, agz)
	a = m.M
	if br == 0 {
		k = b
		l = 356
		goto c
	}
	agA = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[124])))
	agB = *(*int32)(unsafe.Add(a, uint32(br)+4))
	C6 = *(*int32)(unsafe.Add(a, uint32(agB)+72))
	if C6 == 0 {
		goto na
	}
	agC = m.T0[C6].(func(*base.Module, int32, int32) int32)(m, br, C5)
	a = m.M
	d2 = agC
nb:
	if d2 != 0 {
		goto nc
	}
	c = b
	d = 356
	e = 0
	f = br
	goto a
na:
	agD = m.Env.PyObject_GetAttr(m, br, C5)
	a = m.M
	d2 = agD
	goto nb
nc:
	C7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < C7 {
		goto fi
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = C8
	if C8 != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d2
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agF
	hc = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hc == 0 {
		c = b
		d = 356
		e = d2
		f = 0
		goto a
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < C9 {
		goto fj
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Da
	if Da != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
fj:
	agG = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(agG)+uint32(_consts[190])))
	agI = m.Env.PyDict_SetItem(m, b, agH, hc)
	a = m.M
	if !(0 <= agI) {
		c = b
		d = h
		e = 0
		f = hc
		goto a
	}
	Db = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Db {
		goto fk
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = Dc
	if Dc != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
fk:
	agJ = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[123])))
	bs = Fn3691(m, agK)
	a = m.M
	if bs == 0 {
		k = b
		l = 357
		goto c
	}
	agL = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[124])))
	agM = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	De = *(*int32)(unsafe.Add(a, uint32(agM)+72))
	if De == 0 {
		goto nd
	}
	agN = m.T0[De].(func(*base.Module, int32, int32) int32)(m, bs, Dd)
	a = m.M
	d3 = agN
ne:
	if d3 != 0 {
		goto nf
	}
	c = b
	d = 357
	e = 0
	f = bs
	goto a
nd:
	agO = m.Env.PyObject_GetAttr(m, bs, Dd)
	a = m.M
	d3 = agO
	goto ne
nf:
	Df = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Df {
		goto fl
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Dg
	if Dg != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fl:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d3
	agP = m.G1
	agQ = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agQ
	hd = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hd == 0 {
		c = b
		d = 357
		e = d3
		f = 0
		goto a
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Dh {
		goto fm
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Di
	if Di != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
fm:
	agR = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[191])))
	agT = m.Env.PyDict_SetItem(m, b, agS, hd)
	a = m.M
	if !(0 <= agT) {
		c = b
		d = h
		e = 0
		f = hd
		goto a
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Dj {
		goto fn
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = Dk
	if Dk != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
fn:
	agU = m.G1
	agV = *(*int32)(unsafe.Add(a, uint32(agU)+uint32(_consts[123])))
	bt = Fn3691(m, agV)
	a = m.M
	if bt == 0 {
		k = b
		l = 358
		goto c
	}
	agW = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[124])))
	agX = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Dm = *(*int32)(unsafe.Add(a, uint32(agX)+72))
	if Dm == 0 {
		goto ng
	}
	agY = m.T0[Dm].(func(*base.Module, int32, int32) int32)(m, bt, Dl)
	a = m.M
	d4 = agY
nh:
	if d4 != 0 {
		goto ni
	}
	c = b
	d = 358
	e = 0
	f = bt
	goto a
ng:
	agZ = m.Env.PyObject_GetAttr(m, bt, Dl)
	a = m.M
	d4 = agZ
	goto nh
ni:
	Dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Dn {
		goto fo
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Do
	if Do != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fo:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d4
	ag0 = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(ag0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ag1
	he = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if he == 0 {
		c = b
		d = 358
		e = d4
		f = 0
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Dp {
		goto fp
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Dq
	if Dq != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
fp:
	ag2 = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(ag2)+uint32(_consts[192])))
	ag4 = m.Env.PyDict_SetItem(m, b, ag3, he)
	a = m.M
	if !(0 <= ag4) {
		c = b
		d = h
		e = 0
		f = he
		goto a
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Dr {
		goto fq
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Ds
	if Ds != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
fq:
	ag5 = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(ag5)+uint32(_consts[123])))
	bu = Fn3691(m, ag6)
	a = m.M
	if bu == 0 {
		k = b
		l = 359
		goto c
	}
	ag7 = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[124])))
	ag8 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Du = *(*int32)(unsafe.Add(a, uint32(ag8)+72))
	if Du == 0 {
		goto nj
	}
	ag9 = m.T0[Du].(func(*base.Module, int32, int32) int32)(m, bu, Dt)
	a = m.M
	d5 = ag9
nk:
	if d5 != 0 {
		goto nl
	}
	c = b
	d = 359
	e = 0
	f = bu
	goto a
nj:
	aha = m.Env.PyObject_GetAttr(m, bu, Dt)
	a = m.M
	d5 = aha
	goto nk
nl:
	Dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Dv {
		goto fr
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Dw
	if Dw != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d5
	ahb = m.G1
	ahc = *(*int32)(unsafe.Add(a, uint32(ahb)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahc
	hf = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hf == 0 {
		c = b
		d = 359
		e = d5
		f = 0
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Dx {
		goto fs
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Dy
	if Dy != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
fs:
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[193])))
	ahf = m.Env.PyDict_SetItem(m, b, ahe, hf)
	a = m.M
	if !(0 <= ahf) {
		c = b
		d = h
		e = 0
		f = hf
		goto a
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Dz {
		goto ft
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = DA
	if DA != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ft:
	ahg = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[123])))
	bv = Fn3691(m, ahh)
	a = m.M
	if bv == 0 {
		k = b
		l = 360
		goto c
	}
	ahi = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(ahi)+uint32(_consts[124])))
	ahj = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	DC = *(*int32)(unsafe.Add(a, uint32(ahj)+72))
	if DC == 0 {
		goto nm
	}
	ahk = m.T0[DC].(func(*base.Module, int32, int32) int32)(m, bv, DB)
	a = m.M
	d6 = ahk
nn:
	if d6 != 0 {
		goto no
	}
	c = b
	d = 360
	e = 0
	f = bv
	goto a
nm:
	ahl = m.Env.PyObject_GetAttr(m, bv, DB)
	a = m.M
	d6 = ahl
	goto nn
no:
	DD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < DD {
		goto fu
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = DE
	if DE != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fu:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d6
	ahm = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahn
	hg = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hg == 0 {
		c = b
		d = 360
		e = d6
		f = 0
		goto a
	}
	DF = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < DF {
		goto fv
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = DG
	if DG != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
fv:
	aho = m.G1
	ahp = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[194])))
	ahq = m.Env.PyDict_SetItem(m, b, ahp, hg)
	a = m.M
	if !(0 <= ahq) {
		c = b
		d = h
		e = 0
		f = hg
		goto a
	}
	DH = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < DH {
		goto fw
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = DI
	if DI != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
fw:
	ahr = m.G1
	ahs = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[123])))
	bw = Fn3691(m, ahs)
	a = m.M
	if bw == 0 {
		k = b
		l = 361
		goto c
	}
	aht = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[124])))
	ahu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	DK = *(*int32)(unsafe.Add(a, uint32(ahu)+72))
	if DK == 0 {
		goto np
	}
	ahv = m.T0[DK].(func(*base.Module, int32, int32) int32)(m, bw, DJ)
	a = m.M
	d7 = ahv
nq:
	if d7 != 0 {
		goto nr
	}
	c = b
	d = 361
	e = 0
	f = bw
	goto a
np:
	ahw = m.Env.PyObject_GetAttr(m, bw, DJ)
	a = m.M
	d7 = ahw
	goto nq
nr:
	DL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < DL {
		goto fx
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = DM
	if DM != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d7
	ahx = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahy
	hh = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hh == 0 {
		c = b
		d = 361
		e = d7
		f = 0
		goto a
	}
	DN = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < DN {
		goto fy
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = DO
	if DO != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
fy:
	ahz = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[195])))
	ahB = m.Env.PyDict_SetItem(m, b, ahA, hh)
	a = m.M
	if !(0 <= ahB) {
		c = b
		d = h
		e = 0
		f = hh
		goto a
	}
	DP = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < DP {
		goto fz
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = DQ
	if DQ != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
fz:
	ahC = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[123])))
	bx = Fn3691(m, ahD)
	a = m.M
	if bx == 0 {
		k = b
		l = 362
		goto c
	}
	ahE = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[124])))
	ahF = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	DS = *(*int32)(unsafe.Add(a, uint32(ahF)+72))
	if DS == 0 {
		goto ns
	}
	ahG = m.T0[DS].(func(*base.Module, int32, int32) int32)(m, bx, DR)
	a = m.M
	d8 = ahG
nt:
	if d8 != 0 {
		goto nu
	}
	c = b
	d = 362
	e = 0
	f = bx
	goto a
ns:
	ahH = m.Env.PyObject_GetAttr(m, bx, DR)
	a = m.M
	d8 = ahH
	goto nt
nu:
	DT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < DT {
		goto fA
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = DU
	if DU != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
fA:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d8
	ahI = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahJ
	hi = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hi == 0 {
		c = b
		d = 362
		e = d8
		f = 0
		goto a
	}
	DV = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < DV {
		goto fB
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = DW
	if DW != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
fB:
	ahK = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[196])))
	ahM = m.Env.PyDict_SetItem(m, b, ahL, hi)
	a = m.M
	if !(0 <= ahM) {
		c = b
		d = h
		e = 0
		f = hi
		goto a
	}
	DX = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < DX {
		goto fC
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = DY
	if DY != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
fC:
	ahN = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(ahN)+uint32(_consts[123])))
	by = Fn3691(m, ahO)
	a = m.M
	if by == 0 {
		k = b
		l = 363
		goto c
	}
	ahP = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[124])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	D0 = *(*int32)(unsafe.Add(a, uint32(ahQ)+72))
	if D0 == 0 {
		goto nv
	}
	ahR = m.T0[D0].(func(*base.Module, int32, int32) int32)(m, by, DZ)
	a = m.M
	d9 = ahR
nw:
	if d9 != 0 {
		goto nx
	}
	c = b
	d = 363
	e = 0
	f = by
	goto a
nv:
	ahS = m.Env.PyObject_GetAttr(m, by, DZ)
	a = m.M
	d9 = ahS
	goto nw
nx:
	D1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < D1 {
		goto fD
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = D2
	if D2 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d9
	ahT = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahU
	hj = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hj == 0 {
		c = b
		d = 363
		e = d9
		f = 0
		goto a
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < D3 {
		goto fE
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = D4
	if D4 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
fE:
	ahV = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(ahV)+uint32(_consts[197])))
	ahX = m.Env.PyDict_SetItem(m, b, ahW, hj)
	a = m.M
	if !(0 <= ahX) {
		c = b
		d = h
		e = 0
		f = hj
		goto a
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < D5 {
		goto fF
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = D6
	if D6 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
fF:
	ahY = m.G1
	ahZ = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[123])))
	bz = Fn3691(m, ahZ)
	a = m.M
	if bz == 0 {
		k = b
		l = 364
		goto c
	}
	ah0 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(ah0)+uint32(_consts[124])))
	ah1 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(ah1)+72))
	if D8 == 0 {
		goto ny
	}
	ah2 = m.T0[D8].(func(*base.Module, int32, int32) int32)(m, bz, D7)
	a = m.M
	ea = ah2
nz:
	if ea != 0 {
		goto nA
	}
	c = b
	d = 364
	e = 0
	f = bz
	goto a
ny:
	ah3 = m.Env.PyObject_GetAttr(m, bz, D7)
	a = m.M
	ea = ah3
	goto nz
nA:
	D9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < D9 {
		goto fG
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Ea
	if Ea != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
fG:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ea
	ah4 = m.G1
	ah5 = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ah5
	hk = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hk == 0 {
		c = b
		d = 364
		e = ea
		f = 0
		goto a
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Eb {
		goto fH
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Ec
	if Ec != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
fH:
	ah6 = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[198])))
	ah8 = m.Env.PyDict_SetItem(m, b, ah7, hk)
	a = m.M
	if !(0 <= ah8) {
		c = b
		d = h
		e = 0
		f = hk
		goto a
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Ed {
		goto fI
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Ee
	if Ee != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
fI:
	ah9 = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(ah9)+uint32(_consts[123])))
	bA = Fn3691(m, aia)
	a = m.M
	if bA == 0 {
		k = b
		l = 365
		goto c
	}
	aib = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[124])))
	aic = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Eg = *(*int32)(unsafe.Add(a, uint32(aic)+72))
	if Eg == 0 {
		goto nB
	}
	aid = m.T0[Eg].(func(*base.Module, int32, int32) int32)(m, bA, Ef)
	a = m.M
	eb = aid
nC:
	if eb != 0 {
		goto nD
	}
	c = b
	d = 365
	e = 0
	f = bA
	goto a
nB:
	aie = m.Env.PyObject_GetAttr(m, bA, Ef)
	a = m.M
	eb = aie
	goto nC
nD:
	Eh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Eh {
		goto fJ
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Ei
	if Ei != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
fJ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eb
	aif = m.G1
	aig = *(*int32)(unsafe.Add(a, uint32(aif)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aig
	hl = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hl == 0 {
		c = b
		d = 365
		e = eb
		f = 0
		goto a
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < Ej {
		goto fK
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = Ek
	if Ek != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
fK:
	aih = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(aih)+uint32(_consts[199])))
	aij = m.Env.PyDict_SetItem(m, b, aii, hl)
	a = m.M
	if !(0 <= aij) {
		c = b
		d = h
		e = 0
		f = hl
		goto a
	}
	El = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < El {
		goto fL
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = Em
	if Em != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
fL:
	aik = m.G1
	ail = *(*int32)(unsafe.Add(a, uint32(aik)+uint32(_consts[123])))
	bB = Fn3691(m, ail)
	a = m.M
	if bB == 0 {
		k = b
		l = 366
		goto c
	}
	aim = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[124])))
	ain = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Eo = *(*int32)(unsafe.Add(a, uint32(ain)+72))
	if Eo == 0 {
		goto nE
	}
	aio = m.T0[Eo].(func(*base.Module, int32, int32) int32)(m, bB, En)
	a = m.M
	ec = aio
nF:
	if ec != 0 {
		goto nG
	}
	c = b
	d = 366
	e = 0
	f = bB
	goto a
nE:
	aip = m.Env.PyObject_GetAttr(m, bB, En)
	a = m.M
	ec = aip
	goto nF
nG:
	Ep = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Ep {
		goto fM
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Eq
	if Eq != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
fM:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ec
	aiq = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = air
	hm = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hm == 0 {
		c = b
		d = 366
		e = ec
		f = 0
		goto a
	}
	Er = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Er {
		goto fN
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Es
	if Es != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
fN:
	ais = m.G1
	ait = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[200])))
	aiu = m.Env.PyDict_SetItem(m, b, ait, hm)
	a = m.M
	if !(0 <= aiu) {
		c = b
		d = h
		e = 0
		f = hm
		goto a
	}
	Et = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < Et {
		goto fO
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = Eu
	if Eu != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
fO:
	aiv = m.G1
	aiw = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[123])))
	bC = Fn3691(m, aiw)
	a = m.M
	if bC == 0 {
		k = b
		l = 367
		goto c
	}
	aix = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[124])))
	aiy = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(aiy)+72))
	if Ew == 0 {
		goto nH
	}
	aiz = m.T0[Ew].(func(*base.Module, int32, int32) int32)(m, bC, Ev)
	a = m.M
	ed = aiz
nI:
	if ed != 0 {
		goto nJ
	}
	c = b
	d = 367
	e = 0
	f = bC
	goto a
nH:
	aiA = m.Env.PyObject_GetAttr(m, bC, Ev)
	a = m.M
	ed = aiA
	goto nI
nJ:
	Ex = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Ex {
		goto fP
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Ey
	if Ey != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
fP:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ed
	aiB = m.G1
	aiC = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiC
	hn = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hn == 0 {
		c = b
		d = 367
		e = ed
		f = 0
		goto a
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Ez {
		goto fQ
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = EA
	if EA != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
fQ:
	aiD = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[201])))
	aiF = m.Env.PyDict_SetItem(m, b, aiE, hn)
	a = m.M
	if !(0 <= aiF) {
		c = b
		d = h
		e = 0
		f = hn
		goto a
	}
	EB = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < EB {
		goto fR
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = EC
	if EC != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
fR:
	aiG = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[123])))
	bD = Fn3691(m, aiH)
	a = m.M
	if bD == 0 {
		k = b
		l = 368
		goto c
	}
	aiI = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[124])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	EE = *(*int32)(unsafe.Add(a, uint32(aiJ)+72))
	if EE == 0 {
		goto nK
	}
	aiK = m.T0[EE].(func(*base.Module, int32, int32) int32)(m, bD, ED)
	a = m.M
	ee = aiK
nL:
	if ee != 0 {
		goto nM
	}
	c = b
	d = 368
	e = 0
	f = bD
	goto a
nK:
	aiL = m.Env.PyObject_GetAttr(m, bD, ED)
	a = m.M
	ee = aiL
	goto nL
nM:
	EF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < EF {
		goto fS
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = EG
	if EG != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
fS:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ee
	aiM = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiN
	ho = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if ho == 0 {
		c = b
		d = 368
		e = ee
		f = 0
		goto a
	}
	EH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < EH {
		goto fT
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = EI
	if EI != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
fT:
	aiO = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[202])))
	aiQ = m.Env.PyDict_SetItem(m, b, aiP, ho)
	a = m.M
	if !(0 <= aiQ) {
		c = b
		d = h
		e = 0
		f = ho
		goto a
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < EJ {
		goto fU
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = EK
	if EK != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
fU:
	aiR = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(aiR)+uint32(_consts[123])))
	bE = Fn3691(m, aiS)
	a = m.M
	if bE == 0 {
		k = b
		l = 369
		goto c
	}
	aiT = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[124])))
	aiU = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(aiU)+72))
	if EM == 0 {
		goto nN
	}
	aiV = m.T0[EM].(func(*base.Module, int32, int32) int32)(m, bE, EL)
	a = m.M
	ef = aiV
nO:
	if ef != 0 {
		goto nP
	}
	c = b
	d = 369
	e = 0
	f = bE
	goto a
nN:
	aiW = m.Env.PyObject_GetAttr(m, bE, EL)
	a = m.M
	ef = aiW
	goto nO
nP:
	EN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < EN {
		goto fV
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = EO
	if EO != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
fV:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ef
	aiX = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiY
	hp = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hp == 0 {
		c = b
		d = 369
		e = ef
		f = 0
		goto a
	}
	EP = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < EP {
		goto fW
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = EQ
	if EQ != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
fW:
	aiZ = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[203])))
	ai1 = m.Env.PyDict_SetItem(m, b, ai0, hp)
	a = m.M
	if !(0 <= ai1) {
		c = b
		d = h
		e = 0
		f = hp
		goto a
	}
	ER = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < ER {
		goto fX
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = ES
	if ES != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
fX:
	ai2 = m.G1
	ai3 = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[123])))
	bF = Fn3691(m, ai3)
	a = m.M
	if bF == 0 {
		k = b
		l = 370
		goto c
	}
	ai4 = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ai4)+uint32(_consts[124])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	EU = *(*int32)(unsafe.Add(a, uint32(ai5)+72))
	if EU == 0 {
		goto nQ
	}
	ai6 = m.T0[EU].(func(*base.Module, int32, int32) int32)(m, bF, ET)
	a = m.M
	eg = ai6
nR:
	if eg != 0 {
		goto nS
	}
	c = b
	d = 370
	e = 0
	f = bF
	goto a
nQ:
	ai7 = m.Env.PyObject_GetAttr(m, bF, ET)
	a = m.M
	eg = ai7
	goto nR
nS:
	EV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < EV {
		goto fY
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = EW
	if EW != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
fY:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eg
	ai8 = m.G1
	ai9 = *(*int32)(unsafe.Add(a, uint32(ai8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ai9
	hq = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hq == 0 {
		c = b
		d = 370
		e = eg
		f = 0
		goto a
	}
	EX = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < EX {
		goto fZ
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = EY
	if EY != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
fZ:
	aja = m.G1
	ajb = *(*int32)(unsafe.Add(a, uint32(aja)+uint32(_consts[204])))
	ajc = m.Env.PyDict_SetItem(m, b, ajb, hq)
	a = m.M
	if !(0 <= ajc) {
		c = b
		d = h
		e = 0
		f = hq
		goto a
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < EZ {
		goto f0
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = E0
	if E0 != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
f0:
	ajd = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[123])))
	bG = Fn3691(m, aje)
	a = m.M
	if bG == 0 {
		k = b
		l = 371
		goto c
	}
	ajf = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[124])))
	ajg = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(ajg)+72))
	if E2 == 0 {
		goto nT
	}
	ajh = m.T0[E2].(func(*base.Module, int32, int32) int32)(m, bG, E1)
	a = m.M
	eh = ajh
nU:
	if eh != 0 {
		goto nV
	}
	c = b
	d = 371
	e = 0
	f = bG
	goto a
nT:
	aji = m.Env.PyObject_GetAttr(m, bG, E1)
	a = m.M
	eh = aji
	goto nU
nV:
	E3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < E3 {
		goto f1
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = E4
	if E4 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
f1:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eh
	ajj = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(ajj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajk
	hr = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hr == 0 {
		c = b
		d = 371
		e = eh
		f = 0
		goto a
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < E5 {
		goto f2
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = E6
	if E6 != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
f2:
	ajl = m.G1
	ajm = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[205])))
	ajn = m.Env.PyDict_SetItem(m, b, ajm, hr)
	a = m.M
	if !(0 <= ajn) {
		c = b
		d = h
		e = 0
		f = hr
		goto a
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < E7 {
		goto f3
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = E8
	if E8 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
f3:
	ajo = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(ajo)+uint32(_consts[123])))
	bH = Fn3691(m, ajp)
	a = m.M
	if bH == 0 {
		k = b
		l = 372
		goto c
	}
	ajq = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[124])))
	ajr = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	Fa = *(*int32)(unsafe.Add(a, uint32(ajr)+72))
	if Fa == 0 {
		goto nW
	}
	ajs = m.T0[Fa].(func(*base.Module, int32, int32) int32)(m, bH, E9)
	a = m.M
	ei = ajs
nX:
	if ei != 0 {
		goto nY
	}
	c = b
	d = 372
	e = 0
	f = bH
	goto a
nW:
	ajt = m.Env.PyObject_GetAttr(m, bH, E9)
	a = m.M
	ei = ajt
	goto nX
nY:
	Fb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Fb {
		goto f4
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = Fc
	if Fc != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ei
	aju = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajv
	hs = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hs == 0 {
		c = b
		d = 372
		e = ei
		f = 0
		goto a
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < Fd {
		goto f5
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Fe
	if Fe != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
f5:
	ajw = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[206])))
	ajy = m.Env.PyDict_SetItem(m, b, ajx, hs)
	a = m.M
	if !(0 <= ajy) {
		c = b
		d = h
		e = 0
		f = hs
		goto a
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Ff {
		goto f6
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Fg
	if Fg != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
f6:
	ajz = m.G1
	ajA = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[123])))
	bI = Fn3691(m, ajA)
	a = m.M
	if bI == 0 {
		k = b
		l = 373
		goto c
	}
	ajB = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[124])))
	ajC = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	Fi = *(*int32)(unsafe.Add(a, uint32(ajC)+72))
	if Fi == 0 {
		goto nZ
	}
	ajD = m.T0[Fi].(func(*base.Module, int32, int32) int32)(m, bI, Fh)
	a = m.M
	ej = ajD
n0:
	if ej != 0 {
		goto n1
	}
	c = b
	d = 373
	e = 0
	f = bI
	goto a
nZ:
	ajE = m.Env.PyObject_GetAttr(m, bI, Fh)
	a = m.M
	ej = ajE
	goto n0
n1:
	Fj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < Fj {
		goto f7
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = Fk
	if Fk != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
f7:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ej
	ajF = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajG
	ht = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if ht == 0 {
		c = b
		d = 373
		e = ej
		f = 0
		goto a
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Fl {
		goto f8
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = Fm
	if Fm != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
f8:
	ajH = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[207])))
	ajJ = m.Env.PyDict_SetItem(m, b, ajI, ht)
	a = m.M
	if !(0 <= ajJ) {
		c = b
		d = h
		e = 0
		f = ht
		goto a
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Fn {
		goto f9
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Fo
	if Fo != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
f9:
	ajK = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[123])))
	bJ = Fn3691(m, ajL)
	a = m.M
	if bJ == 0 {
		k = b
		l = 374
		goto c
	}
	ajM = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[124])))
	ajN = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	Fq = *(*int32)(unsafe.Add(a, uint32(ajN)+72))
	if Fq == 0 {
		goto n2
	}
	ajO = m.T0[Fq].(func(*base.Module, int32, int32) int32)(m, bJ, Fp)
	a = m.M
	ek = ajO
n3:
	if ek != 0 {
		goto n4
	}
	c = b
	d = 374
	e = 0
	f = bJ
	goto a
n2:
	ajP = m.Env.PyObject_GetAttr(m, bJ, Fp)
	a = m.M
	ek = ajP
	goto n3
n4:
	Fr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Fr {
		goto ga
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Fs
	if Fs != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ga:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ek
	ajQ = m.G1
	ajR = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajR
	hu = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hu == 0 {
		c = b
		d = 374
		e = ek
		f = 0
		goto a
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < Ft {
		goto gb
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = Fu
	if Fu != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
gb:
	ajS = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[208])))
	ajU = m.Env.PyDict_SetItem(m, b, ajT, hu)
	a = m.M
	if !(0 <= ajU) {
		c = b
		d = h
		e = 0
		f = hu
		goto a
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Fv {
		goto gc
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Fw
	if Fw != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
gc:
	ajV = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[123])))
	bK = Fn3691(m, ajW)
	a = m.M
	if bK == 0 {
		k = b
		l = 375
		goto c
	}
	ajX = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[124])))
	ajY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	Fy = *(*int32)(unsafe.Add(a, uint32(ajY)+72))
	if Fy == 0 {
		goto n5
	}
	ajZ = m.T0[Fy].(func(*base.Module, int32, int32) int32)(m, bK, Fx)
	a = m.M
	el = ajZ
n6:
	if el != 0 {
		goto n7
	}
	c = b
	d = 375
	e = 0
	f = bK
	goto a
n5:
	aj0 = m.Env.PyObject_GetAttr(m, bK, Fx)
	a = m.M
	el = aj0
	goto n6
n7:
	Fz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Fz {
		goto gd
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = FA
	if FA != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
gd:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = el
	aj1 = m.G1
	aj2 = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aj2
	hv = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hv == 0 {
		c = b
		d = 375
		e = el
		f = 0
		goto a
	}
	FB = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < FB {
		goto ge
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = FC
	if FC != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
ge:
	aj3 = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[209])))
	aj5 = m.Env.PyDict_SetItem(m, b, aj4, hv)
	a = m.M
	if !(0 <= aj5) {
		c = b
		d = h
		e = 0
		f = hv
		goto a
	}
	FD = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < FD {
		goto gf
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = FE
	if FE != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
gf:
	aj6 = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[123])))
	bL = Fn3691(m, aj7)
	a = m.M
	if bL == 0 {
		k = b
		l = 376
		goto c
	}
	aj8 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[124])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	FG = *(*int32)(unsafe.Add(a, uint32(aj9)+72))
	if FG == 0 {
		goto n8
	}
	aka = m.T0[FG].(func(*base.Module, int32, int32) int32)(m, bL, FF)
	a = m.M
	em = aka
n9:
	if em != 0 {
		goto oa
	}
	c = b
	d = 376
	e = 0
	f = bL
	goto a
n8:
	akb = m.Env.PyObject_GetAttr(m, bL, FF)
	a = m.M
	em = akb
	goto n9
oa:
	FH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < FH {
		goto gg
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = FI
	if FI != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
gg:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = em
	akc = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akd
	hw = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hw == 0 {
		c = b
		d = 376
		e = em
		f = 0
		goto a
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < FJ {
		goto gh
	}
	FK = FJ + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = FK
	if FK != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
gh:
	ake = m.G1
	akf = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[210])))
	akg = m.Env.PyDict_SetItem(m, b, akf, hw)
	a = m.M
	if !(0 <= akg) {
		c = b
		d = h
		e = 0
		f = hw
		goto a
	}
	FL = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < FL {
		goto gi
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = FM
	if FM != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
gi:
	akh = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[123])))
	bM = Fn3691(m, aki)
	a = m.M
	if bM == 0 {
		k = b
		l = 377
		goto c
	}
	akj = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[124])))
	akk = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	FO = *(*int32)(unsafe.Add(a, uint32(akk)+72))
	if FO == 0 {
		goto ob
	}
	akl = m.T0[FO].(func(*base.Module, int32, int32) int32)(m, bM, FN)
	a = m.M
	en = akl
oc:
	if en != 0 {
		goto od
	}
	c = b
	d = 377
	e = 0
	f = bM
	goto a
ob:
	akm = m.Env.PyObject_GetAttr(m, bM, FN)
	a = m.M
	en = akm
	goto oc
od:
	FP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < FP {
		goto gj
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = FQ
	if FQ != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
gj:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = en
	akn = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(akn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ako
	hx = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hx == 0 {
		c = b
		d = 377
		e = en
		f = 0
		goto a
	}
	FR = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < FR {
		goto gk
	}
	FS = FR + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = FS
	if FS != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
gk:
	akp = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(akp)+uint32(_consts[211])))
	akr = m.Env.PyDict_SetItem(m, b, akq, hx)
	a = m.M
	if !(0 <= akr) {
		c = b
		d = h
		e = 0
		f = hx
		goto a
	}
	FT = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < FT {
		goto gl
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = FU
	if FU != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
gl:
	aks = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(aks)+uint32(_consts[123])))
	bN = Fn3691(m, akt)
	a = m.M
	if bN == 0 {
		k = b
		l = 378
		goto c
	}
	aku = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[124])))
	akv = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	FW = *(*int32)(unsafe.Add(a, uint32(akv)+72))
	if FW == 0 {
		goto oe
	}
	akw = m.T0[FW].(func(*base.Module, int32, int32) int32)(m, bN, FV)
	a = m.M
	eo = akw
of:
	if eo != 0 {
		goto og
	}
	c = b
	d = 378
	e = 0
	f = bN
	goto a
oe:
	akx = m.Env.PyObject_GetAttr(m, bN, FV)
	a = m.M
	eo = akx
	goto of
og:
	FX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < FX {
		goto gm
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = FY
	if FY != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
gm:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eo
	aky = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akz
	hy = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hy == 0 {
		c = b
		d = 378
		e = eo
		f = 0
		goto a
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < FZ {
		goto gn
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = F0
	if F0 != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
gn:
	akA = m.G1
	akB = *(*int32)(unsafe.Add(a, uint32(akA)+uint32(_consts[212])))
	akC = m.Env.PyDict_SetItem(m, b, akB, hy)
	a = m.M
	if !(0 <= akC) {
		c = b
		d = h
		e = 0
		f = hy
		goto a
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < F1 {
		goto gp
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = F2
	if F2 != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
gp:
	akD = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[123])))
	bO = Fn3691(m, akE)
	a = m.M
	if bO == 0 {
		k = b
		l = 379
		goto c
	}
	akF = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[124])))
	akG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	F4 = *(*int32)(unsafe.Add(a, uint32(akG)+72))
	if F4 == 0 {
		goto oh
	}
	akH = m.T0[F4].(func(*base.Module, int32, int32) int32)(m, bO, F3)
	a = m.M
	ep = akH
oi:
	if ep != 0 {
		goto oj
	}
	c = b
	d = 379
	e = 0
	f = bO
	goto a
oh:
	akI = m.Env.PyObject_GetAttr(m, bO, F3)
	a = m.M
	ep = akI
	goto oi
oj:
	F5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < F5 {
		goto gq
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = F6
	if F6 != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
gq:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ep
	akJ = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(akJ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akK
	hz = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hz == 0 {
		c = b
		d = 379
		e = ep
		f = 0
		goto a
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < F7 {
		goto gr
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = F8
	if F8 != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
gr:
	akL = m.G1
	akM = *(*int32)(unsafe.Add(a, uint32(akL)+uint32(_consts[213])))
	akN = m.Env.PyDict_SetItem(m, b, akM, hz)
	a = m.M
	if !(0 <= akN) {
		c = b
		d = h
		e = 0
		f = hz
		goto a
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < F9 {
		goto gs
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Ga
	if Ga != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
gs:
	akO = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[123])))
	bP = Fn3691(m, akP)
	a = m.M
	if bP == 0 {
		k = b
		l = 380
		goto c
	}
	akQ = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[124])))
	akR = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Gc = *(*int32)(unsafe.Add(a, uint32(akR)+72))
	if Gc == 0 {
		goto ok
	}
	akS = m.T0[Gc].(func(*base.Module, int32, int32) int32)(m, bP, Gb)
	a = m.M
	eq = akS
ol:
	if eq != 0 {
		goto om
	}
	c = b
	d = 380
	e = 0
	f = bP
	goto a
ok:
	akT = m.Env.PyObject_GetAttr(m, bP, Gb)
	a = m.M
	eq = akT
	goto ol
om:
	Gd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Gd {
		goto gt
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Ge
	if Ge != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
gt:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eq
	akU = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akV
	hA = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hA == 0 {
		c = b
		d = 380
		e = eq
		f = 0
		goto a
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Gf {
		goto gu
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Gg
	if Gg != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
gu:
	akW = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(akW)+uint32(_consts[214])))
	akY = m.Env.PyDict_SetItem(m, b, akX, hA)
	a = m.M
	if !(0 <= akY) {
		c = b
		d = h
		e = 0
		f = hA
		goto a
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Gh {
		goto gv
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = Gi
	if Gi != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
gv:
	akZ = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[123])))
	bQ = Fn3691(m, ak0)
	a = m.M
	if bQ == 0 {
		k = b
		l = 381
		goto c
	}
	ak1 = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[124])))
	ak2 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	Gk = *(*int32)(unsafe.Add(a, uint32(ak2)+72))
	if Gk == 0 {
		goto on
	}
	ak3 = m.T0[Gk].(func(*base.Module, int32, int32) int32)(m, bQ, Gj)
	a = m.M
	er = ak3
oo:
	if er != 0 {
		goto op
	}
	c = b
	d = 381
	e = 0
	f = bQ
	goto a
on:
	ak4 = m.Env.PyObject_GetAttr(m, bQ, Gj)
	a = m.M
	er = ak4
	goto oo
op:
	Gl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Gl {
		goto gw
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Gm
	if Gm != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
gw:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = er
	ak5 = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ak6
	hB = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hB == 0 {
		c = b
		d = 381
		e = er
		f = 0
		goto a
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < Gn {
		goto gx
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = Go
	if Go != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
gx:
	ak7 = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(ak7)+uint32(_consts[215])))
	ak9 = m.Env.PyDict_SetItem(m, b, ak8, hB)
	a = m.M
	if !(0 <= ak9) {
		c = b
		d = h
		e = 0
		f = hB
		goto a
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Gp {
		goto gy
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Gq
	if Gq != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
gy:
	ala = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[123])))
	bR = Fn3691(m, alb)
	a = m.M
	if bR == 0 {
		k = b
		l = 382
		goto c
	}
	alc = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[124])))
	ald = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	Gs = *(*int32)(unsafe.Add(a, uint32(ald)+72))
	if Gs == 0 {
		goto oq
	}
	ale = m.T0[Gs].(func(*base.Module, int32, int32) int32)(m, bR, Gr)
	a = m.M
	es = ale
or:
	if es != 0 {
		goto os
	}
	c = b
	d = 382
	e = 0
	f = bR
	goto a
oq:
	alf = m.Env.PyObject_GetAttr(m, bR, Gr)
	a = m.M
	es = alf
	goto or
os:
	Gt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Gt {
		goto gz
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Gu
	if Gu != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
gz:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = es
	alg = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alh
	hC = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hC == 0 {
		c = b
		d = 382
		e = es
		f = 0
		goto a
	}
	Gv = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Gv {
		goto gA
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Gw
	if Gw != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
gA:
	ali = m.G1
	alj = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[216])))
	alk = m.Env.PyDict_SetItem(m, b, alj, hC)
	a = m.M
	if !(0 <= alk) {
		c = b
		d = h
		e = 0
		f = hC
		goto a
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Gx {
		goto gB
	}
	Gy = Gx + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = Gy
	if Gy != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
gB:
	all = m.G1
	alm = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[123])))
	bS = Fn3691(m, alm)
	a = m.M
	if bS == 0 {
		k = b
		l = 383
		goto c
	}
	aln = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[124])))
	alo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	GA = *(*int32)(unsafe.Add(a, uint32(alo)+72))
	if GA == 0 {
		goto ot
	}
	alp = m.T0[GA].(func(*base.Module, int32, int32) int32)(m, bS, Gz)
	a = m.M
	et = alp
ou:
	if et != 0 {
		goto ov
	}
	c = b
	d = 383
	e = 0
	f = bS
	goto a
ot:
	alq = m.Env.PyObject_GetAttr(m, bS, Gz)
	a = m.M
	et = alq
	goto ou
ov:
	GB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < GB {
		goto gC
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = GC
	if GC != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = et
	alr = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = als
	hD = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hD == 0 {
		c = b
		d = 383
		e = et
		f = 0
		goto a
	}
	GD = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < GD {
		goto gD
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = GE
	if GE != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
gD:
	alt = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[217])))
	alv = m.Env.PyDict_SetItem(m, b, alu, hD)
	a = m.M
	if !(0 <= alv) {
		c = b
		d = h
		e = 0
		f = hD
		goto a
	}
	GF = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < GF {
		goto gE
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = GG
	if GG != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
gE:
	alw = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(alw)+uint32(_consts[123])))
	bT = Fn3691(m, alx)
	a = m.M
	if bT == 0 {
		k = b
		l = 384
		goto c
	}
	aly = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[124])))
	alz = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	GI = *(*int32)(unsafe.Add(a, uint32(alz)+72))
	if GI == 0 {
		goto ow
	}
	alA = m.T0[GI].(func(*base.Module, int32, int32) int32)(m, bT, GH)
	a = m.M
	eu = alA
ox:
	if eu != 0 {
		goto oy
	}
	c = b
	d = 384
	e = 0
	f = bT
	goto a
ow:
	alB = m.Env.PyObject_GetAttr(m, bT, GH)
	a = m.M
	eu = alB
	goto ox
oy:
	GJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < GJ {
		goto gF
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = GK
	if GK != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eu
	alC = m.G1
	alD = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alD
	hE = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hE == 0 {
		c = b
		d = 384
		e = eu
		f = 0
		goto a
	}
	GL = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < GL {
		goto gG
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = GM
	if GM != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
gG:
	alE = m.G1
	alF = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[218])))
	alG = m.Env.PyDict_SetItem(m, b, alF, hE)
	a = m.M
	if !(0 <= alG) {
		c = b
		d = h
		e = 0
		f = hE
		goto a
	}
	GN = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < GN {
		goto gH
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = GO
	if GO != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
gH:
	alH = m.G1
	alI = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[123])))
	bU = Fn3691(m, alI)
	a = m.M
	if bU == 0 {
		k = b
		l = 385
		goto c
	}
	alJ = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[124])))
	alK = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	GQ = *(*int32)(unsafe.Add(a, uint32(alK)+72))
	if GQ == 0 {
		goto oz
	}
	alL = m.T0[GQ].(func(*base.Module, int32, int32) int32)(m, bU, GP)
	a = m.M
	ev = alL
oA:
	if ev != 0 {
		goto oB
	}
	c = b
	d = 385
	e = 0
	f = bU
	goto a
oz:
	alM = m.Env.PyObject_GetAttr(m, bU, GP)
	a = m.M
	ev = alM
	goto oA
oB:
	GR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < GR {
		goto gI
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = GS
	if GS != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
gI:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ev
	alN = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alO
	hF = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hF == 0 {
		c = b
		d = 385
		e = ev
		f = 0
		goto a
	}
	GT = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < GT {
		goto gJ
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = GU
	if GU != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
gJ:
	alP = m.G1
	alQ = *(*int32)(unsafe.Add(a, uint32(alP)+uint32(_consts[219])))
	alR = m.Env.PyDict_SetItem(m, b, alQ, hF)
	a = m.M
	if !(0 <= alR) {
		c = b
		d = h
		e = 0
		f = hF
		goto a
	}
	GV = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < GV {
		goto gK
	}
	GW = GV + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = GW
	if GW != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
gK:
	alS = m.G1
	alT = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[123])))
	bV = Fn3691(m, alT)
	a = m.M
	if bV == 0 {
		k = b
		l = 386
		goto c
	}
	alU = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(alU)+uint32(_consts[124])))
	alV = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	GY = *(*int32)(unsafe.Add(a, uint32(alV)+72))
	if GY == 0 {
		goto oC
	}
	alW = m.T0[GY].(func(*base.Module, int32, int32) int32)(m, bV, GX)
	a = m.M
	ew = alW
oD:
	if ew != 0 {
		goto oE
	}
	c = b
	d = 386
	e = 0
	f = bV
	goto a
oC:
	alX = m.Env.PyObject_GetAttr(m, bV, GX)
	a = m.M
	ew = alX
	goto oD
oE:
	GZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < GZ {
		goto gL
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = G2
	if G2 != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ew
	alY = m.G1
	alZ = *(*int32)(unsafe.Add(a, uint32(alY)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alZ
	hG = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hG == 0 {
		c = b
		d = 386
		e = ew
		f = 0
		goto a
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < G4 {
		goto gM
	}
	Ha = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Ha
	if Ha != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
gM:
	al0 = m.G1
	al1 = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[220])))
	al2 = m.Env.PyDict_SetItem(m, b, al1, hG)
	a = m.M
	if !(0 <= al2) {
		c = b
		d = h
		e = 0
		f = hG
		goto a
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Hb {
		goto gN
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Hc
	if Hc != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
gN:
	al3 = m.G1
	al4 = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[123])))
	bW = Fn3691(m, al4)
	a = m.M
	if bW == 0 {
		k = b
		l = 387
		goto c
	}
	al5 = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[124])))
	al6 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	He = *(*int32)(unsafe.Add(a, uint32(al6)+72))
	if He == 0 {
		goto oF
	}
	al7 = m.T0[He].(func(*base.Module, int32, int32) int32)(m, bW, Hd)
	a = m.M
	ex = al7
oG:
	if ex != 0 {
		goto oH
	}
	c = b
	d = 387
	e = 0
	f = bW
	goto a
oF:
	al8 = m.Env.PyObject_GetAttr(m, bW, Hd)
	a = m.M
	ex = al8
	goto oG
oH:
	Hf = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Hf {
		goto gO
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Hg
	if Hg != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
gO:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ex
	al9 = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(al9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ama
	hH = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hH == 0 {
		c = b
		d = 387
		e = ex
		f = 0
		goto a
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Hh {
		goto gP
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Hi
	if Hi != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
gP:
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[221])))
	amd = m.Env.PyDict_SetItem(m, b, amc, hH)
	a = m.M
	if !(0 <= amd) {
		c = b
		d = h
		e = 0
		f = hH
		goto a
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Hj {
		goto gQ
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Hk
	if Hk != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
gQ:
	ame = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(ame)+uint32(_consts[123])))
	bX = Fn3691(m, amf)
	a = m.M
	if bX == 0 {
		k = b
		l = 388
		goto c
	}
	amg = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[124])))
	amh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	Hm = *(*int32)(unsafe.Add(a, uint32(amh)+72))
	if Hm == 0 {
		goto oI
	}
	ami = m.T0[Hm].(func(*base.Module, int32, int32) int32)(m, bX, Hl)
	a = m.M
	ey = ami
oJ:
	if ey != 0 {
		goto oK
	}
	c = b
	d = 388
	e = 0
	f = bX
	goto a
oI:
	amj = m.Env.PyObject_GetAttr(m, bX, Hl)
	a = m.M
	ey = amj
	goto oJ
oK:
	Hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Hn {
		goto gR
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Ho
	if Ho != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gR:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ey
	amk = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aml
	hI = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hI == 0 {
		c = b
		d = 388
		e = ey
		f = 0
		goto a
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Hp {
		goto gS
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Hq
	if Hq != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
gS:
	amm = m.G1
	amn = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[222])))
	amo = m.Env.PyDict_SetItem(m, b, amn, hI)
	a = m.M
	if !(0 <= amo) {
		c = b
		d = h
		e = 0
		f = hI
		goto a
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Hr {
		goto gT
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Hs
	if Hs != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
gT:
	amp = m.G1
	amq = *(*int32)(unsafe.Add(a, uint32(amp)+uint32(_consts[123])))
	bY = Fn3691(m, amq)
	a = m.M
	if bY == 0 {
		k = b
		l = 389
		goto c
	}
	amr = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[124])))
	ams = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	Hu = *(*int32)(unsafe.Add(a, uint32(ams)+72))
	if Hu == 0 {
		goto oL
	}
	amt = m.T0[Hu].(func(*base.Module, int32, int32) int32)(m, bY, Ht)
	a = m.M
	ez = amt
oM:
	if ez != 0 {
		goto oN
	}
	c = b
	d = 389
	e = 0
	f = bY
	goto a
oL:
	amu = m.Env.PyObject_GetAttr(m, bY, Ht)
	a = m.M
	ez = amu
	goto oM
oN:
	Hv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Hv {
		goto gU
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Hw
	if Hw != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gU:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ez
	amv = m.G1
	amw = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amw
	hJ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hJ == 0 {
		c = b
		d = 389
		e = ez
		f = 0
		goto a
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Hx {
		goto gV
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Hy
	if Hy != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
gV:
	amx = m.G1
	amy = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[223])))
	amz = m.Env.PyDict_SetItem(m, b, amy, hJ)
	a = m.M
	if !(0 <= amz) {
		c = b
		d = h
		e = 0
		f = hJ
		goto a
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Hz {
		goto gW
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = HA
	if HA != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
gW:
	amA = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(amA)+uint32(_consts[123])))
	bZ = Fn3691(m, amB)
	a = m.M
	if bZ == 0 {
		k = b
		l = 391
		goto c
	}
	amC = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[124])))
	amD = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	HC = *(*int32)(unsafe.Add(a, uint32(amD)+72))
	if HC == 0 {
		goto oO
	}
	amE = m.T0[HC].(func(*base.Module, int32, int32) int32)(m, bZ, HB)
	a = m.M
	eA = amE
oP:
	if eA != 0 {
		goto oQ
	}
	c = b
	d = 391
	e = 0
	f = bZ
	goto a
oO:
	amF = m.Env.PyObject_GetAttr(m, bZ, HB)
	a = m.M
	eA = amF
	goto oP
oQ:
	HD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < HD {
		goto gX
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = HE
	if HE != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
gX:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eA
	amG = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amH
	hK = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hK == 0 {
		c = b
		d = 391
		e = eA
		f = 0
		goto a
	}
	HF = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < HF {
		goto gY
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = HG
	if HG != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
gY:
	amI = m.G1
	amJ = *(*int32)(unsafe.Add(a, uint32(amI)+uint32(_consts[90])))
	amK = m.Env.PyDict_SetItem(m, b, amJ, hK)
	a = m.M
	if !(0 <= amK) {
		c = b
		d = h
		e = 0
		f = hK
		goto a
	}
	HH = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < HH {
		goto gZ
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = HI
	if HI != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
gZ:
	amL = m.G1
	amM = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[123])))
	b0 = Fn3691(m, amM)
	a = m.M
	if b0 == 0 {
		k = b
		l = 393
		goto c
	}
	amN = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[124])))
	amO = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	HK = *(*int32)(unsafe.Add(a, uint32(amO)+72))
	if HK == 0 {
		goto oR
	}
	amP = m.T0[HK].(func(*base.Module, int32, int32) int32)(m, b0, HJ)
	a = m.M
	eB = amP
oS:
	if eB != 0 {
		goto oT
	}
	c = b
	d = 393
	e = 0
	f = b0
	goto a
oR:
	amQ = m.Env.PyObject_GetAttr(m, b0, HJ)
	a = m.M
	eB = amQ
	goto oS
oT:
	HL = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < HL {
		goto g0
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = HM
	if HM != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
g0:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eB
	amR = m.G1
	amS = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amS
	hL = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hL == 0 {
		c = b
		d = 393
		e = eB
		f = 0
		goto a
	}
	HN = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < HN {
		goto g1
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = HO
	if HO != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
g1:
	amT = m.G1
	amU = *(*int32)(unsafe.Add(a, uint32(amT)+uint32(_consts[98])))
	amV = m.Env.PyDict_SetItem(m, b, amU, hL)
	a = m.M
	if !(0 <= amV) {
		c = b
		d = h
		e = 0
		f = hL
		goto a
	}
	HP = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < HP {
		goto g2
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = HQ
	if HQ != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
g2:
	amW = m.G1
	amX = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[123])))
	b1 = Fn3691(m, amX)
	a = m.M
	if b1 == 0 {
		k = b
		l = 394
		goto c
	}
	amY = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[124])))
	amZ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	HS = *(*int32)(unsafe.Add(a, uint32(amZ)+72))
	if HS == 0 {
		goto oU
	}
	am0 = m.T0[HS].(func(*base.Module, int32, int32) int32)(m, b1, HR)
	a = m.M
	eC = am0
oV:
	if eC != 0 {
		goto oW
	}
	c = b
	d = 394
	e = 0
	f = b1
	goto a
oU:
	am1 = m.Env.PyObject_GetAttr(m, b1, HR)
	a = m.M
	eC = am1
	goto oV
oW:
	HT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < HT {
		goto g3
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = HU
	if HU != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
g3:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eC
	am2 = m.G1
	am3 = *(*int32)(unsafe.Add(a, uint32(am2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = am3
	hM = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hM == 0 {
		c = b
		d = 394
		e = eC
		f = 0
		goto a
	}
	HV = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < HV {
		goto g4
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = HW
	if HW != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
g4:
	am4 = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[99])))
	am6 = m.Env.PyDict_SetItem(m, b, am5, hM)
	a = m.M
	if !(0 <= am6) {
		c = b
		d = h
		e = 0
		f = hM
		goto a
	}
	HX = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < HX {
		goto g5
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = HY
	if HY != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
g5:
	am7 = m.G1
	am8 = *(*int32)(unsafe.Add(a, uint32(am7)+uint32(_consts[123])))
	b2 = Fn3691(m, am8)
	a = m.M
	if b2 == 0 {
		k = b
		l = 395
		goto c
	}
	am9 = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[124])))
	ana = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	H0 = *(*int32)(unsafe.Add(a, uint32(ana)+72))
	if H0 == 0 {
		goto oX
	}
	anb = m.T0[H0].(func(*base.Module, int32, int32) int32)(m, b2, HZ)
	a = m.M
	eD = anb
oY:
	if eD != 0 {
		goto oZ
	}
	c = b
	d = 395
	e = 0
	f = b2
	goto a
oX:
	anc = m.Env.PyObject_GetAttr(m, b2, HZ)
	a = m.M
	eD = anc
	goto oY
oZ:
	H1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < H1 {
		goto g6
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = H2
	if H2 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
g6:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eD
	and = m.G1
	ane = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ane
	hN = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hN == 0 {
		c = b
		d = 395
		e = eD
		f = 0
		goto a
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < H3 {
		goto g7
	}
	H4 = H3 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = H4
	if H4 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
g7:
	anf = m.G1
	ang = *(*int32)(unsafe.Add(a, uint32(anf)+uint32(_consts[224])))
	anh = m.Env.PyDict_SetItem(m, b, ang, hN)
	a = m.M
	if !(0 <= anh) {
		c = b
		d = h
		e = 0
		f = hN
		goto a
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < H5 {
		goto g8
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = H6
	if H6 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
g8:
	ani = m.G1
	anj = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[123])))
	b3 = Fn3691(m, anj)
	a = m.M
	if b3 == 0 {
		k = b
		l = 396
		goto c
	}
	ank = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(ank)+uint32(_consts[124])))
	anl = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	H8 = *(*int32)(unsafe.Add(a, uint32(anl)+72))
	if H8 == 0 {
		goto o0
	}
	anm = m.T0[H8].(func(*base.Module, int32, int32) int32)(m, b3, H7)
	a = m.M
	eE = anm
o1:
	if eE != 0 {
		goto o2
	}
	c = b
	d = 396
	e = 0
	f = b3
	goto a
o0:
	ann = m.Env.PyObject_GetAttr(m, b3, H7)
	a = m.M
	eE = ann
	goto o1
o2:
	H9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < H9 {
		goto g9
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = Ia
	if Ia != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
g9:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eE
	ano = m.G1
	anp = *(*int32)(unsafe.Add(a, uint32(ano)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anp
	hO = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hO == 0 {
		c = b
		d = 396
		e = eE
		f = 0
		goto a
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Ib {
		goto ha
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Ic
	if Ic != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ha:
	anq = m.G1
	anr = *(*int32)(unsafe.Add(a, uint32(anq)+uint32(_consts[100])))
	ans = m.Env.PyDict_SetItem(m, b, anr, hO)
	a = m.M
	if !(0 <= ans) {
		c = b
		d = h
		e = 0
		f = hO
		goto a
	}
	Id = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Id {
		goto hb
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Ie
	if Ie != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
hb:
	ant = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[123])))
	b4 = Fn3691(m, anu)
	a = m.M
	if b4 == 0 {
		k = b
		l = 397
		goto c
	}
	anv = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[124])))
	anw = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	Ig = *(*int32)(unsafe.Add(a, uint32(anw)+72))
	if Ig == 0 {
		goto o3
	}
	anx = m.T0[Ig].(func(*base.Module, int32, int32) int32)(m, b4, If)
	a = m.M
	eF = anx
o4:
	if eF != 0 {
		goto o5
	}
	c = b
	d = 397
	e = 0
	f = b4
	goto a
o3:
	anz = m.Env.PyObject_GetAttr(m, b4, If)
	a = m.M
	eF = anz
	goto o4
o5:
	Ih = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Ih {
		goto hc
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ii
	if Ii != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eF
	anA = m.G1
	anB = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anB
	hP = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hP == 0 {
		c = b
		d = 397
		e = eF
		f = 0
		goto a
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < Ij {
		goto hd
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = Ik
	if Ik != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
hd:
	anC = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[225])))
	anE = m.Env.PyDict_SetItem(m, b, anD, hP)
	a = m.M
	if !(0 <= anE) {
		c = b
		d = h
		e = 0
		f = hP
		goto a
	}
	Il = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Il {
		goto he
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Im
	if Im != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
he:
	anF = m.G1
	anG = *(*int32)(unsafe.Add(a, uint32(anF)+uint32(_consts[123])))
	b5 = Fn3691(m, anG)
	a = m.M
	if b5 == 0 {
		k = b
		l = 398
		goto c
	}
	anH = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[124])))
	anI = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Io = *(*int32)(unsafe.Add(a, uint32(anI)+72))
	if Io == 0 {
		goto o6
	}
	anJ = m.T0[Io].(func(*base.Module, int32, int32) int32)(m, b5, In)
	a = m.M
	eG = anJ
o7:
	if eG != 0 {
		goto o8
	}
	c = b
	d = 398
	e = 0
	f = b5
	goto a
o6:
	anK = m.Env.PyObject_GetAttr(m, b5, In)
	a = m.M
	eG = anK
	goto o7
o8:
	Ip = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Ip {
		goto hf
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Iq
	if Iq != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
hf:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eG
	anL = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(anL)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anM
	hQ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hQ == 0 {
		c = b
		d = 398
		e = eG
		f = 0
		goto a
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Ir {
		goto hg
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = Is
	if Is != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
hg:
	anN = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(anN)+uint32(_consts[101])))
	anP = m.Env.PyDict_SetItem(m, b, anO, hQ)
	a = m.M
	if !(0 <= anP) {
		c = b
		d = h
		e = 0
		f = hQ
		goto a
	}
	It = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < It {
		goto hh
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Iu
	if Iu != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
hh:
	anQ = m.G1
	anR = *(*int32)(unsafe.Add(a, uint32(anQ)+uint32(_consts[123])))
	b6 = Fn3691(m, anR)
	a = m.M
	if b6 == 0 {
		k = b
		l = 399
		goto c
	}
	anS = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[124])))
	anT = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Iw = *(*int32)(unsafe.Add(a, uint32(anT)+72))
	if Iw == 0 {
		goto o9
	}
	anU = m.T0[Iw].(func(*base.Module, int32, int32) int32)(m, b6, Iv)
	a = m.M
	eH = anU
pa:
	if eH != 0 {
		goto pb
	}
	c = b
	d = 399
	e = 0
	f = b6
	goto a
o9:
	anV = m.Env.PyObject_GetAttr(m, b6, Iv)
	a = m.M
	eH = anV
	goto pa
pb:
	Ix = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ix {
		goto hi
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Iy
	if Iy != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
hi:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eH
	anW = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anX
	hR = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hR == 0 {
		c = b
		d = 399
		e = eH
		f = 0
		goto a
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Iz {
		goto hj
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = IA
	if IA != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
hj:
	anY = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(anY)+uint32(_consts[226])))
	an0 = m.Env.PyDict_SetItem(m, b, anZ, hR)
	a = m.M
	if !(0 <= an0) {
		c = b
		d = h
		e = 0
		f = hR
		goto a
	}
	IB = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < IB {
		goto hk
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = IC
	if IC != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
hk:
	an1 = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[123])))
	b7 = Fn3691(m, an2)
	a = m.M
	if b7 == 0 {
		k = b
		l = 400
		goto c
	}
	an3 = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(an3)+uint32(_consts[124])))
	an4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	IE = *(*int32)(unsafe.Add(a, uint32(an4)+72))
	if IE == 0 {
		goto pc
	}
	an5 = m.T0[IE].(func(*base.Module, int32, int32) int32)(m, b7, ID)
	a = m.M
	eI = an5
pd:
	if eI != 0 {
		goto pe
	}
	c = b
	d = 400
	e = 0
	f = b7
	goto a
pc:
	an6 = m.Env.PyObject_GetAttr(m, b7, ID)
	a = m.M
	eI = an6
	goto pd
pe:
	IF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < IF {
		goto hl
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = IG
	if IG != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
hl:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eI
	an7 = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = an8
	hS = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hS == 0 {
		c = b
		d = 400
		e = eI
		f = 0
		goto a
	}
	IH = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < IH {
		goto hm
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = II
	if II != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
hm:
	an9 = m.G1
	aoa = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[102])))
	aob = m.Env.PyDict_SetItem(m, b, aoa, hS)
	a = m.M
	if !(0 <= aob) {
		c = b
		d = h
		e = 0
		f = hS
		goto a
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < IJ {
		goto hn
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = IK
	if IK != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
hn:
	aoc = m.G1
	aod = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[123])))
	b8 = Fn3691(m, aod)
	a = m.M
	if b8 == 0 {
		p = b
		q = 401
		goto e
	}
	aoe = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[124])))
	aof = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	IM = *(*int32)(unsafe.Add(a, uint32(aof)+72))
	if IM == 0 {
		goto pf
	}
	aog = m.T0[IM].(func(*base.Module, int32, int32) int32)(m, b8, IL)
	a = m.M
	eJ = aog
pg:
	if eJ != 0 {
		goto ph
	}
	c = b
	d = 401
	e = 0
	f = b8
	goto a
pf:
	aoh = m.Env.PyObject_GetAttr(m, b8, IL)
	a = m.M
	eJ = aoh
	goto pg
ph:
	IN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < IN {
		goto ho
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = IO
	if IO != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ho:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eJ
	aoi = m.G1
	aoj = *(*int32)(unsafe.Add(a, uint32(aoi)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aoj
	hT = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hT == 0 {
		c = b
		d = 401
		e = eJ
		f = 0
		goto a
	}
	IP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < IP {
		goto hp
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = IQ
	if IQ != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
hp:
	aok = m.G1
	aol = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[103])))
	aom = m.Env.PyDict_SetItem(m, b, aol, hT)
	a = m.M
	if !(0 <= aom) {
		c = b
		d = h
		e = 0
		f = hT
		goto a
	}
	IR = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < IR {
		goto hq
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = IS
	if IS != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
hq:
	aon = m.G1
	aoo = *(*int32)(unsafe.Add(a, uint32(aon)+uint32(_consts[123])))
	b9 = Fn3691(m, aoo)
	a = m.M
	if b9 == 0 {
		p = b
		q = 403
		goto e
	}
	aop = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(aop)+uint32(_consts[124])))
	aoq = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	IU = *(*int32)(unsafe.Add(a, uint32(aoq)+72))
	if IU == 0 {
		goto pi
	}
	aor = m.T0[IU].(func(*base.Module, int32, int32) int32)(m, b9, IT)
	a = m.M
	eK = aor
pj:
	if eK != 0 {
		goto pk
	}
	c = b
	d = 403
	e = 0
	f = b9
	goto a
pi:
	aos = m.Env.PyObject_GetAttr(m, b9, IT)
	a = m.M
	eK = aos
	goto pj
pk:
	IV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < IV {
		goto hr
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = IW
	if IW != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
hr:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eK
	aot = m.G1
	aou = *(*int32)(unsafe.Add(a, uint32(aot)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aou
	hU = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hU == 0 {
		c = b
		d = 403
		e = eK
		f = 0
		goto a
	}
	IX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < IX {
		goto hs
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = IY
	if IY != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
hs:
	aov = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[48])))
	aox = m.Env.PyDict_SetItem(m, b, aow, hU)
	a = m.M
	if !(0 <= aox) {
		c = b
		d = h
		e = 0
		f = hU
		goto a
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < IZ {
		goto ht
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = I0
	if I0 != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
ht:
	aoy = m.G1
	aoz = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[123])))
	ca = Fn3691(m, aoz)
	a = m.M
	if ca == 0 {
		p = b
		q = 404
		goto e
	}
	aoA = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[124])))
	aoB = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	I2 = *(*int32)(unsafe.Add(a, uint32(aoB)+72))
	if I2 == 0 {
		goto pl
	}
	aoC = m.T0[I2].(func(*base.Module, int32, int32) int32)(m, ca, I1)
	a = m.M
	eL = aoC
pm:
	if eL != 0 {
		goto pn
	}
	c = b
	d = 404
	e = 0
	f = ca
	goto a
pl:
	aoD = m.Env.PyObject_GetAttr(m, ca, I1)
	a = m.M
	eL = aoD
	goto pm
pn:
	I3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < I3 {
		goto hu
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = I4
	if I4 != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
hu:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eL
	aoE = m.G1
	aoF = *(*int32)(unsafe.Add(a, uint32(aoE)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aoF
	hV = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hV == 0 {
		c = b
		d = 404
		e = eL
		f = 0
		goto a
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < I5 {
		goto hv
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = I6
	if I6 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
hv:
	aoG = m.G1
	aoH = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[51])))
	aoI = m.Env.PyDict_SetItem(m, b, aoH, hV)
	a = m.M
	if !(0 <= aoI) {
		c = b
		d = h
		e = 0
		f = hV
		goto a
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < I7 {
		goto hw
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = I8
	if I8 != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
hw:
	I9 = m.G1
	aoJ = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[105])))
	aoK = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[227])))
	aoL = m.Env.PyDict_SetItem(m, b, aoJ, aoK)
	a = m.M
	if aoL < 0 {
		p = b
		q = h
		goto e
	}
	Ja = m.G1
	aoM = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[106])))
	aoN = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[227])))
	aoO = m.Env.PyDict_SetItem(m, b, aoM, aoN)
	a = m.M
	if aoO < 0 {
		p = b
		q = h
		goto e
	}
	Jb = m.G1
	aoP = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[37])))
	aoQ = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[228])))
	aoR = m.Env.PyDict_SetItem(m, b, aoP, aoQ)
	a = m.M
	if aoR < 0 {
		p = b
		q = h
		goto e
	}
	Jc = m.G1
	aoS = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[35])))
	aoT = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[228])))
	aoU = m.Env.PyDict_SetItem(m, b, aoS, aoT)
	a = m.M
	if aoU < 0 {
		p = b
		q = h
		goto e
	}
	Jd = m.G1
	aoV = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[39])))
	aoW = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[228])))
	aoX = m.Env.PyDict_SetItem(m, b, aoV, aoW)
	a = m.M
	if aoX < 0 {
		p = b
		q = h
		goto e
	}
	Je = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[34])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[228])))
	ao0 = m.Env.PyDict_SetItem(m, b, aoY, aoZ)
	a = m.M
	if ao0 < 0 {
		p = b
		q = h
		goto e
	}
	Jf = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[36])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[228])))
	ao3 = m.Env.PyDict_SetItem(m, b, ao1, ao2)
	a = m.M
	if ao3 < 0 {
		p = b
		q = h
		goto e
	}
	ao4 = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[123])))
	cb = Fn3691(m, ao5)
	a = m.M
	if cb == 0 {
		p = b
		q = 414
		goto e
	}
	ao6 = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[124])))
	ao7 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	Jh = *(*int32)(unsafe.Add(a, uint32(ao7)+72))
	if Jh == 0 {
		goto po
	}
	ao8 = m.T0[Jh].(func(*base.Module, int32, int32) int32)(m, cb, Jg)
	a = m.M
	eM = ao8
pp:
	if eM != 0 {
		goto pq
	}
	c = b
	d = 414
	e = 0
	f = cb
	goto a
po:
	ao9 = m.Env.PyObject_GetAttr(m, cb, Jg)
	a = m.M
	eM = ao9
	goto pp
pq:
	Ji = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Ji {
		goto hx
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Jj
	if Jj != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eM
	apa = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apb
	hW = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hW == 0 {
		c = b
		d = 414
		e = eM
		f = 0
		goto a
	}
	Jk = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < Jk {
		goto hy
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = Jl
	if Jl != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
hy:
	apc = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[107])))
	ape = m.Env.PyDict_SetItem(m, b, apd, hW)
	a = m.M
	if !(0 <= ape) {
		c = b
		d = h
		e = 0
		f = hW
		goto a
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Jm {
		goto hz
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Jn
	if Jn != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
hz:
	apf = m.G1
	apg = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[123])))
	cc = Fn3691(m, apg)
	a = m.M
	if cc == 0 {
		p = b
		q = 415
		goto e
	}
	aph = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[124])))
	api = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	Jp = *(*int32)(unsafe.Add(a, uint32(api)+72))
	if Jp == 0 {
		goto pr
	}
	apj = m.T0[Jp].(func(*base.Module, int32, int32) int32)(m, cc, Jo)
	a = m.M
	eN = apj
ps:
	if eN != 0 {
		goto pt
	}
	c = b
	d = 415
	e = 0
	f = cc
	goto a
pr:
	apk = m.Env.PyObject_GetAttr(m, cc, Jo)
	a = m.M
	eN = apk
	goto ps
pt:
	Jq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Jq {
		goto hA
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Jr
	if Jr != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
hA:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eN
	apl = m.G1
	apm = *(*int32)(unsafe.Add(a, uint32(apl)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apm
	hX = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hX == 0 {
		c = b
		d = 415
		e = eN
		f = 0
		goto a
	}
	Js = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Js {
		goto hB
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Jt
	if Jt != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
hB:
	apn = m.G1
	apo = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[108])))
	app = m.Env.PyDict_SetItem(m, b, apo, hX)
	a = m.M
	if !(0 <= app) {
		c = b
		d = h
		e = 0
		f = hX
		goto a
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Ju {
		goto hC
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Jv
	if Jv != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
hC:
	apq = m.G1
	apr = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[123])))
	cd = Fn3691(m, apr)
	a = m.M
	if cd == 0 {
		p = b
		q = 416
		goto e
	}
	aps = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[124])))
	apt = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	Jx = *(*int32)(unsafe.Add(a, uint32(apt)+72))
	if Jx == 0 {
		goto pu
	}
	apu = m.T0[Jx].(func(*base.Module, int32, int32) int32)(m, cd, Jw)
	a = m.M
	eO = apu
pv:
	if eO != 0 {
		goto pw
	}
	c = b
	d = 416
	e = 0
	f = cd
	goto a
pu:
	apv = m.Env.PyObject_GetAttr(m, cd, Jw)
	a = m.M
	eO = apv
	goto pv
pw:
	Jy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Jy {
		goto hD
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Jz
	if Jz != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
hD:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eO
	apw = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apx
	hY = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hY == 0 {
		c = b
		d = 416
		e = eO
		f = 0
		goto a
	}
	JA = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < JA {
		goto hE
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = JB
	if JB != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
hE:
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[111])))
	apA = m.Env.PyDict_SetItem(m, b, apz, hY)
	a = m.M
	if !(0 <= apA) {
		c = b
		d = h
		e = 0
		f = hY
		goto a
	}
	JC = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < JC {
		goto hF
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = JD
	if JD != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
hF:
	apB = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(apB)+uint32(_consts[123])))
	ce = Fn3691(m, apC)
	a = m.M
	if ce == 0 {
		p = b
		q = 417
		goto e
	}
	apD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[124])))
	apE = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	JF = *(*int32)(unsafe.Add(a, uint32(apE)+72))
	if JF == 0 {
		goto px
	}
	apF = m.T0[JF].(func(*base.Module, int32, int32) int32)(m, ce, JE)
	a = m.M
	eP = apF
py:
	if eP != 0 {
		goto pz
	}
	c = b
	d = 417
	e = 0
	f = ce
	goto a
px:
	apG = m.Env.PyObject_GetAttr(m, ce, JE)
	a = m.M
	eP = apG
	goto py
pz:
	JG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < JG {
		goto hG
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = JH
	if JH != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
hG:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eP
	apH = m.G1
	apI = *(*int32)(unsafe.Add(a, uint32(apH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apI
	hZ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hZ == 0 {
		c = b
		d = 417
		e = eP
		f = 0
		goto a
	}
	JI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < JI {
		goto hH
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = JJ
	if JJ != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
hH:
	apJ = m.G1
	apK = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[112])))
	apL = m.Env.PyDict_SetItem(m, b, apK, hZ)
	a = m.M
	if !(0 <= apL) {
		c = b
		d = h
		e = 0
		f = hZ
		goto a
	}
	JK = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < JK {
		goto hI
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = JL
	if JL != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
hI:
	apM = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(apM)+uint32(_consts[123])))
	cf = Fn3691(m, apN)
	a = m.M
	if cf == 0 {
		p = b
		q = 418
		goto e
	}
	apO = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[124])))
	apP = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	JN = *(*int32)(unsafe.Add(a, uint32(apP)+72))
	if JN == 0 {
		goto pA
	}
	apQ = m.T0[JN].(func(*base.Module, int32, int32) int32)(m, cf, JM)
	a = m.M
	eQ = apQ
pB:
	if eQ != 0 {
		goto pC
	}
	c = b
	d = 418
	e = 0
	f = cf
	goto a
pA:
	apR = m.Env.PyObject_GetAttr(m, cf, JM)
	a = m.M
	eQ = apR
	goto pB
pC:
	JO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < JO {
		goto hJ
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = JP
	if JP != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
hJ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eQ
	apS = m.G1
	apT = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apT
	h0 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h0 == 0 {
		c = b
		d = 418
		e = eQ
		f = 0
		goto a
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < JQ {
		goto hK
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = JR
	if JR != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
hK:
	apU = m.G1
	apV = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[229])))
	apW = m.Env.PyDict_SetItem(m, b, apV, h0)
	a = m.M
	if !(0 <= apW) {
		c = b
		d = h
		e = 0
		f = h0
		goto a
	}
	JS = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < JS {
		goto hL
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = JT
	if JT != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
hL:
	apX = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[123])))
	cg = Fn3691(m, apY)
	a = m.M
	if cg == 0 {
		p = b
		q = 419
		goto e
	}
	apZ = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(apZ)+uint32(_consts[124])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	JV = *(*int32)(unsafe.Add(a, uint32(ap0)+72))
	if JV == 0 {
		goto pD
	}
	ap1 = m.T0[JV].(func(*base.Module, int32, int32) int32)(m, cg, JU)
	a = m.M
	eR = ap1
pE:
	if eR != 0 {
		goto pF
	}
	c = b
	d = 419
	e = 0
	f = cg
	goto a
pD:
	ap2 = m.Env.PyObject_GetAttr(m, cg, JU)
	a = m.M
	eR = ap2
	goto pE
pF:
	JW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < JW {
		goto hM
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = JX
	if JX != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
hM:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eR
	ap3 = m.G1
	ap4 = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ap4
	h1 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h1 == 0 {
		c = b
		d = 419
		e = eR
		f = 0
		goto a
	}
	JY = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < JY {
		goto hN
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = JZ
	if JZ != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
hN:
	ap5 = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[230])))
	ap7 = m.Env.PyDict_SetItem(m, b, ap6, h1)
	a = m.M
	if !(0 <= ap7) {
		c = b
		d = h
		e = 0
		f = h1
		goto a
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < J0 {
		goto hO
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = J1
	if J1 != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
hO:
	ap8 = m.G1
	ap9 = *(*int32)(unsafe.Add(a, uint32(ap8)+uint32(_consts[123])))
	ch = Fn3691(m, ap9)
	a = m.M
	if ch == 0 {
		p = b
		q = 420
		goto e
	}
	aqa = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[124])))
	aqb = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	J3 = *(*int32)(unsafe.Add(a, uint32(aqb)+72))
	if J3 == 0 {
		goto pG
	}
	aqc = m.T0[J3].(func(*base.Module, int32, int32) int32)(m, ch, J2)
	a = m.M
	eS = aqc
pH:
	if eS != 0 {
		goto pI
	}
	c = b
	d = 420
	e = 0
	f = ch
	goto a
pG:
	aqd = m.Env.PyObject_GetAttr(m, ch, J2)
	a = m.M
	eS = aqd
	goto pH
pI:
	J4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < J4 {
		goto hP
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = J5
	if J5 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
hP:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eS
	aqe = m.G1
	aqf = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aqf
	h2 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h2 == 0 {
		c = b
		d = 420
		e = eS
		f = 0
		goto a
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < J6 {
		goto hQ
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = J7
	if J7 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
hQ:
	aqg = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[231])))
	aqi = m.Env.PyDict_SetItem(m, b, aqh, h2)
	a = m.M
	if !(0 <= aqi) {
		c = b
		d = h
		e = 0
		f = h2
		goto a
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < J8 {
		goto hR
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = J9
	if J9 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
hR:
	Ka = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[232])))
	aqk = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[228])))
	aql = m.Env.PyDict_SetItem(m, b, aqj, aqk)
	a = m.M
	if aql < 0 {
		p = b
		q = h
		goto e
	}
	aqm = m.G1
	aqn = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[123])))
	ci = Fn3691(m, aqn)
	a = m.M
	if ci == 0 {
		p = b
		q = 423
		goto e
	}
	aqo = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[124])))
	aqp = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	Kc = *(*int32)(unsafe.Add(a, uint32(aqp)+72))
	if Kc == 0 {
		goto pJ
	}
	aqq = m.T0[Kc].(func(*base.Module, int32, int32) int32)(m, ci, Kb)
	a = m.M
	eT = aqq
pK:
	if eT != 0 {
		goto pL
	}
	c = b
	d = 423
	e = 0
	f = ci
	goto a
pJ:
	aqr = m.Env.PyObject_GetAttr(m, ci, Kb)
	a = m.M
	eT = aqr
	goto pK
pL:
	Kd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Kd {
		goto hS
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Ke
	if Ke != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
hS:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eT
	aqs = m.G1
	aqt = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aqt
	h3 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h3 == 0 {
		c = b
		d = 423
		e = eT
		f = 0
		goto a
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < Kf {
		goto hT
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = Kg
	if Kg != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
hT:
	aqu = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[234])))
	aqw = m.Env.PyDict_SetItem(m, b, aqv, h3)
	a = m.M
	if !(0 <= aqw) {
		c = b
		d = h
		e = 0
		f = h3
		goto a
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Kh {
		goto hU
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Ki
	if Ki != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
hU:
	Kj = 0
	Kk = m.G1
	aqx = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[1])))
	aqy = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[235])))
	aqz = m.Env.PyDict_SetItem(m, aqx, aqy, b)
	a = m.M
	if !(Kj <= aqz) {
		c = b
		d = 252
		e = 0
		f = Kj
		goto a
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Kl {
		goto hV
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Km
	if Km != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
hV:
	J = m.Env.PySet_New(m, int32(0))
	a = m.M
	if J == 0 {
		i = t
		j = 425
		goto b
	}
	aqA = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[232])))
	aqC = m.Env.PySet_Add(m, J, aqB)
	a = m.M
	if aqC < 0 {
		goto K
	}
	aqD = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[234])))
	aqF = m.Env.PySet_Add(m, J, aqE)
	a = m.M
	if aqF < 0 {
		goto K
	}
	Kn = m.G1
	aqG = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[1])))
	aqH = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[236])))
	aqI = m.Env.PyDict_SetItem(m, aqG, aqH, J)
	a = m.M
	if !(0 <= aqI) {
		k = J
		l = 425
		goto c
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Ko {
		goto hW
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Kp
	if Kp != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
hW:
	aqJ = m.G1
	aqK = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[26])))
	h4 = Fn3691(m, aqK)
	a = m.M
	if h4 == 0 {
		i = t
		j = 427
		goto b
	}
	aqL = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[12])))
	ik = Fn3691(m, aqM)
	a = m.M
	if ik == 0 {
		h7 = 427
		h8 = h4
		h9 = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ik
	h5 = Fn3692(m, h4, g+52, -2147483647)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Kq {
		goto hX
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Kr
	if Kr != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
hX:
	Ks = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < Ks {
		goto hY
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Kt
	if Kt != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
hY:
	if h5 == 0 {
		i = t
		j = 427
		goto b
	}
	Ku = 0
	Kv = m.G1
	aqN = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[1])))
	aqO = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[237])))
	aqP = m.Env.PyDict_SetItem(m, aqN, aqO, h5)
	a = m.M
	if !(Ku <= aqP) {
		c = h5
		d = 427
		e = 0
		f = Ku
		goto a
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Kw {
		goto hZ
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Kx
	if Kx != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
hZ:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		i = t
		j = 430
		goto b
	}
	Ky = m.G1
	aqQ = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[238])))
	aqR = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[239])))
	aqS = m.Env.PyDict_SetItem(m, H, aqQ, aqR)
	a = m.M
	if aqS < 0 {
		goto L
	}
	Kz = m.G1
	aqT = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[240])))
	aqU = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[241])))
	aqV = m.Env.PyDict_SetItem(m, H, aqT, aqU)
	a = m.M
	if aqV < 0 {
		goto L
	}
	il = m.G1
	aqW = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[242])))
	aqX = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[243])))
	aqY = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[244])))
	cj = Fn3694(m, il+783184, aqW, aqX, aqY, aqZ)
	a = m.M
	if cj == 0 {
		k = H
		l = 430
		goto c
	}
	aq0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = H
	im = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < im {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = im + 1
	if im == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = im
	if im != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	KA = 0
	KB = m.G1
	aq1 = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[1])))
	aq2 = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[242])))
	aq3 = m.Env.PyDict_SetItem(m, aq1, aq2, cj)
	a = m.M
	if !(KA <= aq3) {
		h7 = 430
		h8 = cj
		h9 = KA
		goto j
	}
	KC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < KC {
		goto h0
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = KD
	if KD != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
h0:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		i = t
		j = 460
		goto b
	}
	KE = m.G1
	aq4 = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[240])))
	aq5 = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[245])))
	aq6 = m.Env.PyDict_SetItem(m, ck, aq4, aq5)
	a = m.M
	if aq6 < 0 {
		goto M
	}
	in = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[246])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[243])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	ara = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[247])))
	cl = Fn3694(m, in+783200, aq7, aq8, aq9, ara)
	a = m.M
	if cl == 0 {
		goto M
	}
	arb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = ck
	io = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < io {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = io + 1
	if io == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = io
	if io != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
l:
	KF = 0
	KG = m.G1
	arc = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[1])))
	ard = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[246])))
	are = m.Env.PyDict_SetItem(m, arc, ard, cl)
	a = m.M
	if !(KF <= are) {
		c = cl
		d = 460
		e = 0
		f = KF
		goto a
	}
	KH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < KH {
		goto h1
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = KI
	if KI != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
h1:
	h6 = m.Env.PyDict_New(m)
	a = m.M
	if h6 == 0 {
		goto f
	}
	KJ = 0
	KK = m.G1
	arf = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[1])))
	arg = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[248])))
	arh = m.Env.PyDict_SetItem(m, arf, arg, h6)
	a = m.M
	if !(KJ <= arh) {
		c = h6
		d = 1
		e = 0
		f = KJ
		goto a
	}
	KL = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < KL {
		goto g
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = KM
	if KM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	goto g
h6:
	arp = m.Env.PyErr_Occurred(m)
	a = m.M
	if arp != 0 {
		goto g
	}
	arq = m.G1
	arr = m.G3
	ars = *(*int32)(unsafe.Add(a, uint32(arr)))
	m.Env.PyErr_SetString(m, ars, arq+72206)
	a = m.M
	goto g
h8:
	K5 = 0
	goto h9
}
