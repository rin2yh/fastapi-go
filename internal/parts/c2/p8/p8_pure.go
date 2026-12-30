//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p7"
	"unsafe"
)

func Fn1200(m *base.Module, l0 int32) int32 {
	a := m.M
	var K5, g, K6, jD, K7, K8, K9, jE, jF, it, iN, jG, jH, jI, jJ, jK int32
	var jL, iO, La, Lb, Lc, Ld, iP, jM, iQ, jN, Le, jO, iR, Lf, jP, Lg int32
	var jQ, jR, jS, jT, jU, jV, jW, iS, u, ia, jX, jY, iT, Lh, Li, eU int32
	var iu, cm, Lj, Lk, jZ, j0, Ll, j1, j2, iU, ib, Lm, Ln, iV, iv, iW int32
	var iX, iw, ix, iY, iy, iZ, i0, Lo, Lp, j3, j4, iz, Lq, iA, j5, j6 int32
	var Lr, j7, j8, Ls, j9, ka, Lt, kb, kc, kd, i1, ke, kf, Lu, Lv, Lw int32
	var kg, Lx, kh, Ly, Lz, ki, ic, kj, kk, kl, km, LA, LB, kn, LC, LD int32
	var LE, LF, i2, LG, LH, LI, LJ, i3, LK, LL, ko, LM, LN, I, i4, LO int32
	var LP, LQ, kp, LR, kq, LS, kr, cn, ks, LT, kt, eV, LU, LV, LW, ku int32
	var kv, kw, kx, ky, LX, i5, kz, LY, co, kA, LZ, kB, eW, L0, L3, L5 int32
	var kC, kD, kE, kF, kG, L7, i6, kH, Ma, cp, kI, Mb, kJ, eX, Mc, Md int32
	var Me, kK, kL, kM, kN, i7, Mf, i8, Mg, Mh, cq, kO, Mi, kP, eY, Mj int32
	var Mk, Ml, kQ, kR, kS, kT, iB, Mm, Mn, t, Mo, Mp, y, kU, kV, iC int32
	var kW, eZ, kX, Mq, Mr, Ms, kY, kZ, e0, Mt, Mu, Mv, k0, k1, k2, k3 int32
	var Mw, Mx, id, iD, k4, k5, k6, k7, k8, k9, i9, My, la, Mz, MA, lb int32
	var MB, MC, z, MD, ME, MF, MG, lc, ld, le, lf, lg, ie, MH, MI, e1 int32
	var lh, MJ, MK, ML, li, lj, ig, MM, MN, MO, ja, MP, r, ih, lk, ll int32
	var lm, ln, A, lo, e2, lp, MQ, MR, MS, lq, lr, e3, ls, MT, MU, MV int32
	var lt, lu, e4, lv, MW, MX, MY, lw, lx, e5, ly, MZ, M0, M1, lz, lA int32
	var e6, M2, M3, M4, lB, lC, lD, lE, jb, M5, M6, lF, M7, cr, lG, M8 int32
	var lH, e7, M9, Na, Nb, lI, lJ, lK, lL, iE, Nc, Nd, Ne, v, jc, lM int32
	var lN, e8, lO, e9, lP, Nf, Ng, Nh, lQ, lR, fa, lS, Ni, Nj, Nk, lT int32
	var lU, fb, Nl, Nm, Nn, lV, lW, lX, lY, jd, No, Np, B, lZ, l1, iF int32
	var l2, fc, l3, Nq, Nr, Ns, l4, l5, fd, Nt, Nu, Nv, l6, l7, l8, l9 int32
	var iG, Nw, Nx, Ny, Nz, C, ma, mb, iH, mc, fe, md, NA, NB, NC, me int32
	var mf, ff, ND, NE, NF, mg, mh, mi, mj, je, NG, NH, mk, NI, fg, jf int32
	var NJ, ml, mm, ii, NK, NL, NM, NN, NO, w, jg, mn, mo, fh, mp, fi int32
	var mq, NP, NQ, NR, mr, ms, fj, mt, NS, NT, NU, mu, mv, fk, NV, NW int32
	var NX, mw, mx, my, mz, cs, NY, NZ, N0, N1, N2, N3, N4, s, ij, mA int32
	var mB, mC, mD, D, mE, fl, mF, N5, N6, N7, mG, mH, fm, mI, N8, N9 int32
	var Oa, mJ, mK, fn, mL, Ob, Oc, Od, mM, mN, fo, mO, Oe, Of, Og, mP int32
	var mQ, fp, Oh, Oi, Oj, mR, mS, mT, mU, x, Ok, Ol, Om, On, Oo, Op int32
	var Oq, Or, Os, Ot, Ou, Ov, fq, E, Ow, Ox, Oy, Oz, OA, OB, OC, OD int32
	var OE, OF, jh, mV, fr, OG, OH, OI, mW, mX, mY, mZ, m0, ji, OJ, OK int32
	var m1, OL, ct, m2, OM, m3, fs, ON, OO, OP, m4, m5, m6, m7, jj, OQ int32
	var OR, m8, OS, ft, m9, OT, na, nb, jk, OU, OV, nc, OW, fu, jl, OX int32
	var nd, ne, jm, OY, OZ, nf, O0, cu, ng, O1, nh, fv, O2, O3, O4, ni int32
	var nj, nk, nl, jn, O5, O6, nm, O7, fw, jo, O8, nn, no, jp, O9, Pa int32
	var np, Pb, cv, nq, Pc, nr, fx, Pd, Pe, Pf, ns, nt, nu, nv, K, Pg int32
	var Ph, Pi, Pj, Pk, fy, fz, Pl, Pm, Pn, jq, nw, fA, Po, Pp, Pq, nx int32
	var ny, nz, nA, nB, Pr, Ps, L, Pt, nC, Pu, nD, Pv, Pw, cw, nE, nF int32
	var nG, nH, Px, Py, Pz, nI, nJ, PA, PB, N, PC, nK, PD, nL, PE, PF int32
	var cx, nM, nN, jr, nO, PG, PH, PI, nP, nQ, iI, PJ, PK, PL, PM, F int32
	var nR, nS, iJ, nT, fB, nU, PN, PO, PP, nV, nW, fC, PQ, PR, PS, nX int32
	var nY, nZ, n0, iK, PT, PU, PV, PW, G, n1, n2, iL, n3, fD, n4, PX int32
	var PY, PZ, n5, n6, fE, P0, P1, P2, n7, n8, n9, oa, js, P3, P4, ob int32
	var P5, fF, jt, P6, oc, od, ju, P7, P8, oe, P9, cy, of, Qa, og, fG int32
	var Qb, Qc, Qd, oh, oi, oj, ok, Qe, Qf, fH, ol, om, Qg, Qh, Qi, on int32
	var oo, jv, Qj, Qk, Ql, Qm, b, op, h, Qn, Qo, O, Qp, oq, Qq, or int32
	var Qr, Qs, cz, os, ot, Qt, Qu, fI, ou, ov, ow, Qv, Qw, Qx, ox, oy int32
	var oz, Qy, Qz, P, QA, oA, QB, oB, QC, QD, cA, oC, oD, QE, QF, fJ int32
	var oE, oF, oG, QG, QH, QI, oH, oI, oJ, QJ, QK, Q, QL, oK, QM, oL int32
	var QN, QO, cB, oM, oN, QP, QQ, fK, oO, oP, oQ, QR, QS, QT, oR, oS int32
	var oT, QU, QV, R, QW, oU, QX, oV, QY, QZ, cC, oW, oX, Q0, Q1, fL int32
	var oY, oZ, o0, Q2, Q3, Q4, o1, o2, o3, Q5, Q6, S, Q7, o4, Q8, o5 int32
	var Q9, Ra, cD, o6, o7, Rb, Rc, fM, o8, o9, pa, Rd, Re, Rf, pb, pc int32
	var pd, Rg, Rh, T, Ri, pe, Rj, pf, Rk, Rl, cE, pg, ph, Rm, Rn, fN int32
	var pi, pj, pk, Ro, Rp, Rq, pl, pm, pn, Rr, Rs, U, Rt, po, Ru, pp int32
	var Rv, Rw, cF, pq, pr, Rx, Ry, fO, ps, pt, pu, Rz, RA, RB, pv, pw int32
	var px, RC, RD, V, RE, py, RF, pz, RG, RH, cG, pA, pB, RI, RJ, fP int32
	var pC, pD, pE, RK, RL, RM, pF, pG, pH, RN, RO, W, RP, pI, RQ, pJ int32
	var RR, RS, cH, pK, pL, RT, RU, fQ, pM, pN, pO, RV, RW, RX, pP, pQ int32
	var pR, RY, RZ, X, R0, pS, R1, pT, R2, R3, cI, pU, pV, R4, R5, fR int32
	var pW, pX, pY, R6, R7, R8, pZ, p0, p1, R9, Sa, Y, Sb, p2, Sc, p3 int32
	var Sd, Se, cJ, p4, p5, Sf, Sg, fS, p6, p7, p8, Sh, Si, Sj, p9, qa int32
	var qb, Sk, Sl, Z, Sm, qc, Sn, qd, So, Sp, cK, qe, qf, Sq, Sr, fT int32
	var qg, qh, qi, Ss, St, Su, qj, qk, ql, Sv, Sw, aa, Sx, qm, Sy, qn int32
	var Sz, SA, cL, qo, qp, SB, SC, fU, qq, qr, qs, SD, SE, SF, qt, qu int32
	var qv, SG, SH, ab, SI, qw, SJ, qx, SK, SL, cM, qy, qz, SM, SN, fV int32
	var qA, qB, qC, SO, SP, SQ, qD, qE, qF, SR, SS, ac, ST, qG, SU, qH int32
	var SV, SW, cN, qI, qJ, SX, SY, fW, qK, qL, qM, SZ, S0, S1, qN, qO int32
	var qP, S2, S3, ad, S4, qQ, S5, qR, S6, S7, cO, qS, qT, S8, S9, fX int32
	var qU, qV, qW, Ta, Tb, Tc, qX, qY, qZ, Td, Te, ae, Tf, q0, Tg, q1 int32
	var Th, Ti, cP, q2, q3, Tj, Tk, fY, q4, q5, q6, Tl, Tm, Tn, q7, q8 int32
	var q9, To, Tp, af, Tq, ra, Tr, rb, Ts, Tt, cQ, rc, rd, Tu, Tv, fZ int32
	var re, rf, rg, Tw, Tx, Ty, rh, ri, rj, Tz, TA, ag, TB, rk, TC, rl int32
	var TD, TE, cR, rm, rn, TF, TG, f0, ro, rp, rq, TH, TI, TJ, rr, rs int32
	var rt, TK, TL, ah, TM, ru, TN, rv, TO, TP, cS, rw, rx, TQ, TR, f1 int32
	var ry, rz, rA, TS, TT, TU, rB, rC, rD, TV, TW, ai, TX, rE, TY, rF int32
	var TZ, T1, cT, rG, rH, T2, T3, f2, rI, rJ, rK, T4, T5, T6, rL, rM int32
	var rN, T7, T8, aj, T9, rO, Ua, rP, Ub, Uc, cU, rQ, rR, Ud, Ue, f3 int32
	var rS, rT, rU, Uf, Ug, Uh, rV, rW, rX, Ui, Uj, ak, Uk, rY, Ul, rZ int32
	var Um, Un, cV, r0, r1, Uo, Up, f4, r2, r3, r4, Uq, Ur, Us, r5, r6 int32
	var r7, Ut, Uu, al, Uv, r8, Uw, r9, Ux, Uy, cW, sa, sb, Uz, UA, f5 int32
	var sc, sd, se, UB, UC, UD, sf, sg, sh, UE, UF, am, UG, si, UH, sj int32
	var UI, UJ, cX, sk, sl, UK, UL, f6, sm, sn, so, UM, UN, UO, sp, sq int32
	var sr, UP, UQ, an, UR, ss, US, st, UT, UU, cY, su, sv, UV, UW, f7 int32
	var sw, sx, sy, UX, UY, UZ, sz, sA, sB, U0, U1, ao, U2, sC, U3, sD int32
	var U4, U5, cZ, sE, sF, U6, U7, f8, sG, sH, sI, U8, U9, Va, sJ, sK int32
	var sL, Vb, Vc, ap, Vd, sM, Ve, sN, Vf, Vg, c0, sO, sP, Vh, Vi, f9 int32
	var sQ, sR, sS, Vj, Vk, Vl, sT, sU, sV, Vm, Vn, aq, Vo, sW, Vp, sX int32
	var Vq, Vr, c1, sY, sZ, Vs, Vt, ga, s0, s1, s2, Vu, Vv, Vw, s3, s4 int32
	var s5, Vx, Vy, ar, Vz, s6, VA, s7, VB, VC, c2, s8, s9, VD, VE, gb int32
	var ta, tb, tc, VF, VG, VH, td, te, tf, VI, VJ, as, VK, tg, VL, th int32
	var VM, VN, c3, ti, tj, VO, VP, gc, tk, tl, tm, VQ, VR, VS, tn, to int32
	var tp, VT, VU, at, VV, tq, VW, tr, VX, VY, c4, ts, tt, VZ, V0, gd int32
	var tu, tv, tw, V1, V2, V3, tx, ty, tz, V4, V5, au, V6, tA, V7, tB int32
	var V8, V9, c5, tC, tD, Wa, Wb, ge, tE, tF, tG, Wc, Wd, We, tH, tI int32
	var tJ, Wf, Wg, av, Wh, tK, Wi, tL, Wj, Wk, c6, tM, tN, Wl, Wm, gf int32
	var tO, tP, tQ, Wn, Wo, Wp, tR, tS, tT, Wq, Wr, aw, Ws, tU, Wt, tV int32
	var Wu, Wv, c7, tW, tX, Ww, Wx, gg, tY, tZ, t0, Wy, Wz, WA, t1, t2 int32
	var t3, WB, WC, ax, WD, t4, WE, t5, WF, WG, c8, t6, t7, WH, WI, gh int32
	var t8, t9, ua, WJ, WK, WL, ub, uc, ud, WM, WN, ay, WO, ue, WP, uf int32
	var WQ, WR, c9, ug, uh, WS, WT, gi, ui, uj, uk, WU, WV, WW, ul, um int32
	var un, WX, WY, az, WZ, uo, W0, up, W1, W2, da, uq, ur, W3, W4, gj int32
	var us, ut, uu, W5, W6, W7, uv, uw, ux, W8, W9, aA, Xa, uy, Xb, uz int32
	var Xc, Xd, db, uA, uB, Xe, Xf, gk, uC, uD, uE, Xg, Xh, Xi, uF, uG int32
	var uH, Xj, Xk, aB, Xl, uI, Xm, uJ, Xn, Xo, dc, uK, uL, Xp, Xq, gl int32
	var uM, uN, uO, Xr, Xs, Xt, uP, uQ, uR, Xu, Xv, aC, Xw, uS, Xx, uT int32
	var Xy, Xz, dd, uU, uV, XA, XB, gm, uW, uX, uY, XC, XD, XE, uZ, u0 int32
	var u1, XF, XG, aD, XH, u2, XI, u3, XJ, XK, de, u4, u5, XL, XM, gn int32
	var u6, u7, u8, XN, XO, XP, u9, va, vb, XQ, XR, aE, XS, vc, XT, vd int32
	var XU, XV, df, ve, vf, XW, XX, gp, vg, vh, vi, XY, XZ, X0, vj, vk int32
	var vl, X1, X2, aF, X3, vm, X4, vn, X5, X6, dg, vo, vp, X7, X8, gq int32
	var vq, vr, vs, X9, Ya, Yb, vt, vu, vv, Yc, Yd, aG, Ye, vw, Yf, vx int32
	var Yg, Yh, dh, vy, vz, Yi, Yj, gr, vA, vB, vC, Yk, Yl, Ym, vD, vE int32
	var vF, Yn, Yo, aH, Yp, vG, Yq, vH, Yr, Ys, di, vI, vJ, Yt, Yu, gs int32
	var vK, vL, vM, Yv, Yw, Yx, vN, vO, vP, Yy, Yz, aI, YA, vQ, YB, vR int32
	var YC, YD, dj, vS, vT, YE, YF, gt, vU, vV, vW, YG, YH, YI, vX, vY int32
	var vZ, YJ, YK, aJ, YL, v0, YM, v1, YN, YO, dk, v2, v3, YP, YQ, gu int32
	var v4, v5, v6, YR, YS, YT, v7, v8, v9, YU, YV, aK, YW, wa, YX, wb int32
	var YY, YZ, dl, wc, wd, Y0, Y1, gv, we, wf, wg, Y2, Y3, Y4, wh, wi int32
	var wj, Y5, Y6, aL, Y7, wk, Y8, wl, Y9, Za, dm, wm, wn, Zb, Zc, gw int32
	var wo, wp, wq, Zd, Ze, Zf, wr, ws, wt, Zg, Zh, aM, Zi, wu, Zj, wv int32
	var Zk, Zl, dn, ww, wx, Zm, Zn, gx, wy, wz, wA, Zo, Zp, Zq, wB, wC int32
	var wD, Zr, Zs, aN, Zt, wE, Zu, wF, Zv, Zw, do, wG, wH, Zx, Zy, gy int32
	var wI, wJ, wK, Zz, ZA, ZB, wL, wM, wN, ZC, ZD, aO, ZE, wO, ZF, wP int32
	var ZG, ZH, dp, wQ, wR, ZI, ZJ, gz, wS, wT, wU, ZK, ZL, ZM, wV, wW int32
	var wX, ZN, ZO, aP, ZP, wY, ZQ, wZ, ZR, ZS, dq, w0, w1, ZT, ZU, gA int32
	var w2, w3, w4, ZV, ZW, ZX, w5, w6, w7, ZY, ZZ, aQ, Z0, w8, Z1, w9 int32
	var Z2, Z3, dr, xa, xb, Z4, Z5, gB, xc, xd, xe, Z6, Z7, Z8, xf, xg int32
	var xh, Z9, aaa, aR, aab, xi, aac, xj, aad, aae, ds, xk, xl, aaf, aag, gC int32
	var xm, xn, xo, aah, aai, aaj, xp, xq, xr, aak, aal, aS, aam, xs, aan, xt int32
	var aao, aap, dt, xu, xv, aaq, aar, gD, xw, xx, xy, aas, aat, aau, xz, xA int32
	var xB, aav, aaw, aT, aax, xC, aay, xD, aaz, aaA, du, xE, xF, aaB, aaC, gE int32
	var xG, xH, xI, aaD, aaE, aaF, xJ, xK, xL, aaG, aaH, aU, aaI, xM, aaJ, xN int32
	var aaK, aaL, dv, xO, xP, aaM, aaN, gF, xQ, xR, xS, aaO, aaP, aaQ, xT, xU int32
	var xV, aaR, aaS, aV, aaT, xW, aaU, xX, aaV, aaW, dw, xY, xZ, aaX, aaY, gG int32
	var x0, x1, x2, aaZ, aa0, aa1, x3, x4, x5, aa2, aa3, aW, aa4, x6, aa5, x7 int32
	var aa6, aa7, dx, x8, x9, aa8, aa9, gH, ya, yb, yc, aba, abb, abc, yd, ye int32
	var yf, abd, abe, aX, abf, yg, abg, yh, abh, abi, dy, yi, yj, abj, abk, gI int32
	var yk, yl, ym, abl, abm, abn, yn, yo, yp, abo, abp, aY, abq, yq, abr, yr int32
	var abs, abt, dz, ys, yt, abu, abv, gJ, yu, yv, yw, abw, abx, aby, yx, yy int32
	var yz, abz, abA, aZ, abB, yA, abC, yB, abD, abE, dA, yC, yD, abF, abG, gK int32
	var yE, yF, yG, abH, abI, abJ, yH, yI, yJ, abK, abL, a0, abM, yK, abN, yL int32
	var abO, abP, dB, yM, yN, abQ, abR, gL, yO, yP, yQ, abS, abT, abU, yR, yS int32
	var yT, abV, abW, a1, abX, yU, abY, yV, abZ, ab0, dC, yW, yX, ab1, ab2, gM int32
	var yY, yZ, y0, ab3, ab4, ab5, y1, y2, y3, ab6, ab7, a2, ab8, y4, ab9, y5 int32
	var aca, acb, dD, y6, y7, acc, acd, gN, y8, y9, za, ace, acf, acg, zb, zc int32
	var zd, ach, aci, a3, acj, ze, ack, zf, acl, acm, dE, zg, zh, acn, aco, gO int32
	var zi, zj, zk, acp, acq, acr, zl, zm, zn, acs, act, a4, acu, zo, acv, zp int32
	var acw, acx, dF, zq, zr, acy, acz, gP, zs, zt, zu, acA, acB, acC, zv, zw int32
	var zx, acD, acE, a5, acF, zy, acG, zz, acH, acI, dG, zA, zB, acJ, acK, gQ int32
	var zC, zD, zE, acL, acM, acN, zF, zG, zH, acO, acP, a6, acQ, zI, acR, zJ int32
	var acS, acT, dH, zK, zL, acU, acV, gR, zM, zN, zO, acW, acX, acY, zP, zQ int32
	var zR, acZ, ac0, a7, ac1, zS, ac2, zT, ac3, ac4, dI, zU, zV, ac5, ac6, gS int32
	var zW, zX, zY, ac7, ac8, ac9, zZ, z0, z1, ada, adb, a8, adc, z2, add, z3 int32
	var ade, adf, dJ, z4, z5, adg, adh, gT, z6, z7, z8, adi, adj, adk, z9, Aa int32
	var Ab, adl, adm, a9, adn, Ac, ado, Ad, adp, adq, dK, Ae, Af, adr, ads, gU int32
	var Ag, Ah, Ai, adt, adu, adv, Aj, Ak, Al, adw, adx, ba, ady, Am, adz, An int32
	var adA, adB, dL, Ao, Ap, adC, adD, gV, Aq, Ar, As, adE, adF, adG, At, Au int32
	var Av, adH, adI, bb, adJ, Aw, adK, Ax, adL, adM, dM, Ay, Az, adN, adO, gW int32
	var AA, AB, AC, adP, adQ, adR, AD, AE, AF, adS, adT, bc, adU, AG, adV, AH int32
	var adW, adX, dN, AI, AJ, adY, adZ, gX, AK, AL, AM, ad0, ad1, ad2, AN, AO int32
	var AP, ad3, ad4, bd, ad5, AQ, ad6, AR, ad7, ad8, dO, AS, AT, ad9, aea, gY int32
	var AU, AV, AW, aeb, aec, aed, AX, AY, AZ, aee, aef, be, aeg, A0, aeh, A1 int32
	var aei, aej, dP, A2, A3, aek, ael, gZ, A4, A5, A6, aem, aen, aeo, A7, A8 int32
	var A9, aep, aeq, bf, aer, Ba, aes, Bb, aet, aeu, dQ, Bc, Bd, aev, aew, g0 int32
	var Be, Bf, Bg, aex, aey, aez, Bh, Bi, Bj, aeA, aeB, bg, aeC, Bk, aeD, Bl int32
	var aeE, aeF, dR, Bm, Bn, aeG, aeH, g1, Bo, Bp, Bq, aeI, aeJ, aeK, Br, Bs int32
	var Bt, aeL, aeM, bh, aeN, Bu, aeO, Bv, aeP, aeQ, dS, Bw, Bx, aeR, aeS, g2 int32
	var By, Bz, BA, aeT, aeU, aeV, BB, BC, BD, aeW, aeX, bi, aeY, BE, aeZ, BF int32
	var ae0, ae1, dT, BG, BH, ae2, ae3, g3, BI, BJ, BK, ae4, ae5, ae6, BL, BM int32
	var BN, ae7, ae8, bj, ae9, BO, afa, BP, afb, afc, dU, BQ, BR, afd, afe, g4 int32
	var BS, BT, BU, aff, afg, afh, BV, BW, BX, afi, afj, bk, afk, BY, afl, BZ int32
	var afm, afn, dV, B0, B1, afo, afp, g5, B2, B3, B4, afq, afr, afs, B5, B6 int32
	var B7, aft, afu, bl, afv, B8, afw, B9, afx, afy, dW, Ca, Cb, afz, afA, g6 int32
	var Cc, Cd, Ce, afB, afC, afD, Cf, Cg, Ch, afE, afF, bm, afG, Ci, afH, Cj int32
	var afI, afJ, dX, Ck, Cl, afK, afL, g7, Cm, Cn, Co, afM, afN, afO, Cp, Cq int32
	var Cr, afP, afQ, bn, afR, Cs, afS, Ct, afT, afU, dY, Cu, Cv, afV, afW, g8 int32
	var Cw, Cx, Cy, afX, afY, afZ, Cz, CA, CB, af0, af1, bo, af2, CC, af3, CD int32
	var af4, af5, dZ, CE, CF, af6, af7, g9, CG, CH, CI, af8, af9, aga, CJ, CK int32
	var CL, agb, agc, bp, agd, CM, age, CN, agf, agg, d0, CO, CP, agh, agi, ha int32
	var CQ, CR, CS, agj, agk, agl, CT, CU, CV, agm, agn, bq, ago, CW, agp, CX int32
	var agq, agr, d1, CY, CZ, ags, agt, hb, C0, C1, C2, agu, agv, agw, C3, C4 int32
	var agx, agy, br, agz, C5, agA, C6, agB, agC, d2, C7, C8, agD, agE, hc, C9 int32
	var Da, agF, agG, agH, Db, Dc, agI, agJ, bs, agK, Dd, agL, De, agM, agN, d3 int32
	var Df, Dg, agO, agP, hd, Dh, Di, agQ, agR, agS, Dj, Dk, agT, agU, bt, agV int32
	var Dl, agW, Dm, agX, agY, d4, Dn, Do, agZ, ag0, he, Dp, Dq, ag1, ag2, ag3 int32
	var Dr, Ds, ag4, ag5, bu, ag6, Dt, ag7, Du, ag8, ag9, d5, Dv, Dw, aha, ahb int32
	var hf, Dx, Dy, ahc, ahd, ahe, Dz, DA, ahf, ahg, bv, ahh, DB, ahi, DC, ahj int32
	var ahk, d6, DD, DE, ahl, ahm, hg, DF, DG, ahn, aho, ahp, DH, DI, ahq, ahr int32
	var bw, ahs, DJ, aht, DK, ahu, ahv, d7, DL, DM, ahw, ahx, hh, DN, DO, ahy int32
	var ahz, ahA, DP, DQ, ahB, ahC, bx, ahD, DR, ahE, DS, ahF, ahG, d8, DT, DU int32
	var ahH, ahI, hi, DV, DW, ahJ, ahK, ahL, DX, DY, ahM, ahN, by, ahO, DZ, ahP int32
	var D0, ahQ, ahR, d9, D1, D2, ahS, ahT, hj, D3, D4, ahU, ahV, ahW, D5, D6 int32
	var ahX, ahY, bz, ahZ, D7, ah0, D8, ah1, ah2, ea, D9, Ea, ah3, ah4, hk, Eb int32
	var Ec, ah5, ah6, ah7, Ed, Ee, ah8, ah9, bA, aia, Ef, aib, Eg, aic, aid, eb int32
	var Eh, Ei, aie, aif, hl, Ej, Ek, aig, aih, aii, El, Em, aij, aik, bB, ail int32
	var En, aim, Eo, ain, aio, ec, Ep, Eq, aip, aiq, hm, Er, Es, air, ais, ait int32
	var Et, Eu, aiu, aiv, bC, aiw, Ev, aix, Ew, aiy, aiz, ed, Ex, Ey, aiA, aiB int32
	var hn, Ez, EA, aiC, aiD, aiE, EB, EC, aiF, aiG, bD, aiH, ED, aiI, EE, aiJ int32
	var aiK, ee, EF, EG, aiL, aiM, ho, EH, EI, aiN, aiO, aiP, EJ, EK, aiQ, aiR int32
	var bE, aiS, EL, aiT, EM, aiU, aiV, ef, EN, EO, aiW, aiX, hp, EP, EQ, aiY int32
	var aiZ, ai0, ER, ES, ai1, ai2, bF, ai3, ET, ai4, EU, ai5, ai6, eg, EV, EW int32
	var ai7, ai8, hq, EX, EY, ai9, aja, ajb, EZ, E0, ajc, ajd, bG, aje, E1, ajf int32
	var E2, ajg, ajh, eh, E3, E4, aji, ajj, hr, E5, E6, ajk, ajl, ajm, E7, E8 int32
	var ajn, ajo, bH, ajp, E9, ajq, Fa, ajr, ajs, ei, Fb, Fc, ajt, aju, hs, Fd int32
	var Fe, ajv, ajw, ajx, Ff, Fg, ajy, ajz, bI, ajA, Fh, ajB, Fi, ajC, ajD, ej int32
	var Fj, Fk, ajE, ajF, ht, Fl, Fm, ajG, ajH, ajI, Fn, Fo, ajJ, ajK, bJ, ajL int32
	var Fp, ajM, Fq, ajN, ajO, ek, Fr, Fs, ajP, ajQ, hu, Ft, Fu, ajR, ajS, ajT int32
	var Fv, Fw, ajU, ajV, bK, ajW, Fx, ajX, Fy, ajY, ajZ, el, Fz, FA, aj0, aj1 int32
	var hv, FB, FC, aj2, aj3, aj4, FD, FE, aj5, aj6, bL, aj7, FF, aj8, FG, aj9 int32
	var aka, em, FH, FI, akb, akc, hw, FJ, FK, akd, ake, akf, FL, FM, akg, akh int32
	var bM, aki, FN, akj, FO, akk, akl, en, FP, FQ, akm, akn, hx, FR, FS, ako int32
	var akp, akq, FT, FU, akr, aks, bN, akt, FV, aku, FW, akv, akw, eo, FX, FY int32
	var akx, aky, hy, FZ, F0, akz, akA, akB, F1, F2, akC, akD, bO, akE, F3, akF int32
	var F4, akG, akH, ep, F5, F6, akI, akJ, hz, F7, F8, akK, akL, akM, F9, Ga int32
	var akN, akO, bP, akP, Gb, akQ, Gc, akR, akS, eq, Gd, Ge, akT, akU, hA, Gf int32
	var Gg, akV, akW, akX, Gh, Gi, akY, akZ, bQ, ak0, Gj, ak1, Gk, ak2, ak3, er int32
	var Gl, Gm, ak4, ak5, hB, Gn, Go, ak6, ak7, ak8, Gp, Gq, ak9, ala, bR, alb int32
	var Gr, alc, Gs, ald, ale, es, Gt, Gu, alf, alg, hC, Gv, Gw, alh, ali, alj int32
	var Gx, Gy, alk, all, bS, alm, Gz, aln, GA, alo, alp, et, GB, GC, alq, alr int32
	var hD, GD, GE, als, alt, alu, GF, GG, alv, alw, bT, alx, GH, aly, GI, alz int32
	var alA, eu, GJ, GK, alB, alC, hE, GL, GM, alD, alE, alF, GN, GO, alG, alH int32
	var bU, alI, GP, alJ, GQ, alK, alL, ev, GR, GS, alM, alN, hF, GT, GU, alO int32
	var alP, alQ, GV, GW, alR, alS, bV, alT, GX, alU, GY, alV, alW, ew, GZ, G2 int32
	var alX, alY, hG, G4, G9, alZ, al0, al1, Ha, Hb, al2, al3, bW, al4, Hc, al5 int32
	var Hd, al6, al7, ex, He, Hf, al8, al9, hH, Hg, Hh, ama, amb, amc, Hi, Hj int32
	var amd, ame, bX, amf, Hk, amg, Hl, amh, ami, ey, Hm, Hn, amj, amk, hI, Ho int32
	var Hp, aml, amm, amn, Hq, Hr, amo, amp, bY, amq, Hs, amr, Ht, ams, amt, ez int32
	var Hu, Hv, amu, amv, hJ, Hw, Hx, amw, amx, amy, Hy, Hz, amz, amA, bZ, amB int32
	var HA, amC, HB, amD, amE, eA, HC, HD, amF, amG, hK, HE, HF, amH, amI, amJ int32
	var HG, HH, amK, amL, b0, amM, HI, amN, HJ, amO, amP, eB, HK, HL, amQ, amR int32
	var hL, HM, HN, amS, amT, amU, HO, HP, amV, amW, b1, amX, HQ, amY, HR, amZ int32
	var am0, eC, HS, HT, am1, am2, hM, HU, HV, am3, am4, am5, HW, HX, am6, am7 int32
	var b2, am8, HY, am9, HZ, ana, anb, eD, H0, H1, anc, and, hN, H2, H3, ane int32
	var anf, ang, H4, H5, anh, ani, b3, anj, H6, ank, H7, anl, anm, eE, H8, H9 int32
	var ann, ano, hO, Ia, Ib, anp, anq, anr, Ic, Id, ans, ant, b4, anu, Ie, anv int32
	var If, anw, anx, eF, Ig, Ih, anz, anA, hP, Ii, Ij, anB, anC, anD, Ik, Il int32
	var anE, anF, b5, anG, Im, anH, In, anI, anJ, eG, Io, Ip, anK, anL, hQ, Iq int32
	var Ir, anM, anN, anO, Is, It, anP, anQ, b6, anR, Iu, anS, Iv, anT, anU, eH int32
	var Iw, Ix, anV, anW, hR, Iy, Iz, anX, anY, anZ, IA, IB, an0, an1, b7, an2 int32
	var IC, an3, ID, an4, an5, eI, IE, IF, an6, an7, hS, IG, IH, an8, an9, aoa int32
	var II, IJ, aob, aoc, b8, aod, IK, aoe, IL, aof, aog, eJ, IM, IN, aoh, aoi int32
	var hT, IO, IP, aoj, aok, aol, IQ, IR, aom, aon, b9, aoo, IS, aop, IT, aoq int32
	var aor, eK, IU, IV, aos, aot, hU, IW, IX, aou, aov, aow, IY, IZ, aox, aoy int32
	var ca, aoz, I0, aoA, I1, aoB, aoC, eL, I2, I3, aoD, aoE, hV, I4, I5, aoF int32
	var aoG, aoH, I6, I7, I8, aoI, aoJ, aoK, I9, aoL, aoM, aoN, Ja, aoO, aoP, aoQ int32
	var Jb, aoR, aoS, aoT, Jc, aoU, aoV, aoW, Jd, aoX, aoY, aoZ, Je, ao0, ao1, ao2 int32
	var ao3, ao4, cb, ao5, Jf, ao6, Jg, ao7, ao8, eM, Jh, Ji, ao9, apa, hW, Jj int32
	var Jk, apb, apc, apd, Jl, Jm, ape, apf, cc, apg, Jn, aph, Jo, api, apj, eN int32
	var Jp, Jq, apk, apl, hX, Jr, Js, apm, apn, apo, Jt, Ju, app, apq, cd, apr int32
	var Jv, aps, Jw, apt, apu, eO, Jx, Jy, apv, apw, hY, Jz, JA, apx, apy, apz int32
	var JB, JC, apA, apB, ce, apC, JD, apD, JE, apE, apF, eP, JF, JG, apG, apH int32
	var hZ, JH, JI, apI, apJ, apK, JJ, JK, apL, apM, cf, apN, JL, apO, JM, apP int32
	var apQ, eQ, JN, JO, apR, apS, h0, JP, JQ, apT, apU, apV, JR, JS, apW, apX int32
	var cg, apY, JT, apZ, JU, ap0, ap1, eR, JV, JW, ap2, ap3, h1, JX, JY, ap4 int32
	var ap5, ap6, JZ, J0, ap7, ap8, ch, ap9, J1, aqa, J2, aqb, aqc, eS, J3, J4 int32
	var aqd, aqe, h2, J5, J6, aqf, aqg, aqh, J7, J8, J9, aqi, aqj, aqk, aql, aqm int32
	var ci, aqn, Ka, aqo, Kb, aqp, aqq, eT, Kc, Kd, aqr, aqs, h3, Ke, Kf, aqt int32
	var aqu, aqv, Kg, Kh, Ki, Kj, aqw, aqx, aqy, Kk, Kl, J, aqz, aqA, aqB, aqC int32
	var aqD, aqE, Km, aqF, aqG, aqH, Kn, Ko, aqI, aqJ, h4, aqK, aqL, ik, h5, Kp int32
	var Kq, Kr, Ks, Kt, Ku, aqM, aqN, aqO, Kv, Kw, H, Kx, aqP, aqQ, aqR, Ky int32
	var aqS, aqT, aqU, il, aqV, aqW, aqX, aqY, cj, aqZ, im, Kz, KA, aq0, aq1, aq2 int32
	var KB, KC, ck, KD, aq3, aq4, aq5, in, aq6, aq7, aq8, aq9, cl, ara, io, KE int32
	var KF, arb, arc, ard, KG, KH, h6, KI, KJ, are, arf, arg, KK, KL, p, q int32
	var KM, k, l, KN, n, o, KO, c, d, e, f, KP, KQ, h7, h8, h9 int32
	var KR, KS, ip, iq, ir, is, jw, KT, KU, KV, jx, jy, KW, KX, arh, ari int32
	var arj, jz, jA, KY, KZ, i, j, ark, K0, arl, arm, jB, K1, iM, arn, K2 int32
	var K3, aro, arp, arq, arr, ars, art, K4, jC int32
	var aru, arv, arw, arx, ary, arz, arA, arB, arC int64
	_, _, _ = Le, aqZ, ara
	K5 = m.G0
	g = K5 - 256
	m.G0 = g
	K6 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[0])))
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
	ark = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[0])))
	if K0 == 0 {
		goto h6
	}
	arl = m.G1
	arm = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[1])))
	if i^1|base.B2i32(arm == 0) != 0 {
		iM = K0
		goto h7
	}
	jB = m.G1
	Fn1211(m, jB+58181, j, jB+2800)
	a = m.M
	K1 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[0])))
	if K1 == 0 {
		goto g
	}
	iM = K1
h7:
	arn = m.G1
	*(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[0]))) = 0
	K2 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < K2 {
		goto g
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = K3
	if K3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
g:
	ars = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[0])))
	if art != 0 {
		goto h8
	}
	K4 = -1
h9:
	jC = K4
	goto m
h3:
	K7 = m.G1
	K8 = m.G6
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	m.Env.PyErr_SetString(m, K9, K7+103581)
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
	jI = m.Env.PyImport_AddModuleRef(m, jH+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[2]))) = jI
	if jI == 0 {
		i = iN
		j = 1
		goto b
	}
	jJ = m.G1
	jK = m.Env.PyImport_AddModuleRef(m, jJ+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[3]))) = jK
	if jK == 0 {
		i = iN
		j = 1
		goto b
	}
	jL = 0
	iO = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[0])))
	Lb = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[2])))
	Lc = m.Env.PyObject_SetAttrString(m, La, iO+79008, Lb)
	a = m.M
	if !(jL <= Lc) {
		i = jL
		j = 1
		goto b
	}
	Ld = m.G7
	iP = *(*int32)(unsafe.Add(a, uint32(Ld)))
	if iP&-65536 == 51314688 {
		goto ib
	}
	jM = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(iP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(iP)>>(uint(jM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	iQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = iQ + 58186
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = iQ + 43003
	jN = g + 48
	Le = m.Env.PyOS_snprintf(m, jN, int32(200), iQ+57353, g+jM)
	a = m.M
	jO = 1
	iR = 0
	Lf = m.Env.PyErr_WarnEx(m, iR, jN, jO)
	a = m.M
	if Lf < iR {
		i = iR
		j = jO
		goto b
	}
ib:
	jP = 0
	Lg = m.G1
	jQ = m.Env.PyTuple_New(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[4]))) = jQ
	if jQ == 0 {
		i = jP
		j = 1
		goto b
	}
	jR = 0
	jS = m.G1
	jT = m.Env.PyBytes_FromStringAndSize(m, jS+104795, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[5]))) = jT
	if jT == 0 {
		i = jR
		j = 1
		goto b
	}
	jU = 0
	jV = m.G1
	jW = m.Env.PyUnicode_FromStringAndSize(m, jV+104795, jU)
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
	Lh = m.G1
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(Lh+163216+iT))))
	eU = jY
	iu = Li | 65280
	cm = iT + 1
id:
	if iu&1 == 0 {
		goto ie
	}
	Lj = m.G1
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(Lj+163216+cm))))
	*(*uint8)(unsafe.Add(a, uint32(ia+eU))) = uint8(Lk)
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
	Lo = m.G1
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(Lo+162192+iy))))
	j3 = Lp & 127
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
	Lq = *(*int32)(unsafe.Add(a, uint32(g)+48))
	iA = Lq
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
	Ll = m.G1
	j1 = Ll + 163216 + cm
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
	Lm = m.G1
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(Lm+163216+cm+2))))
	iV = cm + 3
	iv = Ln
	iW = ib<<7&16256 + iU
	goto p
ii:
	arh = m.G1
	ari = m.G6
	arj = *(*int32)(unsafe.Add(a, uint32(ari)))
	m.Env.PyErr_SetString(m, arj, arh+56996)
	a = m.M
	jz = 1
	jA = 0
	KY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < KY {
		i = jA
		j = jz
		goto b
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = KZ
	if KZ != 0 {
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
	Ls = m.G1
	j9 = ia + j7
	ka = m.Env.PyBytes_FromStringAndSize(m, j9, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[7]))) = ka
	if ka == 0 {
		goto q
	}
	Lt = m.G1
	kb = m.Env.PyBytes_FromStringAndSize(m, j9+14, int32(211))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[8]))) = kb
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
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu+794068+i1)))
	Lw = m.Env.PyObject_Hash(m, Lv)
	a = m.M
	if Lw == -1 {
		i = kf
		j = ke
		goto b
	}
	kg = i1 + 4
	if kg != 1136 {
		i1 = kg
		goto io
	}
	Lx = m.G1
	kh = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[9]))) = kh
	if kh == 0 {
		i = kf
		j = ke
		goto b
	}
	Ly = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ly != 0 {
		goto f
	}
	Lz = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = Lz
	ki = 1
	ic = m.Env.PyTuple_Pack(m, ki, g)
	a = m.M
	if ic == 0 {
		goto ip
	}
	kj = m.G1
	kk = Fn1201(m, 0, kj+657232, ic)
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
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[10])))
	kn = LB
iq:
	if kn != 0 {
		goto s
	}
ip:
	LC = m.Env.PyErr_Occurred(m)
	a = m.M
	if LC == 0 {
		goto s
	}
	i = ki
	j = 1
	goto b
ik:
	Lr = m.G1
	*(*int32)(unsafe.Add(a, uint32(Lr+794068+iy+112))) = iA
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
	KW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < KW {
		i = jy
		j = jx
		goto b
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = KX
	if KX != 0 {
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
	KV = 1
	i = KV
	j = KV
	goto b
s:
	LD = m.Env.PyErr_Occurred(m)
	a = m.M
	if LD != 0 {
		goto f
	}
	LE = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[11])))
	if LF == 0 {
		goto is
	}
	i2 = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	LH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[12])))
	LI = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[13])))
	LJ = m.Env.PyObject_SetAttr(m, LG, LH, LI)
	a = m.M
	if LJ < 0 {
		goto f
	}
is:
	i3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if i3 == 0 {
		goto f
	}
	LK = m.G1
	LL = m.Env.PyDict_GetItemString(m, i3, LK+58186)
	a = m.M
	if LL != 0 {
		goto it
	}
	ko = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[0])))
	LN = m.Env.PyDict_SetItemString(m, i3, ko+58186, LM)
	a = m.M
	if LN < 0 {
		goto f
	}
it:
	I = m.G1
	i4 = m.G10
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = i4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = i4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16]))) = i4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17]))) = I + 795176
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))) = I + 795088
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19]))) = I + 795036
	LO = Fn1202(m)
	a = m.M
	if LO < 0 {
		goto f
	}
	LP = Fn1203(m)
	a = m.M
	if LP < 0 {
		goto f
	}
	LQ = Fn1204(m)
	a = m.M
	if LQ < 0 {
		goto f
	}
	kp = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = LR
	kq = 1
	LS = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[21])))
	kr = 0
	cn = Fn1205(m, LS, g+48, kq, kr, kr)
	a = m.M
	if cn == 0 {
		i = kq
		j = 1
		goto b
	}
	ks = 1
	LT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[20])))
	eV = Fn1206(m, cn, kt)
	a = m.M
	if eV == 0 {
		n = cn
		o = ks
		goto d
	}
	LU = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[1])))
	LW = m.Env.PyDict_SetItem(m, LV, kt, eV)
	a = m.M
	if 0 <= LW {
		goto iu
	}
	c = cn
	d = ks
	e = eV
	f = 0
a:
	KP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < KP {
		goto t
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = KQ
	if KQ != 0 {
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
	KR = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < KR {
		ip = h7
		iq = h9
		goto i
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = KS
	if KS != 0 {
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
	KT = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < KT {
		i = jw
		j = ir
		goto b
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = KU
	if KU != 0 {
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
	KO = 0
	c = n
	d = o
	e = KO
	f = KO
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
	LX = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = LX
	i5 = 0
	kz = 1
	LY = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[23])))
	co = Fn1205(m, LY, g+48, kz, i5, i5)
	a = m.M
	if co == 0 {
		i = kz
		j = 2
		goto b
	}
	kA = 2
	LZ = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[22])))
	eW = Fn1206(m, co, kB)
	a = m.M
	if eW == 0 {
		c = co
		d = kA
		e = 0
		f = i5
		goto a
	}
	L0 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[1])))
	L5 = m.Env.PyDict_SetItem(m, L3, kB, eW)
	a = m.M
	if !(0 <= L5) {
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
	L7 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L7
	i6 = 0
	kH = 1
	Ma = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[25])))
	cp = Fn1205(m, Ma, g+48, kH, i6, i6)
	a = m.M
	if cp == 0 {
		i = kH
		j = 3
		goto b
	}
	kI = 3
	Mb = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[24])))
	eX = Fn1206(m, cp, kJ)
	a = m.M
	if eX == 0 {
		c = cp
		d = kI
		e = 0
		f = i6
		goto a
	}
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[1])))
	Me = m.Env.PyDict_SetItem(m, Md, kJ, eX)
	a = m.M
	if !(0 <= Me) {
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
	Mf = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Mf
	i8 = 1
	Mg = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[27])))
	Mh = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[28])))
	cq = Fn1205(m, Mg, g+48, i8, Mh, i8)
	a = m.M
	if cq == 0 {
		i = i8
		j = 5
		goto b
	}
	kO = 5
	Mi = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[26])))
	eY = Fn1206(m, cq, kP)
	a = m.M
	if eY == 0 {
		n = cq
		o = kO
		goto d
	}
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[1])))
	Ml = m.Env.PyDict_SetItem(m, Mk, kP, eY)
	a = m.M
	if !(0 <= Ml) {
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
	Mm = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Mm
	Mn = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Mn
	t = 1
	Mo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[31])))
	Mp = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[32])))
	y = Fn1205(m, Mo, g+48, 2, Mp, t)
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
	eZ = Fn1206(m, y, kW)
	a = m.M
	if eZ == 0 {
		n = y
		o = iC
		goto d
	}
	kX = 0
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[1])))
	Ms = m.Env.PyDict_SetItem(m, Mr, kW, eZ)
	a = m.M
	if Ms < kX {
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
	e0 = Fn1206(m, y, kV)
	a = m.M
	if e0 == 0 {
		n = y
		o = iC
		goto d
	}
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[1])))
	Mv = m.Env.PyDict_SetItem(m, Mu, kV, e0)
	a = m.M
	if !(0 <= Mv) {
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
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[30])))
	id = Fn1207(m, Mx)
	a = m.M
	if id == 0 {
		i = t
		j = 8
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	iD = Fn1208(m, id, g+52, -2147483648)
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
	My = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	la = *(*int32)(unsafe.Add(a, uint32(My)+76))
	if la == 0 {
		goto iw
	}
	Mz = m.T0[la].(func(*base.Module, int32, int32, int32) int32)(m, i9, k9, 0)
	a = m.M
	lb = Mz
ix:
	if 0 <= lb {
		goto iy
	}
	i = t
	j = 9
	goto b
iw:
	MA = m.Env.PyObject_SetAttr(m, i9, k9, int32(0))
	a = m.M
	lb = MA
	goto ix
iy:
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[22])))
	z = Fn1207(m, MC)
	a = m.M
	if z == 0 {
		i = t
		j = 11
		goto b
	}
	MD = m.G12
	if z == MD {
		goto I
	}
	ME = m.G11
	if z == ME {
		goto I
	}
	MF = m.G5
	if z != MF {
		goto iz
	}
I:
	MG = m.G12
	le = base.B2i32(z == MG)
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
	MH = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[33])))
	e1 = Fn1205(m, MI, ie, ie, ie, ie)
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
	KN = 0
	c = k
	d = l
	e = KN
	f = KN
	goto a
e:
	KM = 0
	c = p
	d = q
	e = KM
	f = KM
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
	Qe = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[29])))
	fH = Fn1207(m, Qf)
	a = m.M
	if fH != 0 {
		goto iC
	}
	i = t
	j = 73
	goto b
iB:
	lh = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[1])))
	MK = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[33])))
	ML = m.Env.PyDict_SetItem(m, MJ, MK, e1)
	a = m.M
	if !(0 <= ML) {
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
	MM = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = MM
	MN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = MN
	MO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = MO
	aru = *(*int64)(unsafe.Add(a, uint32(ig)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = aru
	ja = 0
	MP = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[38])))
	r = Fn1205(m, MP, g+48, 5, ja, ja)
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
	e2 = Fn1206(m, r, lo)
	a = m.M
	if e2 == 0 {
		c = r
		d = A
		e = 0
		f = ja
		goto a
	}
	lp = 0
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[1])))
	MS = m.Env.PyDict_SetItem(m, MR, lo, e2)
	a = m.M
	if !(lp <= MS) {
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
	e3 = Fn1206(m, r, ln)
	a = m.M
	if e3 == 0 {
		n = r
		o = A
		goto d
	}
	ls = 0
	MT = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[1])))
	MV = m.Env.PyDict_SetItem(m, MU, ln, e3)
	a = m.M
	if MV < ls {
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
	e4 = Fn1206(m, r, lm)
	a = m.M
	if e4 == 0 {
		n = r
		o = A
		goto d
	}
	lv = 0
	MW = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[1])))
	MY = m.Env.PyDict_SetItem(m, MX, lm, e4)
	a = m.M
	if MY < lv {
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
	e5 = Fn1206(m, r, ll)
	a = m.M
	if e5 == 0 {
		n = r
		o = A
		goto d
	}
	ly = 0
	MZ = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[1])))
	M1 = m.Env.PyDict_SetItem(m, M0, ll, e5)
	a = m.M
	if M1 < ly {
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
	e6 = Fn1206(m, r, lk)
	a = m.M
	if e6 == 0 {
		n = r
		o = A
		goto d
	}
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[1])))
	M4 = m.Env.PyDict_SetItem(m, M3, lk, e6)
	a = m.M
	if !(0 <= M4) {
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
	M5 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = M5
	M6 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[41])))
	lF = 1
	M7 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[42])))
	cr = Fn1205(m, M6, g+48, lF, M7, lF)
	a = m.M
	if cr == 0 {
		i = 1
		j = 23
		goto b
	}
	lG = 23
	M8 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[40])))
	e7 = Fn1206(m, cr, lH)
	a = m.M
	if e7 == 0 {
		n = cr
		o = lG
		goto d
	}
	M9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[1])))
	Nb = m.Env.PyDict_SetItem(m, Na, lH, e7)
	a = m.M
	if !(0 <= Nb) {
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
	Nc = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Nc
	arv = *(*int64)(unsafe.Add(a, uint32(iE)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = arv
	Nd = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[45])))
	Ne = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[46])))
	v = Fn1205(m, Nd, g+48, 3, Ne, 1)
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
	e9 = Fn1206(m, v, lO)
	a = m.M
	if e9 == 0 {
		n = v
		o = e8
		goto d
	}
	lP = 0
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[1])))
	Nh = m.Env.PyDict_SetItem(m, Ng, lO, e9)
	a = m.M
	if Nh < lP {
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
	fa = Fn1206(m, v, lN)
	a = m.M
	if fa == 0 {
		n = v
		o = e8
		goto d
	}
	lS = 0
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[1])))
	Nk = m.Env.PyDict_SetItem(m, Nj, lN, fa)
	a = m.M
	if Nk < lS {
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
	fb = Fn1206(m, v, lM)
	a = m.M
	if fb == 0 {
		n = v
		o = e8
		goto d
	}
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[1])))
	Nn = m.Env.PyDict_SetItem(m, Nm, lM, fb)
	a = m.M
	if !(0 <= Nn) {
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
	arw = *(*int64)(unsafe.Add(a, uint32(jd)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = arw
	No = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[49])))
	Np = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[50])))
	B = Fn1205(m, No, g+48, 2, Np, 1)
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
	fc = Fn1206(m, B, l2)
	a = m.M
	if fc == 0 {
		n = B
		o = iF
		goto d
	}
	l3 = 0
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[1])))
	Ns = m.Env.PyDict_SetItem(m, Nr, l2, fc)
	a = m.M
	if Ns < l3 {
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
	fd = Fn1206(m, B, l1)
	a = m.M
	if fd == 0 {
		n = B
		o = iF
		goto d
	}
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[1])))
	Nv = m.Env.PyDict_SetItem(m, Nu, l1, fd)
	a = m.M
	if !(0 <= Nv) {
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
	Nw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Nw
	Nx = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Nx
	Ny = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[54])))
	Nz = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[55])))
	C = Fn1205(m, Ny, g+48, 2, Nz, 1)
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
	fe = Fn1206(m, C, mc)
	a = m.M
	if fe == 0 {
		n = C
		o = iH
		goto d
	}
	md = 0
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[1])))
	NC = m.Env.PyDict_SetItem(m, NB, mc, fe)
	a = m.M
	if NC < md {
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
	ff = Fn1206(m, C, mb)
	a = m.M
	if ff == 0 {
		n = C
		o = iH
		goto d
	}
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[1])))
	NF = m.Env.PyDict_SetItem(m, NE, mb, ff)
	a = m.M
	if !(0 <= NF) {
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
	NG = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = NG
	NH = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[57])))
	mk = 1
	NI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[58])))
	fg = Fn1205(m, NH, g+48, mk, NI, mk)
	a = m.M
	if fg == 0 {
		i = 1
		j = 27
		goto b
	}
	jf = 0
	NJ = Fn1209(m, fg)
	a = m.M
	if !(jf <= NJ) {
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
	NK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = NK
	NL = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = NL
	NM = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = NM
	NN = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[62])))
	NO = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[63])))
	w = Fn1205(m, NN, g+48, 3, NO, 1)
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
	fi = Fn1206(m, w, mp)
	a = m.M
	if fi == 0 {
		c = w
		d = fh
		e = 0
		f = jf
		goto a
	}
	mq = 0
	NP = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[1])))
	NR = m.Env.PyDict_SetItem(m, NQ, mp, fi)
	a = m.M
	if !(mq <= NR) {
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
	fj = Fn1206(m, w, mo)
	a = m.M
	if fj == 0 {
		n = w
		o = fh
		goto d
	}
	mt = 0
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[1])))
	NU = m.Env.PyDict_SetItem(m, NT, mo, fj)
	a = m.M
	if NU < mt {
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
	fk = Fn1206(m, w, mn)
	a = m.M
	if fk == 0 {
		n = w
		o = fh
		goto d
	}
	NV = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[1])))
	NX = m.Env.PyDict_SetItem(m, NW, mn, fk)
	a = m.M
	if !(0 <= NX) {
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
	NY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = NY
	NZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = NZ
	N0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = N2
	N3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[69])))
	N4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[70])))
	s = Fn1205(m, N3, g+48, 5, N4, 1)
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
	fl = Fn1206(m, s, mE)
	a = m.M
	if fl == 0 {
		n = s
		o = D
		goto d
	}
	mF = 0
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[1])))
	N7 = m.Env.PyDict_SetItem(m, N6, mE, fl)
	a = m.M
	if N7 < mF {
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
	fm = Fn1206(m, s, mD)
	a = m.M
	if fm == 0 {
		n = s
		o = D
		goto d
	}
	mI = 0
	N8 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[1])))
	Oa = m.Env.PyDict_SetItem(m, N9, mD, fm)
	a = m.M
	if Oa < mI {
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
	fn = Fn1206(m, s, mC)
	a = m.M
	if fn == 0 {
		n = s
		o = D
		goto d
	}
	mL = 0
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[1])))
	Od = m.Env.PyDict_SetItem(m, Oc, mC, fn)
	a = m.M
	if Od < mL {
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
	fo = Fn1206(m, s, mB)
	a = m.M
	if fo == 0 {
		n = s
		o = D
		goto d
	}
	mO = 0
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[1])))
	Og = m.Env.PyDict_SetItem(m, Of, mB, fo)
	a = m.M
	if Og < mO {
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
	fp = Fn1206(m, s, mA)
	a = m.M
	if fp == 0 {
		n = s
		o = D
		goto d
	}
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[1])))
	Oj = m.Env.PyDict_SetItem(m, Oi, mA, fp)
	a = m.M
	if !(0 <= Oj) {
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
	Ok = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Ok
	Ol = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ol
	Om = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Om
	On = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = On
	Oo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = Oo
	Op = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Op
	Oq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Oq
	Or = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Or
	Os = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Os
	Ot = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = Ot
	Ou = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	Ov = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	fq = Fn1205(m, Ou, g+48, 10, Ov, 1)
	a = m.M
	if fq == 0 {
		i = 1
		j = 36
		goto b
	}
	E = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Ow
	Ox = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ox
	Oy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Oy
	Oz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = Oz
	OA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = OB
	OC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = OC
	OD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = OD
	OE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = OE
	OF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = OF
	jh = 0
iD:
	mV = *(*int32)(unsafe.Add(a, uint32(g+48+jh)))
	fr = Fn1206(m, fq, mV)
	a = m.M
	if fr == 0 {
		goto O
	}
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[1])))
	OI = m.Env.PyDict_SetItem(m, OH, mV, fr)
	a = m.M
	if OI < 0 {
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
	OJ = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OJ
	OK = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[84])))
	m1 = 1
	OL = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[85])))
	ct = Fn1205(m, OK, g+48, m1, OL, m1)
	a = m.M
	if ct == 0 {
		i = 1
		j = 48
		goto b
	}
	m2 = 48
	OM = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[83])))
	fs = Fn1206(m, ct, m3)
	a = m.M
	if fs == 0 {
		n = ct
		o = m2
		goto d
	}
	ON = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[1])))
	OP = m.Env.PyDict_SetItem(m, OO, m3, fs)
	a = m.M
	if !(0 <= OP) {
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
	OQ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OQ
	OR = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[86])))
	m8 = 1
	OS = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[87])))
	ft = Fn1205(m, OR, g+48, m8, OS, m8)
	a = m.M
	if ft == 0 {
		i = 1
		j = 49
		goto b
	}
	m9 = 0
	OT = Fn1209(m, ft)
	a = m.M
	if !(m9 <= OT) {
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
	OU = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OU
	OV = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[88])))
	nc = 1
	OW = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[89])))
	fu = Fn1205(m, OV, g+48, nc, OW, nc)
	a = m.M
	if fu == 0 {
		i = 1
		j = 50
		goto b
	}
	jl = 0
	OX = Fn1209(m, fu)
	a = m.M
	if !(jl <= OX) {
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
	OY = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = OY
	OZ = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[91])))
	nf = 1
	O0 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[92])))
	cu = Fn1205(m, OZ, g+48, nf, O0, nf)
	a = m.M
	if cu == 0 {
		i = 1
		j = 51
		goto b
	}
	ng = 51
	O1 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[90])))
	fv = Fn1206(m, cu, nh)
	a = m.M
	if fv == 0 {
		c = cu
		d = ng
		e = 0
		f = jl
		goto a
	}
	O2 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[1])))
	O4 = m.Env.PyDict_SetItem(m, O3, nh, fv)
	a = m.M
	if !(0 <= O4) {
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
	O5 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = O5
	O6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[93])))
	nm = 1
	O7 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[94])))
	fw = Fn1205(m, O6, g+48, nm, O7, nm)
	a = m.M
	if fw == 0 {
		i = 1
		j = 52
		goto b
	}
	jo = 0
	O8 = Fn1209(m, fw)
	a = m.M
	if !(jo <= O8) {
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
	O9 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = O9
	Pa = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[96])))
	np = 1
	Pb = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[97])))
	cv = Fn1205(m, Pa, g+48, np, Pb, np)
	a = m.M
	if cv == 0 {
		i = 1
		j = 53
		goto b
	}
	nq = 53
	Pc = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[95])))
	fx = Fn1206(m, cv, nr)
	a = m.M
	if fx == 0 {
		c = cv
		d = nq
		e = 0
		f = jo
		goto a
	}
	Pd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[1])))
	Pf = m.Env.PyDict_SetItem(m, Pe, nr, fx)
	a = m.M
	if !(0 <= Pf) {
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
	Pg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Pg
	arx = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = arx
	ary = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = ary
	arz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = arz
	Ph = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Ph
	Pi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Pi
	Pj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	Pk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	fy = Fn1205(m, Pj, g+48, 9, Pk, 1)
	a = m.M
	if fy == 0 {
		i = 1
		j = 54
		goto b
	}
	fz = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Pl
	arA = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = arA
	arB = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = arB
	arC = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = arC
	Pm = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Pm
	Pn = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Pn
	jq = 0
iE:
	nw = *(*int32)(unsafe.Add(a, uint32(g+48+jq)))
	fA = Fn1206(m, fy, nw)
	a = m.M
	if fA == 0 {
		goto N
	}
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[1])))
	Pq = m.Env.PyDict_SetItem(m, Pp, nw, fA)
	a = m.M
	if Pq < 0 {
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
	Pr = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[33])))
	L = Fn1207(m, Ps)
	a = m.M
	if L == 0 {
		i = 1
		j = 66
		goto b
	}
	Pt = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[105])))
	Pu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(Pu)+72))
	if nD == 0 {
		goto iF
	}
	Pv = m.T0[nD].(func(*base.Module, int32, int32) int32)(m, L, nC)
	a = m.M
	cw = Pv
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
	Pw = m.Env.PyObject_GetAttr(m, L, nC)
	a = m.M
	cw = Pw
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
	Px = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	Py = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[105])))
	Pz = m.Env.PyDict_SetItem(m, Px, Py, cw)
	a = m.M
	if !(0 <= Pz) {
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
	PA = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[33])))
	N = Fn1207(m, PB)
	a = m.M
	if N == 0 {
		i = 1
		j = 67
		goto b
	}
	PC = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[106])))
	PD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(PD)+72))
	if nL == 0 {
		goto iI
	}
	PE = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, N, nK)
	a = m.M
	cx = PE
iJ:
	if cx != 0 {
		goto iK
	}
	ir = 67
	is = N
	goto u
iI:
	PF = m.Env.PyObject_GetAttr(m, N, nK)
	a = m.M
	cx = PF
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
	PG = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	PH = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[106])))
	PI = m.Env.PyDict_SetItem(m, PG, PH, cx)
	a = m.M
	if !(jr <= PI) {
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
	PJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = PJ
	PK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[109])))
	PM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[110])))
	F = Fn1205(m, PL, g+48, 2, PM, 1)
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
	fB = Fn1206(m, F, nT)
	a = m.M
	if fB == 0 {
		c = F
		d = iJ
		e = 0
		f = jr
		goto a
	}
	nU = 0
	PN = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[1])))
	PP = m.Env.PyDict_SetItem(m, PO, nT, fB)
	a = m.M
	if !(nU <= PP) {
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
	fC = Fn1206(m, F, nS)
	a = m.M
	if fC == 0 {
		n = F
		o = iJ
		goto d
	}
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[1])))
	PS = m.Env.PyDict_SetItem(m, PR, nS, fC)
	a = m.M
	if !(0 <= PS) {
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
	PT = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = PT
	PU = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = PU
	PV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[113])))
	PW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[114])))
	G = Fn1205(m, PV, g+48, 2, PW, 1)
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
	fD = Fn1206(m, G, n3)
	a = m.M
	if fD == 0 {
		n = G
		o = iL
		goto d
	}
	n4 = 0
	PX = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[1])))
	PZ = m.Env.PyDict_SetItem(m, PY, n3, fD)
	a = m.M
	if PZ < n4 {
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
	fE = Fn1206(m, G, n2)
	a = m.M
	if fE == 0 {
		n = G
		o = iL
		goto d
	}
	P0 = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[1])))
	P2 = m.Env.PyDict_SetItem(m, P1, n2, fE)
	a = m.M
	if !(0 <= P2) {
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
	P3 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = P3
	P4 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[115])))
	ob = 1
	P5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[116])))
	fF = Fn1205(m, P4, g+48, ob, P5, ob)
	a = m.M
	if fF == 0 {
		i = 1
		j = 70
		goto b
	}
	jt = 0
	P6 = Fn1209(m, fF)
	a = m.M
	if !(jt <= P6) {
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
	P7 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = P7
	P8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[118])))
	oe = 1
	P9 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[119])))
	cy = Fn1205(m, P8, g+48, oe, P9, oe)
	a = m.M
	if cy == 0 {
		i = 1
		j = 71
		goto b
	}
	of = 71
	Qa = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[117])))
	fG = Fn1206(m, cy, og)
	a = m.M
	if fG == 0 {
		c = cy
		d = of
		e = 0
		f = jt
		goto a
	}
	Qb = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[1])))
	Qd = m.Env.PyDict_SetItem(m, Qc, og, fG)
	a = m.M
	if !(0 <= Qd) {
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
	Qg = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	Qh = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[120])))
	Qi = m.Env.PyDict_SetItem(m, Qg, Qh, fH)
	a = m.M
	if !(ol <= Qi) {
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
	Qj = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	Qk = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[121])))
	Ql = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[122])))
	Qm = m.Env.PyDict_SetItem(m, Qj, Qk, Ql)
	a = m.M
	if !(0 <= Qm) {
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
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[123])))
	O = Fn1207(m, Qo)
	a = m.M
	if O == 0 {
		c = b
		d = h
		e = op
		f = 0
		goto a
	}
	Qp = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[124])))
	Qq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	or = *(*int32)(unsafe.Add(a, uint32(Qq)+72))
	if or == 0 {
		goto iL
	}
	Qr = m.T0[or].(func(*base.Module, int32, int32) int32)(m, O, oq)
	a = m.M
	cz = Qr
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
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Qu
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
	Qs = m.Env.PyObject_GetAttr(m, O, oq)
	a = m.M
	cz = Qs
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
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[40])))
	Qx = m.Env.PyDict_SetItem(m, b, Qw, fI)
	a = m.M
	if Qx < ow {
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
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[123])))
	P = Fn1207(m, Qz)
	a = m.M
	if P == 0 {
		c = b
		d = 255
		e = oz
		f = 0
		goto a
	}
	QA = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[124])))
	QB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(QB)+72))
	if oB == 0 {
		goto iO
	}
	QC = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, P, oA)
	a = m.M
	cA = QC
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
	QD = m.Env.PyObject_GetAttr(m, P, oA)
	a = m.M
	cA = QD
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
	QE = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = QF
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
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[79])))
	QI = m.Env.PyDict_SetItem(m, b, QH, fJ)
	a = m.M
	if QI < oG {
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
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[123])))
	Q = Fn1207(m, QK)
	a = m.M
	if Q == 0 {
		c = b
		d = 256
		e = oJ
		f = 0
		goto a
	}
	QL = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[124])))
	QM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(QM)+72))
	if oL == 0 {
		goto iR
	}
	QN = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, Q, oK)
	a = m.M
	cB = QN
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
	QO = m.Env.PyObject_GetAttr(m, Q, oK)
	a = m.M
	cB = QO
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
	QP = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = QQ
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
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[80])))
	QT = m.Env.PyDict_SetItem(m, b, QS, fK)
	a = m.M
	if QT < oQ {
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
	QU = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[123])))
	R = Fn1207(m, QV)
	a = m.M
	if R == 0 {
		c = b
		d = 257
		e = oT
		f = 0
		goto a
	}
	QW = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[124])))
	QX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(QX)+72))
	if oV == 0 {
		goto iU
	}
	QY = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, R, oU)
	a = m.M
	cC = QY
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
	QZ = m.Env.PyObject_GetAttr(m, R, oU)
	a = m.M
	cC = QZ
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
	Q0 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Q1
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
	Q2 = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[71])))
	Q4 = m.Env.PyDict_SetItem(m, b, Q3, fL)
	a = m.M
	if Q4 < o0 {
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
	Q5 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[123])))
	S = Fn1207(m, Q6)
	a = m.M
	if S == 0 {
		c = b
		d = 258
		e = o3
		f = 0
		goto a
	}
	Q7 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[124])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(Q8)+72))
	if o5 == 0 {
		goto iX
	}
	Q9 = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, S, o4)
	a = m.M
	cD = Q9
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
	Ra = m.Env.PyObject_GetAttr(m, S, o4)
	a = m.M
	cD = Ra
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
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Rc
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
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[72])))
	Rf = m.Env.PyDict_SetItem(m, b, Re, fM)
	a = m.M
	if Rf < pa {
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
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[123])))
	T = Fn1207(m, Rh)
	a = m.M
	if T == 0 {
		c = b
		d = 259
		e = pd
		f = 0
		goto a
	}
	Ri = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[124])))
	Rj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(Rj)+72))
	if pf == 0 {
		goto i0
	}
	Rk = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, T, pe)
	a = m.M
	cE = Rk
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
	Rl = m.Env.PyObject_GetAttr(m, T, pe)
	a = m.M
	cE = Rl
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
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Rn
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
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[75])))
	Rq = m.Env.PyDict_SetItem(m, b, Rp, fN)
	a = m.M
	if Rq < pk {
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
	Rr = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[123])))
	U = Fn1207(m, Rs)
	a = m.M
	if U == 0 {
		c = b
		d = 260
		e = pn
		f = 0
		goto a
	}
	Rt = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[124])))
	Ru = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Ru)+72))
	if pp == 0 {
		goto i3
	}
	Rv = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, U, po)
	a = m.M
	cF = Rv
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
	Rw = m.Env.PyObject_GetAttr(m, U, po)
	a = m.M
	cF = Rw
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
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ry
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
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[78])))
	RB = m.Env.PyDict_SetItem(m, b, RA, fO)
	a = m.M
	if RB < pu {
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
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[123])))
	V = Fn1207(m, RD)
	a = m.M
	if V == 0 {
		c = b
		d = 261
		e = px
		f = 0
		goto a
	}
	RE = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[124])))
	RF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(RF)+72))
	if pz == 0 {
		goto i6
	}
	RG = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, V, py)
	a = m.M
	cG = RG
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
	RH = m.Env.PyObject_GetAttr(m, V, py)
	a = m.M
	cG = RH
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
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = RJ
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
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[76])))
	RM = m.Env.PyDict_SetItem(m, b, RL, fP)
	a = m.M
	if RM < pE {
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
	RN = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[123])))
	W = Fn1207(m, RO)
	a = m.M
	if W == 0 {
		c = b
		d = 262
		e = pH
		f = 0
		goto a
	}
	RP = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[124])))
	RQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(RQ)+72))
	if pJ == 0 {
		goto i9
	}
	RR = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, W, pI)
	a = m.M
	cH = RR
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
	RS = m.Env.PyObject_GetAttr(m, W, pI)
	a = m.M
	cH = RS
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
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = RU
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
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[73])))
	RX = m.Env.PyDict_SetItem(m, b, RW, fQ)
	a = m.M
	if RX < pO {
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
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[123])))
	X = Fn1207(m, RZ)
	a = m.M
	if X == 0 {
		c = b
		d = 263
		e = pR
		f = 0
		goto a
	}
	R0 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[124])))
	R1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(R1)+72))
	if pT == 0 {
		goto jc
	}
	R2 = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, X, pS)
	a = m.M
	cI = R2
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
	R3 = m.Env.PyObject_GetAttr(m, X, pS)
	a = m.M
	cI = R3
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
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = R5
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
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[77])))
	R8 = m.Env.PyDict_SetItem(m, b, R7, fR)
	a = m.M
	if R8 < pY {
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
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[123])))
	Y = Fn1207(m, Sa)
	a = m.M
	if Y == 0 {
		c = b
		d = 264
		e = p1
		f = 0
		goto a
	}
	Sb = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[124])))
	Sc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Sc)+72))
	if p3 == 0 {
		goto jf
	}
	Sd = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, Y, p2)
	a = m.M
	cJ = Sd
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
	Se = m.Env.PyObject_GetAttr(m, Y, p2)
	a = m.M
	cJ = Se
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
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Sg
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
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[74])))
	Sj = m.Env.PyDict_SetItem(m, b, Si, fS)
	a = m.M
	if Sj < p8 {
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
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[123])))
	Z = Fn1207(m, Sl)
	a = m.M
	if Z == 0 {
		c = b
		d = 266
		e = qb
		f = 0
		goto a
	}
	Sm = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[124])))
	Sn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(Sn)+72))
	if qd == 0 {
		goto ji
	}
	So = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, Z, qc)
	a = m.M
	cK = So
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
	Sp = m.Env.PyObject_GetAttr(m, Z, qc)
	a = m.M
	cK = Sp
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
	Sq = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Sr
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
	Ss = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[83])))
	Su = m.Env.PyDict_SetItem(m, b, St, fT)
	a = m.M
	if Su < qi {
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
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[123])))
	aa = Fn1207(m, Sw)
	a = m.M
	if aa == 0 {
		c = b
		d = 268
		e = ql
		f = 0
		goto a
	}
	Sx = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[124])))
	Sy = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(Sy)+72))
	if qn == 0 {
		goto jl
	}
	Sz = m.T0[qn].(func(*base.Module, int32, int32) int32)(m, aa, qm)
	a = m.M
	cL = Sz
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
	SA = m.Env.PyObject_GetAttr(m, aa, qm)
	a = m.M
	cL = SA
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
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = SC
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
	SD = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[67])))
	SF = m.Env.PyDict_SetItem(m, b, SE, fU)
	a = m.M
	if SF < qs {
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
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[123])))
	ab = Fn1207(m, SH)
	a = m.M
	if ab == 0 {
		c = b
		d = 269
		e = qv
		f = 0
		goto a
	}
	SI = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[124])))
	SJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(SJ)+72))
	if qx == 0 {
		goto jo
	}
	SK = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, ab, qw)
	a = m.M
	cM = SK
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
	SL = m.Env.PyObject_GetAttr(m, ab, qw)
	a = m.M
	cM = SL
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
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = SN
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
	SO = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[68])))
	SQ = m.Env.PyDict_SetItem(m, b, SP, fV)
	a = m.M
	if SQ < qC {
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
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[123])))
	ac = Fn1207(m, SS)
	a = m.M
	if ac == 0 {
		c = b
		d = 270
		e = qF
		f = 0
		goto a
	}
	ST = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[124])))
	SU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(SU)+72))
	if qH == 0 {
		goto jr
	}
	SV = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, ac, qG)
	a = m.M
	cN = SV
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
	SW = m.Env.PyObject_GetAttr(m, ac, qG)
	a = m.M
	cN = SW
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
	SX = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = SY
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
	SZ = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[64])))
	S1 = m.Env.PyDict_SetItem(m, b, S0, fW)
	a = m.M
	if S1 < qM {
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
	S2 = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[123])))
	ad = Fn1207(m, S3)
	a = m.M
	if ad == 0 {
		c = b
		d = 271
		e = qP
		f = 0
		goto a
	}
	S4 = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[124])))
	S5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(S5)+72))
	if qR == 0 {
		goto ju
	}
	S6 = m.T0[qR].(func(*base.Module, int32, int32) int32)(m, ad, qQ)
	a = m.M
	cO = S6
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
	S7 = m.Env.PyObject_GetAttr(m, ad, qQ)
	a = m.M
	cO = S7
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
	S8 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = S9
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
	Ta = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[65])))
	Tc = m.Env.PyDict_SetItem(m, b, Tb, fX)
	a = m.M
	if Tc < qW {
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
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[123])))
	ae = Fn1207(m, Te)
	a = m.M
	if ae == 0 {
		c = b
		d = 272
		e = qZ
		f = 0
		goto a
	}
	Tf = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[124])))
	Tg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(Tg)+72))
	if q1 == 0 {
		goto jx
	}
	Th = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, ae, q0)
	a = m.M
	cP = Th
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
	Ti = m.Env.PyObject_GetAttr(m, ae, q0)
	a = m.M
	cP = Ti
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
	Tj = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Tk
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
	Tl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[66])))
	Tn = m.Env.PyDict_SetItem(m, b, Tm, fY)
	a = m.M
	if Tn < q6 {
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
	To = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[123])))
	af = Fn1207(m, Tp)
	a = m.M
	if af == 0 {
		c = b
		d = 274
		e = q9
		f = 0
		goto a
	}
	Tq = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[124])))
	Tr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(Tr)+72))
	if rb == 0 {
		goto jA
	}
	Ts = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, af, ra)
	a = m.M
	cQ = Ts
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
	Tt = m.Env.PyObject_GetAttr(m, af, ra)
	a = m.M
	cQ = Tt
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
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Tv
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
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[52])))
	Ty = m.Env.PyDict_SetItem(m, b, Tx, fZ)
	a = m.M
	if Ty < rg {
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
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[123])))
	ag = Fn1207(m, TA)
	a = m.M
	if ag == 0 {
		c = b
		d = 275
		e = rj
		f = 0
		goto a
	}
	TB = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[124])))
	TC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(TC)+72))
	if rl == 0 {
		goto jD
	}
	TD = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, ag, rk)
	a = m.M
	cR = TD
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
	TE = m.Env.PyObject_GetAttr(m, ag, rk)
	a = m.M
	cR = TE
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
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = TG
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
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[53])))
	TJ = m.Env.PyDict_SetItem(m, b, TI, f0)
	a = m.M
	if TJ < rq {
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
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[123])))
	ah = Fn1207(m, TL)
	a = m.M
	if ah == 0 {
		c = b
		d = 277
		e = rt
		f = 0
		goto a
	}
	TM = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[124])))
	TN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(TN)+72))
	if rv == 0 {
		goto jG
	}
	TO = m.T0[rv].(func(*base.Module, int32, int32) int32)(m, ah, ru)
	a = m.M
	cS = TO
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
	TP = m.Env.PyObject_GetAttr(m, ah, ru)
	a = m.M
	cS = TP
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
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = TR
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
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[95])))
	TU = m.Env.PyDict_SetItem(m, b, TT, f1)
	a = m.M
	if TU < rA {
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
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[123])))
	ai = Fn1207(m, TW)
	a = m.M
	if ai == 0 {
		c = b
		d = 279
		e = rD
		f = 0
		goto a
	}
	TX = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[124])))
	TY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(TY)+72))
	if rF == 0 {
		goto jJ
	}
	TZ = m.T0[rF].(func(*base.Module, int32, int32) int32)(m, ai, rE)
	a = m.M
	cT = TZ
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
	T1 = m.Env.PyObject_GetAttr(m, ai, rE)
	a = m.M
	cT = T1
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
	T2 = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = T3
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
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[126])))
	T6 = m.Env.PyDict_SetItem(m, b, T5, f2)
	a = m.M
	if T6 < rK {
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
	T7 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[123])))
	aj = Fn1207(m, T8)
	a = m.M
	if aj == 0 {
		c = b
		d = 280
		e = rN
		f = 0
		goto a
	}
	T9 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[124])))
	Ua = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Ua)+72))
	if rP == 0 {
		goto jM
	}
	Ub = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, aj, rO)
	a = m.M
	cU = Ub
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
	Uc = m.Env.PyObject_GetAttr(m, aj, rO)
	a = m.M
	cU = Uc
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
	Ud = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ue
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
	Uf = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[127])))
	Uh = m.Env.PyDict_SetItem(m, b, Ug, f3)
	a = m.M
	if Uh < rU {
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
	Ui = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[123])))
	ak = Fn1207(m, Uj)
	a = m.M
	if ak == 0 {
		c = b
		d = 281
		e = rX
		f = 0
		goto a
	}
	Uk = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[124])))
	Ul = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(Ul)+72))
	if rZ == 0 {
		goto jP
	}
	Um = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, ak, rY)
	a = m.M
	cV = Um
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
	Un = m.Env.PyObject_GetAttr(m, ak, rY)
	a = m.M
	cV = Un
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
	Uo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Up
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
	Uq = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[128])))
	Us = m.Env.PyDict_SetItem(m, b, Ur, f4)
	a = m.M
	if Us < r4 {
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
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[123])))
	al = Fn1207(m, Uu)
	a = m.M
	if al == 0 {
		c = b
		d = 282
		e = r7
		f = 0
		goto a
	}
	Uv = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[124])))
	Uw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(Uw)+72))
	if r9 == 0 {
		goto jS
	}
	Ux = m.T0[r9].(func(*base.Module, int32, int32) int32)(m, al, r8)
	a = m.M
	cW = Ux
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
	Uy = m.Env.PyObject_GetAttr(m, al, r8)
	a = m.M
	cW = Uy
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
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = UA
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
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[129])))
	UD = m.Env.PyDict_SetItem(m, b, UC, f5)
	a = m.M
	if UD < se {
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
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[123])))
	am = Fn1207(m, UF)
	a = m.M
	if am == 0 {
		c = b
		d = 283
		e = sh
		f = 0
		goto a
	}
	UG = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[124])))
	UH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(UH)+72))
	if sj == 0 {
		goto jV
	}
	UI = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, am, si)
	a = m.M
	cX = UI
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
	UJ = m.Env.PyObject_GetAttr(m, am, si)
	a = m.M
	cX = UJ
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
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = UL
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
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[130])))
	UO = m.Env.PyDict_SetItem(m, b, UN, f6)
	a = m.M
	if UO < so {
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
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[123])))
	an = Fn1207(m, UQ)
	a = m.M
	if an == 0 {
		c = b
		d = 284
		e = sr
		f = 0
		goto a
	}
	UR = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[124])))
	US = *(*int32)(unsafe.Add(a, uint32(an)+4))
	st = *(*int32)(unsafe.Add(a, uint32(US)+72))
	if st == 0 {
		goto jY
	}
	UT = m.T0[st].(func(*base.Module, int32, int32) int32)(m, an, ss)
	a = m.M
	cY = UT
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
	UU = m.Env.PyObject_GetAttr(m, an, ss)
	a = m.M
	cY = UU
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
	UV = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = UW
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
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[131])))
	UZ = m.Env.PyDict_SetItem(m, b, UY, f7)
	a = m.M
	if UZ < sy {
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
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[123])))
	ao = Fn1207(m, U1)
	a = m.M
	if ao == 0 {
		c = b
		d = 285
		e = sB
		f = 0
		goto a
	}
	U2 = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[124])))
	U3 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(U3)+72))
	if sD == 0 {
		goto j1
	}
	U4 = m.T0[sD].(func(*base.Module, int32, int32) int32)(m, ao, sC)
	a = m.M
	cZ = U4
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
	U5 = m.Env.PyObject_GetAttr(m, ao, sC)
	a = m.M
	cZ = U5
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
	U6 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = U7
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
	U8 = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[132])))
	Va = m.Env.PyDict_SetItem(m, b, U9, f8)
	a = m.M
	if Va < sI {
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
	Vb = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[123])))
	ap = Fn1207(m, Vc)
	a = m.M
	if ap == 0 {
		c = b
		d = 287
		e = sL
		f = 0
		goto a
	}
	Vd = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[124])))
	Ve = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(Ve)+72))
	if sN == 0 {
		goto j4
	}
	Vf = m.T0[sN].(func(*base.Module, int32, int32) int32)(m, ap, sM)
	a = m.M
	c0 = Vf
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
	Vg = m.Env.PyObject_GetAttr(m, ap, sM)
	a = m.M
	c0 = Vg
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
	Vh = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Vi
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
	Vj = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[59])))
	Vl = m.Env.PyDict_SetItem(m, b, Vk, f9)
	a = m.M
	if Vl < sS {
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
	Vm = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[123])))
	aq = Fn1207(m, Vn)
	a = m.M
	if aq == 0 {
		c = b
		d = 288
		e = sV
		f = 0
		goto a
	}
	Vo = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[124])))
	Vp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(Vp)+72))
	if sX == 0 {
		goto j7
	}
	Vq = m.T0[sX].(func(*base.Module, int32, int32) int32)(m, aq, sW)
	a = m.M
	c1 = Vq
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
	Vr = m.Env.PyObject_GetAttr(m, aq, sW)
	a = m.M
	c1 = Vr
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
	Vs = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Vt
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
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[61])))
	Vw = m.Env.PyDict_SetItem(m, b, Vv, ga)
	a = m.M
	if Vw < s2 {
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
	Vx = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[123])))
	ar = Fn1207(m, Vy)
	a = m.M
	if ar == 0 {
		c = b
		d = 289
		e = s5
		f = 0
		goto a
	}
	Vz = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[124])))
	VA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(VA)+72))
	if s7 == 0 {
		goto ka
	}
	VB = m.T0[s7].(func(*base.Module, int32, int32) int32)(m, ar, s6)
	a = m.M
	c2 = VB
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
	VC = m.Env.PyObject_GetAttr(m, ar, s6)
	a = m.M
	c2 = VC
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
	VD = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(VD)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = VE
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
	VF = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[60])))
	VH = m.Env.PyDict_SetItem(m, b, VG, gb)
	a = m.M
	if VH < tc {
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
	VI = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[123])))
	as = Fn1207(m, VJ)
	a = m.M
	if as == 0 {
		c = b
		d = 291
		e = tf
		f = 0
		goto a
	}
	VK = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[124])))
	VL = *(*int32)(unsafe.Add(a, uint32(as)+4))
	th = *(*int32)(unsafe.Add(a, uint32(VL)+72))
	if th == 0 {
		goto kd
	}
	VM = m.T0[th].(func(*base.Module, int32, int32) int32)(m, as, tg)
	a = m.M
	c3 = VM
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
	VN = m.Env.PyObject_GetAttr(m, as, tg)
	a = m.M
	c3 = VN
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
	VO = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = VP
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
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[43])))
	VS = m.Env.PyDict_SetItem(m, b, VR, gc)
	a = m.M
	if VS < tm {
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
	VT = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[123])))
	at = Fn1207(m, VU)
	a = m.M
	if at == 0 {
		c = b
		d = 292
		e = tp
		f = 0
		goto a
	}
	VV = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[124])))
	VW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(VW)+72))
	if tr == 0 {
		goto kg
	}
	VX = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, at, tq)
	a = m.M
	c4 = VX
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
	VY = m.Env.PyObject_GetAttr(m, at, tq)
	a = m.M
	c4 = VY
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
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = V0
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
	V1 = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[44])))
	V3 = m.Env.PyDict_SetItem(m, b, V2, gd)
	a = m.M
	if V3 < tw {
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
	V4 = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[123])))
	au = Fn1207(m, V5)
	a = m.M
	if au == 0 {
		c = b
		d = 293
		e = tz
		f = 0
		goto a
	}
	V6 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[124])))
	V7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(V7)+72))
	if tB == 0 {
		goto kj
	}
	V8 = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, au, tA)
	a = m.M
	c5 = V8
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
	V9 = m.Env.PyObject_GetAttr(m, au, tA)
	a = m.M
	c5 = V9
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
	Wa = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Wb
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
	Wc = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[47])))
	We = m.Env.PyDict_SetItem(m, b, Wd, ge)
	a = m.M
	if We < tG {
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
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[123])))
	av = Fn1207(m, Wg)
	a = m.M
	if av == 0 {
		c = b
		d = 295
		e = tJ
		f = 0
		goto a
	}
	Wh = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[124])))
	Wi = *(*int32)(unsafe.Add(a, uint32(av)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(Wi)+72))
	if tL == 0 {
		goto km
	}
	Wj = m.T0[tL].(func(*base.Module, int32, int32) int32)(m, av, tK)
	a = m.M
	c6 = Wj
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
	Wk = m.Env.PyObject_GetAttr(m, av, tK)
	a = m.M
	c6 = Wk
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
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Wm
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
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[133])))
	Wp = m.Env.PyDict_SetItem(m, b, Wo, gf)
	a = m.M
	if Wp < tQ {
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
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[123])))
	aw = Fn1207(m, Wr)
	a = m.M
	if aw == 0 {
		c = b
		d = 296
		e = tT
		f = 0
		goto a
	}
	Ws = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[124])))
	Wt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	tV = *(*int32)(unsafe.Add(a, uint32(Wt)+72))
	if tV == 0 {
		goto kp
	}
	Wu = m.T0[tV].(func(*base.Module, int32, int32) int32)(m, aw, tU)
	a = m.M
	c7 = Wu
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
	Wv = m.Env.PyObject_GetAttr(m, aw, tU)
	a = m.M
	c7 = Wv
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
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Wx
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
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[134])))
	WA = m.Env.PyDict_SetItem(m, b, Wz, gg)
	a = m.M
	if WA < t0 {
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
	WB = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[123])))
	ax = Fn1207(m, WC)
	a = m.M
	if ax == 0 {
		c = b
		d = 298
		e = t3
		f = 0
		goto a
	}
	WD = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[124])))
	WE = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(WE)+72))
	if t5 == 0 {
		goto ks
	}
	WF = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, ax, t4)
	a = m.M
	c8 = WF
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
	WG = m.Env.PyObject_GetAttr(m, ax, t4)
	a = m.M
	c8 = WG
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
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = WI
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
	WJ = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[135])))
	WL = m.Env.PyDict_SetItem(m, b, WK, gh)
	a = m.M
	if WL < ua {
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
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[123])))
	ay = Fn1207(m, WN)
	a = m.M
	if ay == 0 {
		c = b
		d = 299
		e = ud
		f = 0
		goto a
	}
	WO = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[124])))
	WP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(WP)+72))
	if uf == 0 {
		goto kv
	}
	WQ = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, ay, ue)
	a = m.M
	c9 = WQ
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
	WR = m.Env.PyObject_GetAttr(m, ay, ue)
	a = m.M
	c9 = WR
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
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = WT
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
	WU = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[136])))
	WW = m.Env.PyDict_SetItem(m, b, WV, gi)
	a = m.M
	if WW < uk {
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
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[123])))
	az = Fn1207(m, WY)
	a = m.M
	if az == 0 {
		c = b
		d = 300
		e = un
		f = 0
		goto a
	}
	WZ = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[124])))
	W0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	up = *(*int32)(unsafe.Add(a, uint32(W0)+72))
	if up == 0 {
		goto ky
	}
	W1 = m.T0[up].(func(*base.Module, int32, int32) int32)(m, az, uo)
	a = m.M
	da = W1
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
	W2 = m.Env.PyObject_GetAttr(m, az, uo)
	a = m.M
	da = W2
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
	W3 = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = W4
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
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[137])))
	W7 = m.Env.PyDict_SetItem(m, b, W6, gj)
	a = m.M
	if W7 < uu {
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
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[123])))
	aA = Fn1207(m, W9)
	a = m.M
	if aA == 0 {
		c = b
		d = 301
		e = ux
		f = 0
		goto a
	}
	Xa = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[124])))
	Xb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(Xb)+72))
	if uz == 0 {
		goto kB
	}
	Xc = m.T0[uz].(func(*base.Module, int32, int32) int32)(m, aA, uy)
	a = m.M
	db = Xc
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
	Xd = m.Env.PyObject_GetAttr(m, aA, uy)
	a = m.M
	db = Xd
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
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Xf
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
	Xg = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[138])))
	Xi = m.Env.PyDict_SetItem(m, b, Xh, gk)
	a = m.M
	if Xi < uE {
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
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[123])))
	aB = Fn1207(m, Xk)
	a = m.M
	if aB == 0 {
		c = b
		d = 302
		e = uH
		f = 0
		goto a
	}
	Xl = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[124])))
	Xm = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Xm)+72))
	if uJ == 0 {
		goto kE
	}
	Xn = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, aB, uI)
	a = m.M
	dc = Xn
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
	Xo = m.Env.PyObject_GetAttr(m, aB, uI)
	a = m.M
	dc = Xo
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
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Xq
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
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[139])))
	Xt = m.Env.PyDict_SetItem(m, b, Xs, gl)
	a = m.M
	if Xt < uO {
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
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[123])))
	aC = Fn1207(m, Xv)
	a = m.M
	if aC == 0 {
		c = b
		d = 303
		e = uR
		f = 0
		goto a
	}
	Xw = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[124])))
	Xx = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(Xx)+72))
	if uT == 0 {
		goto kH
	}
	Xy = m.T0[uT].(func(*base.Module, int32, int32) int32)(m, aC, uS)
	a = m.M
	dd = Xy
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
	Xz = m.Env.PyObject_GetAttr(m, aC, uS)
	a = m.M
	dd = Xz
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
	XA = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(XA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = XB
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
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[140])))
	XE = m.Env.PyDict_SetItem(m, b, XD, gm)
	a = m.M
	if XE < uY {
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
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[123])))
	aD = Fn1207(m, XG)
	a = m.M
	if aD == 0 {
		c = b
		d = 304
		e = u1
		f = 0
		goto a
	}
	XH = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[124])))
	XI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(XI)+72))
	if u3 == 0 {
		goto kK
	}
	XJ = m.T0[u3].(func(*base.Module, int32, int32) int32)(m, aD, u2)
	a = m.M
	de = XJ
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
	XK = m.Env.PyObject_GetAttr(m, aD, u2)
	a = m.M
	de = XK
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
	XL = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = XM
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
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[141])))
	XP = m.Env.PyDict_SetItem(m, b, XO, gn)
	a = m.M
	if XP < u8 {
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
	XQ = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[123])))
	aE = Fn1207(m, XR)
	a = m.M
	if aE == 0 {
		c = b
		d = 305
		e = vb
		f = 0
		goto a
	}
	XS = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[124])))
	XT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	vd = *(*int32)(unsafe.Add(a, uint32(XT)+72))
	if vd == 0 {
		goto kN
	}
	XU = m.T0[vd].(func(*base.Module, int32, int32) int32)(m, aE, vc)
	a = m.M
	df = XU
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
	XV = m.Env.PyObject_GetAttr(m, aE, vc)
	a = m.M
	df = XV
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
	XW = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = XX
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
	XY = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[142])))
	X0 = m.Env.PyDict_SetItem(m, b, XZ, gp)
	a = m.M
	if X0 < vi {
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
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[123])))
	aF = Fn1207(m, X2)
	a = m.M
	if aF == 0 {
		c = b
		d = 306
		e = vl
		f = 0
		goto a
	}
	X3 = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[124])))
	X4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(X4)+72))
	if vn == 0 {
		goto kQ
	}
	X5 = m.T0[vn].(func(*base.Module, int32, int32) int32)(m, aF, vm)
	a = m.M
	dg = X5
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
	X6 = m.Env.PyObject_GetAttr(m, aF, vm)
	a = m.M
	dg = X6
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
	X7 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X8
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
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[143])))
	Yb = m.Env.PyDict_SetItem(m, b, Ya, gq)
	a = m.M
	if Yb < vs {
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
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[123])))
	aG = Fn1207(m, Yd)
	a = m.M
	if aG == 0 {
		c = b
		d = 307
		e = vv
		f = 0
		goto a
	}
	Ye = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[124])))
	Yf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vx = *(*int32)(unsafe.Add(a, uint32(Yf)+72))
	if vx == 0 {
		goto kT
	}
	Yg = m.T0[vx].(func(*base.Module, int32, int32) int32)(m, aG, vw)
	a = m.M
	dh = Yg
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
	Yh = m.Env.PyObject_GetAttr(m, aG, vw)
	a = m.M
	dh = Yh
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
	Yi = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Yj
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
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[144])))
	Ym = m.Env.PyDict_SetItem(m, b, Yl, gr)
	a = m.M
	if Ym < vC {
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
	Yn = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[123])))
	aH = Fn1207(m, Yo)
	a = m.M
	if aH == 0 {
		c = b
		d = 308
		e = vF
		f = 0
		goto a
	}
	Yp = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(Yp)+uint32(_consts[124])))
	Yq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(Yq)+72))
	if vH == 0 {
		goto kW
	}
	Yr = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, aH, vG)
	a = m.M
	di = Yr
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
	Ys = m.Env.PyObject_GetAttr(m, aH, vG)
	a = m.M
	di = Ys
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
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Yu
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
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[145])))
	Yx = m.Env.PyDict_SetItem(m, b, Yw, gs)
	a = m.M
	if Yx < vM {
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
	Yy = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[123])))
	aI = Fn1207(m, Yz)
	a = m.M
	if aI == 0 {
		c = b
		d = 309
		e = vP
		f = 0
		goto a
	}
	YA = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[124])))
	YB = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	vR = *(*int32)(unsafe.Add(a, uint32(YB)+72))
	if vR == 0 {
		goto kZ
	}
	YC = m.T0[vR].(func(*base.Module, int32, int32) int32)(m, aI, vQ)
	a = m.M
	dj = YC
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
	YD = m.Env.PyObject_GetAttr(m, aI, vQ)
	a = m.M
	dj = YD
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
	YE = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = YF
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
	YG = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[146])))
	YI = m.Env.PyDict_SetItem(m, b, YH, gt)
	a = m.M
	if !(vW <= YI) {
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
	YJ = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[123])))
	aJ = Fn1207(m, YK)
	a = m.M
	if aJ == 0 {
		c = b
		d = 310
		e = vZ
		f = 0
		goto a
	}
	YL = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[124])))
	YM = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	v1 = *(*int32)(unsafe.Add(a, uint32(YM)+72))
	if v1 == 0 {
		goto k2
	}
	YN = m.T0[v1].(func(*base.Module, int32, int32) int32)(m, aJ, v0)
	a = m.M
	dk = YN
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
	YO = m.Env.PyObject_GetAttr(m, aJ, v0)
	a = m.M
	dk = YO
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
	YP = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = YQ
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
	YR = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[147])))
	YT = m.Env.PyDict_SetItem(m, b, YS, gu)
	a = m.M
	if !(v6 <= YT) {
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
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[123])))
	aK = Fn1207(m, YV)
	a = m.M
	if aK == 0 {
		c = b
		d = 311
		e = v9
		f = 0
		goto a
	}
	YW = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[124])))
	YX = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(YX)+72))
	if wb == 0 {
		goto k5
	}
	YY = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, aK, wa)
	a = m.M
	dl = YY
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
	YZ = m.Env.PyObject_GetAttr(m, aK, wa)
	a = m.M
	dl = YZ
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
	Y0 = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Y1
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
	Y2 = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[148])))
	Y4 = m.Env.PyDict_SetItem(m, b, Y3, gv)
	a = m.M
	if !(wg <= Y4) {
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
	Y5 = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[123])))
	aL = Fn1207(m, Y6)
	a = m.M
	if aL == 0 {
		c = b
		d = 312
		e = wj
		f = 0
		goto a
	}
	Y7 = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[124])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(Y8)+72))
	if wl == 0 {
		goto k8
	}
	Y9 = m.T0[wl].(func(*base.Module, int32, int32) int32)(m, aL, wk)
	a = m.M
	dm = Y9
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
	Za = m.Env.PyObject_GetAttr(m, aL, wk)
	a = m.M
	dm = Za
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
	Zb = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Zc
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
	Zd = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[149])))
	Zf = m.Env.PyDict_SetItem(m, b, Ze, gw)
	a = m.M
	if !(wq <= Zf) {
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
	Zg = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[123])))
	aM = Fn1207(m, Zh)
	a = m.M
	if aM == 0 {
		c = b
		d = 313
		e = wt
		f = 0
		goto a
	}
	Zi = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Zi)+uint32(_consts[124])))
	Zj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(Zj)+72))
	if wv == 0 {
		goto lb
	}
	Zk = m.T0[wv].(func(*base.Module, int32, int32) int32)(m, aM, wu)
	a = m.M
	dn = Zk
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
	Zl = m.Env.PyObject_GetAttr(m, aM, wu)
	a = m.M
	dn = Zl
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
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Zn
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
	Zo = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[150])))
	Zq = m.Env.PyDict_SetItem(m, b, Zp, gx)
	a = m.M
	if !(wA <= Zq) {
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
	Zr = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[123])))
	aN = Fn1207(m, Zs)
	a = m.M
	if aN == 0 {
		c = b
		d = 314
		e = wD
		f = 0
		goto a
	}
	Zt = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[124])))
	Zu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(Zu)+72))
	if wF == 0 {
		goto le
	}
	Zv = m.T0[wF].(func(*base.Module, int32, int32) int32)(m, aN, wE)
	a = m.M
	do = Zv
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
	Zw = m.Env.PyObject_GetAttr(m, aN, wE)
	a = m.M
	do = Zw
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
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Zy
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
	Zz = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[151])))
	ZB = m.Env.PyDict_SetItem(m, b, ZA, gy)
	a = m.M
	if !(wK <= ZB) {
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
	ZC = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[123])))
	aO = Fn1207(m, ZD)
	a = m.M
	if aO == 0 {
		c = b
		d = 315
		e = wN
		f = 0
		goto a
	}
	ZE = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[124])))
	ZF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(ZF)+72))
	if wP == 0 {
		goto lh
	}
	ZG = m.T0[wP].(func(*base.Module, int32, int32) int32)(m, aO, wO)
	a = m.M
	dp = ZG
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
	ZH = m.Env.PyObject_GetAttr(m, aO, wO)
	a = m.M
	dp = ZH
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
	ZI = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ZJ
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
	ZK = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[152])))
	ZM = m.Env.PyDict_SetItem(m, b, ZL, gz)
	a = m.M
	if !(wU <= ZM) {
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
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[123])))
	aP = Fn1207(m, ZO)
	a = m.M
	if aP == 0 {
		c = b
		d = 316
		e = wX
		f = 0
		goto a
	}
	ZP = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[124])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(ZQ)+72))
	if wZ == 0 {
		goto lk
	}
	ZR = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, aP, wY)
	a = m.M
	dq = ZR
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
	ZS = m.Env.PyObject_GetAttr(m, aP, wY)
	a = m.M
	dq = ZS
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
	ZT = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ZU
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
	ZV = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[153])))
	ZX = m.Env.PyDict_SetItem(m, b, ZW, gA)
	a = m.M
	if !(w4 <= ZX) {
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
	ZY = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[123])))
	aQ = Fn1207(m, ZZ)
	a = m.M
	if aQ == 0 {
		c = b
		d = 317
		e = w7
		f = 0
		goto a
	}
	Z0 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[124])))
	Z1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(Z1)+72))
	if w9 == 0 {
		goto ln
	}
	Z2 = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, aQ, w8)
	a = m.M
	dr = Z2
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
	Z3 = m.Env.PyObject_GetAttr(m, aQ, w8)
	a = m.M
	dr = Z3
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
	Z4 = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Z5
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
	Z6 = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[154])))
	Z8 = m.Env.PyDict_SetItem(m, b, Z7, gB)
	a = m.M
	if !(xe <= Z8) {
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
	Z9 = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[123])))
	aR = Fn1207(m, aaa)
	a = m.M
	if aR == 0 {
		c = b
		d = 318
		e = xh
		f = 0
		goto a
	}
	aab = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(aab)+uint32(_consts[124])))
	aac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(aac)+72))
	if xj == 0 {
		goto lq
	}
	aad = m.T0[xj].(func(*base.Module, int32, int32) int32)(m, aR, xi)
	a = m.M
	ds = aad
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
	aae = m.Env.PyObject_GetAttr(m, aR, xi)
	a = m.M
	ds = aae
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
	aaf = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aag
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
	aah = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[155])))
	aaj = m.Env.PyDict_SetItem(m, b, aai, gC)
	a = m.M
	if !(xo <= aaj) {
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
	aak = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[123])))
	aS = Fn1207(m, aal)
	a = m.M
	if aS == 0 {
		c = b
		d = 319
		e = xr
		f = 0
		goto a
	}
	aam = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[124])))
	aan = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	xt = *(*int32)(unsafe.Add(a, uint32(aan)+72))
	if xt == 0 {
		goto lt
	}
	aao = m.T0[xt].(func(*base.Module, int32, int32) int32)(m, aS, xs)
	a = m.M
	dt = aao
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
	aap = m.Env.PyObject_GetAttr(m, aS, xs)
	a = m.M
	dt = aap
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
	aaq = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aar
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
	aas = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[156])))
	aau = m.Env.PyDict_SetItem(m, b, aat, gD)
	a = m.M
	if !(xy <= aau) {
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
	aav = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)+uint32(_consts[123])))
	aT = Fn1207(m, aaw)
	a = m.M
	if aT == 0 {
		c = b
		d = 320
		e = xB
		f = 0
		goto a
	}
	aax = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[124])))
	aay = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(aay)+72))
	if xD == 0 {
		goto lw
	}
	aaz = m.T0[xD].(func(*base.Module, int32, int32) int32)(m, aT, xC)
	a = m.M
	du = aaz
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
	aaA = m.Env.PyObject_GetAttr(m, aT, xC)
	a = m.M
	du = aaA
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
	aaB = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aaC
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
	aaD = m.G1
	aaE = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[157])))
	aaF = m.Env.PyDict_SetItem(m, b, aaE, gE)
	a = m.M
	if !(xI <= aaF) {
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
	aaG = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[123])))
	aU = Fn1207(m, aaH)
	a = m.M
	if aU == 0 {
		c = b
		d = 321
		e = xL
		f = 0
		goto a
	}
	aaI = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[124])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(aaJ)+72))
	if xN == 0 {
		goto lz
	}
	aaK = m.T0[xN].(func(*base.Module, int32, int32) int32)(m, aU, xM)
	a = m.M
	dv = aaK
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
	aaL = m.Env.PyObject_GetAttr(m, aU, xM)
	a = m.M
	dv = aaL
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
	aaM = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aaN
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
	aaO = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[158])))
	aaQ = m.Env.PyDict_SetItem(m, b, aaP, gF)
	a = m.M
	if !(xS <= aaQ) {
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
	aaR = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[123])))
	aV = Fn1207(m, aaS)
	a = m.M
	if aV == 0 {
		c = b
		d = 322
		e = xV
		f = 0
		goto a
	}
	aaT = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[124])))
	aaU = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(aaU)+72))
	if xX == 0 {
		goto lC
	}
	aaV = m.T0[xX].(func(*base.Module, int32, int32) int32)(m, aV, xW)
	a = m.M
	dw = aaV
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
	aaW = m.Env.PyObject_GetAttr(m, aV, xW)
	a = m.M
	dw = aaW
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
	aaX = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aaY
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
	aaZ = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[159])))
	aa1 = m.Env.PyDict_SetItem(m, b, aa0, gG)
	a = m.M
	if !(x2 <= aa1) {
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
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[123])))
	aW = Fn1207(m, aa3)
	a = m.M
	if aW == 0 {
		c = b
		d = 324
		e = x5
		f = 0
		goto a
	}
	aa4 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[124])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(aa5)+72))
	if x7 == 0 {
		goto lF
	}
	aa6 = m.T0[x7].(func(*base.Module, int32, int32) int32)(m, aW, x6)
	a = m.M
	dx = aa6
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
	aa7 = m.Env.PyObject_GetAttr(m, aW, x6)
	a = m.M
	dx = aa7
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
	aa8 = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aa9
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
	aba = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[117])))
	abc = m.Env.PyDict_SetItem(m, b, abb, gH)
	a = m.M
	if !(yc <= abc) {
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
	abd = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[123])))
	aX = Fn1207(m, abe)
	a = m.M
	if aX == 0 {
		c = b
		d = 326
		e = yf
		f = 0
		goto a
	}
	abf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[124])))
	abg = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	yh = *(*int32)(unsafe.Add(a, uint32(abg)+72))
	if yh == 0 {
		goto lI
	}
	abh = m.T0[yh].(func(*base.Module, int32, int32) int32)(m, aX, yg)
	a = m.M
	dy = abh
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
	abi = m.Env.PyObject_GetAttr(m, aX, yg)
	a = m.M
	dy = abi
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
	abj = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abk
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
	abl = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[160])))
	abn = m.Env.PyDict_SetItem(m, b, abm, gI)
	a = m.M
	if !(ym <= abn) {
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
	abo = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[123])))
	aY = Fn1207(m, abp)
	a = m.M
	if aY == 0 {
		c = b
		d = 327
		e = yp
		f = 0
		goto a
	}
	abq = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[124])))
	abr = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(abr)+72))
	if yr == 0 {
		goto lL
	}
	abs = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, aY, yq)
	a = m.M
	dz = abs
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
	abt = m.Env.PyObject_GetAttr(m, aY, yq)
	a = m.M
	dz = abt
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
	abu = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abv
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
	abw = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[161])))
	aby = m.Env.PyDict_SetItem(m, b, abx, gJ)
	a = m.M
	if !(yw <= aby) {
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
	abz = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[123])))
	aZ = Fn1207(m, abA)
	a = m.M
	if aZ == 0 {
		c = b
		d = 328
		e = yz
		f = 0
		goto a
	}
	abB = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[124])))
	abC = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yB = *(*int32)(unsafe.Add(a, uint32(abC)+72))
	if yB == 0 {
		goto lO
	}
	abD = m.T0[yB].(func(*base.Module, int32, int32) int32)(m, aZ, yA)
	a = m.M
	dA = abD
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
	abE = m.Env.PyObject_GetAttr(m, aZ, yA)
	a = m.M
	dA = abE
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
	abF = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abG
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
	abH = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[162])))
	abJ = m.Env.PyDict_SetItem(m, b, abI, gK)
	a = m.M
	if !(yG <= abJ) {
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
	abK = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(abK)+uint32(_consts[123])))
	a0 = Fn1207(m, abL)
	a = m.M
	if a0 == 0 {
		c = b
		d = 329
		e = yJ
		f = 0
		goto a
	}
	abM = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[124])))
	abN = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	yL = *(*int32)(unsafe.Add(a, uint32(abN)+72))
	if yL == 0 {
		goto lR
	}
	abO = m.T0[yL].(func(*base.Module, int32, int32) int32)(m, a0, yK)
	a = m.M
	dB = abO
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
	abP = m.Env.PyObject_GetAttr(m, a0, yK)
	a = m.M
	dB = abP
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
	abQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = abR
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
	abS = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[163])))
	abU = m.Env.PyDict_SetItem(m, b, abT, gL)
	a = m.M
	if !(yQ <= abU) {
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
	abV = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(abV)+uint32(_consts[123])))
	a1 = Fn1207(m, abW)
	a = m.M
	if a1 == 0 {
		c = b
		d = 330
		e = yT
		f = 0
		goto a
	}
	abX = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(abX)+uint32(_consts[124])))
	abY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	yV = *(*int32)(unsafe.Add(a, uint32(abY)+72))
	if yV == 0 {
		goto lU
	}
	abZ = m.T0[yV].(func(*base.Module, int32, int32) int32)(m, a1, yU)
	a = m.M
	dC = abZ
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
	ab0 = m.Env.PyObject_GetAttr(m, a1, yU)
	a = m.M
	dC = ab0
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
	ab1 = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ab2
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
	ab3 = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[164])))
	ab5 = m.Env.PyDict_SetItem(m, b, ab4, gM)
	a = m.M
	if !(y0 <= ab5) {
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
	ab6 = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[123])))
	a2 = Fn1207(m, ab7)
	a = m.M
	if a2 == 0 {
		c = b
		d = 331
		e = y3
		f = 0
		goto a
	}
	ab8 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[124])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(ab9)+72))
	if y5 == 0 {
		goto lX
	}
	aca = m.T0[y5].(func(*base.Module, int32, int32) int32)(m, a2, y4)
	a = m.M
	dD = aca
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
	acb = m.Env.PyObject_GetAttr(m, a2, y4)
	a = m.M
	dD = acb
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
	acc = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acd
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
	ace = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[165])))
	acg = m.Env.PyDict_SetItem(m, b, acf, gN)
	a = m.M
	if !(za <= acg) {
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
	ach = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[123])))
	a3 = Fn1207(m, aci)
	a = m.M
	if a3 == 0 {
		c = b
		d = 332
		e = zd
		f = 0
		goto a
	}
	acj = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[124])))
	ack = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	zf = *(*int32)(unsafe.Add(a, uint32(ack)+72))
	if zf == 0 {
		goto l0
	}
	acl = m.T0[zf].(func(*base.Module, int32, int32) int32)(m, a3, ze)
	a = m.M
	dE = acl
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
	acm = m.Env.PyObject_GetAttr(m, a3, ze)
	a = m.M
	dE = acm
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
	acn = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aco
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
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[166])))
	acr = m.Env.PyDict_SetItem(m, b, acq, gO)
	a = m.M
	if !(zk <= acr) {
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
	acs = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[123])))
	a4 = Fn1207(m, act)
	a = m.M
	if a4 == 0 {
		c = b
		d = 333
		e = zn
		f = 0
		goto a
	}
	acu = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[124])))
	acv = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(acv)+72))
	if zp == 0 {
		goto l3
	}
	acw = m.T0[zp].(func(*base.Module, int32, int32) int32)(m, a4, zo)
	a = m.M
	dF = acw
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
	acx = m.Env.PyObject_GetAttr(m, a4, zo)
	a = m.M
	dF = acx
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
	acy = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(acy)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acz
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
	acA = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[167])))
	acC = m.Env.PyDict_SetItem(m, b, acB, gP)
	a = m.M
	if !(zu <= acC) {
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
	acD = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(acD)+uint32(_consts[123])))
	a5 = Fn1207(m, acE)
	a = m.M
	if a5 == 0 {
		c = b
		d = 334
		e = zx
		f = 0
		goto a
	}
	acF = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[124])))
	acG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zz = *(*int32)(unsafe.Add(a, uint32(acG)+72))
	if zz == 0 {
		goto l6
	}
	acH = m.T0[zz].(func(*base.Module, int32, int32) int32)(m, a5, zy)
	a = m.M
	dG = acH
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
	acI = m.Env.PyObject_GetAttr(m, a5, zy)
	a = m.M
	dG = acI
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
	acJ = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acK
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
	acL = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[168])))
	acN = m.Env.PyDict_SetItem(m, b, acM, gQ)
	a = m.M
	if !(zE <= acN) {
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
	acO = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[123])))
	a6 = Fn1207(m, acP)
	a = m.M
	if a6 == 0 {
		c = b
		d = 335
		e = zH
		f = 0
		goto a
	}
	acQ = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[124])))
	acR = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	zJ = *(*int32)(unsafe.Add(a, uint32(acR)+72))
	if zJ == 0 {
		goto l9
	}
	acS = m.T0[zJ].(func(*base.Module, int32, int32) int32)(m, a6, zI)
	a = m.M
	dH = acS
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
	acT = m.Env.PyObject_GetAttr(m, a6, zI)
	a = m.M
	dH = acT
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
	acU = m.G1
	acV = *(*int32)(unsafe.Add(a, uint32(acU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = acV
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
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[169])))
	acY = m.Env.PyDict_SetItem(m, b, acX, gR)
	a = m.M
	if !(zO <= acY) {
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
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[123])))
	a7 = Fn1207(m, ac0)
	a = m.M
	if a7 == 0 {
		c = b
		d = 336
		e = zR
		f = 0
		goto a
	}
	ac1 = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[124])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	zT = *(*int32)(unsafe.Add(a, uint32(ac2)+72))
	if zT == 0 {
		goto mc
	}
	ac3 = m.T0[zT].(func(*base.Module, int32, int32) int32)(m, a7, zS)
	a = m.M
	dI = ac3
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
	ac4 = m.Env.PyObject_GetAttr(m, a7, zS)
	a = m.M
	dI = ac4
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
	ac5 = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ac6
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
	ac7 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[170])))
	ac9 = m.Env.PyDict_SetItem(m, b, ac8, gS)
	a = m.M
	if !(zY <= ac9) {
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
	ada = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[123])))
	a8 = Fn1207(m, adb)
	a = m.M
	if a8 == 0 {
		c = b
		d = 337
		e = z1
		f = 0
		goto a
	}
	adc = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[124])))
	add = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(add)+72))
	if z3 == 0 {
		goto mf
	}
	ade = m.T0[z3].(func(*base.Module, int32, int32) int32)(m, a8, z2)
	a = m.M
	dJ = ade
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
	adf = m.Env.PyObject_GetAttr(m, a8, z2)
	a = m.M
	dJ = adf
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
	adg = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adh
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
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[171])))
	adk = m.Env.PyDict_SetItem(m, b, adj, gT)
	a = m.M
	if !(z8 <= adk) {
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
	adl = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(adl)+uint32(_consts[123])))
	a9 = Fn1207(m, adm)
	a = m.M
	if a9 == 0 {
		c = b
		d = 338
		e = Ab
		f = 0
		goto a
	}
	adn = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[124])))
	ado = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Ad = *(*int32)(unsafe.Add(a, uint32(ado)+72))
	if Ad == 0 {
		goto mi
	}
	adp = m.T0[Ad].(func(*base.Module, int32, int32) int32)(m, a9, Ac)
	a = m.M
	dK = adp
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
	adq = m.Env.PyObject_GetAttr(m, a9, Ac)
	a = m.M
	dK = adq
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
	adr = m.G1
	ads = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ads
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
	adt = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[172])))
	adv = m.Env.PyDict_SetItem(m, b, adu, gU)
	a = m.M
	if !(Ai <= adv) {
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
	adw = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[123])))
	ba = Fn1207(m, adx)
	a = m.M
	if ba == 0 {
		c = b
		d = 339
		e = Al
		f = 0
		goto a
	}
	ady = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[124])))
	adz = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	An = *(*int32)(unsafe.Add(a, uint32(adz)+72))
	if An == 0 {
		goto ml
	}
	adA = m.T0[An].(func(*base.Module, int32, int32) int32)(m, ba, Am)
	a = m.M
	dL = adA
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
	adB = m.Env.PyObject_GetAttr(m, ba, Am)
	a = m.M
	dL = adB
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
	adC = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adD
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
	adE = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(adE)+uint32(_consts[173])))
	adG = m.Env.PyDict_SetItem(m, b, adF, gV)
	a = m.M
	if !(As <= adG) {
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
	adH = m.G1
	adI = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[123])))
	bb = Fn1207(m, adI)
	a = m.M
	if bb == 0 {
		c = b
		d = 340
		e = Av
		f = 0
		goto a
	}
	adJ = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[124])))
	adK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Ax = *(*int32)(unsafe.Add(a, uint32(adK)+72))
	if Ax == 0 {
		goto mo
	}
	adL = m.T0[Ax].(func(*base.Module, int32, int32) int32)(m, bb, Aw)
	a = m.M
	dM = adL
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
	adM = m.Env.PyObject_GetAttr(m, bb, Aw)
	a = m.M
	dM = adM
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
	adN = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adO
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
	adP = m.G1
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[174])))
	adR = m.Env.PyDict_SetItem(m, b, adQ, gW)
	a = m.M
	if !(AC <= adR) {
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
	adS = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[123])))
	bc = Fn1207(m, adT)
	a = m.M
	if bc == 0 {
		c = b
		d = 341
		e = AF
		f = 0
		goto a
	}
	adU = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[124])))
	adV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	AH = *(*int32)(unsafe.Add(a, uint32(adV)+72))
	if AH == 0 {
		goto mr
	}
	adW = m.T0[AH].(func(*base.Module, int32, int32) int32)(m, bc, AG)
	a = m.M
	dN = adW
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
	adX = m.Env.PyObject_GetAttr(m, bc, AG)
	a = m.M
	dN = adX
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
	adY = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = adZ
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
	ad0 = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[175])))
	ad2 = m.Env.PyDict_SetItem(m, b, ad1, gX)
	a = m.M
	if !(AM <= ad2) {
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
	ad3 = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[123])))
	bd = Fn1207(m, ad4)
	a = m.M
	if bd == 0 {
		c = b
		d = 342
		e = AP
		f = 0
		goto a
	}
	ad5 = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(ad5)+uint32(_consts[124])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	AR = *(*int32)(unsafe.Add(a, uint32(ad6)+72))
	if AR == 0 {
		goto mu
	}
	ad7 = m.T0[AR].(func(*base.Module, int32, int32) int32)(m, bd, AQ)
	a = m.M
	dO = ad7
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
	ad8 = m.Env.PyObject_GetAttr(m, bd, AQ)
	a = m.M
	dO = ad8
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
	ad9 = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aea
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
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[176])))
	aed = m.Env.PyDict_SetItem(m, b, aec, gY)
	a = m.M
	if !(AW <= aed) {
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
	aee = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[123])))
	be = Fn1207(m, aef)
	a = m.M
	if be == 0 {
		c = b
		d = 343
		e = AZ
		f = 0
		goto a
	}
	aeg = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[124])))
	aeh = *(*int32)(unsafe.Add(a, uint32(be)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(aeh)+72))
	if A1 == 0 {
		goto mx
	}
	aei = m.T0[A1].(func(*base.Module, int32, int32) int32)(m, be, A0)
	a = m.M
	dP = aei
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
	aej = m.Env.PyObject_GetAttr(m, be, A0)
	a = m.M
	dP = aej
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
	aek = m.G1
	ael = *(*int32)(unsafe.Add(a, uint32(aek)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ael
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
	aem = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[177])))
	aeo = m.Env.PyDict_SetItem(m, b, aen, gZ)
	a = m.M
	if !(A6 <= aeo) {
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
	aep = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[123])))
	bf = Fn1207(m, aeq)
	a = m.M
	if bf == 0 {
		c = b
		d = 344
		e = A9
		f = 0
		goto a
	}
	aer = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[124])))
	aes = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Bb = *(*int32)(unsafe.Add(a, uint32(aes)+72))
	if Bb == 0 {
		goto mA
	}
	aet = m.T0[Bb].(func(*base.Module, int32, int32) int32)(m, bf, Ba)
	a = m.M
	dQ = aet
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
	aeu = m.Env.PyObject_GetAttr(m, bf, Ba)
	a = m.M
	dQ = aeu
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
	aev = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aew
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
	aex = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[178])))
	aez = m.Env.PyDict_SetItem(m, b, aey, g0)
	a = m.M
	if !(Bg <= aez) {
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
	aeA = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(aeA)+uint32(_consts[123])))
	bg = Fn1207(m, aeB)
	a = m.M
	if bg == 0 {
		c = b
		d = 345
		e = Bj
		f = 0
		goto a
	}
	aeC = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[124])))
	aeD = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(aeD)+72))
	if Bl == 0 {
		goto mD
	}
	aeE = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, bg, Bk)
	a = m.M
	dR = aeE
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
	aeF = m.Env.PyObject_GetAttr(m, bg, Bk)
	a = m.M
	dR = aeF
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
	aeG = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aeH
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
	aeI = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[179])))
	aeK = m.Env.PyDict_SetItem(m, b, aeJ, g1)
	a = m.M
	if !(Bq <= aeK) {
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
	aeL = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[123])))
	bh = Fn1207(m, aeM)
	a = m.M
	if bh == 0 {
		c = b
		d = 346
		e = Bt
		f = 0
		goto a
	}
	aeN = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[124])))
	aeO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Bv = *(*int32)(unsafe.Add(a, uint32(aeO)+72))
	if Bv == 0 {
		goto mG
	}
	aeP = m.T0[Bv].(func(*base.Module, int32, int32) int32)(m, bh, Bu)
	a = m.M
	dS = aeP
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
	aeQ = m.Env.PyObject_GetAttr(m, bh, Bu)
	a = m.M
	dS = aeQ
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
	aeR = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aeS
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
	aeT = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[180])))
	aeV = m.Env.PyDict_SetItem(m, b, aeU, g2)
	a = m.M
	if !(BA <= aeV) {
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
	aeW = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[123])))
	bi = Fn1207(m, aeX)
	a = m.M
	if bi == 0 {
		c = b
		d = 347
		e = BD
		f = 0
		goto a
	}
	aeY = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[124])))
	aeZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	BF = *(*int32)(unsafe.Add(a, uint32(aeZ)+72))
	if BF == 0 {
		goto mJ
	}
	ae0 = m.T0[BF].(func(*base.Module, int32, int32) int32)(m, bi, BE)
	a = m.M
	dT = ae0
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
	ae1 = m.Env.PyObject_GetAttr(m, bi, BE)
	a = m.M
	dT = ae1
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
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ae3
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
	ae4 = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[181])))
	ae6 = m.Env.PyDict_SetItem(m, b, ae5, g3)
	a = m.M
	if !(BK <= ae6) {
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
	ae7 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[123])))
	bj = Fn1207(m, ae8)
	a = m.M
	if bj == 0 {
		c = b
		d = 348
		e = BN
		f = 0
		goto a
	}
	ae9 = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(ae9)+uint32(_consts[124])))
	afa = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(afa)+72))
	if BP == 0 {
		goto mM
	}
	afb = m.T0[BP].(func(*base.Module, int32, int32) int32)(m, bj, BO)
	a = m.M
	dU = afb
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
	afc = m.Env.PyObject_GetAttr(m, bj, BO)
	a = m.M
	dU = afc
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
	afd = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(afd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afe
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
	aff = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[182])))
	afh = m.Env.PyDict_SetItem(m, b, afg, g4)
	a = m.M
	if !(BU <= afh) {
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
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[123])))
	bk = Fn1207(m, afj)
	a = m.M
	if bk == 0 {
		c = b
		d = 349
		e = BX
		f = 0
		goto a
	}
	afk = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[124])))
	afl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(afl)+72))
	if BZ == 0 {
		goto mP
	}
	afm = m.T0[BZ].(func(*base.Module, int32, int32) int32)(m, bk, BY)
	a = m.M
	dV = afm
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
	afn = m.Env.PyObject_GetAttr(m, bk, BY)
	a = m.M
	dV = afn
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
	afo = m.G1
	afp = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afp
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
	afq = m.G1
	afr = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[183])))
	afs = m.Env.PyDict_SetItem(m, b, afr, g5)
	a = m.M
	if !(B4 <= afs) {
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
	aft = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[123])))
	bl = Fn1207(m, afu)
	a = m.M
	if bl == 0 {
		c = b
		d = 350
		e = B7
		f = 0
		goto a
	}
	afv = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[124])))
	afw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B9 = *(*int32)(unsafe.Add(a, uint32(afw)+72))
	if B9 == 0 {
		goto mS
	}
	afx = m.T0[B9].(func(*base.Module, int32, int32) int32)(m, bl, B8)
	a = m.M
	dW = afx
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
	afy = m.Env.PyObject_GetAttr(m, bl, B8)
	a = m.M
	dW = afy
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
	afz = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afA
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
	afB = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(afB)+uint32(_consts[184])))
	afD = m.Env.PyDict_SetItem(m, b, afC, g6)
	a = m.M
	if !(Ce <= afD) {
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
	afE = m.G1
	afF = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[123])))
	bm = Fn1207(m, afF)
	a = m.M
	if bm == 0 {
		c = b
		d = 351
		e = Ch
		f = 0
		goto a
	}
	afG = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(afG)+uint32(_consts[124])))
	afH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Cj = *(*int32)(unsafe.Add(a, uint32(afH)+72))
	if Cj == 0 {
		goto mV
	}
	afI = m.T0[Cj].(func(*base.Module, int32, int32) int32)(m, bm, Ci)
	a = m.M
	dX = afI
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
	afJ = m.Env.PyObject_GetAttr(m, bm, Ci)
	a = m.M
	dX = afJ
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
	afK = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(afK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afL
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
	afM = m.G1
	afN = *(*int32)(unsafe.Add(a, uint32(afM)+uint32(_consts[185])))
	afO = m.Env.PyDict_SetItem(m, b, afN, g7)
	a = m.M
	if !(Co <= afO) {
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
	afP = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[123])))
	bn = Fn1207(m, afQ)
	a = m.M
	if bn == 0 {
		c = b
		d = 352
		e = Cr
		f = 0
		goto a
	}
	afR = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[124])))
	afS = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Ct = *(*int32)(unsafe.Add(a, uint32(afS)+72))
	if Ct == 0 {
		goto mY
	}
	afT = m.T0[Ct].(func(*base.Module, int32, int32) int32)(m, bn, Cs)
	a = m.M
	dY = afT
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
	afU = m.Env.PyObject_GetAttr(m, bn, Cs)
	a = m.M
	dY = afU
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
	afV = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = afW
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
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[186])))
	afZ = m.Env.PyDict_SetItem(m, b, afY, g8)
	a = m.M
	if !(Cy <= afZ) {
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
	af0 = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[123])))
	bo = Fn1207(m, af1)
	a = m.M
	if bo == 0 {
		c = b
		d = 353
		e = CB
		f = 0
		goto a
	}
	af2 = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[124])))
	af3 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	CD = *(*int32)(unsafe.Add(a, uint32(af3)+72))
	if CD == 0 {
		goto m1
	}
	af4 = m.T0[CD].(func(*base.Module, int32, int32) int32)(m, bo, CC)
	a = m.M
	dZ = af4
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
	af5 = m.Env.PyObject_GetAttr(m, bo, CC)
	a = m.M
	dZ = af5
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
	af6 = m.G1
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = af7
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
	af8 = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[187])))
	aga = m.Env.PyDict_SetItem(m, b, af9, g9)
	a = m.M
	if !(CI <= aga) {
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
	agb = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[123])))
	bp = Fn1207(m, agc)
	a = m.M
	if bp == 0 {
		c = b
		d = 354
		e = CL
		f = 0
		goto a
	}
	agd = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[124])))
	age = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	CN = *(*int32)(unsafe.Add(a, uint32(age)+72))
	if CN == 0 {
		goto m4
	}
	agf = m.T0[CN].(func(*base.Module, int32, int32) int32)(m, bp, CM)
	a = m.M
	d0 = agf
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
	agg = m.Env.PyObject_GetAttr(m, bp, CM)
	a = m.M
	d0 = agg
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
	agh = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agi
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
	agj = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[188])))
	agl = m.Env.PyDict_SetItem(m, b, agk, ha)
	a = m.M
	if !(CS <= agl) {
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
	agm = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[123])))
	bq = Fn1207(m, agn)
	a = m.M
	if bq == 0 {
		c = b
		d = 355
		e = CV
		f = 0
		goto a
	}
	ago = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[124])))
	agp = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	CX = *(*int32)(unsafe.Add(a, uint32(agp)+72))
	if CX == 0 {
		goto m7
	}
	agq = m.T0[CX].(func(*base.Module, int32, int32) int32)(m, bq, CW)
	a = m.M
	d1 = agq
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
	agr = m.Env.PyObject_GetAttr(m, bq, CW)
	a = m.M
	d1 = agr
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
	ags = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agt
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
	agu = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(agu)+uint32(_consts[189])))
	agw = m.Env.PyDict_SetItem(m, b, agv, hb)
	a = m.M
	if !(C2 <= agw) {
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
	agx = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(agx)+uint32(_consts[123])))
	br = Fn1207(m, agy)
	a = m.M
	if br == 0 {
		k = b
		l = 356
		goto c
	}
	agz = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[124])))
	agA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	C6 = *(*int32)(unsafe.Add(a, uint32(agA)+72))
	if C6 == 0 {
		goto na
	}
	agB = m.T0[C6].(func(*base.Module, int32, int32) int32)(m, br, C5)
	a = m.M
	d2 = agB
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
	agC = m.Env.PyObject_GetAttr(m, br, C5)
	a = m.M
	d2 = agC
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
	agD = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agE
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
	agF = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[190])))
	agH = m.Env.PyDict_SetItem(m, b, agG, hc)
	a = m.M
	if !(0 <= agH) {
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
	agI = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[123])))
	bs = Fn1207(m, agJ)
	a = m.M
	if bs == 0 {
		k = b
		l = 357
		goto c
	}
	agK = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(agK)+uint32(_consts[124])))
	agL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	De = *(*int32)(unsafe.Add(a, uint32(agL)+72))
	if De == 0 {
		goto nd
	}
	agM = m.T0[De].(func(*base.Module, int32, int32) int32)(m, bs, Dd)
	a = m.M
	d3 = agM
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
	agN = m.Env.PyObject_GetAttr(m, bs, Dd)
	a = m.M
	d3 = agN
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
	agO = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(agO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = agP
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
	agQ = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[191])))
	agS = m.Env.PyDict_SetItem(m, b, agR, hd)
	a = m.M
	if !(0 <= agS) {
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
	agT = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[123])))
	bt = Fn1207(m, agU)
	a = m.M
	if bt == 0 {
		k = b
		l = 358
		goto c
	}
	agV = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[124])))
	agW = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Dm = *(*int32)(unsafe.Add(a, uint32(agW)+72))
	if Dm == 0 {
		goto ng
	}
	agX = m.T0[Dm].(func(*base.Module, int32, int32) int32)(m, bt, Dl)
	a = m.M
	d4 = agX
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
	agY = m.Env.PyObject_GetAttr(m, bt, Dl)
	a = m.M
	d4 = agY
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
	agZ = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ag0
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
	ag1 = m.G1
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[192])))
	ag3 = m.Env.PyDict_SetItem(m, b, ag2, he)
	a = m.M
	if !(0 <= ag3) {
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
	ag4 = m.G1
	ag5 = *(*int32)(unsafe.Add(a, uint32(ag4)+uint32(_consts[123])))
	bu = Fn1207(m, ag5)
	a = m.M
	if bu == 0 {
		k = b
		l = 359
		goto c
	}
	ag6 = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(ag6)+uint32(_consts[124])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Du = *(*int32)(unsafe.Add(a, uint32(ag7)+72))
	if Du == 0 {
		goto nj
	}
	ag8 = m.T0[Du].(func(*base.Module, int32, int32) int32)(m, bu, Dt)
	a = m.M
	d5 = ag8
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
	ag9 = m.Env.PyObject_GetAttr(m, bu, Dt)
	a = m.M
	d5 = ag9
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
	aha = m.G1
	ahb = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahb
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
	ahc = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(ahc)+uint32(_consts[193])))
	ahe = m.Env.PyDict_SetItem(m, b, ahd, hf)
	a = m.M
	if !(0 <= ahe) {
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
	ahf = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[123])))
	bv = Fn1207(m, ahg)
	a = m.M
	if bv == 0 {
		k = b
		l = 360
		goto c
	}
	ahh = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[124])))
	ahi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	DC = *(*int32)(unsafe.Add(a, uint32(ahi)+72))
	if DC == 0 {
		goto nm
	}
	ahj = m.T0[DC].(func(*base.Module, int32, int32) int32)(m, bv, DB)
	a = m.M
	d6 = ahj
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
	ahk = m.Env.PyObject_GetAttr(m, bv, DB)
	a = m.M
	d6 = ahk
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
	ahl = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahm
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
	ahn = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[194])))
	ahp = m.Env.PyDict_SetItem(m, b, aho, hg)
	a = m.M
	if !(0 <= ahp) {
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
	ahq = m.G1
	ahr = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[123])))
	bw = Fn1207(m, ahr)
	a = m.M
	if bw == 0 {
		k = b
		l = 361
		goto c
	}
	ahs = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[124])))
	aht = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	DK = *(*int32)(unsafe.Add(a, uint32(aht)+72))
	if DK == 0 {
		goto np
	}
	ahu = m.T0[DK].(func(*base.Module, int32, int32) int32)(m, bw, DJ)
	a = m.M
	d7 = ahu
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
	ahv = m.Env.PyObject_GetAttr(m, bw, DJ)
	a = m.M
	d7 = ahv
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
	ahw = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahx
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
	ahy = m.G1
	ahz = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[195])))
	ahA = m.Env.PyDict_SetItem(m, b, ahz, hh)
	a = m.M
	if !(0 <= ahA) {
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
	ahB = m.G1
	ahC = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[123])))
	bx = Fn1207(m, ahC)
	a = m.M
	if bx == 0 {
		k = b
		l = 362
		goto c
	}
	ahD = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(ahD)+uint32(_consts[124])))
	ahE = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	DS = *(*int32)(unsafe.Add(a, uint32(ahE)+72))
	if DS == 0 {
		goto ns
	}
	ahF = m.T0[DS].(func(*base.Module, int32, int32) int32)(m, bx, DR)
	a = m.M
	d8 = ahF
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
	ahG = m.Env.PyObject_GetAttr(m, bx, DR)
	a = m.M
	d8 = ahG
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
	ahH = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(ahH)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahI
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
	ahJ = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(ahJ)+uint32(_consts[196])))
	ahL = m.Env.PyDict_SetItem(m, b, ahK, hi)
	a = m.M
	if !(0 <= ahL) {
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
	ahM = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(ahM)+uint32(_consts[123])))
	by = Fn1207(m, ahN)
	a = m.M
	if by == 0 {
		k = b
		l = 363
		goto c
	}
	ahO = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[124])))
	ahP = *(*int32)(unsafe.Add(a, uint32(by)+4))
	D0 = *(*int32)(unsafe.Add(a, uint32(ahP)+72))
	if D0 == 0 {
		goto nv
	}
	ahQ = m.T0[D0].(func(*base.Module, int32, int32) int32)(m, by, DZ)
	a = m.M
	d9 = ahQ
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
	ahR = m.Env.PyObject_GetAttr(m, by, DZ)
	a = m.M
	d9 = ahR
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
	ahS = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ahT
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
	ahU = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(ahU)+uint32(_consts[197])))
	ahW = m.Env.PyDict_SetItem(m, b, ahV, hj)
	a = m.M
	if !(0 <= ahW) {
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
	ahX = m.G1
	ahY = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[123])))
	bz = Fn1207(m, ahY)
	a = m.M
	if bz == 0 {
		k = b
		l = 364
		goto c
	}
	ahZ = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[124])))
	ah0 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(ah0)+72))
	if D8 == 0 {
		goto ny
	}
	ah1 = m.T0[D8].(func(*base.Module, int32, int32) int32)(m, bz, D7)
	a = m.M
	ea = ah1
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
	ah2 = m.Env.PyObject_GetAttr(m, bz, D7)
	a = m.M
	ea = ah2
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
	ah3 = m.G1
	ah4 = *(*int32)(unsafe.Add(a, uint32(ah3)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ah4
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
	ah5 = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[198])))
	ah7 = m.Env.PyDict_SetItem(m, b, ah6, hk)
	a = m.M
	if !(0 <= ah7) {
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
	ah8 = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[123])))
	bA = Fn1207(m, ah9)
	a = m.M
	if bA == 0 {
		k = b
		l = 365
		goto c
	}
	aia = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[124])))
	aib = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Eg = *(*int32)(unsafe.Add(a, uint32(aib)+72))
	if Eg == 0 {
		goto nB
	}
	aic = m.T0[Eg].(func(*base.Module, int32, int32) int32)(m, bA, Ef)
	a = m.M
	eb = aic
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
	aid = m.Env.PyObject_GetAttr(m, bA, Ef)
	a = m.M
	eb = aid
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
	aie = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(aie)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aif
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
	aig = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[199])))
	aii = m.Env.PyDict_SetItem(m, b, aih, hl)
	a = m.M
	if !(0 <= aii) {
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
	aij = m.G1
	aik = *(*int32)(unsafe.Add(a, uint32(aij)+uint32(_consts[123])))
	bB = Fn1207(m, aik)
	a = m.M
	if bB == 0 {
		k = b
		l = 366
		goto c
	}
	ail = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[124])))
	aim = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Eo = *(*int32)(unsafe.Add(a, uint32(aim)+72))
	if Eo == 0 {
		goto nE
	}
	ain = m.T0[Eo].(func(*base.Module, int32, int32) int32)(m, bB, En)
	a = m.M
	ec = ain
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
	aio = m.Env.PyObject_GetAttr(m, bB, En)
	a = m.M
	ec = aio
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
	aip = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiq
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
	air = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[200])))
	ait = m.Env.PyDict_SetItem(m, b, ais, hm)
	a = m.M
	if !(0 <= ait) {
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
	aiu = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[123])))
	bC = Fn1207(m, aiv)
	a = m.M
	if bC == 0 {
		k = b
		l = 367
		goto c
	}
	aiw = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[124])))
	aix = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(aix)+72))
	if Ew == 0 {
		goto nH
	}
	aiy = m.T0[Ew].(func(*base.Module, int32, int32) int32)(m, bC, Ev)
	a = m.M
	ed = aiy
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
	aiz = m.Env.PyObject_GetAttr(m, bC, Ev)
	a = m.M
	ed = aiz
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
	aiA = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiB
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
	aiC = m.G1
	aiD = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[201])))
	aiE = m.Env.PyDict_SetItem(m, b, aiD, hn)
	a = m.M
	if !(0 <= aiE) {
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
	aiF = m.G1
	aiG = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[123])))
	bD = Fn1207(m, aiG)
	a = m.M
	if bD == 0 {
		k = b
		l = 368
		goto c
	}
	aiH = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(aiH)+uint32(_consts[124])))
	aiI = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	EE = *(*int32)(unsafe.Add(a, uint32(aiI)+72))
	if EE == 0 {
		goto nK
	}
	aiJ = m.T0[EE].(func(*base.Module, int32, int32) int32)(m, bD, ED)
	a = m.M
	ee = aiJ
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
	aiK = m.Env.PyObject_GetAttr(m, bD, ED)
	a = m.M
	ee = aiK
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
	aiL = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiM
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
	aiN = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[202])))
	aiP = m.Env.PyDict_SetItem(m, b, aiO, ho)
	a = m.M
	if !(0 <= aiP) {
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
	aiQ = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(aiQ)+uint32(_consts[123])))
	bE = Fn1207(m, aiR)
	a = m.M
	if bE == 0 {
		k = b
		l = 369
		goto c
	}
	aiS = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[124])))
	aiT = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(aiT)+72))
	if EM == 0 {
		goto nN
	}
	aiU = m.T0[EM].(func(*base.Module, int32, int32) int32)(m, bE, EL)
	a = m.M
	ef = aiU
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
	aiV = m.Env.PyObject_GetAttr(m, bE, EL)
	a = m.M
	ef = aiV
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
	aiW = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aiX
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
	aiY = m.G1
	aiZ = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[203])))
	ai0 = m.Env.PyDict_SetItem(m, b, aiZ, hp)
	a = m.M
	if !(0 <= ai0) {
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
	ai1 = m.G1
	ai2 = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[123])))
	bF = Fn1207(m, ai2)
	a = m.M
	if bF == 0 {
		k = b
		l = 370
		goto c
	}
	ai3 = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[124])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	EU = *(*int32)(unsafe.Add(a, uint32(ai4)+72))
	if EU == 0 {
		goto nQ
	}
	ai5 = m.T0[EU].(func(*base.Module, int32, int32) int32)(m, bF, ET)
	a = m.M
	eg = ai5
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
	ai6 = m.Env.PyObject_GetAttr(m, bF, ET)
	a = m.M
	eg = ai6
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
	ai7 = m.G1
	ai8 = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ai8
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
	ai9 = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(ai9)+uint32(_consts[204])))
	ajb = m.Env.PyDict_SetItem(m, b, aja, hq)
	a = m.M
	if !(0 <= ajb) {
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
	ajc = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[123])))
	bG = Fn1207(m, ajd)
	a = m.M
	if bG == 0 {
		k = b
		l = 371
		goto c
	}
	aje = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[124])))
	ajf = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(ajf)+72))
	if E2 == 0 {
		goto nT
	}
	ajg = m.T0[E2].(func(*base.Module, int32, int32) int32)(m, bG, E1)
	a = m.M
	eh = ajg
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
	ajh = m.Env.PyObject_GetAttr(m, bG, E1)
	a = m.M
	eh = ajh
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
	aji = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajj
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
	ajk = m.G1
	ajl = *(*int32)(unsafe.Add(a, uint32(ajk)+uint32(_consts[205])))
	ajm = m.Env.PyDict_SetItem(m, b, ajl, hr)
	a = m.M
	if !(0 <= ajm) {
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
	ajn = m.G1
	ajo = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[123])))
	bH = Fn1207(m, ajo)
	a = m.M
	if bH == 0 {
		k = b
		l = 372
		goto c
	}
	ajp = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[124])))
	ajq = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	Fa = *(*int32)(unsafe.Add(a, uint32(ajq)+72))
	if Fa == 0 {
		goto nW
	}
	ajr = m.T0[Fa].(func(*base.Module, int32, int32) int32)(m, bH, E9)
	a = m.M
	ei = ajr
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
	ajs = m.Env.PyObject_GetAttr(m, bH, E9)
	a = m.M
	ei = ajs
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
	ajt = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(ajt)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aju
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
	ajv = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[206])))
	ajx = m.Env.PyDict_SetItem(m, b, ajw, hs)
	a = m.M
	if !(0 <= ajx) {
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
	ajy = m.G1
	ajz = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[123])))
	bI = Fn1207(m, ajz)
	a = m.M
	if bI == 0 {
		k = b
		l = 373
		goto c
	}
	ajA = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[124])))
	ajB = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	Fi = *(*int32)(unsafe.Add(a, uint32(ajB)+72))
	if Fi == 0 {
		goto nZ
	}
	ajC = m.T0[Fi].(func(*base.Module, int32, int32) int32)(m, bI, Fh)
	a = m.M
	ej = ajC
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
	ajD = m.Env.PyObject_GetAttr(m, bI, Fh)
	a = m.M
	ej = ajD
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
	ajE = m.G1
	ajF = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajF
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
	ajG = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[207])))
	ajI = m.Env.PyDict_SetItem(m, b, ajH, ht)
	a = m.M
	if !(0 <= ajI) {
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
	ajJ = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(ajJ)+uint32(_consts[123])))
	bJ = Fn1207(m, ajK)
	a = m.M
	if bJ == 0 {
		k = b
		l = 374
		goto c
	}
	ajL = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(ajL)+uint32(_consts[124])))
	ajM = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	Fq = *(*int32)(unsafe.Add(a, uint32(ajM)+72))
	if Fq == 0 {
		goto n2
	}
	ajN = m.T0[Fq].(func(*base.Module, int32, int32) int32)(m, bJ, Fp)
	a = m.M
	ek = ajN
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
	ajO = m.Env.PyObject_GetAttr(m, bJ, Fp)
	a = m.M
	ek = ajO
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
	ajP = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ajQ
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
	ajR = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[208])))
	ajT = m.Env.PyDict_SetItem(m, b, ajS, hu)
	a = m.M
	if !(0 <= ajT) {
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
	ajU = m.G1
	ajV = *(*int32)(unsafe.Add(a, uint32(ajU)+uint32(_consts[123])))
	bK = Fn1207(m, ajV)
	a = m.M
	if bK == 0 {
		k = b
		l = 375
		goto c
	}
	ajW = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ajW)+uint32(_consts[124])))
	ajX = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	Fy = *(*int32)(unsafe.Add(a, uint32(ajX)+72))
	if Fy == 0 {
		goto n5
	}
	ajY = m.T0[Fy].(func(*base.Module, int32, int32) int32)(m, bK, Fx)
	a = m.M
	el = ajY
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
	ajZ = m.Env.PyObject_GetAttr(m, bK, Fx)
	a = m.M
	el = ajZ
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
	aj0 = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aj1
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
	aj2 = m.G1
	aj3 = *(*int32)(unsafe.Add(a, uint32(aj2)+uint32(_consts[209])))
	aj4 = m.Env.PyDict_SetItem(m, b, aj3, hv)
	a = m.M
	if !(0 <= aj4) {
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
	aj5 = m.G1
	aj6 = *(*int32)(unsafe.Add(a, uint32(aj5)+uint32(_consts[123])))
	bL = Fn1207(m, aj6)
	a = m.M
	if bL == 0 {
		k = b
		l = 376
		goto c
	}
	aj7 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[124])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	FG = *(*int32)(unsafe.Add(a, uint32(aj8)+72))
	if FG == 0 {
		goto n8
	}
	aj9 = m.T0[FG].(func(*base.Module, int32, int32) int32)(m, bL, FF)
	a = m.M
	em = aj9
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
	aka = m.Env.PyObject_GetAttr(m, bL, FF)
	a = m.M
	em = aka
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
	akb = m.G1
	akc = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akc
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
	akd = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[210])))
	akf = m.Env.PyDict_SetItem(m, b, ake, hw)
	a = m.M
	if !(0 <= akf) {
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
	akg = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[123])))
	bM = Fn1207(m, akh)
	a = m.M
	if bM == 0 {
		k = b
		l = 377
		goto c
	}
	aki = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[124])))
	akj = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	FO = *(*int32)(unsafe.Add(a, uint32(akj)+72))
	if FO == 0 {
		goto ob
	}
	akk = m.T0[FO].(func(*base.Module, int32, int32) int32)(m, bM, FN)
	a = m.M
	en = akk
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
	akl = m.Env.PyObject_GetAttr(m, bM, FN)
	a = m.M
	en = akl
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
	akm = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(akm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akn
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
	ako = m.G1
	akp = *(*int32)(unsafe.Add(a, uint32(ako)+uint32(_consts[211])))
	akq = m.Env.PyDict_SetItem(m, b, akp, hx)
	a = m.M
	if !(0 <= akq) {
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
	akr = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(akr)+uint32(_consts[123])))
	bN = Fn1207(m, aks)
	a = m.M
	if bN == 0 {
		k = b
		l = 378
		goto c
	}
	akt = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[124])))
	aku = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	FW = *(*int32)(unsafe.Add(a, uint32(aku)+72))
	if FW == 0 {
		goto oe
	}
	akv = m.T0[FW].(func(*base.Module, int32, int32) int32)(m, bN, FV)
	a = m.M
	eo = akv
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
	akw = m.Env.PyObject_GetAttr(m, bN, FV)
	a = m.M
	eo = akw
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
	akx = m.G1
	aky = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aky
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
	akz = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[212])))
	akB = m.Env.PyDict_SetItem(m, b, akA, hy)
	a = m.M
	if !(0 <= akB) {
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
	akC = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[123])))
	bO = Fn1207(m, akD)
	a = m.M
	if bO == 0 {
		k = b
		l = 379
		goto c
	}
	akE = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[124])))
	akF = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	F4 = *(*int32)(unsafe.Add(a, uint32(akF)+72))
	if F4 == 0 {
		goto oh
	}
	akG = m.T0[F4].(func(*base.Module, int32, int32) int32)(m, bO, F3)
	a = m.M
	ep = akG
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
	akH = m.Env.PyObject_GetAttr(m, bO, F3)
	a = m.M
	ep = akH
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
	akI = m.G1
	akJ = *(*int32)(unsafe.Add(a, uint32(akI)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akJ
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
	akK = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(akK)+uint32(_consts[213])))
	akM = m.Env.PyDict_SetItem(m, b, akL, hz)
	a = m.M
	if !(0 <= akM) {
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
	akN = m.G1
	akO = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[123])))
	bP = Fn1207(m, akO)
	a = m.M
	if bP == 0 {
		k = b
		l = 380
		goto c
	}
	akP = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[124])))
	akQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Gc = *(*int32)(unsafe.Add(a, uint32(akQ)+72))
	if Gc == 0 {
		goto ok
	}
	akR = m.T0[Gc].(func(*base.Module, int32, int32) int32)(m, bP, Gb)
	a = m.M
	eq = akR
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
	akS = m.Env.PyObject_GetAttr(m, bP, Gb)
	a = m.M
	eq = akS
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
	akT = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(akT)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = akU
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
	akV = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[214])))
	akX = m.Env.PyDict_SetItem(m, b, akW, hA)
	a = m.M
	if !(0 <= akX) {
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
	akY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[123])))
	bQ = Fn1207(m, akZ)
	a = m.M
	if bQ == 0 {
		k = b
		l = 381
		goto c
	}
	ak0 = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[124])))
	ak1 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	Gk = *(*int32)(unsafe.Add(a, uint32(ak1)+72))
	if Gk == 0 {
		goto on
	}
	ak2 = m.T0[Gk].(func(*base.Module, int32, int32) int32)(m, bQ, Gj)
	a = m.M
	er = ak2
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
	ak3 = m.Env.PyObject_GetAttr(m, bQ, Gj)
	a = m.M
	er = ak3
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
	ak4 = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ak5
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
	ak6 = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(ak6)+uint32(_consts[215])))
	ak8 = m.Env.PyDict_SetItem(m, b, ak7, hB)
	a = m.M
	if !(0 <= ak8) {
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
	ak9 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[123])))
	bR = Fn1207(m, ala)
	a = m.M
	if bR == 0 {
		k = b
		l = 382
		goto c
	}
	alb = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[124])))
	alc = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	Gs = *(*int32)(unsafe.Add(a, uint32(alc)+72))
	if Gs == 0 {
		goto oq
	}
	ald = m.T0[Gs].(func(*base.Module, int32, int32) int32)(m, bR, Gr)
	a = m.M
	es = ald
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
	ale = m.Env.PyObject_GetAttr(m, bR, Gr)
	a = m.M
	es = ale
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
	alf = m.G1
	alg = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alg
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
	alh = m.G1
	ali = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[216])))
	alj = m.Env.PyDict_SetItem(m, b, ali, hC)
	a = m.M
	if !(0 <= alj) {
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
	alk = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[123])))
	bS = Fn1207(m, all)
	a = m.M
	if bS == 0 {
		k = b
		l = 383
		goto c
	}
	alm = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(alm)+uint32(_consts[124])))
	aln = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	GA = *(*int32)(unsafe.Add(a, uint32(aln)+72))
	if GA == 0 {
		goto ot
	}
	alo = m.T0[GA].(func(*base.Module, int32, int32) int32)(m, bS, Gz)
	a = m.M
	et = alo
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
	alp = m.Env.PyObject_GetAttr(m, bS, Gz)
	a = m.M
	et = alp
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
	alq = m.G1
	alr = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alr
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
	als = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[217])))
	alu = m.Env.PyDict_SetItem(m, b, alt, hD)
	a = m.M
	if !(0 <= alu) {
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
	alv = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[123])))
	bT = Fn1207(m, alw)
	a = m.M
	if bT == 0 {
		k = b
		l = 384
		goto c
	}
	alx = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[124])))
	aly = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	GI = *(*int32)(unsafe.Add(a, uint32(aly)+72))
	if GI == 0 {
		goto ow
	}
	alz = m.T0[GI].(func(*base.Module, int32, int32) int32)(m, bT, GH)
	a = m.M
	eu = alz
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
	alA = m.Env.PyObject_GetAttr(m, bT, GH)
	a = m.M
	eu = alA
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
	alB = m.G1
	alC = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alC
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
	alD = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[218])))
	alF = m.Env.PyDict_SetItem(m, b, alE, hE)
	a = m.M
	if !(0 <= alF) {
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
	alG = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(alG)+uint32(_consts[123])))
	bU = Fn1207(m, alH)
	a = m.M
	if bU == 0 {
		k = b
		l = 385
		goto c
	}
	alI = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[124])))
	alJ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	GQ = *(*int32)(unsafe.Add(a, uint32(alJ)+72))
	if GQ == 0 {
		goto oz
	}
	alK = m.T0[GQ].(func(*base.Module, int32, int32) int32)(m, bU, GP)
	a = m.M
	ev = alK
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
	alL = m.Env.PyObject_GetAttr(m, bU, GP)
	a = m.M
	ev = alL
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
	alM = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alN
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
	alO = m.G1
	alP = *(*int32)(unsafe.Add(a, uint32(alO)+uint32(_consts[219])))
	alQ = m.Env.PyDict_SetItem(m, b, alP, hF)
	a = m.M
	if !(0 <= alQ) {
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
	alR = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[123])))
	bV = Fn1207(m, alS)
	a = m.M
	if bV == 0 {
		k = b
		l = 386
		goto c
	}
	alT = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[124])))
	alU = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	GY = *(*int32)(unsafe.Add(a, uint32(alU)+72))
	if GY == 0 {
		goto oC
	}
	alV = m.T0[GY].(func(*base.Module, int32, int32) int32)(m, bV, GX)
	a = m.M
	ew = alV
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
	alW = m.Env.PyObject_GetAttr(m, bV, GX)
	a = m.M
	ew = alW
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
	alX = m.G1
	alY = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = alY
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
	G9 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = G9
	if G9 != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
gM:
	alZ = m.G1
	al0 = *(*int32)(unsafe.Add(a, uint32(alZ)+uint32(_consts[220])))
	al1 = m.Env.PyDict_SetItem(m, b, al0, hG)
	a = m.M
	if !(0 <= al1) {
		c = b
		d = h
		e = 0
		f = hG
		goto a
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Ha {
		goto gN
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Hb
	if Hb != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
gN:
	al2 = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[123])))
	bW = Fn1207(m, al3)
	a = m.M
	if bW == 0 {
		k = b
		l = 387
		goto c
	}
	al4 = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[124])))
	al5 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	Hd = *(*int32)(unsafe.Add(a, uint32(al5)+72))
	if Hd == 0 {
		goto oF
	}
	al6 = m.T0[Hd].(func(*base.Module, int32, int32) int32)(m, bW, Hc)
	a = m.M
	ex = al6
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
	al7 = m.Env.PyObject_GetAttr(m, bW, Hc)
	a = m.M
	ex = al7
	goto oG
oH:
	He = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < He {
		goto gO
	}
	Hf = He + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Hf
	if Hf != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
gO:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ex
	al8 = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = al9
	hH = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hH == 0 {
		c = b
		d = 387
		e = ex
		f = 0
		goto a
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Hg {
		goto gP
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Hh
	if Hh != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
gP:
	ama = m.G1
	amb = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[221])))
	amc = m.Env.PyDict_SetItem(m, b, amb, hH)
	a = m.M
	if !(0 <= amc) {
		c = b
		d = h
		e = 0
		f = hH
		goto a
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Hi {
		goto gQ
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Hj
	if Hj != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
gQ:
	amd = m.G1
	ame = *(*int32)(unsafe.Add(a, uint32(amd)+uint32(_consts[123])))
	bX = Fn1207(m, ame)
	a = m.M
	if bX == 0 {
		k = b
		l = 388
		goto c
	}
	amf = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[124])))
	amg = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	Hl = *(*int32)(unsafe.Add(a, uint32(amg)+72))
	if Hl == 0 {
		goto oI
	}
	amh = m.T0[Hl].(func(*base.Module, int32, int32) int32)(m, bX, Hk)
	a = m.M
	ey = amh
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
	ami = m.Env.PyObject_GetAttr(m, bX, Hk)
	a = m.M
	ey = ami
	goto oJ
oK:
	Hm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Hm {
		goto gR
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Hn
	if Hn != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gR:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ey
	amj = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amk
	hI = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hI == 0 {
		c = b
		d = 388
		e = ey
		f = 0
		goto a
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Ho {
		goto gS
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Hp
	if Hp != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
gS:
	aml = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[222])))
	amn = m.Env.PyDict_SetItem(m, b, amm, hI)
	a = m.M
	if !(0 <= amn) {
		c = b
		d = h
		e = 0
		f = hI
		goto a
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Hq {
		goto gT
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Hr
	if Hr != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
gT:
	amo = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[123])))
	bY = Fn1207(m, amp)
	a = m.M
	if bY == 0 {
		k = b
		l = 389
		goto c
	}
	amq = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[124])))
	amr = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	Ht = *(*int32)(unsafe.Add(a, uint32(amr)+72))
	if Ht == 0 {
		goto oL
	}
	ams = m.T0[Ht].(func(*base.Module, int32, int32) int32)(m, bY, Hs)
	a = m.M
	ez = ams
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
	amt = m.Env.PyObject_GetAttr(m, bY, Hs)
	a = m.M
	ez = amt
	goto oM
oN:
	Hu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Hu {
		goto gU
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Hv
	if Hv != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gU:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ez
	amu = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amv
	hJ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hJ == 0 {
		c = b
		d = 389
		e = ez
		f = 0
		goto a
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Hw {
		goto gV
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Hx
	if Hx != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
gV:
	amw = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[223])))
	amy = m.Env.PyDict_SetItem(m, b, amx, hJ)
	a = m.M
	if !(0 <= amy) {
		c = b
		d = h
		e = 0
		f = hJ
		goto a
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Hy {
		goto gW
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Hz
	if Hz != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
gW:
	amz = m.G1
	amA = *(*int32)(unsafe.Add(a, uint32(amz)+uint32(_consts[123])))
	bZ = Fn1207(m, amA)
	a = m.M
	if bZ == 0 {
		k = b
		l = 391
		goto c
	}
	amB = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[124])))
	amC = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	HB = *(*int32)(unsafe.Add(a, uint32(amC)+72))
	if HB == 0 {
		goto oO
	}
	amD = m.T0[HB].(func(*base.Module, int32, int32) int32)(m, bZ, HA)
	a = m.M
	eA = amD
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
	amE = m.Env.PyObject_GetAttr(m, bZ, HA)
	a = m.M
	eA = amE
	goto oP
oQ:
	HC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < HC {
		goto gX
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = HD
	if HD != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
gX:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eA
	amF = m.G1
	amG = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amG
	hK = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hK == 0 {
		c = b
		d = 391
		e = eA
		f = 0
		goto a
	}
	HE = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < HE {
		goto gY
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = HF
	if HF != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
gY:
	amH = m.G1
	amI = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[90])))
	amJ = m.Env.PyDict_SetItem(m, b, amI, hK)
	a = m.M
	if !(0 <= amJ) {
		c = b
		d = h
		e = 0
		f = hK
		goto a
	}
	HG = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < HG {
		goto gZ
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = HH
	if HH != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
gZ:
	amK = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[123])))
	b0 = Fn1207(m, amL)
	a = m.M
	if b0 == 0 {
		k = b
		l = 393
		goto c
	}
	amM = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(amM)+uint32(_consts[124])))
	amN = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	HJ = *(*int32)(unsafe.Add(a, uint32(amN)+72))
	if HJ == 0 {
		goto oR
	}
	amO = m.T0[HJ].(func(*base.Module, int32, int32) int32)(m, b0, HI)
	a = m.M
	eB = amO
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
	amP = m.Env.PyObject_GetAttr(m, b0, HI)
	a = m.M
	eB = amP
	goto oS
oT:
	HK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < HK {
		goto g0
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = HL
	if HL != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
g0:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eB
	amQ = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = amR
	hL = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hL == 0 {
		c = b
		d = 393
		e = eB
		f = 0
		goto a
	}
	HM = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < HM {
		goto g1
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = HN
	if HN != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
g1:
	amS = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(amS)+uint32(_consts[98])))
	amU = m.Env.PyDict_SetItem(m, b, amT, hL)
	a = m.M
	if !(0 <= amU) {
		c = b
		d = h
		e = 0
		f = hL
		goto a
	}
	HO = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < HO {
		goto g2
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = HP
	if HP != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
g2:
	amV = m.G1
	amW = *(*int32)(unsafe.Add(a, uint32(amV)+uint32(_consts[123])))
	b1 = Fn1207(m, amW)
	a = m.M
	if b1 == 0 {
		k = b
		l = 394
		goto c
	}
	amX = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[124])))
	amY = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	HR = *(*int32)(unsafe.Add(a, uint32(amY)+72))
	if HR == 0 {
		goto oU
	}
	amZ = m.T0[HR].(func(*base.Module, int32, int32) int32)(m, b1, HQ)
	a = m.M
	eC = amZ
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
	am0 = m.Env.PyObject_GetAttr(m, b1, HQ)
	a = m.M
	eC = am0
	goto oV
oW:
	HS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < HS {
		goto g3
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = HT
	if HT != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
g3:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eC
	am1 = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(am1)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = am2
	hM = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hM == 0 {
		c = b
		d = 394
		e = eC
		f = 0
		goto a
	}
	HU = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < HU {
		goto g4
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = HV
	if HV != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
g4:
	am3 = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(am3)+uint32(_consts[99])))
	am5 = m.Env.PyDict_SetItem(m, b, am4, hM)
	a = m.M
	if !(0 <= am5) {
		c = b
		d = h
		e = 0
		f = hM
		goto a
	}
	HW = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < HW {
		goto g5
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = HX
	if HX != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
g5:
	am6 = m.G1
	am7 = *(*int32)(unsafe.Add(a, uint32(am6)+uint32(_consts[123])))
	b2 = Fn1207(m, am7)
	a = m.M
	if b2 == 0 {
		k = b
		l = 395
		goto c
	}
	am8 = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(am8)+uint32(_consts[124])))
	am9 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	HZ = *(*int32)(unsafe.Add(a, uint32(am9)+72))
	if HZ == 0 {
		goto oX
	}
	ana = m.T0[HZ].(func(*base.Module, int32, int32) int32)(m, b2, HY)
	a = m.M
	eD = ana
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
	anb = m.Env.PyObject_GetAttr(m, b2, HY)
	a = m.M
	eD = anb
	goto oY
oZ:
	H0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < H0 {
		goto g6
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = H1
	if H1 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
g6:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eD
	anc = m.G1
	and = *(*int32)(unsafe.Add(a, uint32(anc)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = and
	hN = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hN == 0 {
		c = b
		d = 395
		e = eD
		f = 0
		goto a
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < H2 {
		goto g7
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = H3
	if H3 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
g7:
	ane = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[224])))
	ang = m.Env.PyDict_SetItem(m, b, anf, hN)
	a = m.M
	if !(0 <= ang) {
		c = b
		d = h
		e = 0
		f = hN
		goto a
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < H4 {
		goto g8
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = H5
	if H5 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
g8:
	anh = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(anh)+uint32(_consts[123])))
	b3 = Fn1207(m, ani)
	a = m.M
	if b3 == 0 {
		k = b
		l = 396
		goto c
	}
	anj = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[124])))
	ank = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	H7 = *(*int32)(unsafe.Add(a, uint32(ank)+72))
	if H7 == 0 {
		goto o0
	}
	anl = m.T0[H7].(func(*base.Module, int32, int32) int32)(m, b3, H6)
	a = m.M
	eE = anl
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
	anm = m.Env.PyObject_GetAttr(m, b3, H6)
	a = m.M
	eE = anm
	goto o1
o2:
	H8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < H8 {
		goto g9
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = H9
	if H9 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
g9:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eE
	ann = m.G1
	ano = *(*int32)(unsafe.Add(a, uint32(ann)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ano
	hO = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hO == 0 {
		c = b
		d = 396
		e = eE
		f = 0
		goto a
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Ia {
		goto ha
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Ib
	if Ib != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ha:
	anp = m.G1
	anq = *(*int32)(unsafe.Add(a, uint32(anp)+uint32(_consts[100])))
	anr = m.Env.PyDict_SetItem(m, b, anq, hO)
	a = m.M
	if !(0 <= anr) {
		c = b
		d = h
		e = 0
		f = hO
		goto a
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Ic {
		goto hb
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Id
	if Id != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
hb:
	ans = m.G1
	ant = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[123])))
	b4 = Fn1207(m, ant)
	a = m.M
	if b4 == 0 {
		k = b
		l = 397
		goto c
	}
	anu = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[124])))
	anv = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	If = *(*int32)(unsafe.Add(a, uint32(anv)+72))
	if If == 0 {
		goto o3
	}
	anw = m.T0[If].(func(*base.Module, int32, int32) int32)(m, b4, Ie)
	a = m.M
	eF = anw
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
	anx = m.Env.PyObject_GetAttr(m, b4, Ie)
	a = m.M
	eF = anx
	goto o4
o5:
	Ig = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Ig {
		goto hc
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ih
	if Ih != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eF
	anz = m.G1
	anA = *(*int32)(unsafe.Add(a, uint32(anz)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anA
	hP = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hP == 0 {
		c = b
		d = 397
		e = eF
		f = 0
		goto a
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < Ii {
		goto hd
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = Ij
	if Ij != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
hd:
	anB = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[225])))
	anD = m.Env.PyDict_SetItem(m, b, anC, hP)
	a = m.M
	if !(0 <= anD) {
		c = b
		d = h
		e = 0
		f = hP
		goto a
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Ik {
		goto he
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Il
	if Il != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
he:
	anE = m.G1
	anF = *(*int32)(unsafe.Add(a, uint32(anE)+uint32(_consts[123])))
	b5 = Fn1207(m, anF)
	a = m.M
	if b5 == 0 {
		k = b
		l = 398
		goto c
	}
	anG = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[124])))
	anH = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	In = *(*int32)(unsafe.Add(a, uint32(anH)+72))
	if In == 0 {
		goto o6
	}
	anI = m.T0[In].(func(*base.Module, int32, int32) int32)(m, b5, Im)
	a = m.M
	eG = anI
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
	anJ = m.Env.PyObject_GetAttr(m, b5, Im)
	a = m.M
	eG = anJ
	goto o7
o8:
	Io = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Io {
		goto hf
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Ip
	if Ip != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
hf:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eG
	anK = m.G1
	anL = *(*int32)(unsafe.Add(a, uint32(anK)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anL
	hQ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hQ == 0 {
		c = b
		d = 398
		e = eG
		f = 0
		goto a
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Iq {
		goto hg
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = Ir
	if Ir != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
hg:
	anM = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(anM)+uint32(_consts[101])))
	anO = m.Env.PyDict_SetItem(m, b, anN, hQ)
	a = m.M
	if !(0 <= anO) {
		c = b
		d = h
		e = 0
		f = hQ
		goto a
	}
	Is = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < Is {
		goto hh
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = It
	if It != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
hh:
	anP = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+uint32(_consts[123])))
	b6 = Fn1207(m, anQ)
	a = m.M
	if b6 == 0 {
		k = b
		l = 399
		goto c
	}
	anR = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(anR)+uint32(_consts[124])))
	anS = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Iv = *(*int32)(unsafe.Add(a, uint32(anS)+72))
	if Iv == 0 {
		goto o9
	}
	anT = m.T0[Iv].(func(*base.Module, int32, int32) int32)(m, b6, Iu)
	a = m.M
	eH = anT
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
	anU = m.Env.PyObject_GetAttr(m, b6, Iu)
	a = m.M
	eH = anU
	goto pa
pb:
	Iw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Iw {
		goto hi
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ix
	if Ix != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
hi:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eH
	anV = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = anW
	hR = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hR == 0 {
		c = b
		d = 399
		e = eH
		f = 0
		goto a
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Iy {
		goto hj
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = Iz
	if Iz != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
hj:
	anX = m.G1
	anY = *(*int32)(unsafe.Add(a, uint32(anX)+uint32(_consts[226])))
	anZ = m.Env.PyDict_SetItem(m, b, anY, hR)
	a = m.M
	if !(0 <= anZ) {
		c = b
		d = h
		e = 0
		f = hR
		goto a
	}
	IA = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < IA {
		goto hk
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = IB
	if IB != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
hk:
	an0 = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(an0)+uint32(_consts[123])))
	b7 = Fn1207(m, an1)
	a = m.M
	if b7 == 0 {
		k = b
		l = 400
		goto c
	}
	an2 = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[124])))
	an3 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ID = *(*int32)(unsafe.Add(a, uint32(an3)+72))
	if ID == 0 {
		goto pc
	}
	an4 = m.T0[ID].(func(*base.Module, int32, int32) int32)(m, b7, IC)
	a = m.M
	eI = an4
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
	an5 = m.Env.PyObject_GetAttr(m, b7, IC)
	a = m.M
	eI = an5
	goto pd
pe:
	IE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < IE {
		goto hl
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = IF
	if IF != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
hl:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eI
	an6 = m.G1
	an7 = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = an7
	hS = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hS == 0 {
		c = b
		d = 400
		e = eI
		f = 0
		goto a
	}
	IG = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < IG {
		goto hm
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = IH
	if IH != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
hm:
	an8 = m.G1
	an9 = *(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[102])))
	aoa = m.Env.PyDict_SetItem(m, b, an9, hS)
	a = m.M
	if !(0 <= aoa) {
		c = b
		d = h
		e = 0
		f = hS
		goto a
	}
	II = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < II {
		goto hn
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = IJ
	if IJ != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
hn:
	aob = m.G1
	aoc = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[123])))
	b8 = Fn1207(m, aoc)
	a = m.M
	if b8 == 0 {
		p = b
		q = 401
		goto e
	}
	aod = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[124])))
	aoe = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	IL = *(*int32)(unsafe.Add(a, uint32(aoe)+72))
	if IL == 0 {
		goto pf
	}
	aof = m.T0[IL].(func(*base.Module, int32, int32) int32)(m, b8, IK)
	a = m.M
	eJ = aof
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
	aog = m.Env.PyObject_GetAttr(m, b8, IK)
	a = m.M
	eJ = aog
	goto pg
ph:
	IM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < IM {
		goto ho
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = IN
	if IN != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ho:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eJ
	aoh = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aoi
	hT = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hT == 0 {
		c = b
		d = 401
		e = eJ
		f = 0
		goto a
	}
	IO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < IO {
		goto hp
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = IP
	if IP != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
hp:
	aoj = m.G1
	aok = *(*int32)(unsafe.Add(a, uint32(aoj)+uint32(_consts[103])))
	aol = m.Env.PyDict_SetItem(m, b, aok, hT)
	a = m.M
	if !(0 <= aol) {
		c = b
		d = h
		e = 0
		f = hT
		goto a
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < IQ {
		goto hq
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = IR
	if IR != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
hq:
	aom = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[123])))
	b9 = Fn1207(m, aon)
	a = m.M
	if b9 == 0 {
		p = b
		q = 403
		goto e
	}
	aoo = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[124])))
	aop = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	IT = *(*int32)(unsafe.Add(a, uint32(aop)+72))
	if IT == 0 {
		goto pi
	}
	aoq = m.T0[IT].(func(*base.Module, int32, int32) int32)(m, b9, IS)
	a = m.M
	eK = aoq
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
	aor = m.Env.PyObject_GetAttr(m, b9, IS)
	a = m.M
	eK = aor
	goto pj
pk:
	IU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < IU {
		goto hr
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = IV
	if IV != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
hr:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eK
	aos = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aot
	hU = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hU == 0 {
		c = b
		d = 403
		e = eK
		f = 0
		goto a
	}
	IW = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < IW {
		goto hs
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = IX
	if IX != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
hs:
	aou = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[48])))
	aow = m.Env.PyDict_SetItem(m, b, aov, hU)
	a = m.M
	if !(0 <= aow) {
		c = b
		d = h
		e = 0
		f = hU
		goto a
	}
	IY = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < IY {
		goto ht
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = IZ
	if IZ != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
ht:
	aox = m.G1
	aoy = *(*int32)(unsafe.Add(a, uint32(aox)+uint32(_consts[123])))
	ca = Fn1207(m, aoy)
	a = m.M
	if ca == 0 {
		p = b
		q = 404
		goto e
	}
	aoz = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(aoz)+uint32(_consts[124])))
	aoA = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	I1 = *(*int32)(unsafe.Add(a, uint32(aoA)+72))
	if I1 == 0 {
		goto pl
	}
	aoB = m.T0[I1].(func(*base.Module, int32, int32) int32)(m, ca, I0)
	a = m.M
	eL = aoB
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
	aoC = m.Env.PyObject_GetAttr(m, ca, I0)
	a = m.M
	eL = aoC
	goto pm
pn:
	I2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < I2 {
		goto hu
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = I3
	if I3 != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
hu:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eL
	aoD = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aoE
	hV = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hV == 0 {
		c = b
		d = 404
		e = eL
		f = 0
		goto a
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < I4 {
		goto hv
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = I5
	if I5 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
hv:
	aoF = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[51])))
	aoH = m.Env.PyDict_SetItem(m, b, aoG, hV)
	a = m.M
	if !(0 <= aoH) {
		c = b
		d = h
		e = 0
		f = hV
		goto a
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < I6 {
		goto hw
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = I7
	if I7 != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
hw:
	I8 = m.G1
	aoI = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[105])))
	aoJ = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[227])))
	aoK = m.Env.PyDict_SetItem(m, b, aoI, aoJ)
	a = m.M
	if aoK < 0 {
		p = b
		q = h
		goto e
	}
	I9 = m.G1
	aoL = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[106])))
	aoM = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[227])))
	aoN = m.Env.PyDict_SetItem(m, b, aoL, aoM)
	a = m.M
	if aoN < 0 {
		p = b
		q = h
		goto e
	}
	Ja = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[37])))
	aoP = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[228])))
	aoQ = m.Env.PyDict_SetItem(m, b, aoO, aoP)
	a = m.M
	if aoQ < 0 {
		p = b
		q = h
		goto e
	}
	Jb = m.G1
	aoR = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[35])))
	aoS = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[228])))
	aoT = m.Env.PyDict_SetItem(m, b, aoR, aoS)
	a = m.M
	if aoT < 0 {
		p = b
		q = h
		goto e
	}
	Jc = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[39])))
	aoV = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[228])))
	aoW = m.Env.PyDict_SetItem(m, b, aoU, aoV)
	a = m.M
	if aoW < 0 {
		p = b
		q = h
		goto e
	}
	Jd = m.G1
	aoX = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[34])))
	aoY = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[228])))
	aoZ = m.Env.PyDict_SetItem(m, b, aoX, aoY)
	a = m.M
	if aoZ < 0 {
		p = b
		q = h
		goto e
	}
	Je = m.G1
	ao0 = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[36])))
	ao1 = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[228])))
	ao2 = m.Env.PyDict_SetItem(m, b, ao0, ao1)
	a = m.M
	if ao2 < 0 {
		p = b
		q = h
		goto e
	}
	ao3 = m.G1
	ao4 = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[123])))
	cb = Fn1207(m, ao4)
	a = m.M
	if cb == 0 {
		p = b
		q = 414
		goto e
	}
	ao5 = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(ao5)+uint32(_consts[124])))
	ao6 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	Jg = *(*int32)(unsafe.Add(a, uint32(ao6)+72))
	if Jg == 0 {
		goto po
	}
	ao7 = m.T0[Jg].(func(*base.Module, int32, int32) int32)(m, cb, Jf)
	a = m.M
	eM = ao7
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
	ao8 = m.Env.PyObject_GetAttr(m, cb, Jf)
	a = m.M
	eM = ao8
	goto pp
pq:
	Jh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Jh {
		goto hx
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ji
	if Ji != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eM
	ao9 = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apa
	hW = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hW == 0 {
		c = b
		d = 414
		e = eM
		f = 0
		goto a
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < Jj {
		goto hy
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = Jk
	if Jk != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
hy:
	apb = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(apb)+uint32(_consts[107])))
	apd = m.Env.PyDict_SetItem(m, b, apc, hW)
	a = m.M
	if !(0 <= apd) {
		c = b
		d = h
		e = 0
		f = hW
		goto a
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Jl {
		goto hz
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Jm
	if Jm != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
hz:
	ape = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[123])))
	cc = Fn1207(m, apf)
	a = m.M
	if cc == 0 {
		p = b
		q = 415
		goto e
	}
	apg = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[124])))
	aph = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	Jo = *(*int32)(unsafe.Add(a, uint32(aph)+72))
	if Jo == 0 {
		goto pr
	}
	api = m.T0[Jo].(func(*base.Module, int32, int32) int32)(m, cc, Jn)
	a = m.M
	eN = api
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
	apj = m.Env.PyObject_GetAttr(m, cc, Jn)
	a = m.M
	eN = apj
	goto ps
pt:
	Jp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Jp {
		goto hA
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Jq
	if Jq != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
hA:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eN
	apk = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apl
	hX = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hX == 0 {
		c = b
		d = 415
		e = eN
		f = 0
		goto a
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Jr {
		goto hB
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Js
	if Js != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
hB:
	apm = m.G1
	apn = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[108])))
	apo = m.Env.PyDict_SetItem(m, b, apn, hX)
	a = m.M
	if !(0 <= apo) {
		c = b
		d = h
		e = 0
		f = hX
		goto a
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Jt {
		goto hC
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Ju
	if Ju != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
hC:
	app = m.G1
	apq = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[123])))
	cd = Fn1207(m, apq)
	a = m.M
	if cd == 0 {
		p = b
		q = 416
		goto e
	}
	apr = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[124])))
	aps = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	Jw = *(*int32)(unsafe.Add(a, uint32(aps)+72))
	if Jw == 0 {
		goto pu
	}
	apt = m.T0[Jw].(func(*base.Module, int32, int32) int32)(m, cd, Jv)
	a = m.M
	eO = apt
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
	apu = m.Env.PyObject_GetAttr(m, cd, Jv)
	a = m.M
	eO = apu
	goto pv
pw:
	Jx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Jx {
		goto hD
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Jy
	if Jy != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
hD:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eO
	apv = m.G1
	apw = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apw
	hY = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hY == 0 {
		c = b
		d = 416
		e = eO
		f = 0
		goto a
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Jz {
		goto hE
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = JA
	if JA != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
hE:
	apx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[111])))
	apz = m.Env.PyDict_SetItem(m, b, apy, hY)
	a = m.M
	if !(0 <= apz) {
		c = b
		d = h
		e = 0
		f = hY
		goto a
	}
	JB = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < JB {
		goto hF
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = JC
	if JC != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
hF:
	apA = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[123])))
	ce = Fn1207(m, apB)
	a = m.M
	if ce == 0 {
		p = b
		q = 417
		goto e
	}
	apC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[124])))
	apD = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	JE = *(*int32)(unsafe.Add(a, uint32(apD)+72))
	if JE == 0 {
		goto px
	}
	apE = m.T0[JE].(func(*base.Module, int32, int32) int32)(m, ce, JD)
	a = m.M
	eP = apE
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
	apF = m.Env.PyObject_GetAttr(m, ce, JD)
	a = m.M
	eP = apF
	goto py
pz:
	JF = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < JF {
		goto hG
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = JG
	if JG != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
hG:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eP
	apG = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(apG)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apH
	hZ = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if hZ == 0 {
		c = b
		d = 417
		e = eP
		f = 0
		goto a
	}
	JH = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < JH {
		goto hH
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = JI
	if JI != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
hH:
	apI = m.G1
	apJ = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[112])))
	apK = m.Env.PyDict_SetItem(m, b, apJ, hZ)
	a = m.M
	if !(0 <= apK) {
		c = b
		d = h
		e = 0
		f = hZ
		goto a
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < JJ {
		goto hI
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = JK
	if JK != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
hI:
	apL = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[123])))
	cf = Fn1207(m, apM)
	a = m.M
	if cf == 0 {
		p = b
		q = 418
		goto e
	}
	apN = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(apN)+uint32(_consts[124])))
	apO = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	JM = *(*int32)(unsafe.Add(a, uint32(apO)+72))
	if JM == 0 {
		goto pA
	}
	apP = m.T0[JM].(func(*base.Module, int32, int32) int32)(m, cf, JL)
	a = m.M
	eQ = apP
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
	apQ = m.Env.PyObject_GetAttr(m, cf, JL)
	a = m.M
	eQ = apQ
	goto pB
pC:
	JN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < JN {
		goto hJ
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = JO
	if JO != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
hJ:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eQ
	apR = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = apS
	h0 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h0 == 0 {
		c = b
		d = 418
		e = eQ
		f = 0
		goto a
	}
	JP = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < JP {
		goto hK
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = JQ
	if JQ != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
hK:
	apT = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[229])))
	apV = m.Env.PyDict_SetItem(m, b, apU, h0)
	a = m.M
	if !(0 <= apV) {
		c = b
		d = h
		e = 0
		f = h0
		goto a
	}
	JR = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < JR {
		goto hL
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = JS
	if JS != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
hL:
	apW = m.G1
	apX = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[123])))
	cg = Fn1207(m, apX)
	a = m.M
	if cg == 0 {
		p = b
		q = 419
		goto e
	}
	apY = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[124])))
	apZ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	JU = *(*int32)(unsafe.Add(a, uint32(apZ)+72))
	if JU == 0 {
		goto pD
	}
	ap0 = m.T0[JU].(func(*base.Module, int32, int32) int32)(m, cg, JT)
	a = m.M
	eR = ap0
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
	ap1 = m.Env.PyObject_GetAttr(m, cg, JT)
	a = m.M
	eR = ap1
	goto pE
pF:
	JV = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < JV {
		goto hM
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = JW
	if JW != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
hM:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eR
	ap2 = m.G1
	ap3 = *(*int32)(unsafe.Add(a, uint32(ap2)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ap3
	h1 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h1 == 0 {
		c = b
		d = 419
		e = eR
		f = 0
		goto a
	}
	JX = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < JX {
		goto hN
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = JY
	if JY != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
hN:
	ap4 = m.G1
	ap5 = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[230])))
	ap6 = m.Env.PyDict_SetItem(m, b, ap5, h1)
	a = m.M
	if !(0 <= ap6) {
		c = b
		d = h
		e = 0
		f = h1
		goto a
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < JZ {
		goto hO
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = J0
	if J0 != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
hO:
	ap7 = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(ap7)+uint32(_consts[123])))
	ch = Fn1207(m, ap8)
	a = m.M
	if ch == 0 {
		p = b
		q = 420
		goto e
	}
	ap9 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(ap9)+uint32(_consts[124])))
	aqa = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	J2 = *(*int32)(unsafe.Add(a, uint32(aqa)+72))
	if J2 == 0 {
		goto pG
	}
	aqb = m.T0[J2].(func(*base.Module, int32, int32) int32)(m, ch, J1)
	a = m.M
	eS = aqb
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
	aqc = m.Env.PyObject_GetAttr(m, ch, J1)
	a = m.M
	eS = aqc
	goto pH
pI:
	J3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < J3 {
		goto hP
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = J4
	if J4 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
hP:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eS
	aqd = m.G1
	aqe = *(*int32)(unsafe.Add(a, uint32(aqd)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aqe
	h2 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h2 == 0 {
		c = b
		d = 420
		e = eS
		f = 0
		goto a
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < J5 {
		goto hQ
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = J6
	if J6 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
hQ:
	aqf = m.G1
	aqg = *(*int32)(unsafe.Add(a, uint32(aqf)+uint32(_consts[231])))
	aqh = m.Env.PyDict_SetItem(m, b, aqg, h2)
	a = m.M
	if !(0 <= aqh) {
		c = b
		d = h
		e = 0
		f = h2
		goto a
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < J7 {
		goto hR
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = J8
	if J8 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
hR:
	J9 = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[232])))
	aqj = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[228])))
	aqk = m.Env.PyDict_SetItem(m, b, aqi, aqj)
	a = m.M
	if aqk < 0 {
		p = b
		q = h
		goto e
	}
	aql = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[123])))
	ci = Fn1207(m, aqm)
	a = m.M
	if ci == 0 {
		p = b
		q = 423
		goto e
	}
	aqn = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(aqn)+uint32(_consts[124])))
	aqo = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	Kb = *(*int32)(unsafe.Add(a, uint32(aqo)+72))
	if Kb == 0 {
		goto pJ
	}
	aqp = m.T0[Kb].(func(*base.Module, int32, int32) int32)(m, ci, Ka)
	a = m.M
	eT = aqp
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
	aqq = m.Env.PyObject_GetAttr(m, ci, Ka)
	a = m.M
	eT = aqq
	goto pK
pL:
	Kc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Kc {
		goto hS
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Kd
	if Kd != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
hS:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eT
	aqr = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aqs
	h3 = m.Env.PyTuple_FromArray(m, g+48, int32(2))
	a = m.M
	if h3 == 0 {
		c = b
		d = 423
		e = eT
		f = 0
		goto a
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < Ke {
		goto hT
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = Kf
	if Kf != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
hT:
	aqt = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[234])))
	aqv = m.Env.PyDict_SetItem(m, b, aqu, h3)
	a = m.M
	if !(0 <= aqv) {
		c = b
		d = h
		e = 0
		f = h3
		goto a
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Kg {
		goto hU
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Kh
	if Kh != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
hU:
	Ki = 0
	Kj = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[1])))
	aqx = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[235])))
	aqy = m.Env.PyDict_SetItem(m, aqw, aqx, b)
	a = m.M
	if !(Ki <= aqy) {
		c = b
		d = 252
		e = 0
		f = Ki
		goto a
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Kk {
		goto hV
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Kl
	if Kl != 0 {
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
	aqz = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[232])))
	aqB = m.Env.PySet_Add(m, J, aqA)
	a = m.M
	if aqB < 0 {
		goto K
	}
	aqC = m.G1
	aqD = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[234])))
	aqE = m.Env.PySet_Add(m, J, aqD)
	a = m.M
	if aqE < 0 {
		goto K
	}
	Km = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[1])))
	aqG = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[236])))
	aqH = m.Env.PyDict_SetItem(m, aqF, aqG, J)
	a = m.M
	if !(0 <= aqH) {
		k = J
		l = 425
		goto c
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Kn {
		goto hW
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Ko
	if Ko != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
hW:
	aqI = m.G1
	aqJ = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[26])))
	h4 = Fn1207(m, aqJ)
	a = m.M
	if h4 == 0 {
		i = t
		j = 427
		goto b
	}
	aqK = m.G1
	aqL = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[12])))
	ik = Fn1207(m, aqL)
	a = m.M
	if ik == 0 {
		h7 = 427
		h8 = h4
		h9 = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ik
	h5 = Fn1208(m, h4, g+52, -2147483647)
	a = m.M
	Kp = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Kp {
		goto hX
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Kq
	if Kq != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
hX:
	Kr = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < Kr {
		goto hY
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Ks
	if Ks != 0 {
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
	Kt = 0
	Ku = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[1])))
	aqN = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[237])))
	aqO = m.Env.PyDict_SetItem(m, aqM, aqN, h5)
	a = m.M
	if !(Kt <= aqO) {
		c = h5
		d = 427
		e = 0
		f = Kt
		goto a
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Kv {
		goto hZ
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Kw
	if Kw != 0 {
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
	Kx = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[238])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[239])))
	aqR = m.Env.PyDict_SetItem(m, H, aqP, aqQ)
	a = m.M
	if aqR < 0 {
		goto L
	}
	Ky = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[240])))
	aqT = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[241])))
	aqU = m.Env.PyDict_SetItem(m, H, aqS, aqT)
	a = m.M
	if aqU < 0 {
		goto L
	}
	il = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[242])))
	aqW = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[243])))
	aqX = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	aqY = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[244])))
	cj = Fn1210(m, il+657200, aqV, aqW, aqX, aqY)
	a = m.M
	if cj == 0 {
		k = H
		l = 430
		goto c
	}
	aqZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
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
	Kz = 0
	KA = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[1])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[242])))
	aq2 = m.Env.PyDict_SetItem(m, aq0, aq1, cj)
	a = m.M
	if !(Kz <= aq2) {
		h7 = 430
		h8 = cj
		h9 = Kz
		goto j
	}
	KB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < KB {
		goto h0
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = KC
	if KC != 0 {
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
	KD = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[240])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[245])))
	aq5 = m.Env.PyDict_SetItem(m, ck, aq3, aq4)
	a = m.M
	if aq5 < 0 {
		goto M
	}
	in = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[246])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[243])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[247])))
	cl = Fn1210(m, in+657216, aq6, aq7, aq8, aq9)
	a = m.M
	if cl == 0 {
		goto M
	}
	ara = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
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
	KE = 0
	KF = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[1])))
	arc = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[246])))
	ard = m.Env.PyDict_SetItem(m, arb, arc, cl)
	a = m.M
	if !(KE <= ard) {
		c = cl
		d = 460
		e = 0
		f = KE
		goto a
	}
	KG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < KG {
		goto h1
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = KH
	if KH != 0 {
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
	KI = 0
	KJ = m.G1
	are = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[1])))
	arf = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[248])))
	arg = m.Env.PyDict_SetItem(m, are, arf, h6)
	a = m.M
	if !(KI <= arg) {
		c = h6
		d = 1
		e = 0
		f = KI
		goto a
	}
	KK = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < KK {
		goto g
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = KL
	if KL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	goto g
h6:
	aro = m.Env.PyErr_Occurred(m)
	a = m.M
	if aro != 0 {
		goto g
	}
	arp = m.G1
	arq = m.G3
	arr = *(*int32)(unsafe.Add(a, uint32(arq)))
	m.Env.PyErr_SetString(m, arr, arp+58181)
	a = m.M
	goto g
h8:
	K4 = 0
	goto h9
}
