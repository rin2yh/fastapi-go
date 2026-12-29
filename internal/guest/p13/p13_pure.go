//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p12"
	"unsafe"
)

func Fn877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	Fn2365(m, l0+-4)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		c = b + -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if c != 0 {
		} else {
			Fn2144(m, l1)
			a = m.M
		}
	}
	return
}
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var qe, OM, b, ON, OO, iP, OP, bz, qf, qg, OQ, h, OR, eo, OS, OT int32
	var OU, OV, OW, qh, OX, qi, OY, OZ, qj, O0, O1, dW, O2, O3, O4, O5 int32
	var O6, ep, O7, O8, O9, d, qk, Pa, ql, Pb, qm, eq, qn, qo, Pc, Pd int32
	var iQ, Pe, bA, qp, qq, Pf, i, Pg, er, Ph, Pi, Pj, Pk, Pl, qr, Pm int32
	var qs, Pn, Po, qt, Pp, Pq, dX, Pr, es, Ps, Pt, Pu, Pv, qu, qv, Pw int32
	var iR, et, qw, qx, Px, Py, bB, qy, qz, qA, iS, qB, qC, Pz, iT, iU int32
	var PA, eu, PB, PC, PD, PE, qD, qE, PF, iV, ev, qF, qG, PG, PH, bC int32
	var qH, qI, PI, qJ, iW, qK, qL, PJ, iX, iY, PK, ew, PL, PM, PN, PO int32
	var qM, qN, PP, iZ, ex, qO, qP, PQ, PR, qQ, s, PS, PT, PU, qR, i0 int32
	var qS, qT, PV, i1, af, i2, PW, PX, PY, qU, PZ, qV, ey, ez, qW, qX int32
	var P0, P1, P2, qY, i3, qZ, q0, P3, i4, P4, P5, eA, q1, q2, P6, P7 int32
	var q3, q4, q5, eB, eC, P8, P9, q6, ag, q7, q8, q9, ra, i5, rb, Qa int32
	var rc, Qb, eD, i6, rd, Qc, Qd, re, rf, rg, Qe, ah, Qf, i7, Qg, i8 int32
	var bD, Qh, bE, i9, rh, eE, ri, Qi, bF, rj, rk, ja, rl, rm, Qj, jb int32
	var Qk, rn, ro, jc, Ql, Qm, Qn, rp, eF, rq, rr, Qo, Qp, rs, rt, ru int32
	var eG, eH, Qq, Qr, rv, ai, rw, rx, ry, rz, jd, rA, Qs, rB, Qt, eI int32
	var je, rC, Qu, Qv, rD, rE, rF, Qw, aj, Qx, jf, Qy, jg, bG, Qz, bH int32
	var jh, rG, eJ, rH, QA, bI, rI, rJ, ji, rK, rL, QB, jj, QC, rM, rN int32
	var jk, QD, QE, QF, rO, eK, rP, rQ, QG, QH, bJ, rR, rS, rT, jl, rU int32
	var rV, QI, jm, QJ, QK, eL, rW, rX, QL, QM, bK, rY, rZ, r0, jn, r1 int32
	var r2, QN, jo, bL, jp, r3, QO, r4, QP, r5, eM, eN, r6, r7, QQ, QR int32
	var r8, r9, sa, eO, eP, QS, QT, sb, ak, sc, sd, se, sf, jq, sg, QU int32
	var sh, QV, eQ, jr, si, QW, QX, sj, sk, sl, QY, al, QZ, js, Q0, jt int32
	var bM, Q1, bN, ju, sm, eR, sn, Q2, bO, so, sp, jv, sq, sr, Q3, jw int32
	var Q4, ss, st, jx, Q5, Q6, Q7, su, eS, sv, sw, sx, sy, Q8, Q9, Ra int32
	var Rb, Rc, Rd, Re, Rf, Rg, e, dY, Rh, Ri, sz, t, Rj, Rk, Rl, sA int32
	var jy, sB, sC, Rm, jz, am, jA, Rn, Ro, Rp, sD, Rq, sE, eT, eU, sF int32
	var sG, Rr, Rs, Rt, sH, jB, sI, sJ, Ru, jC, Rv, Rw, eV, sK, sL, Rx int32
	var Ry, sM, sN, sO, eW, eX, Rz, RA, sP, an, sQ, sR, sS, sT, jD, sU int32
	var RB, sV, RC, eY, jE, sW, RD, RE, sX, sY, sZ, RF, ao, RG, jF, RH int32
	var jG, bP, RI, bQ, jH, s0, eZ, s1, RJ, bR, s2, s3, jI, s4, s5, RK int32
	var jJ, RL, s6, s7, jK, RM, RN, RO, s8, e0, s9, ta, RP, RQ, tb, tc int32
	var td, e1, e2, RR, RS, te, ap, tf, tg, th, ti, jL, tj, RT, tk, RU int32
	var e3, jM, tl, RV, RW, tm, tn, to, RX, aq, RY, jN, RZ, jO, bS, R0 int32
	var bT, jP, tp, e4, tq, R1, bU, tr, ts, jQ, tt, tu, R2, jR, R3, tv int32
	var tw, jS, R4, R5, R6, tx, e5, ty, tz, R7, R8, bV, tA, tB, tC, jT int32
	var tD, tE, R9, jU, Sa, Sb, e6, tF, tG, Sc, Sd, bW, tH, tI, tJ, jV int32
	var tK, tL, Se, jW, bX, jX, tM, Sf, tN, Sg, tO, e7, e8, tP, tQ, Sh int32
	var Si, tR, tS, tT, e9, fa, Sj, Sk, tU, ar, tV, tW, tX, tY, jY, tZ int32
	var Sl, t0, Sm, fb, jZ, t1, Sn, So, t2, t3, t4, Sp, as, Sq, j0, Sr int32
	var j1, bY, Ss, bZ, j2, t5, fc, t6, St, b0, t7, t8, j3, t9, ua, Su int32
	var j4, Sv, ub, uc, j5, Sw, Sx, Sy, ud, fd, ue, uf, ug, uh, Sz, SA int32
	var SB, SC, SD, SE, SF, SG, SH, f, dZ, SI, SJ, ui, j, SK, SL, SM int32
	var SN, uj, j6, uk, ul, SO, j7, at, j8, SP, SQ, SR, um, SS, un, fe int32
	var ff, uo, up, ST, SU, uq, ur, us, fg, fh, SV, SW, ut, au, uu, uv int32
	var uw, ux, j9, uy, SX, uz, SY, fi, ka, uA, SZ, S0, uB, uC, uD, S1 int32
	var av, S2, kb, S3, kc, b1, S4, b2, kd, uE, fj, uF, S5, b3, uG, uH int32
	var ke, uI, uJ, S6, kf, S7, uK, uL, kg, S8, S9, Ta, uM, fk, uN, uO int32
	var Tb, Tc, uP, uQ, uR, fl, fm, Td, Te, uS, aw, uT, uU, uV, uW, kh int32
	var uX, Tf, uY, Tg, fn, ki, uZ, Th, Ti, u0, u1, u2, Tj, ax, Tk, kj int32
	var Tl, kk, b4, Tm, b5, kl, u3, fo, u4, Tn, b6, u5, u6, km, u7, u8 int32
	var To, kn, Tp, u9, va, ko, Tq, Tr, Ts, vb, fp, vc, vd, Tt, Tu, ve int32
	var vf, vg, fq, fr, Tv, Tw, vh, ay, vi, vj, vk, vl, kp, vm, Tx, vn int32
	var Ty, fs, kq, vo, Tz, TA, vp, vq, vr, TB, az, TC, kr, TD, ks, b7 int32
	var TE, b8, kt, vs, ft, vt, TF, b9, vu, vv, ku, vw, vx, TG, kv, TH int32
	var vy, vz, kw, TI, TJ, TK, vA, fu, vB, vC, TL, TM, vD, vE, vF, fv int32
	var fw, TN, TO, vG, aA, vH, vI, vJ, vK, kx, vL, TP, vM, TQ, fx, ky int32
	var vN, TR, TS, vO, vP, vQ, TT, aB, TU, kz, TV, kA, ca, TW, cb, kB int32
	var vR, fy, vS, TX, cc, vT, vU, kC, vV, vW, TY, kD, TZ, vX, vY, kE int32
	var T0, T1, T2, vZ, fz, v0, v1, T3, T4, v2, v3, v4, fA, fB, T5, T6 int32
	var v5, aC, v6, v7, v8, v9, kF, wa, T7, wb, T8, fC, kG, wc, T9, Ua int32
	var wd, we, wf, Ub, aD, Uc, kH, Ud, kI, cd, Ue, ce, kJ, wg, fD, wh int32
	var Uf, cf, wi, wj, kK, wk, wl, Ug, kL, Uh, wm, wn, kM, Ui, Uj, Uk int32
	var wo, fE, wp, wq, wr, Ul, Um, Un, Uo, Up, g, fF, Uq, Ur, ws, Us int32
	var Ut, cg, wt, wu, wv, kN, ww, wx, Uu, kO, Uv, Uw, fG, wy, wz, Ux int32
	var Uy, Uz, UA, wA, wB, d0, wC, wD, UB, UC, E, wE, kP, kQ, wF, wG int32
	var wH, wI, wJ, UD, UE, wK, F, wL, UF, UG, wM, UH, UI, wN, wO, wP int32
	var fH, fI, UJ, UK, wQ, aE, wR, wS, wT, wU, kR, wV, UL, wW, UM, fJ int32
	var kS, wX, UN, UO, wY, wZ, w0, UP, aF, UQ, kT, UR, kU, ch, US, ci int32
	var kV, w1, fK, w2, UT, cj, w3, w4, kW, w5, w6, UU, kX, UV, w7, w8 int32
	var kY, UW, UX, UY, w9, fL, xa, xb, UZ, U0, U1, xc, xd, d1, xe, xf int32
	var U2, U3, G, xg, kZ, k0, xh, xi, xj, xk, xl, U4, U5, xm, H, U6 int32
	var U7, xn, d2, U8, U9, xo, xp, xq, fM, fN, Va, Vb, xr, aG, xs, xt int32
	var xu, xv, k1, xw, Vc, xx, Vd, fO, k2, xy, Ve, Vf, xz, xA, xB, Vg int32
	var aH, Vh, k3, Vi, k4, ck, Vj, cl, k5, xC, fP, xD, Vk, cm, xE, xF int32
	var k6, xG, xH, Vl, k7, Vm, xI, xJ, k8, Vn, Vo, Vp, xK, fQ, xL, xM int32
	var Vq, Vr, Vs, Vt, xN, k9, xO, xP, Vu, la, Vv, Vw, fR, xQ, xR, Vx int32
	var Vy, cn, xS, xT, xU, lb, xV, xW, Vz, lc, co, ld, xX, VA, xY, VB int32
	var xZ, fS, fT, x0, x1, x2, VC, VD, VE, VF, VG, VH, x, fU, VI, VJ int32
	var x3, d3, VK, VL, VM, x4, le, x5, x6, VN, lf, VO, VP, fV, x7, x8 int32
	var VQ, VR, x9, ya, yb, fW, fX, VS, VT, yc, aI, yd, ye, yf, yg, lg int32
	var yh, VU, yi, VV, fY, lh, yj, VW, VX, yk, yl, ym, VY, aJ, VZ, li int32
	var V0, lj, cp, V1, cq, lk, yn, fZ, yo, V2, cr, yp, yq, ll, yr, ys int32
	var V3, lm, V4, yt, yu, ln, V5, V6, V7, yv, f0, yw, yx, V8, V9, Wa int32
	var yy, lo, yz, yA, Wb, lp, Wc, Wd, f1, yB, yC, yD, yE, We, Wf, Wg int32
	var Wh, Wi, Wj, Wk, y, d4, Wl, Wm, yF, f2, Wn, Wo, Wp, yG, lq, yH int32
	var yI, Wq, lr, Wr, Ws, f3, yJ, yK, Wt, Wu, Wv, yL, ls, yM, yN, Ww int32
	var lt, Wx, Wy, f4, yO, yP, Wz, WA, WB, yQ, lu, yR, yS, WC, lv, WD int32
	var WE, f5, yT, yU, yV, yW, yX, WF, WG, WH, WI, WJ, WK, WL, WM, WN int32
	var z, yY, cs, WO, WP, yZ, d5, WQ, WR, WS, y0, lw, y1, y2, WT, lx int32
	var WU, WV, f6, y3, y4, WW, WX, WY, y5, ly, y6, y7, WZ, lz, W0, W1 int32
	var f7, y8, y9, W2, W3, ct, za, zb, zc, lA, zd, ze, W4, lB, W5, W6 int32
	var f8, zf, zg, W7, W8, W9, zh, lC, zi, zj, Xa, lD, lE, Xb, f9, Xc int32
	var Xd, Xe, Xf, zk, zl, Xg, lF, ga, zm, zn, zo, zp, Xh, Xi, Xj, Xk int32
	var Xl, Xm, Xn, Xo, Xp, u, d6, zq, Xq, Xr, zr, Z, Xs, Xt, Xu, zs int32
	var lG, zt, zu, Xv, lH, Xw, Xx, gb, zv, zw, Xy, Xz, XA, zx, lI, zy int32
	var zz, XB, lJ, XC, XD, gc, zA, zB, XE, XF, zC, zD, zE, gd, ge, XG int32
	var XH, zF, aK, zG, zH, zI, zJ, lK, zK, XI, zL, XJ, gf, lL, zM, XK int32
	var XL, zN, zO, zP, XM, aL, XN, lM, XO, lN, cu, XP, cv, lO, zQ, gg int32
	var zR, XQ, cw, zS, zT, lP, zU, zV, XR, lQ, XS, zW, zX, lR, XT, XU int32
	var XV, zY, gh, zZ, z0, XW, XX, z1, z2, z3, gi, gj, XY, XZ, z4, aM int32
	var z5, z6, z7, z8, lS, z9, X0, Aa, X1, gk, lT, Ab, X2, X3, Ac, Ad int32
	var Ae, X4, aN, X5, lU, X6, lV, cx, X7, cy, lW, Af, gl, Ag, X8, cz int32
	var Ah, Ai, lX, Aj, Ak, X9, lY, Ya, Al, Am, lZ, Yb, Yc, Yd, An, gm int32
	var Ao, Ap, Ye, Yf, cA, Aq, Ar, As, l4, At, Au, Yg, l5, cB, l6, Av int32
	var Yh, Aw, Yi, Ax, gn, gp, Ay, Az, AA, AB, Yj, Yk, Yl, Ym, Yn, Yo int32
	var Yp, Yq, k, d7, AC, Yr, Ys, AD, aa, Yt, Yu, Yv, AE, l7, AF, AG int32
	var Yw, l8, Yx, Yy, gq, AH, AI, Yz, YA, YB, AJ, l9, AK, AL, YC, ma int32
	var YD, YE, gr, AM, AN, YF, YG, AO, AP, AQ, gs, gt, YH, YI, AR, aO int32
	var AS, AT, AU, AV, mb, AW, YJ, AX, YK, gu, mc, AY, YL, YM, AZ, A0 int32
	var A1, YN, aP, YO, md, YP, me, cC, YQ, cD, mf, A2, gv, A3, YR, cE int32
	var A4, A5, mg, A6, A7, YS, mh, YT, A8, A9, mi, YU, YV, YW, Ba, gw int32
	var Bb, Bc, YX, YY, Bd, Be, Bf, gx, gy, YZ, Y0, Bg, aQ, Bh, Bi, Bj int32
	var Bk, mj, Bl, Y1, Bm, Y2, gz, mk, Bn, Y3, Y4, Bo, Bp, Bq, Y5, aR int32
	var Y6, ml, Y7, mm, cF, Y8, cG, mn, Br, gA, Bs, Y9, cH, Bt, Bu, mo int32
	var Bv, Bw, Za, mp, Zb, Bx, By, mq, Zc, Zd, Ze, Bz, gB, BA, BB, Zf int32
	var Zg, cI, BC, BD, BE, mr, BF, BG, Zh, ms, cJ, mt, BH, Zi, BI, Zj int32
	var BJ, gC, gD, BK, BL, BM, BN, Zk, Zl, Zm, Zn, Zo, Zp, Zq, Zr, l int32
	var d8, BO, Zs, Zt, BP, cK, Zu, Zv, Zw, Zx, BQ, mu, BR, BS, Zy, mv int32
	var Zz, ZA, gE, BT, BU, ZB, ZC, BV, BW, BX, gF, gG, ZD, ZE, BY, aS int32
	var BZ, B0, B1, B2, mw, B3, ZF, B4, ZG, gH, mx, B5, ZH, ZI, B6, B7 int32
	var B8, ZJ, aT, ZK, my, ZL, mz, cL, ZM, cM, mA, B9, gI, Ca, ZN, cN int32
	var Cb, Cc, mB, Cd, Ce, ZO, mC, ZP, Cf, Cg, mD, ZQ, ZR, ZS, Ch, gJ int32
	var Ci, Cj, ZT, ZU, Ck, Cl, Cm, gK, gL, ZV, ZW, Cn, aU, Co, Cp, Cq int32
	var Cr, mE, Cs, ZX, Ct, ZY, gM, mF, Cu, ZZ, Z0, Cv, Cw, Cx, Z1, aV int32
	var Z2, mG, Z3, mH, cO, Z4, cP, mI, Cy, gN, Cz, Z5, cQ, CA, CB, mJ int32
	var CC, CD, Z6, mK, Z7, CE, CF, mL, Z8, Z9, aaa, CG, gO, CH, CI, CJ int32
	var aab, aac, aad, aae, aaf, A, CK, gP, CL, aag, aah, CM, cR, aai, aaj, aak int32
	var aal, CN, mM, CO, CP, aam, mN, aan, aao, gQ, CQ, CR, aap, aaq, CS, CT int32
	var CU, gR, gS, aar, aas, CV, aW, CW, CX, CY, CZ, mO, C0, aat, C1, aau int32
	var gT, mP, C2, aav, aaw, C3, C4, C5, aax, aX, aay, mQ, aaz, mR, cS, aaA int32
	var cT, mS, C6, gU, C7, aaB, cU, C8, C9, mT, Da, Db, aaC, mU, aaD, Dc int32
	var Dd, mV, aaE, aaF, aaG, De, gV, Df, Dg, aaH, aaI, Dh, Di, Dj, gW, gX int32
	var aaJ, aaK, Dk, aY, Dl, Dm, Dn, Do, mW, Dp, aaL, Dq, aaM, gY, mX, Dr int32
	var aaN, aaO, Ds, Dt, Du, aaP, aZ, aaQ, mY, aaR, mZ, cV, aaS, cW, m0, Dv int32
	var gZ, Dw, aaT, cX, Dx, Dy, m1, Dz, DA, aaU, m2, aaV, DB, DC, m3, aaW int32
	var aaX, aaY, DD, g0, DE, DF, DG, aaZ, aa0, aa1, aa2, aa3, B, g1, DH, aa4 int32
	var aa5, DI, d9, aa6, aa7, DJ, DK, DL, g2, g3, aa8, aa9, DM, a0, DN, DO int32
	var DP, DQ, m4, DR, aba, DS, abb, g4, m5, DT, abc, abd, DU, DV, DW, abe int32
	var a1, abf, m6, abg, m7, cY, abh, cZ, m8, DX, g5, DY, abi, c0, DZ, D0 int32
	var m9, D1, D2, abj, na, abk, D3, D4, nb, abl, abm, abn, D5, g6, D6, D7 int32
	var abo, abp, D8, D9, Ea, g7, g8, abq, abr, Eb, a2, Ec, Ed, Ee, Ef, nc int32
	var Eg, abs, Eh, abt, g9, nd, Ei, abu, abv, Ej, Ek, El, abw, a3, abx, ne int32
	var aby, nf, c1, abz, c2, ng, Em, ha, En, abA, c3, Eo, Ep, nh, Eq, Er int32
	var abB, ni, abC, Es, Et, nj, abD, abE, abF, Eu, hb, Ev, Ew, abG, abH, c4 int32
	var Ex, Ey, Ez, nk, EA, EB, abI, nl, c5, nm, EC, abJ, ED, abK, EE, hc int32
	var hd, EF, EG, abL, abM, abN, abO, EH, EI, ea, EJ, EK, abP, abQ, I, EL int32
	var nn, no, EM, EN, EO, EP, EQ, abR, abS, ER, v, abT, abU, ES, eb, abV int32
	var abW, ET, EU, EV, he, hf, abX, abY, EW, a4, EX, EY, EZ, E0, np, E1 int32
	var abZ, E2, ab0, hg, nq, E3, ab1, ab2, E4, E5, E6, ab3, a5, ab4, nr, ab5 int32
	var ns, c6, ab6, c7, nt, E7, hh, E8, ab7, c8, E9, Fa, nu, Fb, Fc, ab8 int32
	var nv, ab9, Fd, Fe, nw, aca, acb, acc, Ff, hi, Fg, Fh, acd, ace, Fi, Fj int32
	var Fk, hj, hk, acf, acg, Fl, a6, Fm, Fn, Fo, Fp, nx, Fq, ach, Fr, aci int32
	var hl, ny, Fs, acj, ack, Ft, Fu, Fv, acl, a7, acm, nz, acn, nA, c9, aco int32
	var da, nB, Fw, hm, Fx, acp, db, Fy, Fz, nC, FA, FB, acq, nD, acr, FC int32
	var FD, nE, acs, act, acu, FE, hn, FF, FG, acv, acw, dc, FH, FI, FJ, nF int32
	var FK, FL, acx, nG, dd, nH, FM, acy, FN, acz, FO, ho, hp, FP, FQ, acA int32
	var acB, acC, acD, FR, FS, ec, FT, FU, acE, acF, J, FV, nI, nJ, FW, FX int32
	var FY, FZ, F0, acG, acH, F1, w, acI, acJ, F2, hq, acK, acL, acM, acN, F3 int32
	var nK, F4, F5, acO, nL, acP, acQ, hr, F6, F7, acR, acS, F8, F9, Ga, hs int32
	var ht, acT, acU, Gb, a8, Gc, Gd, Ge, Gf, nM, Gg, acV, Gh, acW, hu, nN int32
	var Gi, acX, acY, Gj, Gk, Gl, acZ, a9, ac0, nO, ac1, nP, de, ac2, df, nQ int32
	var Gm, hv, Gn, ac3, dg, Go, Gp, nR, Gq, Gr, ac4, nS, ac5, Gs, Gt, nT int32
	var ac6, ac7, ac8, Gu, hw, Gv, Gw, Gx, ac9, ada, adb, adc, add, K, hx, Gy int32
	var ade, adf, Gz, GA, adg, adh, dh, GB, GC, GD, nU, GE, GF, adi, nV, adj int32
	var adk, hy, GG, GH, adl, adm, di, GI, GJ, GK, nW, GL, GM, adn, nX, ado int32
	var adp, hz, GN, GO, adq, adr, ads, adt, adu, GP, GQ, ed, GR, GS, adv, adw int32
	var L, GT, nY, nZ, GU, GV, GW, GX, GY, adx, ady, GZ, C, adz, adA, G1 int32
	var adB, adC, G2, G3, G4, hA, hB, adD, adE, G5, ba, G6, G7, G8, G9, n0 int32
	var Ha, adF, Hb, adG, hC, n1, Hc, adH, adI, Hd, He, Hf, adJ, bb, adK, n2 int32
	var adL, n3, dj, adM, dk, n4, Hg, hD, Hh, adN, dl, Hi, Hj, n5, Hk, Hl int32
	var adO, n6, adP, Hm, Hn, n7, adQ, adR, adS, Ho, hE, Hp, Hq, adT, adU, Hr int32
	var Hs, Ht, hF, hG, adV, adW, Hu, bc, Hv, Hw, Hx, Hy, n8, Hz, adX, HA int32
	var adY, hH, n9, HB, adZ, ad0, HC, HD, HE, ad1, bd, ad2, oa, ad3, ob, dm int32
	var ad4, dn, oc, HF, hI, HG, ad5, do, HH, HI, od, HJ, HK, ad6, oe, ad7 int32
	var HL, HM, of, ad8, ad9, aea, HN, hJ, HO, HP, aeb, aec, HQ, HR, HS, hK int32
	var hL, aed, aee, HT, be, HU, HV, HW, HX, og, HY, aef, HZ, aeg, hM, oh int32
	var H0, aeh, aei, H1, H2, H3, aej, bf, aek, oi, ael, oj, dp, aem, dq, ok int32
	var H4, hN, H5, aen, dr, H6, H7, ol, H8, H9, aeo, om, aep, Ia, Ib, on int32
	var aeq, aer, aes, Ic, hO, Id, Ie, aet, aeu, If, Ig, Ih, hP, hQ, aev, aew int32
	var Ii, bg, Ij, Ik, Il, Im, oo, In, aex, Io, aey, hR, op, Ip, aez, aeA int32
	var Iq, Ir, Is, aeB, bh, aeC, oq, aeD, or, ds, aeE, dt, os, It, hS, Iu int32
	var aeF, du, Iv, Iw, ot, Ix, Iy, aeG, ou, aeH, Iz, IA, ov, aeI, aeJ, aeK int32
	var IB, hT, IC, ID, aeL, aeM, aeN, IE, IF, ee, IG, IH, aeO, aeP, N, II int32
	var ow, ox, IJ, IK, IL, IM, IN, aeQ, aeR, IO, n, aeS, aeT, IP, aeU, aeV int32
	var IQ, IR, IS, hU, hV, aeW, aeX, IT, bi, IU, IV, IW, IX, oy, IY, aeY int32
	var IZ, aeZ, hW, oz, I0, ae0, ae1, I1, I2, I3, ae2, bj, ae3, oA, ae4, oB int32
	var dv, ae5, dw, oC, I4, hX, I5, ae6, dx, I6, I7, oD, I8, I9, ae7, oE int32
	var ae8, Ja, Jb, oF, ae9, afa, afb, Jc, hY, Jd, Je, afc, afd, Jf, Jg, Jh int32
	var hZ, h0, afe, aff, Ji, bk, Jj, Jk, Jl, Jm, oG, Jn, afg, Jo, afh, h1 int32
	var oH, Jp, afi, afj, Jq, Jr, Js, afk, bl, afl, oI, afm, oJ, dy, afn, dz int32
	var oK, Jt, h2, Ju, afo, dA, Jv, Jw, oL, Jx, Jy, afp, oM, afq, Jz, JA int32
	var oN, afr, afs, aft, JB, h3, JC, JD, afu, afv, JE, JF, JG, h4, h5, afw int32
	var afx, JH, bm, JI, JJ, JK, JL, oO, JM, afy, JN, afz, h6, oP, JO, afA int32
	var afB, JP, JQ, JR, afC, bn, afD, oQ, afE, oR, dB, afF, dC, oS, JS, h7 int32
	var JT, afG, dD, JU, JV, oT, JW, JX, afH, oU, afI, JY, JZ, oV, afJ, afK int32
	var afL, J0, h8, J1, J2, afM, afN, J3, J4, J5, h9, ia, afO, afP, J6, bo int32
	var J7, J8, J9, Ka, oW, Kb, afQ, Kc, afR, ib, oX, Kd, afS, afT, Ke, Kf int32
	var Kg, afU, bp, afV, oY, afW, oZ, dE, afX, dF, o0, Kh, ic, Ki, afY, dG int32
	var Kj, Kk, o1, Kl, Km, afZ, o2, af0, Kn, Ko, o3, af1, af2, af3, Kp, id int32
	var Kq, Kr, af4, af5, af6, Ks, Kt, ef, Ku, Kv, af7, af8, O, Kw, o4, o5 int32
	var Kx, Ky, Kz, KA, KB, af9, aga, KC, o, agb, agc, KD, o6, agd, age, agf int32
	var agg, KE, o7, KF, KG, agh, o8, agi, agj, ie, KH, KI, agk, agl, dH, KJ int32
	var KK, KL, o9, KM, KN, agm, pa, agn, ago, ig, KO, KP, KQ, agp, agq, agr int32
	var ags, agt, agu, P, ih, KR, agv, agw, KS, pb, agx, agy, KT, KU, KV, ii int32
	var ij, agz, agA, KW, bq, KX, KY, KZ, K0, pc, K1, agB, K2, agC, ik, pd int32
	var K3, agD, agE, K4, K5, K6, agF, br, agG, pe, agH, pf, dI, agI, dJ, pg int32
	var K7, il, K8, agJ, dK, K9, La, ph, Lb, Lc, agK, pi, agL, Ld, Le, pj int32
	var agM, agN, agO, Lf, im, Lg, Lh, agP, agQ, dL, Li, Lj, Lk, pk, Ll, Lm int32
	var agR, pl, pm, agS, in, agT, agU, agV, agW, Ln, Lo, agX, pn, io, Lp, Lq int32
	var agY, agZ, ag0, ag1, Lr, Ls, eg, Lt, Lu, ag2, ag3, Q, Lv, po, pp, Lw int32
	var Lx, Ly, Lz, LA, ag4, ag5, LB, D, ag6, ag7, LC, eh, ag8, ag9, dM, LD int32
	var LE, LF, pq, LG, LH, aha, pr, bs, ps, ahb, ahc, ahd, LI, ahe, LJ, ip int32
	var iq, LK, LL, ahf, ahg, LM, LN, LO, ir, is, ahh, ahi, LP, bt, LQ, LR int32
	var LS, LT, pt, LU, ahj, LV, ahk, it, pu, LW, ahl, ahm, LX, LY, LZ, ahn int32
	var bu, aho, pv, ahp, pw, dN, ahq, dO, px, L0, iu, L3, ahr, dP, L4, L5 int32
	var py, L6, L7, ahs, pz, aht, Ma, Mb, pA, ahu, ahv, ahw, Mc, iv, Md, Me int32
	var ahx, ahy, dQ, Mf, Mg, Mh, pB, Mi, Mj, ahz, pC, pD, ahA, iw, ahB, ahC int32
	var ahD, ahE, Mk, Ml, ahF, pE, ix, Mm, Mn, ahG, ahH, dR, Mo, Mp, Mq, pF int32
	var Mr, Ms, ahI, pG, pH, ahJ, iy, ahK, ahL, ahM, ahN, Mt, Mu, ahO, pI, iz int32
	var Mv, Mw, ahP, ahQ, ahR, ahS, ahT, ahU, Mx, My, ei, Mz, MA, ahV, ahW, R int32
	var MB, pJ, pK, MC, MD, ME, MF, MG, ahX, ahY, MH, p, ahZ, ah0, MI, ah1 int32
	var ah2, MJ, MK, ML, iA, iB, ah3, ah4, MM, bv, MN, MO, MP, MQ, pL, MR int32
	var ah5, MS, ah6, iC, pM, MT, ah7, ah8, MU, MV, MW, ah9, bw, aia, pN, aib int32
	var pO, dS, aic, dT, MX, iD, aid, aie, q, MY, MZ, pP, M0, M1, aif, pQ int32
	var pR, aig, aih, aii, M2, aij, M3, iE, M4, M5, aik, ail, aim, ain, M6, iF int32
	var M7, M8, aio, aip, aiq, M9, Na, ej, Nb, Nc, air, ais, S, Nd, pS, pT int32
	var Ne, Nf, Ng, Nh, Ni, ait, aiu, Nj, T, aiv, aiw, Nk, aix, aiy, Nl, Nm int32
	var Nn, iG, iH, aiz, aiA, No, bx, Np, Nq, Nr, Ns, pU, Nt, aiB, Nu, aiC int32
	var iI, pV, Nv, aiD, aiE, Nw, Nx, Ny, aiF, by, aiG, pW, aiH, pX, dU, aiI int32
	var dV, iJ, Nz, aiJ, aiK, r, NA, NB, pY, NC, ND, aiL, pZ, p0, aiM, aiN int32
	var aiO, NE, aiP, NF, iK, NG, NH, aiQ, aiR, aiS, aiT, NI, iL, NJ, NK, aiU int32
	var aiV, aiW, NL, NM, ek, NN, NO, aiX, aiY, U, NP, p1, p2, NQ, NR, NS int32
	var NT, NU, aiZ, ai0, NV, V, ai1, ai2, NW, NX, ai3, ai4, ai5, ai6, NY, p3 int32
	var NZ, N0, ai7, p4, ai8, ai9, iM, N1, N2, N3, aja, ajb, ajc, ajd, aje, ab int32
	var iN, N4, ajf, ajg, N5, ajh, aji, ajj, N6, N7, el, N8, N9, ajk, ajl, W int32
	var Oa, p5, p6, Ob, Oc, Od, Oe, Of, ajm, ajn, Og, ac, ajo, ajp, Oh, ajq int32
	var ajr, ajs, Oi, Oj, em, Ok, Ol, ajt, aju, X, Om, p7, p8, On, Oo, Op int32
	var Oq, Or, ajv, ajw, Os, ad, ajx, ajy, Ot, ajz, ajA, ajB, Ou, Ov, en, Ow int32
	var Ox, ajC, ajD, Y, Oy, p9, qa, Oz, OA, OB, OC, OD, ajE, ajF, OE, ae int32
	var ajG, ajH, iO, OF, qb, OG, OH, ajI, OI, ajJ, qc, ajK, qd, ajL, OJ, ajM int32
	var OK, ajN, OL, ajO, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OW, O0, O5, Pl, Pp, Pv, PE, PO, Qe, Qf, Qg, Qh, Qw, Qx, Qy, Qz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = QY, QZ, Q0, Q1, RF, RG, RH, RI, RX, RY, RZ, R0, Sp, Sq, Sr, Ss
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = S1, S2, S3, S4, Tj, Tk, Tl, Tm, TB, TC, TD, TE, TT, TU, TV, TW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ub, Uc, Ud, Ue, UP, UQ, UR, US, Vg, Vh, Vi, Vj, VY, VZ, V0, V1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Xf, XM, XN, XO, XP, X4, X5, X6, X7, YN, YO, YP, YQ, Y5, Y6, Y7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y8, ZJ, ZK, ZL, ZM, Z1, Z2, Z3, Z4, aax, aay, aaz, aaA, aaP, aaQ, aaR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaS, abe, abf, abg, abh, abw, abx, aby, abz, ab3, ab4, ab5, ab6, acl, acm, acn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aco, acZ, ac0, ac1, ac2, adJ, adK, adL, adM, ad1, ad2, ad3, ad4, aej, aek, ael
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aem, aeB, aeC, aeD, aeE, ae2, ae3, ae4, ae5, afk, afl, afm, afn, afC, afD, afE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = afF, afU, afV, afW, afX, agF, agG, agH, agI, agW, ahn, aho, ahp, ahq, ahE, ahN
	_, _, _, _, _, _, _, _, _ = ah9, aia, aib, aic, aiF, aiG, aiH, aiI, ajH
	qe = 0
	OM = m.G0
	b = OM - 688
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = qe
	if l1 != 20198636 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = qe
b:
	m.G0 = b + 688
	return c
ff:
	ON = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	OO = Fn2158(m, l1, ON, b+684)
	a = m.M
	if !(0 <= OO) {
		c = -1
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iP == 0 {
		OP = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, OP, 16794859)
		a = m.M
		c = -1
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	qf = *(*int32)(unsafe.Add(a, uint32(bz+788)))
	if uint32(qf) <= uint32(b) {
		dW = iP
		goto b1
	}
	if uint32(b) < uint32(qf+-16384) {
		dW = iP
		goto b1
	}
	qg = 16931030
	OQ = m.G0
	h = OQ - 112
	m.G0 = h
	OR = *(*int32)(unsafe.Add(a, uint32(bz+792)))
	if uint32(h) < uint32(OR) {
		goto fg
	}
	eo = bz + 44
	OS = *(*int32)(unsafe.Add(a, uint32(eo)))
	if OS != 0 {
		qi = 0
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = 1
	OT = *(*int32)(unsafe.Add(a, uint32(bz+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = qg
	OU = base.I32_div_s(OT-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = OU
	OV = *(*int32)(unsafe.Add(a, _consts[2]))
	OW = Fn4108(m, bz, OV, 16857192, h+16)
	a = m.M
	qh = -1
	OX = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = OX + qh
	qi = qh
fh:
	m.G0 = h + 112
	if qi != 0 {
		goto a
	}
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	dW = O1
b1:
	O2 = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(O2+87))))
	if O3&1 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	O4 = *(*int32)(unsafe.Add(a, _consts[3]))
	O5 = Fn4103(m, O4, 16983642, b)
	a = m.M
a:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iO != 0 {
		goto fj
	}
	c = -1
	goto b
b2:
	ajO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajO, OL)
	a = m.M
	c = s
	goto b
b3:
	ajN = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajN, OK)
	a = m.M
	c = t
	goto b
b4:
	ajM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajM, OJ)
	a = m.M
	c = d3
	goto b
ai:
	ajL = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajL, qd)
	a = m.M
	c = f2
	goto b
aj:
	ajK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajK, qc)
	a = m.M
	c = d5
	goto b
b5:
	ajJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajJ, OI)
	a = m.M
	c = Z
	goto b
b6:
	ajI = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ajI, OH)
	a = m.M
	c = aa
	goto b
fg:
	OY = *(*int32)(unsafe.Add(a, uint32(bz+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = qg
	OZ = base.I32_div_s(OY-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h))) = OZ
	qj = h + 32
	O0 = Fn12657(m, qj, 80, 16857148, h)
	a = m.M
	Fn4734(m, 16893317, qj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	O6 = m.G0
	ep = O6 - 16
	m.G0 = ep
	O7 = Fn1653(m, dW, ep+12)
	a = m.M
	O8 = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	if O8 == 0 {
		d = O7
		goto fk
	}
	O9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, O9, 16791302)
	a = m.M
	d = -1
fk:
	m.G0 = ep + 16
	if d != -1 {
		goto fl
	}
	qk = 0
	Pa = *(*int32)(unsafe.Add(a, _consts[1]))
	ql = *(*int32)(unsafe.Add(a, uint32(Pa+88)))
	if ql == qk {
		qm = qk
		goto fm
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(ql+4)))
	qm = Pb
fm:
	if qm != 0 {
		goto a
	}
fl:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eq == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qn {
		goto ak
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qo
	if qo != 0 {
		goto ak
	}
	Fn2144(m, eq)
	a = m.M
ak:
	Pc = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	Pd = Fn2158(m, l1, Pc, b+684)
	a = m.M
	if !(0 <= Pd) {
		c = -1
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iQ == 0 {
		Pe = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, Pe, 16794813)
		a = m.M
		c = -1
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	qp = *(*int32)(unsafe.Add(a, uint32(bA+788)))
	if uint32(qp) <= uint32(b) {
		dX = iQ
		goto b7
	}
	if uint32(b) < uint32(qp+-16384) {
		dX = iQ
		goto b7
	}
	qq = 16931030
	Pf = m.G0
	i = Pf - 112
	m.G0 = i
	Pg = *(*int32)(unsafe.Add(a, uint32(bA+792)))
	if uint32(i) < uint32(Pg) {
		goto fn
	}
	er = bA + 44
	Ph = *(*int32)(unsafe.Add(a, uint32(er)))
	if Ph != 0 {
		qs = 0
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = 1
	Pi = *(*int32)(unsafe.Add(a, uint32(bA+784)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = qq
	Pj = base.I32_div_s(Pi-i, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Pj
	Pk = *(*int32)(unsafe.Add(a, _consts[2]))
	Pl = Fn4108(m, bA, Pk, 16857192, i+16)
	a = m.M
	qr = -1
	Pm = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = Pm + qr
	qs = qr
fo:
	m.G0 = i + 112
	if qs != 0 {
		goto a
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	dX = Pq
b7:
	Pr = m.G0
	es = Pr - 16
	m.G0 = es
	Ps = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(Ps+87))))
	if Pt&1 != 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = dX
	Pu = *(*int32)(unsafe.Add(a, _consts[3]))
	Pv = Fn4103(m, Pu, 16983642, es)
	a = m.M
	iR = -1
b8:
	m.G0 = es + 16
	if iR != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if et == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qw = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < qw {
		goto al
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = qx
	if qx != 0 {
		goto al
	}
	Fn2144(m, et)
	a = m.M
al:
	Px = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	Py = Fn2158(m, l1, Px, b+684)
	a = m.M
	if 0 <= Py {
		goto fq
	}
	c = -1
	goto b
fn:
	Pn = *(*int32)(unsafe.Add(a, uint32(bA+784)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = qq
	Po = base.I32_div_s(Pn-i, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(i))) = Po
	qt = i + 32
	Pp = Fn12657(m, qt, 80, 16857148, i)
	a = m.M
	Fn4734(m, 16893317, qt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	qu = -1
	qv = Fn1655(m, dX)
	a = m.M
	if qv != qu {
		goto fr
	}
	Pw = Fn4117(m)
	a = m.M
	if Pw != 0 {
		iR = qu
		goto b8
	}
fr:
	*(*int32)(unsafe.Add(a, uint32(b+680))) = qv
	iR = 0
	goto b8
fq:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bB == 0 {
		goto fs
	}
	if bB != 20198636 {
		goto ft
	}
fs:
	if bB == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qy {
		goto am
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qz
	if qz != 0 {
		goto am
	}
	Fn2144(m, bB)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = d
c:
	PG = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	PH = Fn2158(m, l1, PG, b+684)
	a = m.M
	if 0 <= PH {
		goto fu
	}
	c = -1
	goto b
ft:
	qA = 0
	iS = m.G0
	qB = *(*int32)(unsafe.Add(a, _consts[1]))
	qC = *(*int32)(unsafe.Add(a, uint32(qB+788)))
	if uint32(qC) <= uint32(iS) {
		iT = qA
		goto b9
	}
	if uint32(iS) < uint32(qC+-16384) {
		iT = qA
		goto b9
	}
	Pz = Fn3723(m, qB, 16931030)
	a = m.M
	iT = base.B2i32(Pz != 0)
b9:
	m.G0 = iS
	if iT != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+684))
	PA = m.G0
	eu = PA - 16
	m.G0 = eu
	PB = *(*int32)(unsafe.Add(a, uint32(iU+4)))
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(PB+87))))
	if PC&1 != 0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iU
	PD = *(*int32)(unsafe.Add(a, _consts[3]))
	PE = Fn4103(m, PD, 16983642, eu)
	a = m.M
	iV = -1
ca:
	m.G0 = eu + 16
	if iV != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ev == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qF = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qF {
		goto c
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = qG
	if qG != 0 {
		goto c
	}
	Fn2144(m, ev)
	a = m.M
	goto c
fv:
	qD = -1
	qE = Fn1655(m, iU)
	a = m.M
	if qE != qD {
		goto fw
	}
	PF = Fn4117(m)
	a = m.M
	if PF != 0 {
		iV = qD
		goto ca
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(b+676))) = qE
	iV = 0
	goto ca
fu:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bC == 0 {
		goto fx
	}
	if bC != 20198636 {
		goto fy
	}
fx:
	if bC == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qH {
		goto an
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qI
	if qI != 0 {
		goto an
	}
	Fn2144(m, bC)
	a = m.M
an:
	PI = *(*int32)(unsafe.Add(a, uint32(b)+680))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = PI
d:
	PQ = *(*int32)(unsafe.Add(a, uint32(l0+184)))
	PR = *(*int32)(unsafe.Add(a, _consts[1]))
	qQ = Fn586(m, PR, l1, PQ)
	a = m.M
	switch qQ + 1 {
	case 0:
		c = qQ
		goto b
	case 1:
		goto fz
	default:
	}
	s = -1
	PS = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	PT = Fn2158(m, l1, PS, b+684)
	a = m.M
	if PT < 0 {
		c = s
		goto b
	}
	PU = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if PU != 0 {
		goto fA
	}
	OL = 16906564
	goto b2
fy:
	qJ = 0
	iW = m.G0
	qK = *(*int32)(unsafe.Add(a, _consts[1]))
	qL = *(*int32)(unsafe.Add(a, uint32(qK+788)))
	if uint32(qL) <= uint32(iW) {
		iX = qJ
		goto cb
	}
	if uint32(iW) < uint32(qL+-16384) {
		iX = qJ
		goto cb
	}
	PJ = Fn3723(m, qK, 16931030)
	a = m.M
	iX = base.B2i32(PJ != 0)
cb:
	m.G0 = iW
	if iX != 0 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+684))
	PK = m.G0
	ew = PK - 16
	m.G0 = ew
	PL = *(*int32)(unsafe.Add(a, uint32(iY+4)))
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(PL+87))))
	if PM&1 != 0 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = iY
	PN = *(*int32)(unsafe.Add(a, _consts[3]))
	PO = Fn4103(m, PN, 16983642, ew)
	a = m.M
	iZ = -1
cc:
	m.G0 = ew + 16
	if iZ != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ex == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qO = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qO {
		goto d
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = qP
	if qP != 0 {
		goto d
	}
	Fn2144(m, ex)
	a = m.M
	goto d
fB:
	qM = -1
	qN = Fn1655(m, iY)
	a = m.M
	if qN != qM {
		goto fC
	}
	PP = Fn4117(m)
	a = m.M
	if PP != 0 {
		iZ = qM
		goto cc
	}
fC:
	*(*int32)(unsafe.Add(a, uint32(b+672))) = qN
	iZ = 0
	goto cc
fz:
	Rh = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	Ri = *(*int32)(unsafe.Add(a, _consts[1]))
	sz = Fn586(m, Ri, l1, Rh)
	a = m.M
	switch sz + 1 {
	case 0:
		c = sz
		goto b
	case 1:
		goto fD
	default:
	}
	t = -1
	Rj = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	Rk = Fn2158(m, l1, Rj, b+684)
	a = m.M
	if Rk < 0 {
		c = t
		goto b
	}
	Rl = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Rl != 0 {
		goto fE
	}
	OK = 16906383
	goto b3
fA:
	qR = 0
	i0 = m.G0
	qS = *(*int32)(unsafe.Add(a, _consts[1]))
	qT = *(*int32)(unsafe.Add(a, uint32(qS+788)))
	if uint32(qT) <= uint32(i0) {
		i1 = qR
		goto cd
	}
	if uint32(i0) < uint32(qT+-16384) {
		i1 = qR
		goto cd
	}
	PV = Fn3723(m, qS, 16932825)
	a = m.M
	i1 = base.B2i32(PV != 0)
cd:
	m.G0 = i0
	if i1 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+684))
	i2 = b + 668
	PW = base.B2i32(af == 20198636)
	if af == 20198636 {
		goto ce
	}
	PX = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if PX == 20225472 {
		goto ce
	}
	PY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, PY, 16859658)
	a = m.M
	ey = -1
ao:
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ez == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	qW = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qW {
		goto ap
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qX
	if qX != 0 {
		goto ap
	}
	Fn2144(m, ez)
	a = m.M
ap:
	P0 = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	P1 = Fn2158(m, l1, P0, b+684)
	a = m.M
	if P1 < 0 {
		c = s
		goto b
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if P2 != 0 {
		goto fF
	}
	OL = 16906517
	goto b2
ce:
	if PW != 0 {
		qU = 0
		*(*int32)(unsafe.Add(a, uint32(i2))) = qU
		ey = qU
		goto ao
	}
	PZ = Fn4699(m, l3, af)
	a = m.M
	if !(0 <= PZ) {
		*(*int32)(unsafe.Add(a, uint32(i2))) = 0
		ey = -1
		goto ao
	}
	qV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < qV {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = qV + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(i2))) = af
	ey = 0
	goto ao
fF:
	qY = 0
	i3 = m.G0
	qZ = *(*int32)(unsafe.Add(a, _consts[1]))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ+788)))
	if uint32(q0) <= uint32(i3) {
		i4 = qY
		goto cf
	}
	if uint32(i3) < uint32(q0+-16384) {
		i4 = qY
		goto cf
	}
	P3 = Fn3723(m, qZ, 16932825)
	a = m.M
	i4 = base.B2i32(P3 != 0)
cf:
	m.G0 = i3
	if i4 != 0 {
		goto a
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	P5 = Fn3580(m, l0, P4, b+664, l3)
	a = m.M
	if P5 != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eA == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	q1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < q1 {
		goto aq
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = q2
	if q2 != 0 {
		goto aq
	}
	Fn2144(m, eA)
	a = m.M
aq:
	P6 = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	P7 = Fn2158(m, l1, P6, b+684)
	a = m.M
	if P7 < 0 {
		c = s
		goto b
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if q3 != 0 {
		i6 = q3
		goto fH
	}
	q4 = 0
	q5 = 0
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[6])))
	if eC == q5 {
		goto fI
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[6]))) = P8
	P9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[7]))) = P9 + -1
	Fn2197(m, eC)
	a = m.M
	ag = eC
fJ:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = 0
	q7 = *(*int32)(unsafe.Add(a, _consts[5]))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7+3836)))
	q9 = q8 + 4
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	i5 = ag + -8
	*(*int32)(unsafe.Add(a, uint32(ra))) = i5
	rb = ag + -4
	Qa = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = ra | Qa&3
	*(*int32)(unsafe.Add(a, uint32(ag+16))) = q4
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = q4
	rc = q7 + 3824
	Qb = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = Qb + 1
	*(*int32)(unsafe.Add(a, uint32(i5))) = q8
	*(*int32)(unsafe.Add(a, uint32(q9))) = i5
	eD = ag
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eD
	if eD == 0 {
		c = s
		goto b
	}
	i6 = eD
fH:
	rd = *(*int32)(unsafe.Add(a, uint32(i6+4)))
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(rd+87))))
	if Qc&2 != 0 {
		goto fL
	}
	Qd = *(*int32)(unsafe.Add(a, _consts[0]))
	re = *(*int32)(unsafe.Add(a, uint32(rd+12)))
	rf = Fn12692(m, re, 46)
	a = m.M
	if rf != 0 {
		goto fM
	}
	rg = re
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rg
	Qe = Fn4103(m, Qd, 16851781, b+16)
	a = m.M
	goto a
fO:
	eD = q5
	goto fK
fI:
	q6 = Fn4220(m, 20187664)
	a = m.M
	if q6 == 0 {
		goto fO
	}
	ag = q6
	goto fJ
fL:
	ah = *(*int32)(unsafe.Add(a, uint32(i6+8)))
	if uint32(ah) < 1073741825 {
		goto fP
	}
	Qf = Fn4137(m)
	a = m.M
	bE = 0
ar:
	if bE == 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ah < 1 {
		goto fQ
	}
	rh = i9
	eE = 0
	ri = ah
fR:
	Qi = *(*int32)(unsafe.Add(a, uint32(rh+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(Qi+eE)))
	rj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rj {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = rj + 1
fS:
	rk = 0
	ja = m.G0
	rl = *(*int32)(unsafe.Add(a, _consts[1]))
	rm = *(*int32)(unsafe.Add(a, uint32(rl+788)))
	if uint32(rm) <= uint32(ja) {
		jb = rk
		goto cg
	}
	if uint32(ja) < uint32(rm+-16384) {
		jb = rk
		goto cg
	}
	Qj = Fn3723(m, rl, 16932825)
	a = m.M
	jb = base.B2i32(Qj != 0)
cg:
	m.G0 = ja
	if jb != 0 {
		goto a
	}
	Qk = Fn3543(m, l0, bF, b+652, l3)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rn {
		goto ch
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ro
	if ro != 0 {
		goto ch
	}
	Fn2144(m, bF)
	a = m.M
ch:
	if Qk != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Ql = *(*int32)(unsafe.Add(a, uint32(jc+8)))
	if ah == Ql {
		goto fT
	}
	Qm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Qm, 16882170)
	a = m.M
	goto a
fM:
	rg = rf + 1
	goto fN
fP:
	if ah != 0 {
		goto fU
	}
	i7 = 0
fV:
	if !(uint32(i7) < 4294967284) {
		Qg = Fn4137(m)
		a = m.M
		bE = 0
		goto ar
	}
	i8 = i7 + 12
	bD = Fn4698(m, l3, i8)
	a = m.M
	if bD != 0 {
		goto fW
	}
	Qh = Fn4137(m)
	a = m.M
	bE = 0
	goto ar
fU:
	i7 = ah<<2 + -4
	goto fV
fW:
	if i8 == 0 {
		goto fX
	}
	base.MemoryFill(m, bD, int32(0), i8)
fX:
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = bD + 8
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah
	bE = bD
	goto ar
e:
	Qo = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	Qp = Fn2158(m, l1, Qo, b+684)
	a = m.M
	if Qp < 0 {
		c = s
		goto b
	}
	rs = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if rs != 0 {
		je = rs
		goto fY
	}
	rt = 0
	ru = 0
	eG = *(*int32)(unsafe.Add(a, _consts[5]))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[6])))
	if eH == ru {
		goto fZ
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[6]))) = Qq
	Qr = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7]))) = Qr + -1
	Fn2197(m, eH)
	a = m.M
	ai = eH
f0:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = 0
	rw = *(*int32)(unsafe.Add(a, _consts[5]))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+3836)))
	ry = rx + 4
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	jd = ai + -8
	*(*int32)(unsafe.Add(a, uint32(rz))) = jd
	rA = ai + -4
	Qs = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rz | Qs&3
	*(*int32)(unsafe.Add(a, uint32(ai+16))) = rt
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = rt
	rB = rw + 3824
	Qt = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = Qt + 1
	*(*int32)(unsafe.Add(a, uint32(jd))) = rx
	*(*int32)(unsafe.Add(a, uint32(ry))) = jd
	eI = ai
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eI
	if eI == 0 {
		c = s
		goto b
	}
	je = eI
fY:
	rC = *(*int32)(unsafe.Add(a, uint32(je+4)))
	Qu = int32(*(*uint8)(unsafe.Add(a, uint32(rC+87))))
	if Qu&2 != 0 {
		goto f2
	}
	Qv = *(*int32)(unsafe.Add(a, _consts[0]))
	rD = *(*int32)(unsafe.Add(a, uint32(rC+12)))
	rE = Fn12692(m, rD, 46)
	a = m.M
	if rE != 0 {
		goto f3
	}
	rF = rD
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rF
	Qw = Fn4103(m, Qv, 16852150, b+32)
	a = m.M
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	rq = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rq {
		goto e
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rr
	if rr != 0 {
		goto e
	}
	Fn2144(m, eF)
	a = m.M
	goto e
fQ:
	if i9 == 0 {
		goto e
	}
	eF = i9
	goto ci
fT:
	Qn = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(bE+8+eE))) = Qn
	rp = ri + -1
	if rp != 0 {
		rh = jc
		eE = eE + 4
		ri = rp
		goto fR
	}
	eF = jc
	goto ci
f5:
	eI = ru
	goto f1
fZ:
	rv = Fn4220(m, 20187664)
	a = m.M
	if rv == 0 {
		goto f5
	}
	ai = rv
	goto f0
f2:
	aj = *(*int32)(unsafe.Add(a, uint32(je+8)))
	if uint32(aj) < 1073741825 {
		goto f6
	}
	Qx = Fn4137(m)
	a = m.M
	bH = 0
as:
	if bH == 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aj < 1 {
		goto f7
	}
	rG = jh
	eJ = 0
	rH = aj
f8:
	QA = *(*int32)(unsafe.Add(a, uint32(rG+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(QA+eJ)))
	rI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rI {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = rI + 1
f9:
	rJ = 0
	ji = m.G0
	rK = *(*int32)(unsafe.Add(a, _consts[1]))
	rL = *(*int32)(unsafe.Add(a, uint32(rK+788)))
	if uint32(rL) <= uint32(ji) {
		jj = rJ
		goto cj
	}
	if uint32(ji) < uint32(rL+-16384) {
		jj = rJ
		goto cj
	}
	QB = Fn3723(m, rK, 16932825)
	a = m.M
	jj = base.B2i32(QB != 0)
cj:
	m.G0 = ji
	if jj != 0 {
		goto a
	}
	QC = Fn3546(m, l0, bI, b+652, l3)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rM {
		goto ck
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rN
	if rN != 0 {
		goto ck
	}
	Fn2144(m, bI)
	a = m.M
ck:
	if QC != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+684))
	QD = *(*int32)(unsafe.Add(a, uint32(jk+8)))
	if aj == QD {
		goto ga
	}
	QE = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, QE, 16882546)
	a = m.M
	goto a
f3:
	rF = rE + 1
	goto f4
f6:
	if aj != 0 {
		goto gb
	}
	jf = 0
gc:
	if !(uint32(jf) < 4294967284) {
		Qy = Fn4137(m)
		a = m.M
		bH = 0
		goto as
	}
	jg = jf + 12
	bG = Fn4698(m, l3, jg)
	a = m.M
	if bG != 0 {
		goto gd
	}
	Qz = Fn4137(m)
	a = m.M
	bH = 0
	goto as
gb:
	jf = aj<<2 + -4
	goto gc
gd:
	if jg == 0 {
		goto ge
	}
	base.MemoryFill(m, bG, int32(0), jg)
ge:
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = bG + 8
	*(*int32)(unsafe.Add(a, uint32(bG))) = aj
	bH = bG
	goto as
f:
	QG = *(*int32)(unsafe.Add(a, uint32(l0+904)))
	QH = Fn2158(m, l1, QG, b+684)
	a = m.M
	if QH < 0 {
		c = s
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bJ == 0 {
		goto gf
	}
	if bJ != 20198636 {
		goto gg
	}
gf:
	if bJ == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rR {
		goto at
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rS
	if rS != 0 {
		goto at
	}
	Fn2144(m, bJ)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
g:
	QL = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	QM = Fn2158(m, l1, QL, b+684)
	a = m.M
	if QM < 0 {
		c = s
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bK == 0 {
		goto gh
	}
	if bK != 20198636 {
		goto gi
	}
gh:
	if bK == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	rY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rY {
		goto au
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rZ
	if rZ != 0 {
		goto au
	}
	Fn2144(m, bK)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 0
h:
	QQ = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	QR = Fn2158(m, l1, QQ, b+684)
	a = m.M
	if QR < 0 {
		c = s
		goto b
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if r8 != 0 {
		jr = r8
		goto gj
	}
	r9 = 0
	sa = 0
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[6])))
	if eP == sa {
		goto gk
	}
	QS = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[6]))) = QS
	QT = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[7]))) = QT + -1
	Fn2197(m, eP)
	a = m.M
	ak = eP
gl:
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 0
	sc = *(*int32)(unsafe.Add(a, _consts[5]))
	sd = *(*int32)(unsafe.Add(a, uint32(sc+3836)))
	se = sd + 4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	jq = ak + -8
	*(*int32)(unsafe.Add(a, uint32(sf))) = jq
	sg = ak + -4
	QU = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = sf | QU&3
	*(*int32)(unsafe.Add(a, uint32(ak+16))) = r9
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = r9
	sh = sc + 3824
	QV = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = QV + 1
	*(*int32)(unsafe.Add(a, uint32(jq))) = sd
	*(*int32)(unsafe.Add(a, uint32(se))) = jq
	eQ = ak
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eQ
	if eQ == 0 {
		c = s
		goto b
	}
	jr = eQ
gj:
	si = *(*int32)(unsafe.Add(a, uint32(jr+4)))
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(si+87))))
	if QW&2 != 0 {
		goto gn
	}
	QX = *(*int32)(unsafe.Add(a, _consts[0]))
	sj = *(*int32)(unsafe.Add(a, uint32(si+12)))
	sk = Fn12692(m, sj, 46)
	a = m.M
	if sk != 0 {
		goto gp
	}
	sl = sj
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sl
	QY = Fn4103(m, QX, 16853641, b+48)
	a = m.M
	goto a
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	rP = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rP {
		goto f
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rQ
	if rQ != 0 {
		goto f
	}
	Fn2144(m, eK)
	a = m.M
	goto f
f7:
	if jh == 0 {
		goto f
	}
	eK = jh
	goto cl
ga:
	QF = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(bH+8+eJ))) = QF
	rO = rH + -1
	if rO != 0 {
		rG = jk
		eJ = eJ + 4
		rH = rO
		goto f8
	}
	eK = jk
	goto cl
gg:
	rT = 0
	jl = m.G0
	rU = *(*int32)(unsafe.Add(a, _consts[1]))
	rV = *(*int32)(unsafe.Add(a, uint32(rU+788)))
	if uint32(rV) <= uint32(jl) {
		jm = rT
		goto cm
	}
	if uint32(jl) < uint32(rV+-16384) {
		jm = rT
		goto cm
	}
	QI = Fn3723(m, rU, 16932825)
	a = m.M
	jm = base.B2i32(QI != 0)
cm:
	m.G0 = jl
	if jm != 0 {
		goto a
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	QK = Fn3546(m, l0, QJ, b+660, l3)
	a = m.M
	if QK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eL == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	rW = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rW {
		goto g
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rX
	if rX != 0 {
		goto g
	}
	Fn2144(m, eL)
	a = m.M
	goto g
gi:
	r0 = 0
	jn = m.G0
	r1 = *(*int32)(unsafe.Add(a, _consts[1]))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1+788)))
	if uint32(r2) <= uint32(jn) {
		jo = r0
		goto cn
	}
	if uint32(jn) < uint32(r2+-16384) {
		jo = r0
		goto cn
	}
	QN = Fn3723(m, r1, 16932825)
	a = m.M
	jo = base.B2i32(QN != 0)
cn:
	m.G0 = jn
	if jo != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+684))
	jp = b + 656
	r3 = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	if r3 == 20225472 {
		goto co
	}
	if r3 == 20154224 {
		goto co
	}
	QO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, QO, 16859693)
	a = m.M
	eM = -1
av:
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eN == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	r6 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < r6 {
		goto h
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = r7
	if r7 != 0 {
		goto h
	}
	Fn2144(m, eN)
	a = m.M
	goto h
co:
	if bL == 20198636 {
		r4 = 0
		*(*int32)(unsafe.Add(a, uint32(jp))) = r4
		eM = r4
		goto av
	}
	QP = Fn4699(m, l3, bL)
	a = m.M
	if !(0 <= QP) {
		*(*int32)(unsafe.Add(a, uint32(jp))) = 0
		eM = -1
		goto av
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < r5 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = r5 + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(jp))) = bL
	eM = 0
	goto av
gs:
	eQ = sa
	goto gm
gk:
	sb = Fn4220(m, 20187664)
	a = m.M
	if sb == 0 {
		goto gs
	}
	ak = sb
	goto gl
gn:
	al = *(*int32)(unsafe.Add(a, uint32(jr+8)))
	if uint32(al) < 1073741825 {
		goto gt
	}
	QZ = Fn4137(m)
	a = m.M
	bN = 0
aw:
	if bN == 0 {
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if al < 1 {
		goto gu
	}
	sm = ju
	eR = 0
	sn = al
gv:
	Q2 = *(*int32)(unsafe.Add(a, uint32(sm+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q2+eR)))
	so = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < so {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = so + 1
gw:
	sp = 0
	jv = m.G0
	sq = *(*int32)(unsafe.Add(a, _consts[1]))
	sr = *(*int32)(unsafe.Add(a, uint32(sq+788)))
	if uint32(sr) <= uint32(jv) {
		jw = sp
		goto cp
	}
	if uint32(jv) < uint32(sr+-16384) {
		jw = sp
		goto cp
	}
	Q3 = Fn3723(m, sq, 16932825)
	a = m.M
	jw = base.B2i32(Q3 != 0)
cp:
	m.G0 = jv
	if jw != 0 {
		goto a
	}
	Q4 = Fn3581(m, l0, bO, b+652, l3)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ss {
		goto cq
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = st
	if st != 0 {
		goto cq
	}
	Fn2144(m, bO)
	a = m.M
cq:
	if Q4 != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Q5 = *(*int32)(unsafe.Add(a, uint32(jx+8)))
	if al == Q5 {
		goto gx
	}
	Q6 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Q6, 16884064)
	a = m.M
	goto a
gp:
	sl = sk + 1
	goto gq
gt:
	if al != 0 {
		goto gy
	}
	js = 0
gz:
	if !(uint32(js) < 4294967284) {
		Q0 = Fn4137(m)
		a = m.M
		bN = 0
		goto aw
	}
	jt = js + 12
	bM = Fn4698(m, l3, jt)
	a = m.M
	if bM != 0 {
		goto gA
	}
	Q1 = Fn4137(m)
	a = m.M
	bN = 0
	goto aw
gy:
	js = al<<2 + -4
	goto gz
gA:
	if jt == 0 {
		goto gB
	}
	base.MemoryFill(m, bM, int32(0), jt)
gB:
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = bM + 8
	*(*int32)(unsafe.Add(a, uint32(bM))) = al
	bN = bM
	goto aw
i:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+668))
	sy = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+656))
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if sx != 0 {
		goto gC
	}
	Rd = 0
	Re = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Re, 16906476)
	a = m.M
	dY = Rd
ax:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dY
	if dY != 0 {
		c = 0
		goto b
	}
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	sv = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < sv {
		goto i
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = sw
	if sw != 0 {
		goto i
	}
	Fn2144(m, eS)
	a = m.M
	goto i
gu:
	if ju == 0 {
		goto i
	}
	eS = ju
	goto cr
gx:
	Q7 = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(bN+8+eR))) = Q7
	su = sn + -1
	if su != 0 {
		sm = jx
		eR = eR + 4
		sn = su
		goto gv
	}
	eS = jx
	goto cr
gC:
	if sy == 0 {
		Rf = 0
		Rg = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Rg, 16906435)
		a = m.M
		dY = Rf
		goto ax
	}
	e = Fn4698(m, l3, 48)
	a = m.M
	if e == 0 {
		dY = 0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+44))) = Rc
	*(*int32)(unsafe.Add(a, uint32(e+40))) = Rb
	*(*int32)(unsafe.Add(a, uint32(e+36))) = Ra
	*(*int32)(unsafe.Add(a, uint32(e+32))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = bN
	*(*int32)(unsafe.Add(a, uint32(e+24))) = Q9
	*(*int32)(unsafe.Add(a, uint32(e+20))) = Q8
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bH
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bE
	*(*int32)(unsafe.Add(a, uint32(e+8))) = sy
	*(*int32)(unsafe.Add(a, uint32(e+4))) = sx
	dY = e
	goto ax
fD:
	SI = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	SJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ui = Fn586(m, SJ, l1, SI)
	a = m.M
	switch ui + 1 {
	case 0:
		c = ui
		goto b
	case 1:
		goto gD
	default:
	}
	j = -1
	SK = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	SL = Fn2158(m, l1, SK, b+684)
	a = m.M
	if SL < 0 {
		c = j
		goto b
	}
	SM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if SM != 0 {
		goto gE
	}
	SN = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, SN, 16906195)
	a = m.M
	c = j
	goto b
fE:
	sA = 0
	jy = m.G0
	sB = *(*int32)(unsafe.Add(a, _consts[1]))
	sC = *(*int32)(unsafe.Add(a, uint32(sB+788)))
	if uint32(sC) <= uint32(jy) {
		jz = sA
		goto cs
	}
	if uint32(jy) < uint32(sC+-16384) {
		jz = sA
		goto cs
	}
	Rm = Fn3723(m, sB, 16932783)
	a = m.M
	jz = base.B2i32(Rm != 0)
cs:
	m.G0 = jy
	if jz != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+684))
	jA = b + 668
	Rn = base.B2i32(am == 20198636)
	if am == 20198636 {
		goto ct
	}
	Ro = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if Ro == 20225472 {
		goto ct
	}
	Rp = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Rp, 16859658)
	a = m.M
	eT = -1
ay:
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eU == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	sF = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sF {
		goto az
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = sG
	if sG != 0 {
		goto az
	}
	Fn2144(m, eU)
	a = m.M
az:
	Rr = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	Rs = Fn2158(m, l1, Rr, b+684)
	a = m.M
	if Rs < 0 {
		c = t
		goto b
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Rt != 0 {
		goto gF
	}
	OK = 16906331
	goto b3
ct:
	if Rn != 0 {
		sD = 0
		*(*int32)(unsafe.Add(a, uint32(jA))) = sD
		eT = sD
		goto ay
	}
	Rq = Fn4699(m, l3, am)
	a = m.M
	if !(0 <= Rq) {
		*(*int32)(unsafe.Add(a, uint32(jA))) = 0
		eT = -1
		goto ay
	}
	sE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < sE {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = sE + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(jA))) = am
	eT = 0
	goto ay
gF:
	sH = 0
	jB = m.G0
	sI = *(*int32)(unsafe.Add(a, _consts[1]))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI+788)))
	if uint32(sJ) <= uint32(jB) {
		jC = sH
		goto cu
	}
	if uint32(jB) < uint32(sJ+-16384) {
		jC = sH
		goto cu
	}
	Ru = Fn3723(m, sI, 16932783)
	a = m.M
	jC = base.B2i32(Ru != 0)
cu:
	m.G0 = jB
	if jC != 0 {
		goto a
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Rw = Fn3580(m, l0, Rv, b+664, l3)
	a = m.M
	if Rw != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eV == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	sK = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < sK {
		goto aA
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = sL
	if sL != 0 {
		goto aA
	}
	Fn2144(m, eV)
	a = m.M
aA:
	Rx = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	Ry = Fn2158(m, l1, Rx, b+684)
	a = m.M
	if Ry < 0 {
		c = t
		goto b
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if sM != 0 {
		jE = sM
		goto gH
	}
	sN = 0
	sO = 0
	eW = *(*int32)(unsafe.Add(a, _consts[5]))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[6])))
	if eX == sO {
		goto gI
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[6]))) = Rz
	RA = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[7]))) = RA + -1
	Fn2197(m, eX)
	a = m.M
	an = eX
gJ:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = 0
	sQ = *(*int32)(unsafe.Add(a, _consts[5]))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ+3836)))
	sS = sR + 4
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	jD = an + -8
	*(*int32)(unsafe.Add(a, uint32(sT))) = jD
	sU = an + -4
	RB = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sT | RB&3
	*(*int32)(unsafe.Add(a, uint32(an+16))) = sN
	*(*int32)(unsafe.Add(a, uint32(an+8))) = sN
	sV = sQ + 3824
	RC = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = RC + 1
	*(*int32)(unsafe.Add(a, uint32(jD))) = sR
	*(*int32)(unsafe.Add(a, uint32(sS))) = jD
	eY = an
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eY
	if eY == 0 {
		c = t
		goto b
	}
	jE = eY
gH:
	sW = *(*int32)(unsafe.Add(a, uint32(jE+4)))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(sW+87))))
	if RD&2 != 0 {
		goto gL
	}
	RE = *(*int32)(unsafe.Add(a, _consts[0]))
	sX = *(*int32)(unsafe.Add(a, uint32(sW+12)))
	sY = Fn12692(m, sX, 46)
	a = m.M
	if sY != 0 {
		goto gM
	}
	sZ = sX
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sZ
	RF = Fn4103(m, RE, 16851776, b+64)
	a = m.M
	goto a
gO:
	eY = sO
	goto gK
gI:
	sP = Fn4220(m, 20187664)
	a = m.M
	if sP == 0 {
		goto gO
	}
	an = sP
	goto gJ
gL:
	ao = *(*int32)(unsafe.Add(a, uint32(jE+8)))
	if uint32(ao) < 1073741825 {
		goto gP
	}
	RG = Fn4137(m)
	a = m.M
	bQ = 0
aB:
	if bQ == 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ao < 1 {
		goto gQ
	}
	s0 = jH
	eZ = 0
	s1 = ao
gR:
	RJ = *(*int32)(unsafe.Add(a, uint32(s0+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(RJ+eZ)))
	s2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < s2 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = s2 + 1
gS:
	s3 = 0
	jI = m.G0
	s4 = *(*int32)(unsafe.Add(a, _consts[1]))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4+788)))
	if uint32(s5) <= uint32(jI) {
		jJ = s3
		goto cv
	}
	if uint32(jI) < uint32(s5+-16384) {
		jJ = s3
		goto cv
	}
	RK = Fn3723(m, s4, 16932783)
	a = m.M
	jJ = base.B2i32(RK != 0)
cv:
	m.G0 = jI
	if jJ != 0 {
		goto a
	}
	RL = Fn3543(m, l0, bR, b+652, l3)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < s6 {
		goto cw
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = s7
	if s7 != 0 {
		goto cw
	}
	Fn2144(m, bR)
	a = m.M
cw:
	if RL != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+684))
	RM = *(*int32)(unsafe.Add(a, uint32(jK+8)))
	if ao == RM {
		goto gT
	}
	RN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, RN, 16882165)
	a = m.M
	goto a
gM:
	sZ = sY + 1
	goto gN
gP:
	if ao != 0 {
		goto gU
	}
	jF = 0
gV:
	if !(uint32(jF) < 4294967284) {
		RH = Fn4137(m)
		a = m.M
		bQ = 0
		goto aB
	}
	jG = jF + 12
	bP = Fn4698(m, l3, jG)
	a = m.M
	if bP != 0 {
		goto gW
	}
	RI = Fn4137(m)
	a = m.M
	bQ = 0
	goto aB
gU:
	jF = ao<<2 + -4
	goto gV
gW:
	if jG == 0 {
		goto gX
	}
	base.MemoryFill(m, bP, int32(0), jG)
gX:
	*(*int32)(unsafe.Add(a, uint32(bP+4))) = bP + 8
	*(*int32)(unsafe.Add(a, uint32(bP))) = ao
	bQ = bP
	goto aB
j:
	RP = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	RQ = Fn2158(m, l1, RP, b+684)
	a = m.M
	if RQ < 0 {
		c = t
		goto b
	}
	tb = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if tb != 0 {
		jM = tb
		goto gY
	}
	tc = 0
	td = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[5]))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[6])))
	if e2 == td {
		goto gZ
	}
	RR = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[6]))) = RR
	RS = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[7]))) = RS + -1
	Fn2197(m, e2)
	a = m.M
	ap = e2
g0:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = 0
	tf = *(*int32)(unsafe.Add(a, _consts[5]))
	tg = *(*int32)(unsafe.Add(a, uint32(tf+3836)))
	th = tg + 4
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	jL = ap + -8
	*(*int32)(unsafe.Add(a, uint32(ti))) = jL
	tj = ap + -4
	RT = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = ti | RT&3
	*(*int32)(unsafe.Add(a, uint32(ap+16))) = tc
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = tc
	tk = tf + 3824
	RU = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = RU + 1
	*(*int32)(unsafe.Add(a, uint32(jL))) = tg
	*(*int32)(unsafe.Add(a, uint32(th))) = jL
	e3 = ap
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = e3
	if e3 == 0 {
		c = t
		goto b
	}
	jM = e3
gY:
	tl = *(*int32)(unsafe.Add(a, uint32(jM+4)))
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(tl+87))))
	if RV&2 != 0 {
		goto g2
	}
	RW = *(*int32)(unsafe.Add(a, _consts[0]))
	tm = *(*int32)(unsafe.Add(a, uint32(tl+12)))
	tn = Fn12692(m, tm, 46)
	a = m.M
	if tn != 0 {
		goto g3
	}
	to = tm
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = to
	RX = Fn4103(m, RW, 16852145, b+80)
	a = m.M
	goto a
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	s9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < s9 {
		goto j
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ta
	if ta != 0 {
		goto j
	}
	Fn2144(m, e0)
	a = m.M
	goto j
gQ:
	if jH == 0 {
		goto j
	}
	e0 = jH
	goto cx
gT:
	RO = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(bQ+8+eZ))) = RO
	s8 = s1 + -1
	if s8 != 0 {
		s0 = jK
		eZ = eZ + 4
		s1 = s8
		goto gR
	}
	e0 = jK
	goto cx
g5:
	e3 = td
	goto g1
gZ:
	te = Fn4220(m, 20187664)
	a = m.M
	if te == 0 {
		goto g5
	}
	ap = te
	goto g0
g2:
	aq = *(*int32)(unsafe.Add(a, uint32(jM+8)))
	if uint32(aq) < 1073741825 {
		goto g6
	}
	RY = Fn4137(m)
	a = m.M
	bT = 0
aC:
	if bT == 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aq < 1 {
		goto g7
	}
	tp = jP
	e4 = 0
	tq = aq
g8:
	R1 = *(*int32)(unsafe.Add(a, uint32(tp+12)))
	bU = *(*int32)(unsafe.Add(a, uint32(R1+e4)))
	tr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tr {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = tr + 1
g9:
	ts = 0
	jQ = m.G0
	tt = *(*int32)(unsafe.Add(a, _consts[1]))
	tu = *(*int32)(unsafe.Add(a, uint32(tt+788)))
	if uint32(tu) <= uint32(jQ) {
		jR = ts
		goto cy
	}
	if uint32(jQ) < uint32(tu+-16384) {
		jR = ts
		goto cy
	}
	R2 = Fn3723(m, tt, 16932783)
	a = m.M
	jR = base.B2i32(R2 != 0)
cy:
	m.G0 = jQ
	if jR != 0 {
		goto a
	}
	R3 = Fn3546(m, l0, bU, b+652, l3)
	a = m.M
	tv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tv {
		goto cz
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tw
	if tw != 0 {
		goto cz
	}
	Fn2144(m, bU)
	a = m.M
cz:
	if R3 != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+684))
	R4 = *(*int32)(unsafe.Add(a, uint32(jS+8)))
	if aq == R4 {
		goto ha
	}
	R5 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, R5, 16882541)
	a = m.M
	goto a
g3:
	to = tn + 1
	goto g4
g6:
	if aq != 0 {
		goto hb
	}
	jN = 0
hc:
	if !(uint32(jN) < 4294967284) {
		RZ = Fn4137(m)
		a = m.M
		bT = 0
		goto aC
	}
	jO = jN + 12
	bS = Fn4698(m, l3, jO)
	a = m.M
	if bS != 0 {
		goto hd
	}
	R0 = Fn4137(m)
	a = m.M
	bT = 0
	goto aC
hb:
	jN = aq<<2 + -4
	goto hc
hd:
	if jO == 0 {
		goto he
	}
	base.MemoryFill(m, bS, int32(0), jO)
he:
	*(*int32)(unsafe.Add(a, uint32(bS+4))) = bS + 8
	*(*int32)(unsafe.Add(a, uint32(bS))) = aq
	bT = bS
	goto aC
k:
	R7 = *(*int32)(unsafe.Add(a, uint32(l0+904)))
	R8 = Fn2158(m, l1, R7, b+684)
	a = m.M
	if R8 < 0 {
		c = t
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bV == 0 {
		goto hf
	}
	if bV != 20198636 {
		goto hg
	}
hf:
	if bV == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	tA = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < tA {
		goto aD
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = tB
	if tB != 0 {
		goto aD
	}
	Fn2144(m, bV)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
l:
	Sc = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	Sd = Fn2158(m, l1, Sc, b+684)
	a = m.M
	if Sd < 0 {
		c = t
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bW == 0 {
		goto hh
	}
	if bW != 20198636 {
		goto hi
	}
hh:
	if bW == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	tH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tH {
		goto aE
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = tI
	if tI != 0 {
		goto aE
	}
	Fn2144(m, bW)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 0
m:
	Sh = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	Si = Fn2158(m, l1, Sh, b+684)
	a = m.M
	if Si < 0 {
		c = t
		goto b
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if tR != 0 {
		jZ = tR
		goto hj
	}
	tS = 0
	tT = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[5]))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[6])))
	if fa == tT {
		goto hk
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[6]))) = Sj
	Sk = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[7]))) = Sk + -1
	Fn2197(m, fa)
	a = m.M
	ar = fa
hl:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 0
	tV = *(*int32)(unsafe.Add(a, _consts[5]))
	tW = *(*int32)(unsafe.Add(a, uint32(tV+3836)))
	tX = tW + 4
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	jY = ar + -8
	*(*int32)(unsafe.Add(a, uint32(tY))) = jY
	tZ = ar + -4
	Sl = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = tY | Sl&3
	*(*int32)(unsafe.Add(a, uint32(ar+16))) = tS
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = tS
	t0 = tV + 3824
	Sm = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = Sm + 1
	*(*int32)(unsafe.Add(a, uint32(jY))) = tW
	*(*int32)(unsafe.Add(a, uint32(tX))) = jY
	fb = ar
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fb
	if fb == 0 {
		c = t
		goto b
	}
	jZ = fb
hj:
	t1 = *(*int32)(unsafe.Add(a, uint32(jZ+4)))
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(t1+87))))
	if Sn&2 != 0 {
		goto hn
	}
	So = *(*int32)(unsafe.Add(a, _consts[0]))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1+12)))
	t3 = Fn12692(m, t2, 46)
	a = m.M
	if t3 != 0 {
		goto ho
	}
	t4 = t2
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t4
	Sp = Fn4103(m, So, 16853636, b+96)
	a = m.M
	goto a
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	ty = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ty {
		goto k
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = tz
	if tz != 0 {
		goto k
	}
	Fn2144(m, e5)
	a = m.M
	goto k
g7:
	if jP == 0 {
		goto k
	}
	e5 = jP
	goto cA
ha:
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(bT+8+e4))) = R6
	tx = tq + -1
	if tx != 0 {
		tp = jS
		e4 = e4 + 4
		tq = tx
		goto g8
	}
	e5 = jS
	goto cA
hg:
	tC = 0
	jT = m.G0
	tD = *(*int32)(unsafe.Add(a, _consts[1]))
	tE = *(*int32)(unsafe.Add(a, uint32(tD+788)))
	if uint32(tE) <= uint32(jT) {
		jU = tC
		goto cB
	}
	if uint32(jT) < uint32(tE+-16384) {
		jU = tC
		goto cB
	}
	R9 = Fn3723(m, tD, 16932783)
	a = m.M
	jU = base.B2i32(R9 != 0)
cB:
	m.G0 = jT
	if jU != 0 {
		goto a
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Sb = Fn3546(m, l0, Sa, b+660, l3)
	a = m.M
	if Sb != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if e6 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	tF = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tF {
		goto l
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = tG
	if tG != 0 {
		goto l
	}
	Fn2144(m, e6)
	a = m.M
	goto l
hi:
	tJ = 0
	jV = m.G0
	tK = *(*int32)(unsafe.Add(a, _consts[1]))
	tL = *(*int32)(unsafe.Add(a, uint32(tK+788)))
	if uint32(tL) <= uint32(jV) {
		jW = tJ
		goto cC
	}
	if uint32(jV) < uint32(tL+-16384) {
		jW = tJ
		goto cC
	}
	Se = Fn3723(m, tK, 16932783)
	a = m.M
	jW = base.B2i32(Se != 0)
cC:
	m.G0 = jV
	if jW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+684))
	jX = b + 656
	tM = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	if tM == 20225472 {
		goto cD
	}
	if tM == 20154224 {
		goto cD
	}
	Sf = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Sf, 16859693)
	a = m.M
	e7 = -1
aF:
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if e8 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	tP = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < tP {
		goto m
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = tQ
	if tQ != 0 {
		goto m
	}
	Fn2144(m, e8)
	a = m.M
	goto m
cD:
	if bX == 20198636 {
		tN = 0
		*(*int32)(unsafe.Add(a, uint32(jX))) = tN
		e7 = tN
		goto aF
	}
	Sg = Fn4699(m, l3, bX)
	a = m.M
	if !(0 <= Sg) {
		*(*int32)(unsafe.Add(a, uint32(jX))) = 0
		e7 = -1
		goto aF
	}
	tO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < tO {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = tO + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(jX))) = bX
	e7 = 0
	goto aF
hr:
	fb = tT
	goto hm
hk:
	tU = Fn4220(m, 20187664)
	a = m.M
	if tU == 0 {
		goto hr
	}
	ar = tU
	goto hl
hn:
	as = *(*int32)(unsafe.Add(a, uint32(jZ+8)))
	if uint32(as) < 1073741825 {
		goto hs
	}
	Sq = Fn4137(m)
	a = m.M
	bZ = 0
aG:
	if bZ == 0 {
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if as < 1 {
		goto ht
	}
	t5 = j2
	fc = 0
	t6 = as
hu:
	St = *(*int32)(unsafe.Add(a, uint32(t5+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(St+fc)))
	t7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < t7 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = t7 + 1
hv:
	t8 = 0
	j3 = m.G0
	t9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ua = *(*int32)(unsafe.Add(a, uint32(t9+788)))
	if uint32(ua) <= uint32(j3) {
		j4 = t8
		goto cE
	}
	if uint32(j3) < uint32(ua+-16384) {
		j4 = t8
		goto cE
	}
	Su = Fn3723(m, t9, 16932783)
	a = m.M
	j4 = base.B2i32(Su != 0)
cE:
	m.G0 = j3
	if j4 != 0 {
		goto a
	}
	Sv = Fn3581(m, l0, b0, b+652, l3)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ub {
		goto cF
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uc
	if uc != 0 {
		goto cF
	}
	Fn2144(m, b0)
	a = m.M
cF:
	if Sv != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Sw = *(*int32)(unsafe.Add(a, uint32(j5+8)))
	if as == Sw {
		goto hw
	}
	Sx = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Sx, 16884059)
	a = m.M
	goto a
ho:
	t4 = t3 + 1
	goto hp
hs:
	if as != 0 {
		goto hx
	}
	j0 = 0
hy:
	if !(uint32(j0) < 4294967284) {
		Sr = Fn4137(m)
		a = m.M
		bZ = 0
		goto aG
	}
	j1 = j0 + 12
	bY = Fn4698(m, l3, j1)
	a = m.M
	if bY != 0 {
		goto hz
	}
	Ss = Fn4137(m)
	a = m.M
	bZ = 0
	goto aG
hx:
	j0 = as<<2 + -4
	goto hy
hz:
	if j1 == 0 {
		goto hA
	}
	base.MemoryFill(m, bY, int32(0), j1)
hA:
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = bY + 8
	*(*int32)(unsafe.Add(a, uint32(bY))) = as
	bZ = bY
	goto aG
n:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+668))
	uh = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+660))
	SA = *(*int32)(unsafe.Add(a, uint32(b)+656))
	SB = *(*int32)(unsafe.Add(a, uint32(b)+680))
	SC = *(*int32)(unsafe.Add(a, uint32(b)+676))
	SD = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if ug != 0 {
		goto hB
	}
	SE = 0
	SF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, SF, 16906285)
	a = m.M
	dZ = SE
aH:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dZ
	if dZ != 0 {
		c = 0
		goto b
	}
	goto a
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	ue = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ue {
		goto n
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = uf
	if uf != 0 {
		goto n
	}
	Fn2144(m, fd)
	a = m.M
	goto n
ht:
	if j2 == 0 {
		goto n
	}
	fd = j2
	goto cG
hw:
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(bZ+8+fc))) = Sy
	ud = t6 + -1
	if ud != 0 {
		t5 = j5
		fc = fc + 4
		t6 = ud
		goto hu
	}
	fd = j5
	goto cG
hB:
	if uh == 0 {
		SG = 0
		SH = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, SH, 16906239)
		a = m.M
		dZ = SG
		goto aH
	}
	f = Fn4698(m, l3, 48)
	a = m.M
	if f == 0 {
		dZ = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*int32)(unsafe.Add(a, uint32(f+44))) = SD
	*(*int32)(unsafe.Add(a, uint32(f+40))) = SC
	*(*int32)(unsafe.Add(a, uint32(f+36))) = SB
	*(*int32)(unsafe.Add(a, uint32(f+32))) = d
	*(*int32)(unsafe.Add(a, uint32(f+28))) = bZ
	*(*int32)(unsafe.Add(a, uint32(f+24))) = SA
	*(*int32)(unsafe.Add(a, uint32(f+20))) = Sz
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bQ
	*(*int32)(unsafe.Add(a, uint32(f+8))) = uh
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ug
	dZ = f
	goto aH
gD:
	Uq = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	Ur = *(*int32)(unsafe.Add(a, _consts[1]))
	ws = Fn586(m, Ur, l1, Uq)
	a = m.M
	switch ws + 1 {
	case 0:
		c = ws
		goto b
	case 1:
		goto hC
	default:
	}
	Us = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	Ut = Fn2158(m, l1, Us, b+684)
	a = m.M
	if 0 <= Ut {
		goto hD
	}
	c = -1
	goto b
gE:
	uj = 0
	j6 = m.G0
	uk = *(*int32)(unsafe.Add(a, _consts[1]))
	ul = *(*int32)(unsafe.Add(a, uint32(uk+788)))
	if uint32(ul) <= uint32(j6) {
		j7 = uj
		goto cH
	}
	if uint32(j6) < uint32(ul+-16384) {
		j7 = uj
		goto cH
	}
	SO = Fn3723(m, uk, 16932749)
	a = m.M
	j7 = base.B2i32(SO != 0)
cH:
	m.G0 = j6
	if j7 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+684))
	j8 = b + 668
	SP = base.B2i32(at == 20198636)
	if at == 20198636 {
		goto cI
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if SQ == 20225472 {
		goto cI
	}
	SR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, SR, 16859658)
	a = m.M
	fe = -1
aI:
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ff == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	uo = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < uo {
		goto aJ
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = up
	if up != 0 {
		goto aJ
	}
	Fn2144(m, ff)
	a = m.M
aJ:
	ST = *(*int32)(unsafe.Add(a, uint32(l0+632)))
	SU = Fn2158(m, l1, ST, b+684)
	a = m.M
	if SU < 0 {
		c = j
		goto b
	}
	uq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if uq != 0 {
		ka = uq
		goto hE
	}
	ur = 0
	us = 0
	fg = *(*int32)(unsafe.Add(a, _consts[5]))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[6])))
	if fh == us {
		goto hF
	}
	SV = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[6]))) = SV
	SW = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[7]))) = SW + -1
	Fn2197(m, fh)
	a = m.M
	au = fh
hG:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = 0
	uu = *(*int32)(unsafe.Add(a, _consts[5]))
	uv = *(*int32)(unsafe.Add(a, uint32(uu+3836)))
	uw = uv + 4
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	j9 = au + -8
	*(*int32)(unsafe.Add(a, uint32(ux))) = j9
	uy = au + -4
	SX = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = ux | SX&3
	*(*int32)(unsafe.Add(a, uint32(au+16))) = ur
	*(*int32)(unsafe.Add(a, uint32(au+8))) = ur
	uz = uu + 3824
	SY = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = SY + 1
	*(*int32)(unsafe.Add(a, uint32(j9))) = uv
	*(*int32)(unsafe.Add(a, uint32(uw))) = j9
	fi = au
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fi
	if fi == 0 {
		c = j
		goto b
	}
	ka = fi
hE:
	uA = *(*int32)(unsafe.Add(a, uint32(ka+4)))
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(uA+87))))
	if SZ&2 != 0 {
		goto hI
	}
	S0 = *(*int32)(unsafe.Add(a, _consts[0]))
	uB = *(*int32)(unsafe.Add(a, uint32(uA+12)))
	uC = Fn12692(m, uB, 46)
	a = m.M
	if uC != 0 {
		goto hJ
	}
	uD = uB
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uD
	S1 = Fn4103(m, S0, 16854232, b+112)
	a = m.M
	goto a
cI:
	if SP != 0 {
		um = 0
		*(*int32)(unsafe.Add(a, uint32(j8))) = um
		fe = um
		goto aI
	}
	SS = Fn4699(m, l3, at)
	a = m.M
	if !(0 <= SS) {
		*(*int32)(unsafe.Add(a, uint32(j8))) = 0
		fe = -1
		goto aI
	}
	un = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < un {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = un + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(j8))) = at
	fe = 0
	goto aI
hM:
	fi = us
	goto hH
hF:
	ut = Fn4220(m, 20187664)
	a = m.M
	if ut == 0 {
		goto hM
	}
	au = ut
	goto hG
hI:
	av = *(*int32)(unsafe.Add(a, uint32(ka+8)))
	if uint32(av) < 1073741825 {
		goto hN
	}
	S2 = Fn4137(m)
	a = m.M
	b2 = 0
aK:
	if b2 == 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if av < 1 {
		goto hO
	}
	uE = kd
	fj = 0
	uF = av
hP:
	S5 = *(*int32)(unsafe.Add(a, uint32(uE+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(S5+fj)))
	uG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uG {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = uG + 1
hQ:
	uH = 0
	ke = m.G0
	uI = *(*int32)(unsafe.Add(a, _consts[1]))
	uJ = *(*int32)(unsafe.Add(a, uint32(uI+788)))
	if uint32(uJ) <= uint32(ke) {
		kf = uH
		goto cJ
	}
	if uint32(ke) < uint32(uJ+-16384) {
		kf = uH
		goto cJ
	}
	S6 = Fn3723(m, uI, 16932749)
	a = m.M
	kf = base.B2i32(S6 != 0)
cJ:
	m.G0 = ke
	if kf != 0 {
		goto a
	}
	S7 = Fn3546(m, l0, b3, b+664, l3)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uK {
		goto cK
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = uL
	if uL != 0 {
		goto cK
	}
	Fn2144(m, b3)
	a = m.M
cK:
	if S7 != 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+684))
	S8 = *(*int32)(unsafe.Add(a, uint32(kg+8)))
	if av == S8 {
		goto hR
	}
	S9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, S9, 16884666)
	a = m.M
	goto a
hJ:
	uD = uC + 1
	goto hK
hN:
	if av != 0 {
		goto hS
	}
	kb = 0
hT:
	if !(uint32(kb) < 4294967284) {
		S3 = Fn4137(m)
		a = m.M
		b2 = 0
		goto aK
	}
	kc = kb + 12
	b1 = Fn4698(m, l3, kc)
	a = m.M
	if b1 != 0 {
		goto hU
	}
	S4 = Fn4137(m)
	a = m.M
	b2 = 0
	goto aK
hS:
	kb = av<<2 + -4
	goto hT
hU:
	if kc == 0 {
		goto hV
	}
	base.MemoryFill(m, b1, int32(0), kc)
hV:
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = b1 + 8
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	b2 = b1
	goto aK
o:
	Tb = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	Tc = Fn2158(m, l1, Tb, b+684)
	a = m.M
	if Tc < 0 {
		c = j
		goto b
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if uP != 0 {
		ki = uP
		goto hW
	}
	uQ = 0
	uR = 0
	fl = *(*int32)(unsafe.Add(a, _consts[5]))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[6])))
	if fm == uR {
		goto hX
	}
	Td = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[6]))) = Td
	Te = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[7]))) = Te + -1
	Fn2197(m, fm)
	a = m.M
	aw = fm
hY:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = 0
	uT = *(*int32)(unsafe.Add(a, _consts[5]))
	uU = *(*int32)(unsafe.Add(a, uint32(uT+3836)))
	uV = uU + 4
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	kh = aw + -8
	*(*int32)(unsafe.Add(a, uint32(uW))) = kh
	uX = aw + -4
	Tf = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uW | Tf&3
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = uQ
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = uQ
	uY = uT + 3824
	Tg = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = Tg + 1
	*(*int32)(unsafe.Add(a, uint32(kh))) = uU
	*(*int32)(unsafe.Add(a, uint32(uV))) = kh
	fn = aw
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fn
	if fn == 0 {
		c = j
		goto b
	}
	ki = fn
hW:
	uZ = *(*int32)(unsafe.Add(a, uint32(ki+4)))
	Th = int32(*(*uint8)(unsafe.Add(a, uint32(uZ+87))))
	if Th&2 != 0 {
		goto h0
	}
	Ti = *(*int32)(unsafe.Add(a, _consts[0]))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ+12)))
	u1 = Fn12692(m, u0, 46)
	a = m.M
	if u1 != 0 {
		goto h1
	}
	u2 = u0
h2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u2
	Tj = Fn4103(m, Ti, 16854657, b+128)
	a = m.M
	goto a
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	uN = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < uN {
		goto o
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = uO
	if uO != 0 {
		goto o
	}
	Fn2144(m, fk)
	a = m.M
	goto o
hO:
	if kd == 0 {
		goto o
	}
	fk = kd
	goto cL
hR:
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b2+8+fj))) = Ta
	uM = uF + -1
	if uM != 0 {
		uE = kg
		fj = fj + 4
		uF = uM
		goto hP
	}
	fk = kg
	goto cL
h3:
	fn = uR
	goto hZ
hX:
	uS = Fn4220(m, 20187664)
	a = m.M
	if uS == 0 {
		goto h3
	}
	aw = uS
	goto hY
h0:
	ax = *(*int32)(unsafe.Add(a, uint32(ki+8)))
	if uint32(ax) < 1073741825 {
		goto h4
	}
	Tk = Fn4137(m)
	a = m.M
	b5 = 0
aL:
	if b5 == 0 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ax < 1 {
		goto h5
	}
	u3 = kl
	fo = 0
	u4 = ax
h6:
	Tn = *(*int32)(unsafe.Add(a, uint32(u3+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(Tn+fo)))
	u5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < u5 {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = u5 + 1
h7:
	u6 = 0
	km = m.G0
	u7 = *(*int32)(unsafe.Add(a, _consts[1]))
	u8 = *(*int32)(unsafe.Add(a, uint32(u7+788)))
	if uint32(u8) <= uint32(km) {
		kn = u6
		goto cM
	}
	if uint32(km) < uint32(u8+-16384) {
		kn = u6
		goto cM
	}
	To = Fn3723(m, u7, 16932749)
	a = m.M
	kn = base.B2i32(To != 0)
cM:
	m.G0 = km
	if kn != 0 {
		goto a
	}
	Tp = Fn3582(m, l0, b6, b+664, l3)
	a = m.M
	u9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < u9 {
		goto cN
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = va
	if va != 0 {
		goto cN
	}
	Fn2144(m, b6)
	a = m.M
cN:
	if Tp != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Tq = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	if ax == Tq {
		goto h8
	}
	Tr = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Tr, 16885099)
	a = m.M
	goto a
h1:
	u2 = u1 + 1
	goto h2
h4:
	if ax != 0 {
		goto h9
	}
	kj = 0
ia:
	if !(uint32(kj) < 4294967284) {
		Tl = Fn4137(m)
		a = m.M
		b5 = 0
		goto aL
	}
	kk = kj + 12
	b4 = Fn4698(m, l3, kk)
	a = m.M
	if b4 != 0 {
		goto ib
	}
	Tm = Fn4137(m)
	a = m.M
	b5 = 0
	goto aL
h9:
	kj = ax<<2 + -4
	goto ia
ib:
	if kk == 0 {
		goto ic
	}
	base.MemoryFill(m, b4, int32(0), kk)
ic:
	*(*int32)(unsafe.Add(a, uint32(b4+4))) = b4 + 8
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax
	b5 = b4
	goto aL
p:
	Tt = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	Tu = Fn2158(m, l1, Tt, b+684)
	a = m.M
	if Tu < 0 {
		c = j
		goto b
	}
	ve = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ve != 0 {
		kq = ve
		goto id
	}
	vf = 0
	vg = 0
	fq = *(*int32)(unsafe.Add(a, _consts[5]))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[6])))
	if fr == vg {
		goto ie
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[6]))) = Tv
	Tw = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[7]))) = Tw + -1
	Fn2197(m, fr)
	a = m.M
	ay = fr
ig:
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = 0
	vi = *(*int32)(unsafe.Add(a, _consts[5]))
	vj = *(*int32)(unsafe.Add(a, uint32(vi+3836)))
	vk = vj + 4
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	kp = ay + -8
	*(*int32)(unsafe.Add(a, uint32(vl))) = kp
	vm = ay + -4
	Tx = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vl | Tx&3
	*(*int32)(unsafe.Add(a, uint32(ay+16))) = vf
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = vf
	vn = vi + 3824
	Ty = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = Ty + 1
	*(*int32)(unsafe.Add(a, uint32(kp))) = vj
	*(*int32)(unsafe.Add(a, uint32(vk))) = kp
	fs = ay
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fs
	if fs == 0 {
		c = j
		goto b
	}
	kq = fs
id:
	vo = *(*int32)(unsafe.Add(a, uint32(kq+4)))
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(vo+87))))
	if Tz&2 != 0 {
		goto ii
	}
	TA = *(*int32)(unsafe.Add(a, _consts[0]))
	vp = *(*int32)(unsafe.Add(a, uint32(vo+12)))
	vq = Fn12692(m, vp, 46)
	a = m.M
	if vq != 0 {
		goto ij
	}
	vr = vp
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vr
	TB = Fn4103(m, TA, 16851725, b+144)
	a = m.M
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	vc = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < vc {
		goto p
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = vd
	if vd != 0 {
		goto p
	}
	Fn2144(m, fp)
	a = m.M
	goto p
h5:
	if kl == 0 {
		goto p
	}
	fp = kl
	goto cO
h8:
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b5+8+fo))) = Ts
	vb = u4 + -1
	if vb != 0 {
		u3 = ko
		fo = fo + 4
		u4 = vb
		goto h6
	}
	fp = ko
	goto cO
il:
	fs = vg
	goto ih
ie:
	vh = Fn4220(m, 20187664)
	a = m.M
	if vh == 0 {
		goto il
	}
	ay = vh
	goto ig
ii:
	az = *(*int32)(unsafe.Add(a, uint32(kq+8)))
	if uint32(az) < 1073741825 {
		goto im
	}
	TC = Fn4137(m)
	a = m.M
	b8 = 0
aM:
	if b8 == 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if az < 1 {
		goto in
	}
	vs = kt
	ft = 0
	vt = az
io:
	TF = *(*int32)(unsafe.Add(a, uint32(vs+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(TF+ft)))
	vu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vu {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = vu + 1
ip:
	vv = 0
	ku = m.G0
	vw = *(*int32)(unsafe.Add(a, _consts[1]))
	vx = *(*int32)(unsafe.Add(a, uint32(vw+788)))
	if uint32(vx) <= uint32(ku) {
		kv = vv
		goto cP
	}
	if uint32(ku) < uint32(vx+-16384) {
		kv = vv
		goto cP
	}
	TG = Fn3723(m, vw, 16932749)
	a = m.M
	kv = base.B2i32(TG != 0)
cP:
	m.G0 = ku
	if kv != 0 {
		goto a
	}
	TH = Fn3543(m, l0, b9, b+664, l3)
	a = m.M
	vy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vy {
		goto cQ
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vz
	if vz != 0 {
		goto cQ
	}
	Fn2144(m, b9)
	a = m.M
cQ:
	if TH != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+684))
	TI = *(*int32)(unsafe.Add(a, uint32(kw+8)))
	if az == TI {
		goto iq
	}
	TJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, TJ, 16882113)
	a = m.M
	goto a
ij:
	vr = vq + 1
	goto ik
im:
	if az != 0 {
		goto ir
	}
	kr = 0
is:
	if !(uint32(kr) < 4294967284) {
		TD = Fn4137(m)
		a = m.M
		b8 = 0
		goto aM
	}
	ks = kr + 12
	b7 = Fn4698(m, l3, ks)
	a = m.M
	if b7 != 0 {
		goto it
	}
	TE = Fn4137(m)
	a = m.M
	b8 = 0
	goto aM
ir:
	kr = az<<2 + -4
	goto is
it:
	if ks == 0 {
		goto iu
	}
	base.MemoryFill(m, b7, int32(0), ks)
iu:
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = b7 + 8
	*(*int32)(unsafe.Add(a, uint32(b7))) = az
	b8 = b7
	goto aM
q:
	TL = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	TM = Fn2158(m, l1, TL, b+684)
	a = m.M
	if TM < 0 {
		c = j
		goto b
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if vD != 0 {
		ky = vD
		goto iv
	}
	vE = 0
	vF = 0
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[6])))
	if fw == vF {
		goto iw
	}
	TN = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[6]))) = TN
	TO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[7]))) = TO + -1
	Fn2197(m, fw)
	a = m.M
	aA = fw
ix:
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = 0
	vH = *(*int32)(unsafe.Add(a, _consts[5]))
	vI = *(*int32)(unsafe.Add(a, uint32(vH+3836)))
	vJ = vI + 4
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	kx = aA + -8
	*(*int32)(unsafe.Add(a, uint32(vK))) = kx
	vL = aA + -4
	TP = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vK | TP&3
	*(*int32)(unsafe.Add(a, uint32(aA+16))) = vE
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = vE
	vM = vH + 3824
	TQ = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = TQ + 1
	*(*int32)(unsafe.Add(a, uint32(kx))) = vI
	*(*int32)(unsafe.Add(a, uint32(vJ))) = kx
	fx = aA
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fx
	if fx == 0 {
		c = j
		goto b
	}
	ky = fx
iv:
	vN = *(*int32)(unsafe.Add(a, uint32(ky+4)))
	TR = int32(*(*uint8)(unsafe.Add(a, uint32(vN+87))))
	if TR&2 != 0 {
		goto iz
	}
	TS = *(*int32)(unsafe.Add(a, _consts[0]))
	vO = *(*int32)(unsafe.Add(a, uint32(vN+12)))
	vP = Fn12692(m, vO, 46)
	a = m.M
	if vP != 0 {
		goto iA
	}
	vQ = vO
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = vQ
	TT = Fn4103(m, TS, 16852084, b+160)
	a = m.M
	goto a
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	vB = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < vB {
		goto q
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = vC
	if vC != 0 {
		goto q
	}
	Fn2144(m, fu)
	a = m.M
	goto q
in:
	if kt == 0 {
		goto q
	}
	fu = kt
	goto cR
iq:
	TK = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b8+8+ft))) = TK
	vA = vt + -1
	if vA != 0 {
		vs = kw
		ft = ft + 4
		vt = vA
		goto io
	}
	fu = kw
	goto cR
iC:
	fx = vF
	goto iy
iw:
	vG = Fn4220(m, 20187664)
	a = m.M
	if vG == 0 {
		goto iC
	}
	aA = vG
	goto ix
iz:
	aB = *(*int32)(unsafe.Add(a, uint32(ky+8)))
	if uint32(aB) < 1073741825 {
		goto iD
	}
	TU = Fn4137(m)
	a = m.M
	cb = 0
aN:
	if cb == 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aB < 1 {
		goto iE
	}
	vR = kB
	fy = 0
	vS = aB
iF:
	TX = *(*int32)(unsafe.Add(a, uint32(vR+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(TX+fy)))
	vT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vT {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = vT + 1
iG:
	vU = 0
	kC = m.G0
	vV = *(*int32)(unsafe.Add(a, _consts[1]))
	vW = *(*int32)(unsafe.Add(a, uint32(vV+788)))
	if uint32(vW) <= uint32(kC) {
		kD = vU
		goto cS
	}
	if uint32(kC) < uint32(vW+-16384) {
		kD = vU
		goto cS
	}
	TY = Fn3723(m, vV, 16932749)
	a = m.M
	kD = base.B2i32(TY != 0)
cS:
	m.G0 = kC
	if kD != 0 {
		goto a
	}
	TZ = Fn3546(m, l0, cc, b+664, l3)
	a = m.M
	vX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vX {
		goto cT
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = vY
	if vY != 0 {
		goto cT
	}
	Fn2144(m, cc)
	a = m.M
cT:
	if TZ != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+684))
	T0 = *(*int32)(unsafe.Add(a, uint32(kE+8)))
	if aB == T0 {
		goto iH
	}
	T1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, T1, 16882479)
	a = m.M
	goto a
iA:
	vQ = vP + 1
	goto iB
iD:
	if aB != 0 {
		goto iI
	}
	kz = 0
iJ:
	if !(uint32(kz) < 4294967284) {
		TV = Fn4137(m)
		a = m.M
		cb = 0
		goto aN
	}
	kA = kz + 12
	ca = Fn4698(m, l3, kA)
	a = m.M
	if ca != 0 {
		goto iK
	}
	TW = Fn4137(m)
	a = m.M
	cb = 0
	goto aN
iI:
	kz = aB<<2 + -4
	goto iJ
iK:
	if kA == 0 {
		goto iL
	}
	base.MemoryFill(m, ca, int32(0), kA)
iL:
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = ca + 8
	*(*int32)(unsafe.Add(a, uint32(ca))) = aB
	cb = ca
	goto aN
r:
	T3 = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	T4 = Fn2158(m, l1, T3, b+684)
	a = m.M
	if T4 < 0 {
		c = j
		goto b
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if v2 != 0 {
		kG = v2
		goto iM
	}
	v3 = 0
	v4 = 0
	fA = *(*int32)(unsafe.Add(a, _consts[5]))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[6])))
	if fB == v4 {
		goto iN
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[6]))) = T5
	T6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[7]))) = T6 + -1
	Fn2197(m, fB)
	a = m.M
	aC = fB
iO:
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = 0
	v6 = *(*int32)(unsafe.Add(a, _consts[5]))
	v7 = *(*int32)(unsafe.Add(a, uint32(v6+3836)))
	v8 = v7 + 4
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	kF = aC + -8
	*(*int32)(unsafe.Add(a, uint32(v9))) = kF
	wa = aC + -4
	T7 = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = v9 | T7&3
	*(*int32)(unsafe.Add(a, uint32(aC+16))) = v3
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = v3
	wb = v6 + 3824
	T8 = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = T8 + 1
	*(*int32)(unsafe.Add(a, uint32(kF))) = v7
	*(*int32)(unsafe.Add(a, uint32(v8))) = kF
	fC = aC
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fC
	if fC == 0 {
		c = j
		goto b
	}
	kG = fC
iM:
	wc = *(*int32)(unsafe.Add(a, uint32(kG+4)))
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(wc+87))))
	if T9&2 != 0 {
		goto iQ
	}
	Ua = *(*int32)(unsafe.Add(a, _consts[0]))
	wd = *(*int32)(unsafe.Add(a, uint32(wc+12)))
	we = Fn12692(m, wd, 46)
	a = m.M
	if we != 0 {
		goto iR
	}
	wf = wd
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = wf
	Ub = Fn4103(m, Ua, 16853578, b+176)
	a = m.M
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	v0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < v0 {
		goto r
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = v1
	if v1 != 0 {
		goto r
	}
	Fn2144(m, fz)
	a = m.M
	goto r
iE:
	if kB == 0 {
		goto r
	}
	fz = kB
	goto cU
iH:
	T2 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(cb+8+fy))) = T2
	vZ = vS + -1
	if vZ != 0 {
		vR = kE
		fy = fy + 4
		vS = vZ
		goto iF
	}
	fz = kE
	goto cU
iT:
	fC = v4
	goto iP
iN:
	v5 = Fn4220(m, 20187664)
	a = m.M
	if v5 == 0 {
		goto iT
	}
	aC = v5
	goto iO
iQ:
	aD = *(*int32)(unsafe.Add(a, uint32(kG+8)))
	if uint32(aD) < 1073741825 {
		goto iU
	}
	Uc = Fn4137(m)
	a = m.M
	ce = 0
aO:
	if ce == 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aD < 1 {
		goto iV
	}
	wg = kJ
	fD = 0
	wh = aD
iW:
	Uf = *(*int32)(unsafe.Add(a, uint32(wg+12)))
	cf = *(*int32)(unsafe.Add(a, uint32(Uf+fD)))
	wi = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < wi {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = wi + 1
iX:
	wj = 0
	kK = m.G0
	wk = *(*int32)(unsafe.Add(a, _consts[1]))
	wl = *(*int32)(unsafe.Add(a, uint32(wk+788)))
	if uint32(wl) <= uint32(kK) {
		kL = wj
		goto cV
	}
	if uint32(kK) < uint32(wl+-16384) {
		kL = wj
		goto cV
	}
	Ug = Fn3723(m, wk, 16932749)
	a = m.M
	kL = base.B2i32(Ug != 0)
cV:
	m.G0 = kK
	if kL != 0 {
		goto a
	}
	Uh = Fn3581(m, l0, cf, b+664, l3)
	a = m.M
	wm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < wm {
		goto cW
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = wn
	if wn != 0 {
		goto cW
	}
	Fn2144(m, cf)
	a = m.M
cW:
	if Uh != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Ui = *(*int32)(unsafe.Add(a, uint32(kM+8)))
	if aD == Ui {
		goto iY
	}
	Uj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Uj, 16884000)
	a = m.M
	goto a
iR:
	wf = we + 1
	goto iS
iU:
	if aD != 0 {
		goto iZ
	}
	kH = 0
i0:
	if !(uint32(kH) < 4294967284) {
		Ud = Fn4137(m)
		a = m.M
		ce = 0
		goto aO
	}
	kI = kH + 12
	cd = Fn4698(m, l3, kI)
	a = m.M
	if cd != 0 {
		goto i1
	}
	Ue = Fn4137(m)
	a = m.M
	ce = 0
	goto aO
iZ:
	kH = aD<<2 + -4
	goto i0
i1:
	if kI == 0 {
		goto i2
	}
	base.MemoryFill(m, cd, int32(0), kI)
i2:
	*(*int32)(unsafe.Add(a, uint32(cd+4))) = cd + 8
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD
	ce = cd
	goto aO
s:
	wr = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Ul = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Um = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Un = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if wr != 0 {
		goto i3
	}
	Uo = 0
	Up = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Up, 16906157)
	a = m.M
	fF = Uo
cX:
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF
	if fF != 0 {
		c = 0
		goto b
	}
	goto a
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	wp = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < wp {
		goto s
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = wq
	if wq != 0 {
		goto s
	}
	Fn2144(m, fE)
	a = m.M
	goto s
iV:
	if kJ == 0 {
		goto s
	}
	fE = kJ
	goto cY
iY:
	Uk = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(ce+8+fD))) = Uk
	wo = wh + -1
	if wo != 0 {
		wg = kM
		fD = fD + 4
		wh = wo
		goto iW
	}
	fE = kM
	goto cY
i3:
	g = Fn4698(m, l3, 48)
	a = m.M
	if g == 0 {
		fF = 0
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	*(*int32)(unsafe.Add(a, uint32(g+44))) = Un
	*(*int32)(unsafe.Add(a, uint32(g+40))) = Um
	*(*int32)(unsafe.Add(a, uint32(g+36))) = Ul
	*(*int32)(unsafe.Add(a, uint32(g+32))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = ce
	*(*int32)(unsafe.Add(a, uint32(g+20))) = cb
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b8
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b5
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b2
	*(*int32)(unsafe.Add(a, uint32(g+4))) = wr
	fF = g
	goto cX
hC:
	UF = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	UG = *(*int32)(unsafe.Add(a, _consts[1]))
	wM = Fn586(m, UG, l1, UF)
	a = m.M
	switch wM + 1 {
	case 0:
		c = wM
		goto b
	case 1:
		goto i4
	default:
	}
	UH = *(*int32)(unsafe.Add(a, uint32(l0+944)))
	UI = Fn2158(m, l1, UH, b+684)
	a = m.M
	if 0 <= UI {
		goto i5
	}
	c = -1
	goto b
hD:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if cg == 0 {
		goto i6
	}
	if cg != 20198636 {
		goto i7
	}
i6:
	if cg == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	wt = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < wt {
		goto aP
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = wu
	if wu != 0 {
		goto aP
	}
	Fn2144(m, cg)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
t:
	Ux = *(*int32)(unsafe.Add(a, uint32(b)+672))
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Uz = *(*int32)(unsafe.Add(a, uint32(b)+680))
	UA = *(*int32)(unsafe.Add(a, uint32(b)+668))
	wA = 48
	wB = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(l3+wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(d0+wB)))
	wD = wC + wA
	UB = *(*int32)(unsafe.Add(a, uint32(d0)))
	if uint32(UB) < uint32(wD) {
		goto i8
	}
	UC = *(*int32)(unsafe.Add(a, uint32(d0+12)))
	wF = d0
	wG = wC
	wH = wD
	wI = UC
i9:
	*(*int32)(unsafe.Add(a, uint32(wF+4))) = wH
	wJ = wI + wG
	if wJ != 0 {
		goto ja
	}
jb:
	UD = Fn4137(m)
	a = m.M
	F = UD
jc:
	if F == 0 {
		goto jd
	}
	wL = 4
	*(*int32)(unsafe.Add(a, uint32(F+wL))) = UA
	*(*int32)(unsafe.Add(a, uint32(F))) = wL
	*(*int32)(unsafe.Add(a, uint32(F+44))) = Ux
	*(*int32)(unsafe.Add(a, uint32(F+40))) = Uy
	*(*int32)(unsafe.Add(a, uint32(F+36))) = Uz
	*(*int32)(unsafe.Add(a, uint32(F+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	c = 0
	goto b
i7:
	wv = 0
	kN = m.G0
	ww = *(*int32)(unsafe.Add(a, _consts[1]))
	wx = *(*int32)(unsafe.Add(a, uint32(ww+788)))
	if uint32(wx) <= uint32(kN) {
		kO = wv
		goto cZ
	}
	if uint32(kN) < uint32(wx+-16384) {
		kO = wv
		goto cZ
	}
	Uu = Fn3723(m, ww, 16932028)
	a = m.M
	kO = base.B2i32(Uu != 0)
cZ:
	m.G0 = kN
	if kO != 0 {
		goto a
	}
	Uv = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Uw = Fn3546(m, l0, Uv, b+668, l3)
	a = m.M
	if Uw != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if fG == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < wy {
		goto t
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = wz
	if wz != 0 {
		goto t
	}
	Fn2144(m, fG)
	a = m.M
	goto t
jd:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
ja:
	UE = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	wK = *(*int32)(unsafe.Add(a, uint32(UE+8)))
	if wK == 0 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = wK
je:
	F = wJ
	goto jc
i8:
	E = Fn2362(m, 8208)
	a = m.M
	if E == 0 {
		goto jb
	}
	wE = 8
	*(*int32)(unsafe.Add(a, uint32(E+wE))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 8192
	kP = E + 16
	*(*int32)(unsafe.Add(a, uint32(E+12))) = kP
	*(*int32)(unsafe.Add(a, uint32(d0+wE))) = E
	kQ = (E+23)&-8 - kP
	*(*int32)(unsafe.Add(a, uint32(E+4))) = kQ
	wF = E
	wG = kQ
	wH = kQ + wA
	wI = kP
	goto i9
i4:
	U6 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	U7 = *(*int32)(unsafe.Add(a, _consts[1]))
	xn = Fn586(m, U7, l1, U6)
	a = m.M
	switch xn + 1 {
	case 0:
		c = xn
		goto b
	case 1:
		goto jf
	default:
	}
	d2 = -1
	U8 = *(*int32)(unsafe.Add(a, uint32(l0+944)))
	U9 = Fn2158(m, l1, U8, b+684)
	a = m.M
	if U9 < 0 {
		c = d2
		goto b
	}
	xo = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if xo != 0 {
		k2 = xo
		goto jg
	}
	xp = 0
	xq = 0
	fM = *(*int32)(unsafe.Add(a, _consts[5]))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[6])))
	if fN == xq {
		goto jh
	}
	Va = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[6]))) = Va
	Vb = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[7]))) = Vb + -1
	Fn2197(m, fN)
	a = m.M
	aG = fN
ji:
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = 0
	xs = *(*int32)(unsafe.Add(a, _consts[5]))
	xt = *(*int32)(unsafe.Add(a, uint32(xs+3836)))
	xu = xt + 4
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	k1 = aG + -8
	*(*int32)(unsafe.Add(a, uint32(xv))) = k1
	xw = aG + -4
	Vc = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xv | Vc&3
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = xp
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = xp
	xx = xs + 3824
	Vd = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = Vd + 1
	*(*int32)(unsafe.Add(a, uint32(k1))) = xt
	*(*int32)(unsafe.Add(a, uint32(xu))) = k1
	fO = aG
jj:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fO
	if fO == 0 {
		c = d2
		goto b
	}
	k2 = fO
jg:
	xy = *(*int32)(unsafe.Add(a, uint32(k2+4)))
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(xy+87))))
	if Ve&2 != 0 {
		goto jk
	}
	Vf = *(*int32)(unsafe.Add(a, _consts[0]))
	xz = *(*int32)(unsafe.Add(a, uint32(xy+12)))
	xA = Fn12692(m, xz, 46)
	a = m.M
	if xA != 0 {
		goto jl
	}
	xB = xz
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = xB
	Vg = Fn4103(m, Vf, 16852572, b+208)
	a = m.M
	goto a
i5:
	wN = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if wN != 0 {
		kS = wN
		goto jn
	}
	wO = 0
	wP = 0
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[6])))
	if fI == wP {
		goto jo
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[6]))) = UJ
	UK = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[7]))) = UK + -1
	Fn2197(m, fI)
	a = m.M
	aE = fI
jp:
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = 0
	wR = *(*int32)(unsafe.Add(a, _consts[5]))
	wS = *(*int32)(unsafe.Add(a, uint32(wR+3836)))
	wT = wS + 4
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	kR = aE + -8
	*(*int32)(unsafe.Add(a, uint32(wU))) = kR
	wV = aE + -4
	UL = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wU | UL&3
	*(*int32)(unsafe.Add(a, uint32(aE+16))) = wO
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = wO
	wW = wR + 3824
	UM = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = UM + 1
	*(*int32)(unsafe.Add(a, uint32(kR))) = wS
	*(*int32)(unsafe.Add(a, uint32(wT))) = kR
	fJ = aE
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fJ
	if fJ == 0 {
		c = -1
		goto b
	}
	kS = fJ
jn:
	wX = *(*int32)(unsafe.Add(a, uint32(kS+4)))
	UN = int32(*(*uint8)(unsafe.Add(a, uint32(wX+87))))
	if UN&2 != 0 {
		goto jr
	}
	UO = *(*int32)(unsafe.Add(a, _consts[0]))
	wY = *(*int32)(unsafe.Add(a, uint32(wX+12)))
	wZ = Fn12692(m, wY, 46)
	a = m.M
	if wZ != 0 {
		goto js
	}
	w0 = wY
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = w0
	UP = Fn4103(m, UO, 16852624, b+192)
	a = m.M
	goto a
ju:
	fJ = wP
	goto jq
jo:
	wQ = Fn4220(m, 20187664)
	a = m.M
	if wQ == 0 {
		goto ju
	}
	aE = wQ
	goto jp
jr:
	aF = *(*int32)(unsafe.Add(a, uint32(kS+8)))
	if uint32(aF) < 1073741825 {
		goto jv
	}
	UQ = Fn4137(m)
	a = m.M
	ci = 0
aQ:
	if ci == 0 {
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aF < 1 {
		goto jw
	}
	w1 = kV
	fK = 0
	w2 = aF
jx:
	UT = *(*int32)(unsafe.Add(a, uint32(w1+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(UT+fK)))
	w3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < w3 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = w3 + 1
jy:
	w4 = 0
	kW = m.G0
	w5 = *(*int32)(unsafe.Add(a, _consts[1]))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5+788)))
	if uint32(w6) <= uint32(kW) {
		kX = w4
		goto c0
	}
	if uint32(kW) < uint32(w6+-16384) {
		kX = w4
		goto c0
	}
	UU = Fn3723(m, w5, 16933038)
	a = m.M
	kX = base.B2i32(UU != 0)
c0:
	m.G0 = kW
	if kX != 0 {
		goto a
	}
	UV = Fn3546(m, l0, cj, b+668, l3)
	a = m.M
	w7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < w7 {
		goto c1
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = w8
	if w8 != 0 {
		goto c1
	}
	Fn2144(m, cj)
	a = m.M
c1:
	if UV != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+684))
	UW = *(*int32)(unsafe.Add(a, uint32(kY+8)))
	if aF == UW {
		goto jz
	}
	UX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, UX, 16883029)
	a = m.M
	goto a
js:
	w0 = wZ + 1
	goto jt
jv:
	if aF != 0 {
		goto jA
	}
	kT = 0
jB:
	if !(uint32(kT) < 4294967284) {
		UR = Fn4137(m)
		a = m.M
		ci = 0
		goto aQ
	}
	kU = kT + 12
	ch = Fn4698(m, l3, kU)
	a = m.M
	if ch != 0 {
		goto jC
	}
	US = Fn4137(m)
	a = m.M
	ci = 0
	goto aQ
jA:
	kT = aF<<2 + -4
	goto jB
jC:
	if kU == 0 {
		goto jD
	}
	base.MemoryFill(m, ch, int32(0), kU)
jD:
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = ch + 8
	*(*int32)(unsafe.Add(a, uint32(ch))) = aF
	ci = ch
	goto aQ
u:
	UZ = *(*int32)(unsafe.Add(a, uint32(b)+672))
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	U1 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	xc = 48
	xd = 4
	d1 = *(*int32)(unsafe.Add(a, uint32(l3+xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(d1+xd)))
	xf = xe + xc
	U2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if uint32(U2) < uint32(xf) {
		goto jE
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(d1+12)))
	xh = d1
	xi = xe
	xj = xf
	xk = U3
jF:
	*(*int32)(unsafe.Add(a, uint32(xh+4))) = xj
	xl = xk + xi
	if xl != 0 {
		goto jG
	}
jH:
	U4 = Fn4137(m)
	a = m.M
	H = U4
jI:
	if H == 0 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = ci
	*(*int32)(unsafe.Add(a, uint32(H))) = 5
	*(*int32)(unsafe.Add(a, uint32(H+44))) = UZ
	*(*int32)(unsafe.Add(a, uint32(H+40))) = U0
	*(*int32)(unsafe.Add(a, uint32(H+36))) = U1
	*(*int32)(unsafe.Add(a, uint32(H+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	c = 0
	goto b
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	xa = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < xa {
		goto u
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = xb
	if xb != 0 {
		goto u
	}
	Fn2144(m, fL)
	a = m.M
	goto u
jw:
	if kV == 0 {
		goto u
	}
	fL = kV
	goto c2
jz:
	UY = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(ci+8+fK))) = UY
	w9 = w2 + -1
	if w9 != 0 {
		w1 = kY
		fK = fK + 4
		w2 = w9
		goto jx
	}
	fL = kY
	goto c2
jJ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
jG:
	U5 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	xm = *(*int32)(unsafe.Add(a, uint32(U5+8)))
	if xm == 0 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = xm
jK:
	H = xl
	goto jI
jE:
	G = Fn2362(m, 8208)
	a = m.M
	if G == 0 {
		goto jH
	}
	xg = 8
	*(*int32)(unsafe.Add(a, uint32(G+xg))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = 8192
	kZ = G + 16
	*(*int32)(unsafe.Add(a, uint32(G+12))) = kZ
	*(*int32)(unsafe.Add(a, uint32(d1+xg))) = G
	k0 = (G+23)&-8 - kZ
	*(*int32)(unsafe.Add(a, uint32(G+4))) = k0
	xh = G
	xi = k0
	xj = k0 + xc
	xk = kZ
	goto jF
jf:
	VI = *(*int32)(unsafe.Add(a, uint32(l0+512)))
	VJ = *(*int32)(unsafe.Add(a, _consts[1]))
	x3 = Fn586(m, VJ, l1, VI)
	a = m.M
	switch x3 + 1 {
	case 0:
		c = x3
		goto b
	case 1:
		goto jL
	default:
	}
	d3 = -1
	VK = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	VL = Fn2158(m, l1, VK, b+684)
	a = m.M
	if VL < 0 {
		c = d3
		goto b
	}
	VM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if VM != 0 {
		goto jM
	}
	OJ = 16847575
	goto b4
jN:
	fO = xq
	goto jj
jh:
	xr = Fn4220(m, 20187664)
	a = m.M
	if xr == 0 {
		goto jN
	}
	aG = xr
	goto ji
jk:
	aH = *(*int32)(unsafe.Add(a, uint32(k2+8)))
	if uint32(aH) < 1073741825 {
		goto jO
	}
	Vh = Fn4137(m)
	a = m.M
	cl = 0
aR:
	if cl == 0 {
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aH < 1 {
		goto jP
	}
	xC = k5
	fP = 0
	xD = aH
jQ:
	Vk = *(*int32)(unsafe.Add(a, uint32(xC+12)))
	cm = *(*int32)(unsafe.Add(a, uint32(Vk+fP)))
	xE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < xE {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = xE + 1
jR:
	xF = 0
	k6 = m.G0
	xG = *(*int32)(unsafe.Add(a, _consts[1]))
	xH = *(*int32)(unsafe.Add(a, uint32(xG+788)))
	if uint32(xH) <= uint32(k6) {
		k7 = xF
		goto c3
	}
	if uint32(k6) < uint32(xH+-16384) {
		k7 = xF
		goto c3
	}
	Vl = Fn3723(m, xG, 16932317)
	a = m.M
	k7 = base.B2i32(Vl != 0)
c3:
	m.G0 = k6
	if k7 != 0 {
		goto a
	}
	Vm = Fn3546(m, l0, cm, b+660, l3)
	a = m.M
	xI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < xI {
		goto c4
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = xJ
	if xJ != 0 {
		goto c4
	}
	Fn2144(m, cm)
	a = m.M
c4:
	if Vm != 0 {
		goto a
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Vn = *(*int32)(unsafe.Add(a, uint32(k8+8)))
	if aH == Vn {
		goto jS
	}
	Vo = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Vo, 16882976)
	a = m.M
	goto a
jl:
	xB = xA + 1
	goto jm
jO:
	if aH != 0 {
		goto jT
	}
	k3 = 0
jU:
	if !(uint32(k3) < 4294967284) {
		Vi = Fn4137(m)
		a = m.M
		cl = 0
		goto aR
	}
	k4 = k3 + 12
	ck = Fn4698(m, l3, k4)
	a = m.M
	if ck != 0 {
		goto jV
	}
	Vj = Fn4137(m)
	a = m.M
	cl = 0
	goto aR
jT:
	k3 = aH<<2 + -4
	goto jU
jV:
	if k4 == 0 {
		goto jW
	}
	base.MemoryFill(m, ck, int32(0), k4)
jW:
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = ck + 8
	*(*int32)(unsafe.Add(a, uint32(ck))) = aH
	cl = ck
	goto aR
v:
	Vq = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	Vr = Fn2158(m, l1, Vq, b+684)
	a = m.M
	if Vr < 0 {
		c = d2
		goto b
	}
	Vs = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Vs != 0 {
		goto jX
	}
	Vt = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Vt, 16889276)
	a = m.M
	c = d2
	goto b
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	xL = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < xL {
		goto v
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = xM
	if xM != 0 {
		goto v
	}
	Fn2144(m, fQ)
	a = m.M
	goto v
jP:
	if k5 == 0 {
		goto v
	}
	fQ = k5
	goto c5
jS:
	Vp = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*int32)(unsafe.Add(a, uint32(cl+8+fP))) = Vp
	xK = xD + -1
	if xK != 0 {
		xC = k8
		fP = fP + 4
		xD = xK
		goto jQ
	}
	fQ = k8
	goto c5
jX:
	xN = 0
	k9 = m.G0
	xO = *(*int32)(unsafe.Add(a, _consts[1]))
	xP = *(*int32)(unsafe.Add(a, uint32(xO+788)))
	if uint32(xP) <= uint32(k9) {
		la = xN
		goto c6
	}
	if uint32(k9) < uint32(xP+-16384) {
		la = xN
		goto c6
	}
	Vu = Fn3723(m, xO, 16932317)
	a = m.M
	la = base.B2i32(Vu != 0)
c6:
	m.G0 = k9
	if la != 0 {
		goto a
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Vw = Fn3546(m, l0, Vv, b+668, l3)
	a = m.M
	if Vw != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if fR == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	xQ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < xQ {
		goto aS
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = xR
	if xR != 0 {
		goto aS
	}
	Fn2144(m, fR)
	a = m.M
aS:
	Vx = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	Vy = Fn2158(m, l1, Vx, b+684)
	a = m.M
	if Vy < 0 {
		c = d2
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if cn == 0 {
		goto jY
	}
	if cn != 20198636 {
		goto jZ
	}
jY:
	if cn == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	xS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < xS {
		goto aT
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = xT
	if xT != 0 {
		goto aT
	}
	Fn2144(m, cn)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
w:
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	VC = *(*int32)(unsafe.Add(a, uint32(b)+664))
	VD = *(*int32)(unsafe.Add(a, uint32(b)+680))
	VE = *(*int32)(unsafe.Add(a, uint32(b)+676))
	VF = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if x2 != 0 {
		goto j0
	}
	VG = 0
	VH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, VH, 16889239)
	a = m.M
	fU = VG
c7:
	*(*int32)(unsafe.Add(a, uint32(l2))) = fU
	if fU != 0 {
		c = 0
		goto b
	}
	goto a
jZ:
	xU = 0
	lb = m.G0
	xV = *(*int32)(unsafe.Add(a, _consts[1]))
	xW = *(*int32)(unsafe.Add(a, uint32(xV+788)))
	if uint32(xW) <= uint32(lb) {
		lc = xU
		goto c8
	}
	if uint32(lb) < uint32(xW+-16384) {
		lc = xU
		goto c8
	}
	Vz = Fn3723(m, xV, 16932317)
	a = m.M
	lc = base.B2i32(Vz != 0)
c8:
	m.G0 = lb
	if lc != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ld = b + 664
	xX = *(*int32)(unsafe.Add(a, uint32(co+4)))
	if xX == 20225472 {
		goto c9
	}
	if xX == 20154224 {
		goto c9
	}
	VA = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, VA, 16859693)
	a = m.M
	fS = -1
aU:
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if fT == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	x0 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < x0 {
		goto w
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = x1
	if x1 != 0 {
		goto w
	}
	Fn2144(m, fT)
	a = m.M
	goto w
c9:
	if co == 20198636 {
		xY = 0
		*(*int32)(unsafe.Add(a, uint32(ld))) = xY
		fS = xY
		goto aU
	}
	VB = Fn4699(m, l3, co)
	a = m.M
	if !(0 <= VB) {
		*(*int32)(unsafe.Add(a, uint32(ld))) = 0
		fS = -1
		goto aU
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < xZ {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = xZ + 1
j1:
	*(*int32)(unsafe.Add(a, uint32(ld))) = co
	fS = 0
	goto aU
j0:
	x = Fn4698(m, l3, 48)
	a = m.M
	if x == 0 {
		fU = 0
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 6
	*(*int32)(unsafe.Add(a, uint32(x+44))) = VF
	*(*int32)(unsafe.Add(a, uint32(x+40))) = VE
	*(*int32)(unsafe.Add(a, uint32(x+36))) = VD
	*(*int32)(unsafe.Add(a, uint32(x+32))) = d
	*(*int32)(unsafe.Add(a, uint32(x+12))) = VC
	*(*int32)(unsafe.Add(a, uint32(x+8))) = x2
	*(*int32)(unsafe.Add(a, uint32(x+4))) = cl
	fU = x
	goto c7
jL:
	Wl = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	Wm = *(*int32)(unsafe.Add(a, _consts[1]))
	yF = Fn586(m, Wm, l1, Wl)
	a = m.M
	switch yF + 1 {
	case 0:
		c = yF
		goto b
	case 1:
		goto j2
	default:
	}
	f2 = -1
	Wn = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	Wo = Fn2158(m, l1, Wn, b+684)
	a = m.M
	if Wo < 0 {
		c = f2
		goto b
	}
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Wp != 0 {
		goto j3
	}
	qd = 16889103
	goto ai
jM:
	x4 = 0
	le = m.G0
	x5 = *(*int32)(unsafe.Add(a, _consts[1]))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5+788)))
	if uint32(x6) <= uint32(le) {
		lf = x4
		goto da
	}
	if uint32(le) < uint32(x6+-16384) {
		lf = x4
		goto da
	}
	VN = Fn3723(m, x5, 16931252)
	a = m.M
	lf = base.B2i32(VN != 0)
da:
	m.G0 = le
	if lf != 0 {
		goto a
	}
	VO = *(*int32)(unsafe.Add(a, uint32(b)+684))
	VP = Fn3546(m, l0, VO, b+668, l3)
	a = m.M
	if VP != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if fV == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	x7 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < x7 {
		goto aV
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = x8
	if x8 != 0 {
		goto aV
	}
	Fn2144(m, fV)
	a = m.M
aV:
	VQ = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	VR = Fn2158(m, l1, VQ, b+684)
	a = m.M
	if VR < 0 {
		c = d3
		goto b
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if x9 != 0 {
		lh = x9
		goto j4
	}
	ya = 0
	yb = 0
	fW = *(*int32)(unsafe.Add(a, _consts[5]))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[6])))
	if fX == yb {
		goto j5
	}
	VS = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[6]))) = VS
	VT = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[7]))) = VT + -1
	Fn2197(m, fX)
	a = m.M
	aI = fX
j6:
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = 0
	yd = *(*int32)(unsafe.Add(a, _consts[5]))
	ye = *(*int32)(unsafe.Add(a, uint32(yd+3836)))
	yf = ye + 4
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	lg = aI + -8
	*(*int32)(unsafe.Add(a, uint32(yg))) = lg
	yh = aI + -4
	VU = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yg | VU&3
	*(*int32)(unsafe.Add(a, uint32(aI+16))) = ya
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = ya
	yi = yd + 3824
	VV = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = VV + 1
	*(*int32)(unsafe.Add(a, uint32(lg))) = ye
	*(*int32)(unsafe.Add(a, uint32(yf))) = lg
	fY = aI
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fY
	if fY == 0 {
		c = d3
		goto b
	}
	lh = fY
j4:
	yj = *(*int32)(unsafe.Add(a, uint32(lh+4)))
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(yj+87))))
	if VW&2 != 0 {
		goto j8
	}
	VX = *(*int32)(unsafe.Add(a, _consts[0]))
	yk = *(*int32)(unsafe.Add(a, uint32(yj+12)))
	yl = Fn12692(m, yk, 46)
	a = m.M
	if yl != 0 {
		goto j9
	}
	ym = yk
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ym
	VY = Fn4103(m, VX, 16853519, b+224)
	a = m.M
	goto a
kb:
	fY = yb
	goto j7
j5:
	yc = Fn4220(m, 20187664)
	a = m.M
	if yc == 0 {
		goto kb
	}
	aI = yc
	goto j6
j8:
	aJ = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	if uint32(aJ) < 1073741825 {
		goto kc
	}
	VZ = Fn4137(m)
	a = m.M
	cq = 0
aW:
	if cq == 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aJ < 1 {
		goto kd
	}
	yn = lk
	fZ = 0
	yo = aJ
ke:
	V2 = *(*int32)(unsafe.Add(a, uint32(yn+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(V2+fZ)))
	yp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < yp {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = yp + 1
kf:
	yq = 0
	ll = m.G0
	yr = *(*int32)(unsafe.Add(a, _consts[1]))
	ys = *(*int32)(unsafe.Add(a, uint32(yr+788)))
	if uint32(ys) <= uint32(ll) {
		lm = yq
		goto db
	}
	if uint32(ll) < uint32(ys+-16384) {
		lm = yq
		goto db
	}
	V3 = Fn3723(m, yr, 16931252)
	a = m.M
	lm = base.B2i32(V3 != 0)
db:
	m.G0 = ll
	if lm != 0 {
		goto a
	}
	V4 = Fn3581(m, l0, cr, b+660, l3)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < yt {
		goto dc
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = yu
	if yu != 0 {
		goto dc
	}
	Fn2144(m, cr)
	a = m.M
dc:
	if V4 != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+684))
	V5 = *(*int32)(unsafe.Add(a, uint32(ln+8)))
	if aJ == V5 {
		goto kg
	}
	V6 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, V6, 16883940)
	a = m.M
	goto a
j9:
	ym = yl + 1
	goto ka
kc:
	if aJ != 0 {
		goto kh
	}
	li = 0
ki:
	if !(uint32(li) < 4294967284) {
		V0 = Fn4137(m)
		a = m.M
		cq = 0
		goto aW
	}
	lj = li + 12
	cp = Fn4698(m, l3, lj)
	a = m.M
	if cp != 0 {
		goto kj
	}
	V1 = Fn4137(m)
	a = m.M
	cq = 0
	goto aW
kh:
	li = aJ<<2 + -4
	goto ki
kj:
	if lj == 0 {
		goto kk
	}
	base.MemoryFill(m, cp, int32(0), lj)
kk:
	*(*int32)(unsafe.Add(a, uint32(cp+4))) = cp + 8
	*(*int32)(unsafe.Add(a, uint32(cp))) = aJ
	cq = cp
	goto aW
x:
	V8 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	V9 = Fn2158(m, l1, V8, b+684)
	a = m.M
	if V9 < 0 {
		c = d3
		goto b
	}
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Wa != 0 {
		goto kl
	}
	OJ = 16847529
	goto b4
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	yw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < yw {
		goto x
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = yx
	if yx != 0 {
		goto x
	}
	Fn2144(m, f0)
	a = m.M
	goto x
kd:
	if lk == 0 {
		goto x
	}
	f0 = lk
	goto dd
kg:
	V7 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*int32)(unsafe.Add(a, uint32(cq+8+fZ))) = V7
	yv = yo + -1
	if yv != 0 {
		yn = ln
		fZ = fZ + 4
		yo = yv
		goto ke
	}
	f0 = ln
	goto dd
kl:
	yy = 0
	lo = m.G0
	yz = *(*int32)(unsafe.Add(a, _consts[1]))
	yA = *(*int32)(unsafe.Add(a, uint32(yz+788)))
	if uint32(yA) <= uint32(lo) {
		lp = yy
		goto de
	}
	if uint32(lo) < uint32(yA+-16384) {
		lp = yy
		goto de
	}
	Wb = Fn3723(m, yz, 16931252)
	a = m.M
	lp = base.B2i32(Wb != 0)
de:
	m.G0 = lo
	if lp != 0 {
		goto a
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Wd = Fn3546(m, l0, Wc, b+664, l3)
	a = m.M
	if Wd != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f1 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	yB = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < yB {
		goto aX
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = yC
	if yC != 0 {
		goto aX
	}
	Fn2144(m, f1)
	a = m.M
aX:
	yD = *(*int32)(unsafe.Add(a, uint32(b)+668))
	yE = *(*int32)(unsafe.Add(a, uint32(b)+664))
	We = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Wf = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Wg = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if yD != 0 {
		goto km
	}
	Wh = 0
	Wi = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Wi, 16847490)
	a = m.M
	d4 = Wh
aY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d4
	if d4 != 0 {
		c = 0
		goto b
	}
	goto a
km:
	if yE == 0 {
		Wj = 0
		Wk = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Wk, 16847450)
		a = m.M
		d4 = Wj
		goto aY
	}
	y = Fn4698(m, l3, 48)
	a = m.M
	if y == 0 {
		d4 = 0
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	*(*int32)(unsafe.Add(a, uint32(y+44))) = Wg
	*(*int32)(unsafe.Add(a, uint32(y+40))) = Wf
	*(*int32)(unsafe.Add(a, uint32(y+36))) = We
	*(*int32)(unsafe.Add(a, uint32(y+32))) = d
	*(*int32)(unsafe.Add(a, uint32(y+12))) = yE
	*(*int32)(unsafe.Add(a, uint32(y+8))) = cq
	*(*int32)(unsafe.Add(a, uint32(y+4))) = yD
	d4 = y
	goto aY
j2:
	WO = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	WP = *(*int32)(unsafe.Add(a, _consts[1]))
	yZ = Fn586(m, WP, l1, WO)
	a = m.M
	switch yZ + 1 {
	case 0:
		c = yZ
		goto b
	case 1:
		goto kn
	default:
	}
	d5 = -1
	WQ = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	WR = Fn2158(m, l1, WQ, b+684)
	a = m.M
	if WR < 0 {
		c = d5
		goto b
	}
	WS = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if WS != 0 {
		goto ko
	}
	qc = 16888840
	goto aj
j3:
	yG = 0
	lq = m.G0
	yH = *(*int32)(unsafe.Add(a, _consts[1]))
	yI = *(*int32)(unsafe.Add(a, uint32(yH+788)))
	if uint32(yI) <= uint32(lq) {
		lr = yG
		goto df
	}
	if uint32(lq) < uint32(yI+-16384) {
		lr = yG
		goto df
	}
	Wq = Fn3723(m, yH, 16932282)
	a = m.M
	lr = base.B2i32(Wq != 0)
df:
	m.G0 = lq
	if lr != 0 {
		goto a
	}
	Wr = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Ws = Fn3546(m, l0, Wr, b+668, l3)
	a = m.M
	if Ws != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f3 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	yJ = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < yJ {
		goto aZ
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = yK
	if yK != 0 {
		goto aZ
	}
	Fn2144(m, f3)
	a = m.M
aZ:
	Wt = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	Wu = Fn2158(m, l1, Wt, b+684)
	a = m.M
	if Wu < 0 {
		c = f2
		goto b
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Wv == 0 {
		qd = 16889150
		goto ai
	}
	yL = 0
	ls = m.G0
	yM = *(*int32)(unsafe.Add(a, _consts[1]))
	yN = *(*int32)(unsafe.Add(a, uint32(yM+788)))
	if uint32(yN) <= uint32(ls) {
		lt = yL
		goto dg
	}
	if uint32(ls) < uint32(yN+-16384) {
		lt = yL
		goto dg
	}
	Ww = Fn3723(m, yM, 16932282)
	a = m.M
	lt = base.B2i32(Ww != 0)
dg:
	m.G0 = ls
	if lt != 0 {
		goto a
	}
	Wx = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Wy = Fn3583(m, l0, Wx, b+664)
	a = m.M
	if Wy != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f4 == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	yO = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < yO {
		goto a0
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = yP
	if yP != 0 {
		goto a0
	}
	Fn2144(m, f4)
	a = m.M
a0:
	Wz = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	WA = Fn2158(m, l1, Wz, b+684)
	a = m.M
	if WA < 0 {
		c = f2
		goto b
	}
	WB = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if WB == 0 {
		qd = 16889193
		goto ai
	}
	yQ = 0
	lu = m.G0
	yR = *(*int32)(unsafe.Add(a, _consts[1]))
	yS = *(*int32)(unsafe.Add(a, uint32(yR+788)))
	if uint32(yS) <= uint32(lu) {
		lv = yQ
		goto dh
	}
	if uint32(lu) < uint32(yS+-16384) {
		lv = yQ
		goto dh
	}
	WC = Fn3723(m, yR, 16932282)
	a = m.M
	lv = base.B2i32(WC != 0)
dh:
	m.G0 = lu
	if lv != 0 {
		goto a
	}
	WD = *(*int32)(unsafe.Add(a, uint32(b)+684))
	WE = Fn3546(m, l0, WD, b+660, l3)
	a = m.M
	if WE != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f5 == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	yT = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < yT {
		goto a1
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = yU
	if yU != 0 {
		goto a1
	}
	Fn2144(m, f5)
	a = m.M
a1:
	yV = *(*int32)(unsafe.Add(a, uint32(b)+668))
	yW = *(*int32)(unsafe.Add(a, uint32(b)+664))
	yX = *(*int32)(unsafe.Add(a, uint32(b)+660))
	WF = *(*int32)(unsafe.Add(a, uint32(b)+680))
	WG = *(*int32)(unsafe.Add(a, uint32(b)+676))
	WH = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if yV != 0 {
		goto kp
	}
	WI = 0
	WJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, WJ, 16888985)
	a = m.M
	cs = WI
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cs
	if cs != 0 {
		c = 0
		goto b
	}
	goto a
kp:
	if yW == 0 {
		WK = 0
		WL = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, WL, 16889026)
		a = m.M
		cs = WK
		goto y
	}
	if yX == 0 {
		WM = 0
		WN = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, WN, 16889063)
		a = m.M
		cs = WM
		goto y
	}
	z = Fn4698(m, l3, 48)
	a = m.M
	if z == 0 {
		cs = 0
		goto y
	}
	yY = 8
	*(*int32)(unsafe.Add(a, uint32(z))) = yY
	*(*int32)(unsafe.Add(a, uint32(z+44))) = WH
	*(*int32)(unsafe.Add(a, uint32(z+40))) = WG
	*(*int32)(unsafe.Add(a, uint32(z+36))) = WF
	*(*int32)(unsafe.Add(a, uint32(z+32))) = d
	*(*int32)(unsafe.Add(a, uint32(z+12))) = yX
	*(*int32)(unsafe.Add(a, uint32(z+yY))) = yW
	*(*int32)(unsafe.Add(a, uint32(z+4))) = yV
	cs = z
	goto y
kn:
	Xq = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	Xr = *(*int32)(unsafe.Add(a, _consts[1]))
	zr = Fn586(m, Xr, l1, Xq)
	a = m.M
	switch zr + 1 {
	case 0:
		c = zr
		goto b
	case 1:
		goto kq
	default:
	}
	Z = -1
	Xs = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	Xt = Fn2158(m, l1, Xs, b+684)
	a = m.M
	if Xt < 0 {
		c = Z
		goto b
	}
	Xu = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Xu != 0 {
		goto kr
	}
	OI = 16864512
	goto b5
ko:
	y0 = 0
	lw = m.G0
	y1 = *(*int32)(unsafe.Add(a, _consts[1]))
	y2 = *(*int32)(unsafe.Add(a, uint32(y1+788)))
	if uint32(y2) <= uint32(lw) {
		lx = y0
		goto di
	}
	if uint32(lw) < uint32(y2+-16384) {
		lx = y0
		goto di
	}
	WT = Fn3723(m, y1, 16932247)
	a = m.M
	lx = base.B2i32(WT != 0)
di:
	m.G0 = lw
	if lx != 0 {
		goto a
	}
	WU = *(*int32)(unsafe.Add(a, uint32(b)+684))
	WV = Fn3546(m, l0, WU, b+668, l3)
	a = m.M
	if WV != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f6 == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	y3 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < y3 {
		goto a2
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = y4
	if y4 != 0 {
		goto a2
	}
	Fn2144(m, f6)
	a = m.M
a2:
	WW = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	WX = Fn2158(m, l1, WW, b+684)
	a = m.M
	if WX < 0 {
		c = d5
		goto b
	}
	WY = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if WY == 0 {
		qc = 16888887
		goto aj
	}
	y5 = 0
	ly = m.G0
	y6 = *(*int32)(unsafe.Add(a, _consts[1]))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6+788)))
	if uint32(y7) <= uint32(ly) {
		lz = y5
		goto dj
	}
	if uint32(ly) < uint32(y7+-16384) {
		lz = y5
		goto dj
	}
	WZ = Fn3723(m, y6, 16932247)
	a = m.M
	lz = base.B2i32(WZ != 0)
dj:
	m.G0 = ly
	if lz != 0 {
		goto a
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	W1 = Fn3546(m, l0, W0, b+664, l3)
	a = m.M
	if W1 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f7 == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	y8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < y8 {
		goto a3
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = y9
	if y9 != 0 {
		goto a3
	}
	Fn2144(m, f7)
	a = m.M
a3:
	W2 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	W3 = Fn2158(m, l1, W2, b+684)
	a = m.M
	if W3 < 0 {
		c = d5
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ct == 0 {
		goto ks
	}
	if ct != 20198636 {
		goto kt
	}
ks:
	if ct == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	za = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < za {
		goto a4
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = zb
	if zb != 0 {
		goto a4
	}
	Fn2144(m, ct)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
z:
	W7 = *(*int32)(unsafe.Add(a, uint32(l0+912)))
	W8 = Fn2158(m, l1, W7, b+684)
	a = m.M
	if W8 < 0 {
		c = d5
		goto b
	}
	W9 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if W9 != 0 {
		goto ku
	}
	qc = 16888938
	goto aj
kt:
	zc = 0
	lA = m.G0
	zd = *(*int32)(unsafe.Add(a, _consts[1]))
	ze = *(*int32)(unsafe.Add(a, uint32(zd+788)))
	if uint32(ze) <= uint32(lA) {
		lB = zc
		goto dk
	}
	if uint32(lA) < uint32(ze+-16384) {
		lB = zc
		goto dk
	}
	W4 = Fn3723(m, zd, 16932247)
	a = m.M
	lB = base.B2i32(W4 != 0)
dk:
	m.G0 = lA
	if lB != 0 {
		goto a
	}
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	W6 = Fn3546(m, l0, W5, b+660, l3)
	a = m.M
	if W6 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if f8 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	zf = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < zf {
		goto z
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = zg
	if zg != 0 {
		goto z
	}
	Fn2144(m, f8)
	a = m.M
	goto z
ku:
	zh = 0
	lC = m.G0
	zi = *(*int32)(unsafe.Add(a, _consts[1]))
	zj = *(*int32)(unsafe.Add(a, uint32(zi+788)))
	if uint32(zj) <= uint32(lC) {
		lD = zh
		goto dl
	}
	if uint32(lC) < uint32(zj+-16384) {
		lD = zh
		goto dl
	}
	Xa = Fn3723(m, zi, 16932247)
	a = m.M
	lD = base.B2i32(Xa != 0)
dl:
	m.G0 = lC
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Xb = m.G0
	f9 = Xb - 16
	m.G0 = f9
	Xc = *(*int32)(unsafe.Add(a, uint32(lE+4)))
	Xd = int32(*(*uint8)(unsafe.Add(a, uint32(Xc+87))))
	if Xd&1 != 0 {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = lE
	Xe = *(*int32)(unsafe.Add(a, _consts[3]))
	Xf = Fn4103(m, Xe, 16983642, f9)
	a = m.M
	lF = -1
dm:
	m.G0 = f9 + 16
	if lF != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ga == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	zm = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < zm {
		goto a5
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = zn
	if zn != 0 {
		goto a5
	}
	Fn2144(m, ga)
	a = m.M
a5:
	zo = *(*int32)(unsafe.Add(a, uint32(b)+668))
	zp = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Xi = *(*int32)(unsafe.Add(a, uint32(b)+656))
	Xj = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Xk = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Xl = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if zo != 0 {
		goto kw
	}
	Xm = 0
	Xn = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Xn, 16888754)
	a = m.M
	d6 = Xm
a6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d6
	zq = 0
	if d6 == zq {
		goto a
	}
	c = zq
	goto b
kv:
	zk = -1
	zl = Fn1655(m, lE)
	a = m.M
	if zl != zk {
		goto kx
	}
	Xg = Fn4117(m)
	a = m.M
	if Xg != 0 {
		lF = zk
		goto dm
	}
kx:
	*(*int32)(unsafe.Add(a, uint32(b+656))) = zl
	lF = 0
	goto dm
kw:
	if zp == 0 {
		Xo = 0
		Xp = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Xp, 16888795)
		a = m.M
		d6 = Xo
		goto a6
	}
	u = Fn4698(m, l3, 48)
	a = m.M
	if u == 0 {
		d6 = 0
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 9
	*(*int32)(unsafe.Add(a, uint32(u+44))) = Xl
	*(*int32)(unsafe.Add(a, uint32(u+40))) = Xk
	*(*int32)(unsafe.Add(a, uint32(u+36))) = Xj
	*(*int32)(unsafe.Add(a, uint32(u+32))) = d
	*(*int32)(unsafe.Add(a, uint32(u+16))) = Xi
	*(*int32)(unsafe.Add(a, uint32(u+12))) = Xh
	*(*int32)(unsafe.Add(a, uint32(u+8))) = zp
	*(*int32)(unsafe.Add(a, uint32(u+4))) = zo
	d6 = u
	goto a6
kq:
	Yr = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Ys = *(*int32)(unsafe.Add(a, _consts[1]))
	AD = Fn586(m, Ys, l1, Yr)
	a = m.M
	switch AD + 1 {
	case 0:
		c = AD
		goto b
	case 1:
		goto ky
	default:
	}
	aa = -1
	Yt = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	Yu = Fn2158(m, l1, Yt, b+684)
	a = m.M
	if Yu < 0 {
		c = aa
		goto b
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Yv != 0 {
		goto kz
	}
	OH = 16864354
	goto b6
kr:
	zs = 0
	lG = m.G0
	zt = *(*int32)(unsafe.Add(a, _consts[1]))
	zu = *(*int32)(unsafe.Add(a, uint32(zt+788)))
	if uint32(zu) <= uint32(lG) {
		lH = zs
		goto dn
	}
	if uint32(lG) < uint32(zu+-16384) {
		lH = zs
		goto dn
	}
	Xv = Fn3723(m, zt, 16931521)
	a = m.M
	lH = base.B2i32(Xv != 0)
dn:
	m.G0 = lG
	if lH != 0 {
		goto a
	}
	Xw = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Xx = Fn3546(m, l0, Xw, b+668, l3)
	a = m.M
	if Xx != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gb == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	zv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < zv {
		goto a7
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = zw
	if zw != 0 {
		goto a7
	}
	Fn2144(m, gb)
	a = m.M
a7:
	Xy = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	Xz = Fn2158(m, l1, Xy, b+684)
	a = m.M
	if Xz < 0 {
		c = Z
		goto b
	}
	XA = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if XA == 0 {
		OI = 16864553
		goto b5
	}
	zx = 0
	lI = m.G0
	zy = *(*int32)(unsafe.Add(a, _consts[1]))
	zz = *(*int32)(unsafe.Add(a, uint32(zy+788)))
	if uint32(zz) <= uint32(lI) {
		lJ = zx
		goto do
	}
	if uint32(lI) < uint32(zz+-16384) {
		lJ = zx
		goto do
	}
	XB = Fn3723(m, zy, 16931521)
	a = m.M
	lJ = base.B2i32(XB != 0)
do:
	m.G0 = lI
	if lJ != 0 {
		goto a
	}
	XC = *(*int32)(unsafe.Add(a, uint32(b)+684))
	XD = Fn3546(m, l0, XC, b+664, l3)
	a = m.M
	if XD != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gc == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	zA = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < zA {
		goto a8
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = zB
	if zB != 0 {
		goto a8
	}
	Fn2144(m, gc)
	a = m.M
a8:
	XE = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	XF = Fn2158(m, l1, XE, b+684)
	a = m.M
	if XF < 0 {
		c = Z
		goto b
	}
	zC = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if zC != 0 {
		lL = zC
		goto kA
	}
	zD = 0
	zE = 0
	gd = *(*int32)(unsafe.Add(a, _consts[5]))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[6])))
	if ge == zE {
		goto kB
	}
	XG = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[6]))) = XG
	XH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[7]))) = XH + -1
	Fn2197(m, ge)
	a = m.M
	aK = ge
kC:
	*(*int32)(unsafe.Add(a, uint32(aK+12))) = 0
	zG = *(*int32)(unsafe.Add(a, _consts[5]))
	zH = *(*int32)(unsafe.Add(a, uint32(zG+3836)))
	zI = zH + 4
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	lK = aK + -8
	*(*int32)(unsafe.Add(a, uint32(zJ))) = lK
	zK = aK + -4
	XI = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zJ | XI&3
	*(*int32)(unsafe.Add(a, uint32(aK+16))) = zD
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = zD
	zL = zG + 3824
	XJ = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = XJ + 1
	*(*int32)(unsafe.Add(a, uint32(lK))) = zH
	*(*int32)(unsafe.Add(a, uint32(zI))) = lK
	gf = aK
kD:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gf
	if gf == 0 {
		c = Z
		goto b
	}
	lL = gf
kA:
	zM = *(*int32)(unsafe.Add(a, uint32(lL+4)))
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(zM+87))))
	if XK&2 != 0 {
		goto kE
	}
	XL = *(*int32)(unsafe.Add(a, _consts[0]))
	zN = *(*int32)(unsafe.Add(a, uint32(zM+12)))
	zO = Fn12692(m, zN, 46)
	a = m.M
	if zO != 0 {
		goto kF
	}
	zP = zN
kG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = zP
	XM = Fn4103(m, XL, 16851521, b+240)
	a = m.M
	goto a
kH:
	gf = zE
	goto kD
kB:
	zF = Fn4220(m, 20187664)
	a = m.M
	if zF == 0 {
		goto kH
	}
	aK = zF
	goto kC
kE:
	aL = *(*int32)(unsafe.Add(a, uint32(lL+8)))
	if uint32(aL) < 1073741825 {
		goto kI
	}
	XN = Fn4137(m)
	a = m.M
	cv = 0
a9:
	if cv == 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aL < 1 {
		goto kJ
	}
	zQ = lO
	gg = 0
	zR = aL
kK:
	XQ = *(*int32)(unsafe.Add(a, uint32(zQ+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(XQ+gg)))
	zS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < zS {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = zS + 1
kL:
	zT = 0
	lP = m.G0
	zU = *(*int32)(unsafe.Add(a, _consts[1]))
	zV = *(*int32)(unsafe.Add(a, uint32(zU+788)))
	if uint32(zV) <= uint32(lP) {
		lQ = zT
		goto dp
	}
	if uint32(lP) < uint32(zV+-16384) {
		lQ = zT
		goto dp
	}
	XR = Fn3723(m, zU, 16931521)
	a = m.M
	lQ = base.B2i32(XR != 0)
dp:
	m.G0 = lP
	if lQ != 0 {
		goto a
	}
	XS = Fn3543(m, l0, cw, b+656, l3)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < zW {
		goto dq
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = zX
	if zX != 0 {
		goto dq
	}
	Fn2144(m, cw)
	a = m.M
dq:
	if XS != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+684))
	XT = *(*int32)(unsafe.Add(a, uint32(lR+8)))
	if aL == XT {
		goto kM
	}
	XU = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, XU, 16881905)
	a = m.M
	goto a
kF:
	zP = zO + 1
	goto kG
kI:
	if aL != 0 {
		goto kN
	}
	lM = 0
kO:
	if !(uint32(lM) < 4294967284) {
		XO = Fn4137(m)
		a = m.M
		cv = 0
		goto a9
	}
	lN = lM + 12
	cu = Fn4698(m, l3, lN)
	a = m.M
	if cu != 0 {
		goto kP
	}
	XP = Fn4137(m)
	a = m.M
	cv = 0
	goto a9
kN:
	lM = aL<<2 + -4
	goto kO
kP:
	if lN == 0 {
		goto kQ
	}
	base.MemoryFill(m, cu, int32(0), lN)
kQ:
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = cu + 8
	*(*int32)(unsafe.Add(a, uint32(cu))) = aL
	cv = cu
	goto a9
A:
	XW = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	XX = Fn2158(m, l1, XW, b+684)
	a = m.M
	if XX < 0 {
		c = Z
		goto b
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if z1 != 0 {
		lT = z1
		goto kR
	}
	z2 = 0
	z3 = 0
	gi = *(*int32)(unsafe.Add(a, _consts[5]))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[6])))
	if gj == z3 {
		goto kS
	}
	XY = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[6]))) = XY
	XZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[7]))) = XZ + -1
	Fn2197(m, gj)
	a = m.M
	aM = gj
kT:
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = 0
	z5 = *(*int32)(unsafe.Add(a, _consts[5]))
	z6 = *(*int32)(unsafe.Add(a, uint32(z5+3836)))
	z7 = z6 + 4
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	lS = aM + -8
	*(*int32)(unsafe.Add(a, uint32(z8))) = lS
	z9 = aM + -4
	X0 = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = z8 | X0&3
	*(*int32)(unsafe.Add(a, uint32(aM+16))) = z2
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = z2
	Aa = z5 + 3824
	X1 = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = X1 + 1
	*(*int32)(unsafe.Add(a, uint32(lS))) = z6
	*(*int32)(unsafe.Add(a, uint32(z7))) = lS
	gk = aM
kU:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gk
	if gk == 0 {
		c = Z
		goto b
	}
	lT = gk
kR:
	Ab = *(*int32)(unsafe.Add(a, uint32(lT+4)))
	X2 = int32(*(*uint8)(unsafe.Add(a, uint32(Ab+87))))
	if X2&2 != 0 {
		goto kV
	}
	X3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab+12)))
	Ad = Fn12692(m, Ac, 46)
	a = m.M
	if Ad != 0 {
		goto kW
	}
	Ae = Ac
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Ae
	X4 = Fn4103(m, X3, 16854765, b+256)
	a = m.M
	goto a
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	zZ = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < zZ {
		goto A
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = z0
	if z0 != 0 {
		goto A
	}
	Fn2144(m, gh)
	a = m.M
	goto A
kJ:
	if lO == 0 {
		goto A
	}
	gh = lO
	goto dr
kM:
	XV = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(cv+8+gg))) = XV
	zY = zR + -1
	if zY != 0 {
		zQ = lR
		gg = gg + 4
		zR = zY
		goto kK
	}
	gh = lR
	goto dr
kY:
	gk = z3
	goto kU
kS:
	z4 = Fn4220(m, 20187664)
	a = m.M
	if z4 == 0 {
		goto kY
	}
	aM = z4
	goto kT
kV:
	aN = *(*int32)(unsafe.Add(a, uint32(lT+8)))
	if uint32(aN) < 1073741825 {
		goto kZ
	}
	X5 = Fn4137(m)
	a = m.M
	cy = 0
ba:
	if cy == 0 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aN < 1 {
		goto k0
	}
	Af = lW
	gl = 0
	Ag = aN
k1:
	X8 = *(*int32)(unsafe.Add(a, uint32(Af+12)))
	cz = *(*int32)(unsafe.Add(a, uint32(X8+gl)))
	Ah = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Ah {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = Ah + 1
k2:
	Ai = 0
	lX = m.G0
	Aj = *(*int32)(unsafe.Add(a, _consts[1]))
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj+788)))
	if uint32(Ak) <= uint32(lX) {
		lY = Ai
		goto ds
	}
	if uint32(lX) < uint32(Ak+-16384) {
		lY = Ai
		goto ds
	}
	X9 = Fn3723(m, Aj, 16931521)
	a = m.M
	lY = base.B2i32(X9 != 0)
ds:
	m.G0 = lX
	if lY != 0 {
		goto a
	}
	Ya = Fn3543(m, l0, cz, b+656, l3)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Al {
		goto dt
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Am
	if Am != 0 {
		goto dt
	}
	Fn2144(m, cz)
	a = m.M
dt:
	if Ya != 0 {
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Yb = *(*int32)(unsafe.Add(a, uint32(lZ+8)))
	if aN == Yb {
		goto k3
	}
	Yc = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Yc, 16885209)
	a = m.M
	goto a
kW:
	Ae = Ad + 1
	goto kX
kZ:
	if aN != 0 {
		goto k4
	}
	lU = 0
k5:
	if !(uint32(lU) < 4294967284) {
		X6 = Fn4137(m)
		a = m.M
		cy = 0
		goto ba
	}
	lV = lU + 12
	cx = Fn4698(m, l3, lV)
	a = m.M
	if cx != 0 {
		goto k6
	}
	X7 = Fn4137(m)
	a = m.M
	cy = 0
	goto ba
k4:
	lU = aN<<2 + -4
	goto k5
k6:
	if lV == 0 {
		goto k7
	}
	base.MemoryFill(m, cx, int32(0), lV)
k7:
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = cx + 8
	*(*int32)(unsafe.Add(a, uint32(cx))) = aN
	cy = cx
	goto ba
B:
	Ye = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	Yf = Fn2158(m, l1, Ye, b+684)
	a = m.M
	if Yf < 0 {
		c = Z
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if cA == 0 {
		goto k8
	}
	if cA != 20198636 {
		goto k9
	}
k8:
	if cA == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Aq = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Aq {
		goto bb
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Ar
	if Ar != 0 {
		goto bb
	}
	Fn2144(m, cA)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
C:
	AA = *(*int32)(unsafe.Add(a, uint32(b)+668))
	AB = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Yj = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Yk = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Yl = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Ym = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if AA != 0 {
		goto la
	}
	Yn = 0
	Yo = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Yo, 16864444)
	a = m.M
	d7 = Yn
bc:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d7
	AC = 0
	if d7 == AC {
		goto a
	}
	c = AC
	goto b
du:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Ao = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Ao {
		goto B
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Ap
	if Ap != 0 {
		goto B
	}
	Fn2144(m, gm)
	a = m.M
	goto B
k0:
	if lW == 0 {
		goto B
	}
	gm = lW
	goto du
k3:
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(cy+8+gl))) = Yd
	An = Ag + -1
	if An != 0 {
		Af = lZ
		gl = gl + 4
		Ag = An
		goto k1
	}
	gm = lZ
	goto du
k9:
	As = 0
	l4 = m.G0
	At = *(*int32)(unsafe.Add(a, _consts[1]))
	Au = *(*int32)(unsafe.Add(a, uint32(At+788)))
	if uint32(Au) <= uint32(l4) {
		l5 = As
		goto dv
	}
	if uint32(l4) < uint32(Au+-16384) {
		l5 = As
		goto dv
	}
	Yg = Fn3723(m, At, 16931521)
	a = m.M
	l5 = base.B2i32(Yg != 0)
dv:
	m.G0 = l4
	if l5 != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+684))
	l6 = b + 660
	Av = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if Av == 20225472 {
		goto dw
	}
	if Av == 20154224 {
		goto dw
	}
	Yh = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Yh, 16859693)
	a = m.M
	gn = -1
bd:
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gp == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Ay = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Ay {
		goto C
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Az
	if Az != 0 {
		goto C
	}
	Fn2144(m, gp)
	a = m.M
	goto C
dw:
	if cB == 20198636 {
		Aw = 0
		*(*int32)(unsafe.Add(a, uint32(l6))) = Aw
		gn = Aw
		goto bd
	}
	Yi = Fn4699(m, l3, cB)
	a = m.M
	if !(0 <= Yi) {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 0
		gn = -1
		goto bd
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Ax {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = Ax + 1
lb:
	*(*int32)(unsafe.Add(a, uint32(l6))) = cB
	gn = 0
	goto bd
la:
	if AB == 0 {
		Yp = 0
		Yq = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Yq, 16864479)
		a = m.M
		d7 = Yp
		goto bc
	}
	k = Fn4698(m, l3, 48)
	a = m.M
	if k == 0 {
		d7 = 0
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	*(*int32)(unsafe.Add(a, uint32(k+44))) = Ym
	*(*int32)(unsafe.Add(a, uint32(k+40))) = Yl
	*(*int32)(unsafe.Add(a, uint32(k+36))) = Yk
	*(*int32)(unsafe.Add(a, uint32(k+32))) = d
	*(*int32)(unsafe.Add(a, uint32(k+20))) = Yj
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(k+12))) = cv
	*(*int32)(unsafe.Add(a, uint32(k+8))) = AB
	*(*int32)(unsafe.Add(a, uint32(k+4))) = AA
	d7 = k
	goto bc
ky:
	Zs = *(*int32)(unsafe.Add(a, uint32(l0+548)))
	Zt = *(*int32)(unsafe.Add(a, _consts[1]))
	BP = Fn586(m, Zt, l1, Zs)
	a = m.M
	switch BP + 1 {
	case 0:
		c = BP
		goto b
	case 1:
		goto lc
	default:
	}
	cK = -1
	Zu = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	Zv = Fn2158(m, l1, Zu, b+684)
	a = m.M
	if Zv < 0 {
		c = cK
		goto b
	}
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Zw != 0 {
		goto ld
	}
	Zx = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Zx, 16925428)
	a = m.M
	c = cK
	goto b
kz:
	AE = 0
	l7 = m.G0
	AF = *(*int32)(unsafe.Add(a, _consts[1]))
	AG = *(*int32)(unsafe.Add(a, uint32(AF+788)))
	if uint32(AG) <= uint32(l7) {
		l8 = AE
		goto dx
	}
	if uint32(l7) < uint32(AG+-16384) {
		l8 = AE
		goto dx
	}
	Yw = Fn3723(m, AF, 16931487)
	a = m.M
	l8 = base.B2i32(Yw != 0)
dx:
	m.G0 = l7
	if l8 != 0 {
		goto a
	}
	Yx = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Yy = Fn3546(m, l0, Yx, b+668, l3)
	a = m.M
	if Yy != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gq == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	AH = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < AH {
		goto be
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = AI
	if AI != 0 {
		goto be
	}
	Fn2144(m, gq)
	a = m.M
be:
	Yz = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	YA = Fn2158(m, l1, Yz, b+684)
	a = m.M
	if YA < 0 {
		c = aa
		goto b
	}
	YB = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if YB == 0 {
		OH = 16864400
		goto b6
	}
	AJ = 0
	l9 = m.G0
	AK = *(*int32)(unsafe.Add(a, _consts[1]))
	AL = *(*int32)(unsafe.Add(a, uint32(AK+788)))
	if uint32(AL) <= uint32(l9) {
		ma = AJ
		goto dy
	}
	if uint32(l9) < uint32(AL+-16384) {
		ma = AJ
		goto dy
	}
	YC = Fn3723(m, AK, 16931487)
	a = m.M
	ma = base.B2i32(YC != 0)
dy:
	m.G0 = l9
	if ma != 0 {
		goto a
	}
	YD = *(*int32)(unsafe.Add(a, uint32(b)+684))
	YE = Fn3546(m, l0, YD, b+664, l3)
	a = m.M
	if YE != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gr == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	AM = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < AM {
		goto bf
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = AN
	if AN != 0 {
		goto bf
	}
	Fn2144(m, gr)
	a = m.M
bf:
	YF = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	YG = Fn2158(m, l1, YF, b+684)
	a = m.M
	if YG < 0 {
		c = aa
		goto b
	}
	AO = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if AO != 0 {
		mc = AO
		goto le
	}
	AP = 0
	AQ = 0
	gs = *(*int32)(unsafe.Add(a, _consts[5]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[6])))
	if gt == AQ {
		goto lf
	}
	YH = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[6]))) = YH
	YI = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[7]))) = YI + -1
	Fn2197(m, gt)
	a = m.M
	aO = gt
lg:
	*(*int32)(unsafe.Add(a, uint32(aO+12))) = 0
	AS = *(*int32)(unsafe.Add(a, _consts[5]))
	AT = *(*int32)(unsafe.Add(a, uint32(AS+3836)))
	AU = AT + 4
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	mb = aO + -8
	*(*int32)(unsafe.Add(a, uint32(AV))) = mb
	AW = aO + -4
	YJ = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = AV | YJ&3
	*(*int32)(unsafe.Add(a, uint32(aO+16))) = AP
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = AP
	AX = AS + 3824
	YK = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = YK + 1
	*(*int32)(unsafe.Add(a, uint32(mb))) = AT
	*(*int32)(unsafe.Add(a, uint32(AU))) = mb
	gu = aO
lh:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gu
	if gu == 0 {
		c = aa
		goto b
	}
	mc = gu
le:
	AY = *(*int32)(unsafe.Add(a, uint32(mc+4)))
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(AY+87))))
	if YL&2 != 0 {
		goto li
	}
	YM = *(*int32)(unsafe.Add(a, _consts[0]))
	AZ = *(*int32)(unsafe.Add(a, uint32(AY+12)))
	A0 = Fn12692(m, AZ, 46)
	a = m.M
	if A0 != 0 {
		goto lj
	}
	A1 = AZ
lk:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = A1
	YN = Fn4103(m, YM, 16851516, b+272)
	a = m.M
	goto a
ll:
	gu = AQ
	goto lh
lf:
	AR = Fn4220(m, 20187664)
	a = m.M
	if AR == 0 {
		goto ll
	}
	aO = AR
	goto lg
li:
	aP = *(*int32)(unsafe.Add(a, uint32(mc+8)))
	if uint32(aP) < 1073741825 {
		goto lm
	}
	YO = Fn4137(m)
	a = m.M
	cD = 0
bg:
	if cD == 0 {
		goto a
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aP < 1 {
		goto ln
	}
	A2 = mf
	gv = 0
	A3 = aP
lo:
	YR = *(*int32)(unsafe.Add(a, uint32(A2+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(YR+gv)))
	A4 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < A4 {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = A4 + 1
lp:
	A5 = 0
	mg = m.G0
	A6 = *(*int32)(unsafe.Add(a, _consts[1]))
	A7 = *(*int32)(unsafe.Add(a, uint32(A6+788)))
	if uint32(A7) <= uint32(mg) {
		mh = A5
		goto dz
	}
	if uint32(mg) < uint32(A7+-16384) {
		mh = A5
		goto dz
	}
	YS = Fn3723(m, A6, 16931487)
	a = m.M
	mh = base.B2i32(YS != 0)
dz:
	m.G0 = mg
	if mh != 0 {
		goto a
	}
	YT = Fn3543(m, l0, cE, b+656, l3)
	a = m.M
	A8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < A8 {
		goto dA
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = A9
	if A9 != 0 {
		goto dA
	}
	Fn2144(m, cE)
	a = m.M
dA:
	if YT != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+684))
	YU = *(*int32)(unsafe.Add(a, uint32(mi+8)))
	if aP == YU {
		goto lq
	}
	YV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, YV, 16881900)
	a = m.M
	goto a
lj:
	A1 = A0 + 1
	goto lk
lm:
	if aP != 0 {
		goto lr
	}
	md = 0
ls:
	if !(uint32(md) < 4294967284) {
		YP = Fn4137(m)
		a = m.M
		cD = 0
		goto bg
	}
	me = md + 12
	cC = Fn4698(m, l3, me)
	a = m.M
	if cC != 0 {
		goto lt
	}
	YQ = Fn4137(m)
	a = m.M
	cD = 0
	goto bg
lr:
	md = aP<<2 + -4
	goto ls
lt:
	if me == 0 {
		goto lu
	}
	base.MemoryFill(m, cC, int32(0), me)
lu:
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = cC + 8
	*(*int32)(unsafe.Add(a, uint32(cC))) = aP
	cD = cC
	goto bg
D:
	YX = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	YY = Fn2158(m, l1, YX, b+684)
	a = m.M
	if YY < 0 {
		c = aa
		goto b
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Bd != 0 {
		mk = Bd
		goto lv
	}
	Be = 0
	Bf = 0
	gx = *(*int32)(unsafe.Add(a, _consts[5]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[6])))
	if gy == Bf {
		goto lw
	}
	YZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[6]))) = YZ
	Y0 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[7]))) = Y0 + -1
	Fn2197(m, gy)
	a = m.M
	aQ = gy
lx:
	*(*int32)(unsafe.Add(a, uint32(aQ+12))) = 0
	Bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh+3836)))
	Bj = Bi + 4
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	mj = aQ + -8
	*(*int32)(unsafe.Add(a, uint32(Bk))) = mj
	Bl = aQ + -4
	Y1 = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bk | Y1&3
	*(*int32)(unsafe.Add(a, uint32(aQ+16))) = Be
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = Be
	Bm = Bh + 3824
	Y2 = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Y2 + 1
	*(*int32)(unsafe.Add(a, uint32(mj))) = Bi
	*(*int32)(unsafe.Add(a, uint32(Bj))) = mj
	gz = aQ
ly:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gz
	if gz == 0 {
		c = aa
		goto b
	}
	mk = gz
lv:
	Bn = *(*int32)(unsafe.Add(a, uint32(mk+4)))
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(Bn+87))))
	if Y3&2 != 0 {
		goto lz
	}
	Y4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn+12)))
	Bp = Fn12692(m, Bo, 46)
	a = m.M
	if Bp != 0 {
		goto lA
	}
	Bq = Bo
lB:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = Bq
	Y5 = Fn4103(m, Y4, 16854760, b+288)
	a = m.M
	goto a
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Bb = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < Bb {
		goto D
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = Bc
	if Bc != 0 {
		goto D
	}
	Fn2144(m, gw)
	a = m.M
	goto D
ln:
	if mf == 0 {
		goto D
	}
	gw = mf
	goto dB
lq:
	YW = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(cD+8+gv))) = YW
	Ba = A3 + -1
	if Ba != 0 {
		A2 = mi
		gv = gv + 4
		A3 = Ba
		goto lo
	}
	gw = mi
	goto dB
lC:
	gz = Bf
	goto ly
lw:
	Bg = Fn4220(m, 20187664)
	a = m.M
	if Bg == 0 {
		goto lC
	}
	aQ = Bg
	goto lx
lz:
	aR = *(*int32)(unsafe.Add(a, uint32(mk+8)))
	if uint32(aR) < 1073741825 {
		goto lD
	}
	Y6 = Fn4137(m)
	a = m.M
	cG = 0
bh:
	if cG == 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aR < 1 {
		goto lE
	}
	Br = mn
	gA = 0
	Bs = aR
lF:
	Y9 = *(*int32)(unsafe.Add(a, uint32(Br+12)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y9+gA)))
	Bt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Bt {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = Bt + 1
lG:
	Bu = 0
	mo = m.G0
	Bv = *(*int32)(unsafe.Add(a, _consts[1]))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv+788)))
	if uint32(Bw) <= uint32(mo) {
		mp = Bu
		goto dC
	}
	if uint32(mo) < uint32(Bw+-16384) {
		mp = Bu
		goto dC
	}
	Za = Fn3723(m, Bv, 16931487)
	a = m.M
	mp = base.B2i32(Za != 0)
dC:
	m.G0 = mo
	if mp != 0 {
		goto a
	}
	Zb = Fn3543(m, l0, cH, b+656, l3)
	a = m.M
	Bx = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Bx {
		goto dD
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = By
	if By != 0 {
		goto dD
	}
	Fn2144(m, cH)
	a = m.M
dD:
	if Zb != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Zc = *(*int32)(unsafe.Add(a, uint32(mq+8)))
	if aR == Zc {
		goto lH
	}
	Zd = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Zd, 16885204)
	a = m.M
	goto a
lA:
	Bq = Bp + 1
	goto lB
lD:
	if aR != 0 {
		goto lI
	}
	ml = 0
lJ:
	if !(uint32(ml) < 4294967284) {
		Y7 = Fn4137(m)
		a = m.M
		cG = 0
		goto bh
	}
	mm = ml + 12
	cF = Fn4698(m, l3, mm)
	a = m.M
	if cF != 0 {
		goto lK
	}
	Y8 = Fn4137(m)
	a = m.M
	cG = 0
	goto bh
lI:
	ml = aR<<2 + -4
	goto lJ
lK:
	if mm == 0 {
		goto lL
	}
	base.MemoryFill(m, cF, int32(0), mm)
lL:
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = cF + 8
	*(*int32)(unsafe.Add(a, uint32(cF))) = aR
	cG = cF
	goto bh
E:
	Zf = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	Zg = Fn2158(m, l1, Zf, b+684)
	a = m.M
	if Zg < 0 {
		c = aa
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if cI == 0 {
		goto lM
	}
	if cI != 20198636 {
		goto lN
	}
lM:
	if cI == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	BC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < BC {
		goto bi
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = BD
	if BD != 0 {
		goto bi
	}
	Fn2144(m, cI)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
F:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+668))
	BN = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Zl = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Zm = *(*int32)(unsafe.Add(a, uint32(b)+676))
	Zn = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if BM != 0 {
		goto lO
	}
	Zo = 0
	Zp = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Zp, 16864276)
	a = m.M
	d8 = Zo
bj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d8
	BO = 0
	if d8 == BO {
		goto a
	}
	c = BO
	goto b
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	BA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < BA {
		goto E
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = BB
	if BB != 0 {
		goto E
	}
	Fn2144(m, gB)
	a = m.M
	goto E
lE:
	if mn == 0 {
		goto E
	}
	gB = mn
	goto dE
lH:
	Ze = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(cG+8+gA))) = Ze
	Bz = Bs + -1
	if Bz != 0 {
		Br = mq
		gA = gA + 4
		Bs = Bz
		goto lF
	}
	gB = mq
	goto dE
lN:
	BE = 0
	mr = m.G0
	BF = *(*int32)(unsafe.Add(a, _consts[1]))
	BG = *(*int32)(unsafe.Add(a, uint32(BF+788)))
	if uint32(BG) <= uint32(mr) {
		ms = BE
		goto dF
	}
	if uint32(mr) < uint32(BG+-16384) {
		ms = BE
		goto dF
	}
	Zh = Fn3723(m, BF, 16931487)
	a = m.M
	ms = base.B2i32(Zh != 0)
dF:
	m.G0 = mr
	if ms != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	mt = b + 660
	BH = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	if BH == 20225472 {
		goto dG
	}
	if BH == 20154224 {
		goto dG
	}
	Zi = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Zi, 16859693)
	a = m.M
	gC = -1
bk:
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gD == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	BK = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < BK {
		goto F
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = BL
	if BL != 0 {
		goto F
	}
	Fn2144(m, gD)
	a = m.M
	goto F
dG:
	if cJ == 20198636 {
		BI = 0
		*(*int32)(unsafe.Add(a, uint32(mt))) = BI
		gC = BI
		goto bk
	}
	Zj = Fn4699(m, l3, cJ)
	a = m.M
	if !(0 <= Zj) {
		*(*int32)(unsafe.Add(a, uint32(mt))) = 0
		gC = -1
		goto bk
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < BJ {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = BJ + 1
lP:
	*(*int32)(unsafe.Add(a, uint32(mt))) = cJ
	gC = 0
	goto bk
lO:
	if BN == 0 {
		Zq = 0
		Zr = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Zr, 16864316)
		a = m.M
		d8 = Zq
		goto bj
	}
	l = Fn4698(m, l3, 48)
	a = m.M
	if l == 0 {
		d8 = 0
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 11
	*(*int32)(unsafe.Add(a, uint32(l+44))) = Zn
	*(*int32)(unsafe.Add(a, uint32(l+40))) = Zm
	*(*int32)(unsafe.Add(a, uint32(l+36))) = Zl
	*(*int32)(unsafe.Add(a, uint32(l+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l+20))) = Zk
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cG
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cD
	*(*int32)(unsafe.Add(a, uint32(l+8))) = BN
	*(*int32)(unsafe.Add(a, uint32(l+4))) = BM
	d8 = l
	goto bj
lc:
	aag = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	aah = *(*int32)(unsafe.Add(a, _consts[1]))
	CM = Fn586(m, aah, l1, aag)
	a = m.M
	switch CM + 1 {
	case 0:
		c = CM
		goto b
	case 1:
		goto lQ
	default:
	}
	cR = -1
	aai = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	aaj = Fn2158(m, l1, aai, b+684)
	a = m.M
	if aaj < 0 {
		c = cR
		goto b
	}
	aak = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aak != 0 {
		goto lR
	}
	aal = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aal, 16906803)
	a = m.M
	c = cR
	goto b
ld:
	BQ = 0
	mu = m.G0
	BR = *(*int32)(unsafe.Add(a, _consts[1]))
	BS = *(*int32)(unsafe.Add(a, uint32(BR+788)))
	if uint32(BS) <= uint32(mu) {
		mv = BQ
		goto dH
	}
	if uint32(mu) < uint32(BS+-16384) {
		mv = BQ
		goto dH
	}
	Zy = Fn3723(m, BR, 16933375)
	a = m.M
	mv = base.B2i32(Zy != 0)
dH:
	m.G0 = mu
	if mv != 0 {
		goto a
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ZA = Fn3546(m, l0, Zz, b+668, l3)
	a = m.M
	if ZA != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gE == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	BT = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < BT {
		goto bl
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = BU
	if BU != 0 {
		goto bl
	}
	Fn2144(m, gE)
	a = m.M
bl:
	ZB = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	ZC = Fn2158(m, l1, ZB, b+684)
	a = m.M
	if ZC < 0 {
		c = cK
		goto b
	}
	BV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if BV != 0 {
		mx = BV
		goto lS
	}
	BW = 0
	BX = 0
	gF = *(*int32)(unsafe.Add(a, _consts[5]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[6])))
	if gG == BX {
		goto lT
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[6]))) = ZD
	ZE = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[7]))) = ZE + -1
	Fn2197(m, gG)
	a = m.M
	aS = gG
lU:
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = 0
	BZ = *(*int32)(unsafe.Add(a, _consts[5]))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ+3836)))
	B1 = B0 + 4
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	mw = aS + -8
	*(*int32)(unsafe.Add(a, uint32(B2))) = mw
	B3 = aS + -4
	ZF = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = B2 | ZF&3
	*(*int32)(unsafe.Add(a, uint32(aS+16))) = BW
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = BW
	B4 = BZ + 3824
	ZG = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = ZG + 1
	*(*int32)(unsafe.Add(a, uint32(mw))) = B0
	*(*int32)(unsafe.Add(a, uint32(B1))) = mw
	gH = aS
lV:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gH
	if gH == 0 {
		c = cK
		goto b
	}
	mx = gH
lS:
	B5 = *(*int32)(unsafe.Add(a, uint32(mx+4)))
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(B5+87))))
	if ZH&2 != 0 {
		goto lW
	}
	ZI = *(*int32)(unsafe.Add(a, _consts[0]))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5+12)))
	B7 = Fn12692(m, B6, 46)
	a = m.M
	if B7 != 0 {
		goto lX
	}
	B8 = B6
lY:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = B8
	ZJ = Fn4103(m, ZI, 16852036, b+304)
	a = m.M
	goto a
lZ:
	gH = BX
	goto lV
lT:
	BY = Fn4220(m, 20187664)
	a = m.M
	if BY == 0 {
		goto lZ
	}
	aS = BY
	goto lU
lW:
	aT = *(*int32)(unsafe.Add(a, uint32(mx+8)))
	if uint32(aT) < 1073741825 {
		goto l0
	}
	ZK = Fn4137(m)
	a = m.M
	cM = 0
bm:
	if cM == 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aT < 1 {
		goto l1
	}
	B9 = mA
	gI = 0
	Ca = aT
l2:
	ZN = *(*int32)(unsafe.Add(a, uint32(B9+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(ZN+gI)))
	Cb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Cb {
		goto l3
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = Cb + 1
l3:
	Cc = 0
	mB = m.G0
	Cd = *(*int32)(unsafe.Add(a, _consts[1]))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd+788)))
	if uint32(Ce) <= uint32(mB) {
		mC = Cc
		goto dI
	}
	if uint32(mB) < uint32(Ce+-16384) {
		mC = Cc
		goto dI
	}
	ZO = Fn3723(m, Cd, 16933375)
	a = m.M
	mC = base.B2i32(ZO != 0)
dI:
	m.G0 = mB
	if mC != 0 {
		goto a
	}
	ZP = Fn3543(m, l0, cN, b+664, l3)
	a = m.M
	Cf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Cf {
		goto dJ
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = Cg
	if Cg != 0 {
		goto dJ
	}
	Fn2144(m, cN)
	a = m.M
dJ:
	if ZP != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ZQ = *(*int32)(unsafe.Add(a, uint32(mD+8)))
	if aT == ZQ {
		goto l4
	}
	ZR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ZR, 16882430)
	a = m.M
	goto a
lX:
	B8 = B7 + 1
	goto lY
l0:
	if aT != 0 {
		goto l5
	}
	my = 0
l6:
	if !(uint32(my) < 4294967284) {
		ZL = Fn4137(m)
		a = m.M
		cM = 0
		goto bm
	}
	mz = my + 12
	cL = Fn4698(m, l3, mz)
	a = m.M
	if cL != 0 {
		goto l7
	}
	ZM = Fn4137(m)
	a = m.M
	cM = 0
	goto bm
l5:
	my = aT<<2 + -4
	goto l6
l7:
	if mz == 0 {
		goto l8
	}
	base.MemoryFill(m, cL, int32(0), mz)
l8:
	*(*int32)(unsafe.Add(a, uint32(cL+4))) = cL + 8
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	cM = cL
	goto bm
G:
	ZT = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	ZU = Fn2158(m, l1, ZT, b+684)
	a = m.M
	if ZU < 0 {
		c = cK
		goto b
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Ck != 0 {
		mF = Ck
		goto l9
	}
	Cl = 0
	Cm = 0
	gK = *(*int32)(unsafe.Add(a, _consts[5]))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[6])))
	if gL == Cm {
		goto ma
	}
	ZV = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[6]))) = ZV
	ZW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[7]))) = ZW + -1
	Fn2197(m, gL)
	a = m.M
	aU = gL
mb:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = 0
	Co = *(*int32)(unsafe.Add(a, _consts[5]))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co+3836)))
	Cq = Cp + 4
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	mE = aU + -8
	*(*int32)(unsafe.Add(a, uint32(Cr))) = mE
	Cs = aU + -4
	ZX = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = Cr | ZX&3
	*(*int32)(unsafe.Add(a, uint32(aU+16))) = Cl
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = Cl
	Ct = Co + 3824
	ZY = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Ct))) = ZY + 1
	*(*int32)(unsafe.Add(a, uint32(mE))) = Cp
	*(*int32)(unsafe.Add(a, uint32(Cq))) = mE
	gM = aU
mc:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gM
	if gM == 0 {
		c = cK
		goto b
	}
	mF = gM
l9:
	Cu = *(*int32)(unsafe.Add(a, uint32(mF+4)))
	ZZ = int32(*(*uint8)(unsafe.Add(a, uint32(Cu+87))))
	if ZZ&2 != 0 {
		goto md
	}
	Z0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu+12)))
	Cw = Fn12692(m, Cv, 46)
	a = m.M
	if Cw != 0 {
		goto me
	}
	Cx = Cv
mf:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Cx
	Z1 = Fn4103(m, Z0, 16854912, b+320)
	a = m.M
	goto a
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Ci = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Ci {
		goto G
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Cj
	if Cj != 0 {
		goto G
	}
	Fn2144(m, gJ)
	a = m.M
	goto G
l1:
	if mA == 0 {
		goto G
	}
	gJ = mA
	goto dK
l4:
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(cM+8+gI))) = ZS
	Ch = Ca + -1
	if Ch != 0 {
		B9 = mD
		gI = gI + 4
		Ca = Ch
		goto l2
	}
	gJ = mD
	goto dK
mg:
	gM = Cm
	goto mc
ma:
	Cn = Fn4220(m, 20187664)
	a = m.M
	if Cn == 0 {
		goto mg
	}
	aU = Cn
	goto mb
md:
	aV = *(*int32)(unsafe.Add(a, uint32(mF+8)))
	if uint32(aV) < 1073741825 {
		goto mh
	}
	Z2 = Fn4137(m)
	a = m.M
	cP = 0
bn:
	if cP == 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aV < 1 {
		goto mi
	}
	Cy = mI
	gN = 0
	Cz = aV
mj:
	Z5 = *(*int32)(unsafe.Add(a, uint32(Cy+12)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Z5+gN)))
	CA = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < CA {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = CA + 1
mk:
	CB = 0
	mJ = m.G0
	CC = *(*int32)(unsafe.Add(a, _consts[1]))
	CD = *(*int32)(unsafe.Add(a, uint32(CC+788)))
	if uint32(CD) <= uint32(mJ) {
		mK = CB
		goto dL
	}
	if uint32(mJ) < uint32(CD+-16384) {
		mK = CB
		goto dL
	}
	Z6 = Fn3723(m, CC, 16933375)
	a = m.M
	mK = base.B2i32(Z6 != 0)
dL:
	m.G0 = mJ
	if mK != 0 {
		goto a
	}
	Z7 = Fn3543(m, l0, cQ, b+664, l3)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < CE {
		goto dM
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = CF
	if CF != 0 {
		goto dM
	}
	Fn2144(m, cQ)
	a = m.M
dM:
	if Z7 != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Z8 = *(*int32)(unsafe.Add(a, uint32(mL+8)))
	if aV == Z8 {
		goto ml
	}
	Z9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Z9, 16885359)
	a = m.M
	goto a
me:
	Cx = Cw + 1
	goto mf
mh:
	if aV != 0 {
		goto mm
	}
	mG = 0
mn:
	if !(uint32(mG) < 4294967284) {
		Z3 = Fn4137(m)
		a = m.M
		cP = 0
		goto bn
	}
	mH = mG + 12
	cO = Fn4698(m, l3, mH)
	a = m.M
	if cO != 0 {
		goto mo
	}
	Z4 = Fn4137(m)
	a = m.M
	cP = 0
	goto bn
mm:
	mG = aV<<2 + -4
	goto mn
mo:
	if mH == 0 {
		goto mp
	}
	base.MemoryFill(m, cO, int32(0), mH)
mp:
	*(*int32)(unsafe.Add(a, uint32(cO+4))) = cO + 8
	*(*int32)(unsafe.Add(a, uint32(cO))) = aV
	cP = cO
	goto bn
H:
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+668))
	aab = *(*int32)(unsafe.Add(a, uint32(b)+680))
	aac = *(*int32)(unsafe.Add(a, uint32(b)+676))
	aad = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if CJ != 0 {
		goto mq
	}
	aae = 0
	aaf = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aaf, 16925393)
	a = m.M
	gP = aae
dN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gP
	CL = 0
	if gP == CL {
		goto a
	}
	c = CL
	goto b
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	CH = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < CH {
		goto H
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = CI
	if CI != 0 {
		goto H
	}
	Fn2144(m, gO)
	a = m.M
	goto H
mi:
	if mI == 0 {
		goto H
	}
	gO = mI
	goto dO
ml:
	aaa = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(cP+8+gN))) = aaa
	CG = Cz + -1
	if CG != 0 {
		Cy = mL
		gN = gN + 4
		Cz = CG
		goto mj
	}
	gO = mL
	goto dO
mq:
	A = Fn4698(m, l3, 48)
	a = m.M
	if A == 0 {
		gP = 0
		goto dN
	}
	CK = 12
	*(*int32)(unsafe.Add(a, uint32(A))) = CK
	*(*int32)(unsafe.Add(a, uint32(A+44))) = aad
	*(*int32)(unsafe.Add(a, uint32(A+40))) = aac
	*(*int32)(unsafe.Add(a, uint32(A+36))) = aab
	*(*int32)(unsafe.Add(a, uint32(A+32))) = d
	*(*int32)(unsafe.Add(a, uint32(A+CK))) = cP
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cM
	*(*int32)(unsafe.Add(a, uint32(A+4))) = CJ
	gP = A
	goto dN
lQ:
	aa4 = *(*int32)(unsafe.Add(a, uint32(l0+552)))
	aa5 = *(*int32)(unsafe.Add(a, _consts[1]))
	DI = Fn586(m, aa5, l1, aa4)
	a = m.M
	switch DI + 1 {
	case 0:
		c = DI
		goto b
	case 1:
		goto mr
	default:
	}
	d9 = -1
	aa6 = *(*int32)(unsafe.Add(a, uint32(l0+772)))
	aa7 = Fn2158(m, l1, aa6, b+684)
	a = m.M
	if aa7 < 0 {
		c = d9
		goto b
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if DJ != 0 {
		m5 = DJ
		goto ms
	}
	DK = 0
	DL = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[5]))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[6])))
	if g3 == DL {
		goto mt
	}
	aa8 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[6]))) = aa8
	aa9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[7]))) = aa9 + -1
	Fn2197(m, g3)
	a = m.M
	a0 = g3
mu:
	*(*int32)(unsafe.Add(a, uint32(a0+12))) = 0
	DN = *(*int32)(unsafe.Add(a, _consts[5]))
	DO = *(*int32)(unsafe.Add(a, uint32(DN+3836)))
	DP = DO + 4
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	m4 = a0 + -8
	*(*int32)(unsafe.Add(a, uint32(DQ))) = m4
	DR = a0 + -4
	aba = *(*int32)(unsafe.Add(a, uint32(DR)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = DQ | aba&3
	*(*int32)(unsafe.Add(a, uint32(a0+16))) = DK
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = DK
	DS = DN + 3824
	abb = *(*int32)(unsafe.Add(a, uint32(DS)))
	*(*int32)(unsafe.Add(a, uint32(DS))) = abb + 1
	*(*int32)(unsafe.Add(a, uint32(m4))) = DO
	*(*int32)(unsafe.Add(a, uint32(DP))) = m4
	g4 = a0
mv:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g4
	if g4 == 0 {
		c = d9
		goto b
	}
	m5 = g4
ms:
	DT = *(*int32)(unsafe.Add(a, uint32(m5+4)))
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(DT+87))))
	if abc&2 != 0 {
		goto mw
	}
	abd = *(*int32)(unsafe.Add(a, _consts[0]))
	DU = *(*int32)(unsafe.Add(a, uint32(DT+12)))
	DV = Fn12692(m, DU, 46)
	a = m.M
	if DV != 0 {
		goto mx
	}
	DW = DU
my:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = DW
	abe = Fn4103(m, abd, 16853471, b+368)
	a = m.M
	goto a
lR:
	CN = 0
	mM = m.G0
	CO = *(*int32)(unsafe.Add(a, _consts[1]))
	CP = *(*int32)(unsafe.Add(a, uint32(CO+788)))
	if uint32(CP) <= uint32(mM) {
		mN = CN
		goto dP
	}
	if uint32(mM) < uint32(CP+-16384) {
		mN = CN
		goto dP
	}
	aam = Fn3723(m, CO, 16932862)
	a = m.M
	mN = base.B2i32(aam != 0)
dP:
	m.G0 = mM
	if mN != 0 {
		goto a
	}
	aan = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aao = Fn3546(m, l0, aan, b+668, l3)
	a = m.M
	if aao != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if gQ == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	CQ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < CQ {
		goto bo
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = CR
	if CR != 0 {
		goto bo
	}
	Fn2144(m, gQ)
	a = m.M
bo:
	aap = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	aaq = Fn2158(m, l1, aap, b+684)
	a = m.M
	if aaq < 0 {
		c = cR
		goto b
	}
	CS = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if CS != 0 {
		mP = CS
		goto mz
	}
	CT = 0
	CU = 0
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[6])))
	if gS == CU {
		goto mA
	}
	aar = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[6]))) = aar
	aas = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[7]))) = aas + -1
	Fn2197(m, gS)
	a = m.M
	aW = gS
mB:
	*(*int32)(unsafe.Add(a, uint32(aW+12))) = 0
	CW = *(*int32)(unsafe.Add(a, _consts[5]))
	CX = *(*int32)(unsafe.Add(a, uint32(CW+3836)))
	CY = CX + 4
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	mO = aW + -8
	*(*int32)(unsafe.Add(a, uint32(CZ))) = mO
	C0 = aW + -4
	aat = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = CZ | aat&3
	*(*int32)(unsafe.Add(a, uint32(aW+16))) = CT
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = CT
	C1 = CW + 3824
	aau = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = aau + 1
	*(*int32)(unsafe.Add(a, uint32(mO))) = CX
	*(*int32)(unsafe.Add(a, uint32(CY))) = mO
	gT = aW
mC:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gT
	if gT == 0 {
		c = cR
		goto b
	}
	mP = gT
mz:
	C2 = *(*int32)(unsafe.Add(a, uint32(mP+4)))
	aav = int32(*(*uint8)(unsafe.Add(a, uint32(C2+87))))
	if aav&2 != 0 {
		goto mD
	}
	aaw = *(*int32)(unsafe.Add(a, _consts[0]))
	C3 = *(*int32)(unsafe.Add(a, uint32(C2+12)))
	C4 = Fn12692(m, C3, 46)
	a = m.M
	if C4 != 0 {
		goto mE
	}
	C5 = C3
mF:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = C5
	aax = Fn4103(m, aaw, 16851835, b+336)
	a = m.M
	goto a
mG:
	gT = CU
	goto mC
mA:
	CV = Fn4220(m, 20187664)
	a = m.M
	if CV == 0 {
		goto mG
	}
	aW = CV
	goto mB
mD:
	aX = *(*int32)(unsafe.Add(a, uint32(mP+8)))
	if uint32(aX) < 1073741825 {
		goto mH
	}
	aay = Fn4137(m)
	a = m.M
	cT = 0
bp:
	if cT == 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aX < 1 {
		goto mI
	}
	C6 = mS
	gU = 0
	C7 = aX
mJ:
	aaB = *(*int32)(unsafe.Add(a, uint32(C6+12)))
	cU = *(*int32)(unsafe.Add(a, uint32(aaB+gU)))
	C8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < C8 {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = C8 + 1
mK:
	C9 = 0
	mT = m.G0
	Da = *(*int32)(unsafe.Add(a, _consts[1]))
	Db = *(*int32)(unsafe.Add(a, uint32(Da+788)))
	if uint32(Db) <= uint32(mT) {
		mU = C9
		goto dQ
	}
	if uint32(mT) < uint32(Db+-16384) {
		mU = C9
		goto dQ
	}
	aaC = Fn3723(m, Da, 16932862)
	a = m.M
	mU = base.B2i32(aaC != 0)
dQ:
	m.G0 = mT
	if mU != 0 {
		goto a
	}
	aaD = Fn3543(m, l0, cU, b+664, l3)
	a = m.M
	Dc = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Dc {
		goto dR
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Dd
	if Dd != 0 {
		goto dR
	}
	Fn2144(m, cU)
	a = m.M
dR:
	if aaD != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aaE = *(*int32)(unsafe.Add(a, uint32(mV+8)))
	if aX == aaE {
		goto mL
	}
	aaF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aaF, 16882225)
	a = m.M
	goto a
mE:
	C5 = C4 + 1
	goto mF
mH:
	if aX != 0 {
		goto mM
	}
	mQ = 0
mN:
	if !(uint32(mQ) < 4294967284) {
		aaz = Fn4137(m)
		a = m.M
		cT = 0
		goto bp
	}
	mR = mQ + 12
	cS = Fn4698(m, l3, mR)
	a = m.M
	if cS != 0 {
		goto mO
	}
	aaA = Fn4137(m)
	a = m.M
	cT = 0
	goto bp
mM:
	mQ = aX<<2 + -4
	goto mN
mO:
	if mR == 0 {
		goto mP
	}
	base.MemoryFill(m, cS, int32(0), mR)
mP:
	*(*int32)(unsafe.Add(a, uint32(cS+4))) = cS + 8
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX
	cT = cS
	goto bp
I:
	aaH = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	aaI = Fn2158(m, l1, aaH, b+684)
	a = m.M
	if aaI < 0 {
		c = cR
		goto b
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Dh != 0 {
		mX = Dh
		goto mQ
	}
	Di = 0
	Dj = 0
	gW = *(*int32)(unsafe.Add(a, _consts[5]))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[6])))
	if gX == Dj {
		goto mR
	}
	aaJ = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[6]))) = aaJ
	aaK = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[7]))) = aaK + -1
	Fn2197(m, gX)
	a = m.M
	aY = gX
mS:
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = 0
	Dl = *(*int32)(unsafe.Add(a, _consts[5]))
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl+3836)))
	Dn = Dm + 4
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	mW = aY + -8
	*(*int32)(unsafe.Add(a, uint32(Do))) = mW
	Dp = aY + -4
	aaL = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Do | aaL&3
	*(*int32)(unsafe.Add(a, uint32(aY+16))) = Di
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = Di
	Dq = Dl + 3824
	aaM = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = aaM + 1
	*(*int32)(unsafe.Add(a, uint32(mW))) = Dm
	*(*int32)(unsafe.Add(a, uint32(Dn))) = mW
	gY = aY
mT:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gY
	if gY == 0 {
		c = cR
		goto b
	}
	mX = gY
mQ:
	Dr = *(*int32)(unsafe.Add(a, uint32(mX+4)))
	aaN = int32(*(*uint8)(unsafe.Add(a, uint32(Dr+87))))
	if aaN&2 != 0 {
		goto mU
	}
	aaO = *(*int32)(unsafe.Add(a, _consts[0]))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr+12)))
	Dt = Fn12692(m, Ds, 46)
	a = m.M
	if Dt != 0 {
		goto mV
	}
	Du = Ds
mW:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Du
	aaP = Fn4103(m, aaO, 16854865, b+352)
	a = m.M
	goto a
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Df = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < Df {
		goto I
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = Dg
	if Dg != 0 {
		goto I
	}
	Fn2144(m, gV)
	a = m.M
	goto I
mI:
	if mS == 0 {
		goto I
	}
	gV = mS
	goto dS
mL:
	aaG = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(cT+8+gU))) = aaG
	De = C7 + -1
	if De != 0 {
		C6 = mV
		gU = gU + 4
		C7 = De
		goto mJ
	}
	gV = mV
	goto dS
mX:
	gY = Dj
	goto mT
mR:
	Dk = Fn4220(m, 20187664)
	a = m.M
	if Dk == 0 {
		goto mX
	}
	aY = Dk
	goto mS
mU:
	aZ = *(*int32)(unsafe.Add(a, uint32(mX+8)))
	if uint32(aZ) < 1073741825 {
		goto mY
	}
	aaQ = Fn4137(m)
	a = m.M
	cW = 0
bq:
	if cW == 0 {
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aZ < 1 {
		goto mZ
	}
	Dv = m0
	gZ = 0
	Dw = aZ
m0:
	aaT = *(*int32)(unsafe.Add(a, uint32(Dv+12)))
	cX = *(*int32)(unsafe.Add(a, uint32(aaT+gZ)))
	Dx = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Dx {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = Dx + 1
m1:
	Dy = 0
	m1 = m.G0
	Dz = *(*int32)(unsafe.Add(a, _consts[1]))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz+788)))
	if uint32(DA) <= uint32(m1) {
		m2 = Dy
		goto dT
	}
	if uint32(m1) < uint32(DA+-16384) {
		m2 = Dy
		goto dT
	}
	aaU = Fn3723(m, Dz, 16932862)
	a = m.M
	m2 = base.B2i32(aaU != 0)
dT:
	m.G0 = m1
	if m2 != 0 {
		goto a
	}
	aaV = Fn3543(m, l0, cX, b+664, l3)
	a = m.M
	DB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < DB {
		goto dU
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = DC
	if DC != 0 {
		goto dU
	}
	Fn2144(m, cX)
	a = m.M
dU:
	if aaV != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aaW = *(*int32)(unsafe.Add(a, uint32(m3+8)))
	if aZ == aaW {
		goto m2
	}
	aaX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aaX, 16885311)
	a = m.M
	goto a
mV:
	Du = Dt + 1
	goto mW
mY:
	if aZ != 0 {
		goto m3
	}
	mY = 0
m4:
	if !(uint32(mY) < 4294967284) {
		aaR = Fn4137(m)
		a = m.M
		cW = 0
		goto bq
	}
	mZ = mY + 12
	cV = Fn4698(m, l3, mZ)
	a = m.M
	if cV != 0 {
		goto m5
	}
	aaS = Fn4137(m)
	a = m.M
	cW = 0
	goto bq
m3:
	mY = aZ<<2 + -4
	goto m4
m5:
	if mZ == 0 {
		goto m6
	}
	base.MemoryFill(m, cV, int32(0), mZ)
m6:
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = cV + 8
	*(*int32)(unsafe.Add(a, uint32(cV))) = aZ
	cW = cV
	goto bq
J:
	DG = *(*int32)(unsafe.Add(a, uint32(b)+668))
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+680))
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if DG != 0 {
		goto m7
	}
	aa2 = 0
	aa3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aa3, 16906771)
	a = m.M
	g1 = aa2
dV:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g1
	DH = 0
	if g1 == DH {
		goto a
	}
	c = DH
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	DE = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < DE {
		goto J
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = DF
	if DF != 0 {
		goto J
	}
	Fn2144(m, g0)
	a = m.M
	goto J
mZ:
	if m0 == 0 {
		goto J
	}
	g0 = m0
	goto dW
m2:
	aaY = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(cW+8+gZ))) = aaY
	DD = Dw + -1
	if DD != 0 {
		Dv = m3
		gZ = gZ + 4
		Dw = DD
		goto m0
	}
	g0 = m3
	goto dW
m7:
	B = Fn4698(m, l3, 48)
	a = m.M
	if B == 0 {
		g1 = 0
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 13
	*(*int32)(unsafe.Add(a, uint32(B+44))) = aa1
	*(*int32)(unsafe.Add(a, uint32(B+40))) = aa0
	*(*int32)(unsafe.Add(a, uint32(B+36))) = aaZ
	*(*int32)(unsafe.Add(a, uint32(B+32))) = d
	*(*int32)(unsafe.Add(a, uint32(B+12))) = cW
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cT
	*(*int32)(unsafe.Add(a, uint32(B+4))) = DG
	g1 = B
	goto dV
mr:
	abT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	abU = *(*int32)(unsafe.Add(a, _consts[1]))
	ES = Fn586(m, abU, l1, abT)
	a = m.M
	switch ES + 1 {
	case 0:
		c = ES
		goto b
	case 1:
		goto m8
	default:
	}
	eb = -1
	abV = *(*int32)(unsafe.Add(a, uint32(l0+772)))
	abW = Fn2158(m, l1, abV, b+684)
	a = m.M
	if abW < 0 {
		c = eb
		goto b
	}
	ET = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ET != 0 {
		nq = ET
		goto m9
	}
	EU = 0
	EV = 0
	he = *(*int32)(unsafe.Add(a, _consts[5]))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[6])))
	if hf == EV {
		goto na
	}
	abX = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[6]))) = abX
	abY = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[7]))) = abY + -1
	Fn2197(m, hf)
	a = m.M
	a4 = hf
nb:
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = 0
	EX = *(*int32)(unsafe.Add(a, _consts[5]))
	EY = *(*int32)(unsafe.Add(a, uint32(EX+3836)))
	EZ = EY + 4
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	np = a4 + -8
	*(*int32)(unsafe.Add(a, uint32(E0))) = np
	E1 = a4 + -4
	abZ = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(E1))) = E0 | abZ&3
	*(*int32)(unsafe.Add(a, uint32(a4+16))) = EU
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = EU
	E2 = EX + 3824
	ab0 = *(*int32)(unsafe.Add(a, uint32(E2)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = ab0 + 1
	*(*int32)(unsafe.Add(a, uint32(np))) = EY
	*(*int32)(unsafe.Add(a, uint32(EZ))) = np
	hg = a4
nc:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hg
	if hg == 0 {
		c = eb
		goto b
	}
	nq = hg
m9:
	E3 = *(*int32)(unsafe.Add(a, uint32(nq+4)))
	ab1 = int32(*(*uint8)(unsafe.Add(a, uint32(E3+87))))
	if ab1&2 != 0 {
		goto nd
	}
	ab2 = *(*int32)(unsafe.Add(a, _consts[0]))
	E4 = *(*int32)(unsafe.Add(a, uint32(E3+12)))
	E5 = Fn12692(m, E4, 46)
	a = m.M
	if E5 != 0 {
		goto ne
	}
	E6 = E4
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = E6
	ab3 = Fn4103(m, ab2, 16853466, b+400)
	a = m.M
	goto a
ng:
	g4 = DL
	goto mv
mt:
	DM = Fn4220(m, 20187664)
	a = m.M
	if DM == 0 {
		goto ng
	}
	a0 = DM
	goto mu
mw:
	a1 = *(*int32)(unsafe.Add(a, uint32(m5+8)))
	if uint32(a1) < 1073741825 {
		goto nh
	}
	abf = Fn4137(m)
	a = m.M
	cZ = 0
br:
	if cZ == 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if a1 < 1 {
		goto ni
	}
	DX = m8
	g5 = 0
	DY = a1
nj:
	abi = *(*int32)(unsafe.Add(a, uint32(DX+12)))
	c0 = *(*int32)(unsafe.Add(a, uint32(abi+g5)))
	DZ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < DZ {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = DZ + 1
nk:
	D0 = 0
	m9 = m.G0
	D1 = *(*int32)(unsafe.Add(a, _consts[1]))
	D2 = *(*int32)(unsafe.Add(a, uint32(D1+788)))
	if uint32(D2) <= uint32(m9) {
		na = D0
		goto dX
	}
	if uint32(m9) < uint32(D2+-16384) {
		na = D0
		goto dX
	}
	abj = Fn3723(m, D1, 16932621)
	a = m.M
	na = base.B2i32(abj != 0)
dX:
	m.G0 = m9
	if na != 0 {
		goto a
	}
	abk = Fn3584(m, l0, c0, b+664, l3)
	a = m.M
	D3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < D3 {
		goto dY
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = D4
	if D4 != 0 {
		goto dY
	}
	Fn2144(m, c0)
	a = m.M
dY:
	if abk != 0 {
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+684))
	abl = *(*int32)(unsafe.Add(a, uint32(nb+8)))
	if a1 == abl {
		goto nl
	}
	abm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, abm, 16883891)
	a = m.M
	goto a
mx:
	DW = DV + 1
	goto my
nh:
	if a1 != 0 {
		goto nm
	}
	m6 = 0
nn:
	if !(uint32(m6) < 4294967284) {
		abg = Fn4137(m)
		a = m.M
		cZ = 0
		goto br
	}
	m7 = m6 + 12
	cY = Fn4698(m, l3, m7)
	a = m.M
	if cY != 0 {
		goto no
	}
	abh = Fn4137(m)
	a = m.M
	cZ = 0
	goto br
nm:
	m6 = a1<<2 + -4
	goto nn
no:
	if m7 == 0 {
		goto np
	}
	base.MemoryFill(m, cY, int32(0), m7)
np:
	*(*int32)(unsafe.Add(a, uint32(cY+4))) = cY + 8
	*(*int32)(unsafe.Add(a, uint32(cY))) = a1
	cZ = cY
	goto br
K:
	abo = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	abp = Fn2158(m, l1, abo, b+684)
	a = m.M
	if abp < 0 {
		c = d9
		goto b
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if D8 != 0 {
		nd = D8
		goto nq
	}
	D9 = 0
	Ea = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[5]))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[6])))
	if g8 == Ea {
		goto nr
	}
	abq = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[6]))) = abq
	abr = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[7]))) = abr + -1
	Fn2197(m, g8)
	a = m.M
	a2 = g8
ns:
	*(*int32)(unsafe.Add(a, uint32(a2+12))) = 0
	Ec = *(*int32)(unsafe.Add(a, _consts[5]))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec+3836)))
	Ee = Ed + 4
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)))
	nc = a2 + -8
	*(*int32)(unsafe.Add(a, uint32(Ef))) = nc
	Eg = a2 + -4
	abs = *(*int32)(unsafe.Add(a, uint32(Eg)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = Ef | abs&3
	*(*int32)(unsafe.Add(a, uint32(a2+16))) = D9
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = D9
	Eh = Ec + 3824
	abt = *(*int32)(unsafe.Add(a, uint32(Eh)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = abt + 1
	*(*int32)(unsafe.Add(a, uint32(nc))) = Ed
	*(*int32)(unsafe.Add(a, uint32(Ee))) = nc
	g9 = a2
nt:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g9
	if g9 == 0 {
		c = d9
		goto b
	}
	nd = g9
nq:
	Ei = *(*int32)(unsafe.Add(a, uint32(nd+4)))
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(Ei+87))))
	if abu&2 != 0 {
		goto nu
	}
	abv = *(*int32)(unsafe.Add(a, _consts[0]))
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei+12)))
	Ek = Fn12692(m, Ej, 46)
	a = m.M
	if Ek != 0 {
		goto nv
	}
	El = Ej
nw:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = El
	abw = Fn4103(m, abv, 16851678, b+384)
	a = m.M
	goto a
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	D6 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < D6 {
		goto K
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = D7
	if D7 != 0 {
		goto K
	}
	Fn2144(m, g6)
	a = m.M
	goto K
ni:
	if m8 == 0 {
		goto K
	}
	g6 = m8
	goto dZ
nl:
	abn = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(cZ+8+g5))) = abn
	D5 = DY + -1
	if D5 != 0 {
		DX = nb
		g5 = g5 + 4
		DY = D5
		goto nj
	}
	g6 = nb
	goto dZ
nx:
	g9 = Ea
	goto nt
nr:
	Eb = Fn4220(m, 20187664)
	a = m.M
	if Eb == 0 {
		goto nx
	}
	a2 = Eb
	goto ns
nu:
	a3 = *(*int32)(unsafe.Add(a, uint32(nd+8)))
	if uint32(a3) < 1073741825 {
		goto ny
	}
	abx = Fn4137(m)
	a = m.M
	c2 = 0
bs:
	if c2 == 0 {
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if a3 < 1 {
		goto nz
	}
	Em = ng
	ha = 0
	En = a3
nA:
	abA = *(*int32)(unsafe.Add(a, uint32(Em+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(abA+ha)))
	Eo = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Eo {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = Eo + 1
nB:
	Ep = 0
	nh = m.G0
	Eq = *(*int32)(unsafe.Add(a, _consts[1]))
	Er = *(*int32)(unsafe.Add(a, uint32(Eq+788)))
	if uint32(Er) <= uint32(nh) {
		ni = Ep
		goto d0
	}
	if uint32(nh) < uint32(Er+-16384) {
		ni = Ep
		goto d0
	}
	abB = Fn3723(m, Eq, 16932621)
	a = m.M
	ni = base.B2i32(abB != 0)
d0:
	m.G0 = nh
	if ni != 0 {
		goto a
	}
	abC = Fn3543(m, l0, c3, b+664, l3)
	a = m.M
	Es = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Es {
		goto d1
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Et
	if Et != 0 {
		goto d1
	}
	Fn2144(m, c3)
	a = m.M
d1:
	if abC != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+684))
	abD = *(*int32)(unsafe.Add(a, uint32(nj+8)))
	if a3 == abD {
		goto nC
	}
	abE = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, abE, 16882065)
	a = m.M
	goto a
nv:
	El = Ek + 1
	goto nw
ny:
	if a3 != 0 {
		goto nD
	}
	ne = 0
nE:
	if !(uint32(ne) < 4294967284) {
		aby = Fn4137(m)
		a = m.M
		c2 = 0
		goto bs
	}
	nf = ne + 12
	c1 = Fn4698(m, l3, nf)
	a = m.M
	if c1 != 0 {
		goto nF
	}
	abz = Fn4137(m)
	a = m.M
	c2 = 0
	goto bs
nD:
	ne = a3<<2 + -4
	goto nE
nF:
	if nf == 0 {
		goto nG
	}
	base.MemoryFill(m, c1, int32(0), nf)
nG:
	*(*int32)(unsafe.Add(a, uint32(c1+4))) = c1 + 8
	*(*int32)(unsafe.Add(a, uint32(c1))) = a3
	c2 = c1
	goto bs
L:
	abG = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	abH = Fn2158(m, l1, abG, b+684)
	a = m.M
	if abH < 0 {
		c = d9
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if c4 == 0 {
		goto nH
	}
	if c4 != 20198636 {
		goto nI
	}
nH:
	if c4 == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Ex = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Ex {
		goto bt
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Ey
	if Ey != 0 {
		goto bt
	}
	Fn2144(m, c4)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
M:
	abL = *(*int32)(unsafe.Add(a, uint32(b)+672))
	abM = *(*int32)(unsafe.Add(a, uint32(b)+676))
	abN = *(*int32)(unsafe.Add(a, uint32(b)+680))
	abO = *(*int32)(unsafe.Add(a, uint32(b)+668))
	EH = 48
	EI = 4
	ea = *(*int32)(unsafe.Add(a, uint32(l3+EI)))
	EJ = *(*int32)(unsafe.Add(a, uint32(ea+EI)))
	EK = EJ + EH
	abP = *(*int32)(unsafe.Add(a, uint32(ea)))
	if uint32(abP) < uint32(EK) {
		goto nJ
	}
	abQ = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	EM = ea
	EN = EJ
	EO = EK
	EP = abQ
nK:
	*(*int32)(unsafe.Add(a, uint32(EM+4))) = EO
	EQ = EP + EN
	if EQ != 0 {
		goto nL
	}
nM:
	abR = Fn4137(m)
	a = m.M
	v = abR
nN:
	if v == 0 {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = abO
	*(*int32)(unsafe.Add(a, uint32(v+8))) = c2
	*(*int32)(unsafe.Add(a, uint32(v+4))) = cZ
	*(*int32)(unsafe.Add(a, uint32(v))) = 14
	*(*int32)(unsafe.Add(a, uint32(v+44))) = abL
	*(*int32)(unsafe.Add(a, uint32(v+40))) = abM
	*(*int32)(unsafe.Add(a, uint32(v+36))) = abN
	*(*int32)(unsafe.Add(a, uint32(v+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	c = 0
	goto b
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Ev = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < Ev {
		goto L
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = Ew
	if Ew != 0 {
		goto L
	}
	Fn2144(m, hb)
	a = m.M
	goto L
nz:
	if ng == 0 {
		goto L
	}
	hb = ng
	goto d2
nC:
	abF = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(c2+8+ha))) = abF
	Eu = En + -1
	if Eu != 0 {
		Em = nj
		ha = ha + 4
		En = Eu
		goto nA
	}
	hb = nj
	goto d2
nI:
	Ez = 0
	nk = m.G0
	EA = *(*int32)(unsafe.Add(a, _consts[1]))
	EB = *(*int32)(unsafe.Add(a, uint32(EA+788)))
	if uint32(EB) <= uint32(nk) {
		nl = Ez
		goto d3
	}
	if uint32(nk) < uint32(EB+-16384) {
		nl = Ez
		goto d3
	}
	abI = Fn3723(m, EA, 16932621)
	a = m.M
	nl = base.B2i32(abI != 0)
d3:
	m.G0 = nk
	if nl != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	nm = b + 668
	EC = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	if EC == 20225472 {
		goto d4
	}
	if EC == 20154224 {
		goto d4
	}
	abJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, abJ, 16859693)
	a = m.M
	hc = -1
bu:
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if hd == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	EF = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < EF {
		goto M
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = EG
	if EG != 0 {
		goto M
	}
	Fn2144(m, hd)
	a = m.M
	goto M
d4:
	if c5 == 20198636 {
		ED = 0
		*(*int32)(unsafe.Add(a, uint32(nm))) = ED
		hc = ED
		goto bu
	}
	abK = Fn4699(m, l3, c5)
	a = m.M
	if !(0 <= abK) {
		*(*int32)(unsafe.Add(a, uint32(nm))) = 0
		hc = -1
		goto bu
	}
	EE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < EE {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = EE + 1
nP:
	*(*int32)(unsafe.Add(a, uint32(nm))) = c5
	hc = 0
	goto bu
nO:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
nL:
	abS = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ER = *(*int32)(unsafe.Add(a, uint32(abS+8)))
	if ER == 0 {
		goto nQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = ER
nQ:
	v = EQ
	goto nN
nJ:
	I = Fn2362(m, 8208)
	a = m.M
	if I == 0 {
		goto nM
	}
	EL = 8
	*(*int32)(unsafe.Add(a, uint32(I+EL))) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = 8192
	nn = I + 16
	*(*int32)(unsafe.Add(a, uint32(I+12))) = nn
	*(*int32)(unsafe.Add(a, uint32(ea+EL))) = I
	no = (I+23)&-8 - nn
	*(*int32)(unsafe.Add(a, uint32(I+4))) = no
	EM = I
	EN = no
	EO = no + EH
	EP = nn
	goto nK
m8:
	acI = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	acJ = *(*int32)(unsafe.Add(a, _consts[1]))
	F2 = Fn586(m, acJ, l1, acI)
	a = m.M
	switch F2 + 1 {
	case 0:
		c = F2
		goto b
	case 1:
		goto nR
	default:
	}
	hq = -1
	acK = *(*int32)(unsafe.Add(a, uint32(l0+932)))
	acL = Fn2158(m, l1, acK, b+684)
	a = m.M
	if acL < 0 {
		c = hq
		goto b
	}
	acM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if acM != 0 {
		goto nS
	}
	acN = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, acN, 16899669)
	a = m.M
	c = hq
	goto b
nT:
	hg = EV
	goto nc
na:
	EW = Fn4220(m, 20187664)
	a = m.M
	if EW == 0 {
		goto nT
	}
	a4 = EW
	goto nb
nd:
	a5 = *(*int32)(unsafe.Add(a, uint32(nq+8)))
	if uint32(a5) < 1073741825 {
		goto nU
	}
	ab4 = Fn4137(m)
	a = m.M
	c7 = 0
bv:
	if c7 == 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if a5 < 1 {
		goto nV
	}
	E7 = nt
	hh = 0
	E8 = a5
nW:
	ab7 = *(*int32)(unsafe.Add(a, uint32(E7+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ab7+hh)))
	E9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < E9 {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = E9 + 1
nX:
	Fa = 0
	nu = m.G0
	Fb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb+788)))
	if uint32(Fc) <= uint32(nu) {
		nv = Fa
		goto d5
	}
	if uint32(nu) < uint32(Fc+-16384) {
		nv = Fa
		goto d5
	}
	ab8 = Fn3723(m, Fb, 16932586)
	a = m.M
	nv = base.B2i32(ab8 != 0)
d5:
	m.G0 = nu
	if nv != 0 {
		goto a
	}
	ab9 = Fn3584(m, l0, c8, b+664, l3)
	a = m.M
	Fd = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Fd {
		goto d6
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Fe
	if Fe != 0 {
		goto d6
	}
	Fn2144(m, c8)
	a = m.M
d6:
	if ab9 != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aca = *(*int32)(unsafe.Add(a, uint32(nw+8)))
	if a5 == aca {
		goto nY
	}
	acb = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, acb, 16883886)
	a = m.M
	goto a
ne:
	E6 = E5 + 1
	goto nf
nU:
	if a5 != 0 {
		goto nZ
	}
	nr = 0
n0:
	if !(uint32(nr) < 4294967284) {
		ab5 = Fn4137(m)
		a = m.M
		c7 = 0
		goto bv
	}
	ns = nr + 12
	c6 = Fn4698(m, l3, ns)
	a = m.M
	if c6 != 0 {
		goto n1
	}
	ab6 = Fn4137(m)
	a = m.M
	c7 = 0
	goto bv
nZ:
	nr = a5<<2 + -4
	goto n0
n1:
	if ns == 0 {
		goto n2
	}
	base.MemoryFill(m, c6, int32(0), ns)
n2:
	*(*int32)(unsafe.Add(a, uint32(c6+4))) = c6 + 8
	*(*int32)(unsafe.Add(a, uint32(c6))) = a5
	c7 = c6
	goto bv
N:
	acd = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	ace = Fn2158(m, l1, acd, b+684)
	a = m.M
	if ace < 0 {
		c = eb
		goto b
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Fi != 0 {
		ny = Fi
		goto n3
	}
	Fj = 0
	Fk = 0
	hj = *(*int32)(unsafe.Add(a, _consts[5]))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[6])))
	if hk == Fk {
		goto n4
	}
	acf = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[6]))) = acf
	acg = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[7]))) = acg + -1
	Fn2197(m, hk)
	a = m.M
	a6 = hk
n5:
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = 0
	Fm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm+3836)))
	Fo = Fn + 4
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	nx = a6 + -8
	*(*int32)(unsafe.Add(a, uint32(Fp))) = nx
	Fq = a6 + -4
	ach = *(*int32)(unsafe.Add(a, uint32(Fq)))
	*(*int32)(unsafe.Add(a, uint32(Fq))) = Fp | ach&3
	*(*int32)(unsafe.Add(a, uint32(a6+16))) = Fj
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = Fj
	Fr = Fm + 3824
	aci = *(*int32)(unsafe.Add(a, uint32(Fr)))
	*(*int32)(unsafe.Add(a, uint32(Fr))) = aci + 1
	*(*int32)(unsafe.Add(a, uint32(nx))) = Fn
	*(*int32)(unsafe.Add(a, uint32(Fo))) = nx
	hl = a6
n6:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hl
	if hl == 0 {
		c = eb
		goto b
	}
	ny = hl
n3:
	Fs = *(*int32)(unsafe.Add(a, uint32(ny+4)))
	acj = int32(*(*uint8)(unsafe.Add(a, uint32(Fs+87))))
	if acj&2 != 0 {
		goto n7
	}
	ack = *(*int32)(unsafe.Add(a, _consts[0]))
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs+12)))
	Fu = Fn12692(m, Ft, 46)
	a = m.M
	if Fu != 0 {
		goto n8
	}
	Fv = Ft
n9:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Fv
	acl = Fn4103(m, ack, 16851673, b+416)
	a = m.M
	goto a
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < Fg {
		goto N
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = Fh
	if Fh != 0 {
		goto N
	}
	Fn2144(m, hi)
	a = m.M
	goto N
nV:
	if nt == 0 {
		goto N
	}
	hi = nt
	goto d7
nY:
	acc = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(c7+8+hh))) = acc
	Ff = E8 + -1
	if Ff != 0 {
		E7 = nw
		hh = hh + 4
		E8 = Ff
		goto nW
	}
	hi = nw
	goto d7
oa:
	hl = Fk
	goto n6
n4:
	Fl = Fn4220(m, 20187664)
	a = m.M
	if Fl == 0 {
		goto oa
	}
	a6 = Fl
	goto n5
n7:
	a7 = *(*int32)(unsafe.Add(a, uint32(ny+8)))
	if uint32(a7) < 1073741825 {
		goto ob
	}
	acm = Fn4137(m)
	a = m.M
	da = 0
bw:
	if da == 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if a7 < 1 {
		goto oc
	}
	Fw = nB
	hm = 0
	Fx = a7
od:
	acp = *(*int32)(unsafe.Add(a, uint32(Fw+12)))
	db = *(*int32)(unsafe.Add(a, uint32(acp+hm)))
	Fy = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Fy {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = Fy + 1
oe:
	Fz = 0
	nC = m.G0
	FA = *(*int32)(unsafe.Add(a, _consts[1]))
	FB = *(*int32)(unsafe.Add(a, uint32(FA+788)))
	if uint32(FB) <= uint32(nC) {
		nD = Fz
		goto d8
	}
	if uint32(nC) < uint32(FB+-16384) {
		nD = Fz
		goto d8
	}
	acq = Fn3723(m, FA, 16932586)
	a = m.M
	nD = base.B2i32(acq != 0)
d8:
	m.G0 = nC
	if nD != 0 {
		goto a
	}
	acr = Fn3543(m, l0, db, b+664, l3)
	a = m.M
	FC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < FC {
		goto d9
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = FD
	if FD != 0 {
		goto d9
	}
	Fn2144(m, db)
	a = m.M
d9:
	if acr != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b)+684))
	acs = *(*int32)(unsafe.Add(a, uint32(nE+8)))
	if a7 == acs {
		goto of
	}
	act = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, act, 16882060)
	a = m.M
	goto a
n8:
	Fv = Fu + 1
	goto n9
ob:
	if a7 != 0 {
		goto og
	}
	nz = 0
oh:
	if !(uint32(nz) < 4294967284) {
		acn = Fn4137(m)
		a = m.M
		da = 0
		goto bw
	}
	nA = nz + 12
	c9 = Fn4698(m, l3, nA)
	a = m.M
	if c9 != 0 {
		goto oi
	}
	aco = Fn4137(m)
	a = m.M
	da = 0
	goto bw
og:
	nz = a7<<2 + -4
	goto oh
oi:
	if nA == 0 {
		goto oj
	}
	base.MemoryFill(m, c9, int32(0), nA)
oj:
	*(*int32)(unsafe.Add(a, uint32(c9+4))) = c9 + 8
	*(*int32)(unsafe.Add(a, uint32(c9))) = a7
	da = c9
	goto bw
O:
	acv = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	acw = Fn2158(m, l1, acv, b+684)
	a = m.M
	if acw < 0 {
		c = eb
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dc == 0 {
		goto ok
	}
	if dc != 20198636 {
		goto ol
	}
ok:
	if dc == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	FH = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < FH {
		goto bx
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = FI
	if FI != 0 {
		goto bx
	}
	Fn2144(m, dc)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
P:
	acA = *(*int32)(unsafe.Add(a, uint32(b)+672))
	acB = *(*int32)(unsafe.Add(a, uint32(b)+676))
	acC = *(*int32)(unsafe.Add(a, uint32(b)+680))
	acD = *(*int32)(unsafe.Add(a, uint32(b)+668))
	FR = 48
	FS = 4
	ec = *(*int32)(unsafe.Add(a, uint32(l3+FS)))
	FT = *(*int32)(unsafe.Add(a, uint32(ec+FS)))
	FU = FT + FR
	acE = *(*int32)(unsafe.Add(a, uint32(ec)))
	if uint32(acE) < uint32(FU) {
		goto om
	}
	acF = *(*int32)(unsafe.Add(a, uint32(ec+12)))
	FW = ec
	FX = FT
	FY = FU
	FZ = acF
on:
	*(*int32)(unsafe.Add(a, uint32(FW+4))) = FY
	F0 = FZ + FX
	if F0 != 0 {
		goto oo
	}
op:
	acG = Fn4137(m)
	a = m.M
	w = acG
oq:
	if w == 0 {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(w+12))) = acD
	*(*int32)(unsafe.Add(a, uint32(w+8))) = da
	*(*int32)(unsafe.Add(a, uint32(w+4))) = c7
	*(*int32)(unsafe.Add(a, uint32(w))) = 15
	*(*int32)(unsafe.Add(a, uint32(w+44))) = acA
	*(*int32)(unsafe.Add(a, uint32(w+40))) = acB
	*(*int32)(unsafe.Add(a, uint32(w+36))) = acC
	*(*int32)(unsafe.Add(a, uint32(w+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	c = 0
	goto b
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	FF = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < FF {
		goto O
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = FG
	if FG != 0 {
		goto O
	}
	Fn2144(m, hn)
	a = m.M
	goto O
oc:
	if nB == 0 {
		goto O
	}
	hn = nB
	goto ea
of:
	acu = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(da+8+hm))) = acu
	FE = Fx + -1
	if FE != 0 {
		Fw = nE
		hm = hm + 4
		Fx = FE
		goto od
	}
	hn = nE
	goto ea
ol:
	FJ = 0
	nF = m.G0
	FK = *(*int32)(unsafe.Add(a, _consts[1]))
	FL = *(*int32)(unsafe.Add(a, uint32(FK+788)))
	if uint32(FL) <= uint32(nF) {
		nG = FJ
		goto eb
	}
	if uint32(nF) < uint32(FL+-16384) {
		nG = FJ
		goto eb
	}
	acx = Fn3723(m, FK, 16932586)
	a = m.M
	nG = base.B2i32(acx != 0)
eb:
	m.G0 = nF
	if nG != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+684))
	nH = b + 668
	FM = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	if FM == 20225472 {
		goto ec
	}
	if FM == 20154224 {
		goto ec
	}
	acy = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, acy, 16859693)
	a = m.M
	ho = -1
by:
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if hp == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	FP = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < FP {
		goto P
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = FQ
	if FQ != 0 {
		goto P
	}
	Fn2144(m, hp)
	a = m.M
	goto P
ec:
	if dd == 20198636 {
		FN = 0
		*(*int32)(unsafe.Add(a, uint32(nH))) = FN
		ho = FN
		goto by
	}
	acz = Fn4699(m, l3, dd)
	a = m.M
	if !(0 <= acz) {
		*(*int32)(unsafe.Add(a, uint32(nH))) = 0
		ho = -1
		goto by
	}
	FO = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < FO {
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = FO + 1
os:
	*(*int32)(unsafe.Add(a, uint32(nH))) = dd
	ho = 0
	goto by
or:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
oo:
	acH = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	F1 = *(*int32)(unsafe.Add(a, uint32(acH+8)))
	if F1 == 0 {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = F1
ot:
	w = F0
	goto oq
om:
	J = Fn2362(m, 8208)
	a = m.M
	if J == 0 {
		goto op
	}
	FV = 8
	*(*int32)(unsafe.Add(a, uint32(J+FV))) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 8192
	nI = J + 16
	*(*int32)(unsafe.Add(a, uint32(J+12))) = nI
	*(*int32)(unsafe.Add(a, uint32(ec+FV))) = J
	nJ = (J+23)&-8 - nI
	*(*int32)(unsafe.Add(a, uint32(J+4))) = nJ
	FW = J
	FX = nJ
	FY = nJ + FR
	FZ = nI
	goto on
nR:
	ade = *(*int32)(unsafe.Add(a, uint32(l0+452)))
	adf = *(*int32)(unsafe.Add(a, _consts[1]))
	Gz = Fn586(m, adf, l1, ade)
	a = m.M
	switch Gz + 1 {
	case 0:
		c = Gz
		goto b
	case 1:
		goto ou
	default:
	}
	GA = -1
	adg = *(*int32)(unsafe.Add(a, uint32(l0+716)))
	adh = Fn2158(m, l1, adg, b+684)
	a = m.M
	if adh < 0 {
		c = GA
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dh == 0 {
		goto ov
	}
	if dh != 20198636 {
		goto ow
	}
ov:
	if dh == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	GB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < GB {
		goto bz
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = GC
	if GC != 0 {
		goto bz
	}
	Fn2144(m, dh)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
Q:
	adl = *(*int32)(unsafe.Add(a, uint32(l0+652)))
	adm = Fn2158(m, l1, adl, b+684)
	a = m.M
	if adm < 0 {
		c = GA
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if di == 0 {
		goto ox
	}
	if di != 20198636 {
		goto oy
	}
ox:
	if di == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	GI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < GI {
		goto bA
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = GJ
	if GJ != 0 {
		goto bA
	}
	Fn2144(m, di)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
R:
	adq = *(*int32)(unsafe.Add(a, uint32(b)+672))
	adr = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ads = *(*int32)(unsafe.Add(a, uint32(b)+680))
	adt = *(*int32)(unsafe.Add(a, uint32(b)+664))
	adu = *(*int32)(unsafe.Add(a, uint32(b)+668))
	GP = 48
	GQ = 4
	ed = *(*int32)(unsafe.Add(a, uint32(l3+GQ)))
	GR = *(*int32)(unsafe.Add(a, uint32(ed+GQ)))
	GS = GR + GP
	adv = *(*int32)(unsafe.Add(a, uint32(ed)))
	if uint32(adv) < uint32(GS) {
		goto oz
	}
	adw = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	GU = ed
	GV = GR
	GW = GS
	GX = adw
oA:
	*(*int32)(unsafe.Add(a, uint32(GU+4))) = GW
	GY = GX + GV
	if GY != 0 {
		goto oB
	}
oC:
	adx = Fn4137(m)
	a = m.M
	C = adx
oD:
	if C == 0 {
		goto oE
	}
	*(*int32)(unsafe.Add(a, uint32(C+8))) = adt
	*(*int32)(unsafe.Add(a, uint32(C+4))) = adu
	*(*int32)(unsafe.Add(a, uint32(C))) = 17
	*(*int32)(unsafe.Add(a, uint32(C+44))) = adq
	*(*int32)(unsafe.Add(a, uint32(C+40))) = adr
	*(*int32)(unsafe.Add(a, uint32(C+36))) = ads
	*(*int32)(unsafe.Add(a, uint32(C+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	c = 0
	goto b
nS:
	F3 = 0
	nK = m.G0
	F4 = *(*int32)(unsafe.Add(a, _consts[1]))
	F5 = *(*int32)(unsafe.Add(a, uint32(F4+788)))
	if uint32(F5) <= uint32(nK) {
		nL = F3
		goto ed
	}
	if uint32(nK) < uint32(F5+-16384) {
		nL = F3
		goto ed
	}
	acO = Fn3723(m, F4, 16932651)
	a = m.M
	nL = base.B2i32(acO != 0)
ed:
	m.G0 = nK
	if nL != 0 {
		goto a
	}
	acP = *(*int32)(unsafe.Add(a, uint32(b)+684))
	acQ = Fn3546(m, l0, acP, b+668, l3)
	a = m.M
	if acQ != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if hr == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	F6 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < F6 {
		goto bB
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = F7
	if F7 != 0 {
		goto bB
	}
	Fn2144(m, hr)
	a = m.M
bB:
	acR = *(*int32)(unsafe.Add(a, uint32(l0+648)))
	acS = Fn2158(m, l1, acR, b+684)
	a = m.M
	if acS < 0 {
		c = hq
		goto b
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if F8 != 0 {
		nN = F8
		goto oF
	}
	F9 = 0
	Ga = 0
	hs = *(*int32)(unsafe.Add(a, _consts[5]))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[6])))
	if ht == Ga {
		goto oG
	}
	acT = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[6]))) = acT
	acU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[7]))) = acU + -1
	Fn2197(m, ht)
	a = m.M
	a8 = ht
oH:
	*(*int32)(unsafe.Add(a, uint32(a8+12))) = 0
	Gc = *(*int32)(unsafe.Add(a, _consts[5]))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc+3836)))
	Ge = Gd + 4
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	nM = a8 + -8
	*(*int32)(unsafe.Add(a, uint32(Gf))) = nM
	Gg = a8 + -4
	acV = *(*int32)(unsafe.Add(a, uint32(Gg)))
	*(*int32)(unsafe.Add(a, uint32(Gg))) = Gf | acV&3
	*(*int32)(unsafe.Add(a, uint32(a8+16))) = F9
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = F9
	Gh = Gc + 3824
	acW = *(*int32)(unsafe.Add(a, uint32(Gh)))
	*(*int32)(unsafe.Add(a, uint32(Gh))) = acW + 1
	*(*int32)(unsafe.Add(a, uint32(nM))) = Gd
	*(*int32)(unsafe.Add(a, uint32(Ge))) = nM
	hu = a8
oI:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hu
	if hu == 0 {
		c = hq
		goto b
	}
	nN = hu
oF:
	Gi = *(*int32)(unsafe.Add(a, uint32(nN+4)))
	acX = int32(*(*uint8)(unsafe.Add(a, uint32(Gi+87))))
	if acX&2 != 0 {
		goto oJ
	}
	acY = *(*int32)(unsafe.Add(a, _consts[0]))
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi+12)))
	Gk = Fn12692(m, Gj, 46)
	a = m.M
	if Gk != 0 {
		goto oK
	}
	Gl = Gj
oL:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = Gl
	acZ = Fn4103(m, acY, 16854183, b+432)
	a = m.M
	goto a
oM:
	hu = Ga
	goto oI
oG:
	Gb = Fn4220(m, 20187664)
	a = m.M
	if Gb == 0 {
		goto oM
	}
	a8 = Gb
	goto oH
oJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(nN+8)))
	if uint32(a9) < 1073741825 {
		goto oN
	}
	ac0 = Fn4137(m)
	a = m.M
	df = 0
bC:
	if df == 0 {
		goto a
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if a9 < 1 {
		goto oO
	}
	Gm = nQ
	hv = 0
	Gn = a9
oP:
	ac3 = *(*int32)(unsafe.Add(a, uint32(Gm+12)))
	dg = *(*int32)(unsafe.Add(a, uint32(ac3+hv)))
	Go = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Go {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = Go + 1
oQ:
	Gp = 0
	nR = m.G0
	Gq = *(*int32)(unsafe.Add(a, _consts[1]))
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq+788)))
	if uint32(Gr) <= uint32(nR) {
		nS = Gp
		goto ee
	}
	if uint32(nR) < uint32(Gr+-16384) {
		nS = Gp
		goto ee
	}
	ac4 = Fn3723(m, Gq, 16932651)
	a = m.M
	nS = base.B2i32(ac4 != 0)
ee:
	m.G0 = nR
	if nS != 0 {
		goto a
	}
	ac5 = Fn3585(m, l0, dg, b+664, l3)
	a = m.M
	Gs = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Gs {
		goto ef
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Gt
	if Gt != 0 {
		goto ef
	}
	Fn2144(m, dg)
	a = m.M
ef:
	if ac5 != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ac6 = *(*int32)(unsafe.Add(a, uint32(nT+8)))
	if a9 == ac6 {
		goto oR
	}
	ac7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ac7, 16884616)
	a = m.M
	goto a
oK:
	Gl = Gk + 1
	goto oL
oN:
	if a9 != 0 {
		goto oS
	}
	nO = 0
oT:
	if !(uint32(nO) < 4294967284) {
		ac1 = Fn4137(m)
		a = m.M
		df = 0
		goto bC
	}
	nP = nO + 12
	de = Fn4698(m, l3, nP)
	a = m.M
	if de != 0 {
		goto oU
	}
	ac2 = Fn4137(m)
	a = m.M
	df = 0
	goto bC
oS:
	nO = a9<<2 + -4
	goto oT
oU:
	if nP == 0 {
		goto oV
	}
	base.MemoryFill(m, de, int32(0), nP)
oV:
	*(*int32)(unsafe.Add(a, uint32(de+4))) = de + 8
	*(*int32)(unsafe.Add(a, uint32(de))) = a9
	df = de
	goto bC
S:
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+668))
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	ada = *(*int32)(unsafe.Add(a, uint32(b)+676))
	adb = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if Gx != 0 {
		goto oW
	}
	adc = 0
	add = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, add, 16899631)
	a = m.M
	hx = adc
eg:
	*(*int32)(unsafe.Add(a, uint32(l2))) = hx
	Gy = 0
	if hx == Gy {
		goto a
	}
	c = Gy
	goto b
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Gv = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Gv {
		goto S
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Gw
	if Gw != 0 {
		goto S
	}
	Fn2144(m, hw)
	a = m.M
	goto S
oO:
	if nQ == 0 {
		goto S
	}
	hw = nQ
	goto eh
oR:
	ac8 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(df+8+hv))) = ac8
	Gu = Gn + -1
	if Gu != 0 {
		Gm = nT
		hv = hv + 4
		Gn = Gu
		goto oP
	}
	hw = nT
	goto eh
oW:
	K = Fn4698(m, l3, 48)
	a = m.M
	if K == 0 {
		hx = 0
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 16
	*(*int32)(unsafe.Add(a, uint32(K+44))) = adb
	*(*int32)(unsafe.Add(a, uint32(K+40))) = ada
	*(*int32)(unsafe.Add(a, uint32(K+36))) = ac9
	*(*int32)(unsafe.Add(a, uint32(K+32))) = d
	*(*int32)(unsafe.Add(a, uint32(K+8))) = df
	*(*int32)(unsafe.Add(a, uint32(K+4))) = Gx
	hx = K
	goto eg
ou:
	adz = *(*int32)(unsafe.Add(a, uint32(l0+504)))
	adA = *(*int32)(unsafe.Add(a, _consts[1]))
	G1 = Fn586(m, adA, l1, adz)
	a = m.M
	switch G1 + 1 {
	case 0:
		c = G1
		goto b
	case 1:
		goto oX
	default:
	}
	adB = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	adC = Fn2158(m, l1, adB, b+684)
	a = m.M
	if 0 <= adC {
		goto oY
	}
	c = -1
	goto b
ow:
	GD = 0
	nU = m.G0
	GE = *(*int32)(unsafe.Add(a, _consts[1]))
	GF = *(*int32)(unsafe.Add(a, uint32(GE+788)))
	if uint32(GF) <= uint32(nU) {
		nV = GD
		goto ei
	}
	if uint32(nU) < uint32(GF+-16384) {
		nV = GD
		goto ei
	}
	adi = Fn3723(m, GE, 16933070)
	a = m.M
	nV = base.B2i32(adi != 0)
ei:
	m.G0 = nU
	if nV != 0 {
		goto a
	}
	adj = *(*int32)(unsafe.Add(a, uint32(b)+684))
	adk = Fn3546(m, l0, adj, b+668, l3)
	a = m.M
	if adk != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if hy == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	GG = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < GG {
		goto Q
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = GH
	if GH != 0 {
		goto Q
	}
	Fn2144(m, hy)
	a = m.M
	goto Q
oy:
	GK = 0
	nW = m.G0
	GL = *(*int32)(unsafe.Add(a, _consts[1]))
	GM = *(*int32)(unsafe.Add(a, uint32(GL+788)))
	if uint32(GM) <= uint32(nW) {
		nX = GK
		goto ej
	}
	if uint32(nW) < uint32(GM+-16384) {
		nX = GK
		goto ej
	}
	adn = Fn3723(m, GL, 16933070)
	a = m.M
	nX = base.B2i32(adn != 0)
ej:
	m.G0 = nW
	if nX != 0 {
		goto a
	}
	ado = *(*int32)(unsafe.Add(a, uint32(b)+684))
	adp = Fn3546(m, l0, ado, b+664, l3)
	a = m.M
	if adp != 0 {
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if hz == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	GN = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < GN {
		goto R
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = GO
	if GO != 0 {
		goto R
	}
	Fn2144(m, hz)
	a = m.M
	goto R
oE:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
oB:
	ady = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	GZ = *(*int32)(unsafe.Add(a, uint32(ady+8)))
	if GZ == 0 {
		goto oZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = GZ
oZ:
	C = GY
	goto oD
oz:
	L = Fn2362(m, 8208)
	a = m.M
	if L == 0 {
		goto oC
	}
	GT = 8
	*(*int32)(unsafe.Add(a, uint32(L+GT))) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = 8192
	nY = L + 16
	*(*int32)(unsafe.Add(a, uint32(L+12))) = nY
	*(*int32)(unsafe.Add(a, uint32(ed+GT))) = L
	nZ = (L+23)&-8 - nY
	*(*int32)(unsafe.Add(a, uint32(L+4))) = nZ
	GU = L
	GV = nZ
	GW = nZ + GP
	GX = nY
	goto oA
oX:
	aeS = *(*int32)(unsafe.Add(a, uint32(l0+500)))
	aeT = *(*int32)(unsafe.Add(a, _consts[1]))
	IP = Fn586(m, aeT, l1, aeS)
	a = m.M
	switch IP + 1 {
	case 0:
		c = IP
		goto b
	case 1:
		goto o0
	default:
	}
	aeU = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	aeV = Fn2158(m, l1, aeU, b+684)
	a = m.M
	if 0 <= aeV {
		goto o1
	}
	c = -1
	goto b
oY:
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if G2 != 0 {
		n1 = G2
		goto ek
	}
	G3 = 0
	G4 = 0
	hA = *(*int32)(unsafe.Add(a, _consts[5]))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[6])))
	if hB == G4 {
		goto o2
	}
	adD = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[6]))) = adD
	adE = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[7]))) = adE + -1
	Fn2197(m, hB)
	a = m.M
	ba = hB
o3:
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = 0
	G6 = *(*int32)(unsafe.Add(a, _consts[5]))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6+3836)))
	G8 = G7 + 4
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	n0 = ba + -8
	*(*int32)(unsafe.Add(a, uint32(G9))) = n0
	Ha = ba + -4
	adF = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(Ha))) = G9 | adF&3
	*(*int32)(unsafe.Add(a, uint32(ba+16))) = G3
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = G3
	Hb = G6 + 3824
	adG = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(Hb))) = adG + 1
	*(*int32)(unsafe.Add(a, uint32(n0))) = G7
	*(*int32)(unsafe.Add(a, uint32(G8))) = n0
	hC = ba
o4:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hC
	if hC != 0 {
		n1 = hC
		goto ek
	}
	c = -1
	goto b
ek:
	Hc = *(*int32)(unsafe.Add(a, uint32(n1+4)))
	adH = int32(*(*uint8)(unsafe.Add(a, uint32(Hc+87))))
	if adH&2 != 0 {
		goto o5
	}
	adI = *(*int32)(unsafe.Add(a, _consts[0]))
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc+12)))
	He = Fn12692(m, Hd, 46)
	a = m.M
	if He != 0 {
		goto o6
	}
	Hf = Hd
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = Hf
	adJ = Fn4103(m, adI, 16851470, b+448)
	a = m.M
	goto a
o8:
	hC = G4
	goto o4
o2:
	G5 = Fn4220(m, 20187664)
	a = m.M
	if G5 == 0 {
		goto o8
	}
	ba = G5
	goto o3
o5:
	bb = *(*int32)(unsafe.Add(a, uint32(n1+8)))
	if uint32(bb) < 1073741825 {
		goto o9
	}
	adK = Fn4137(m)
	a = m.M
	dk = 0
bD:
	if dk == 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bb < 1 {
		goto pa
	}
	Hg = n4
	hD = 0
	Hh = bb
pb:
	adN = *(*int32)(unsafe.Add(a, uint32(Hg+12)))
	dl = *(*int32)(unsafe.Add(a, uint32(adN+hD)))
	Hi = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Hi {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = Hi + 1
pc:
	Hj = 0
	n5 = m.G0
	Hk = *(*int32)(unsafe.Add(a, _consts[1]))
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk+788)))
	if uint32(Hl) <= uint32(n5) {
		n6 = Hj
		goto el
	}
	if uint32(n5) < uint32(Hl+-16384) {
		n6 = Hj
		goto el
	}
	adO = Fn3723(m, Hk, 16930838)
	a = m.M
	n6 = base.B2i32(adO != 0)
el:
	m.G0 = n5
	if n6 != 0 {
		goto a
	}
	adP = Fn3543(m, l0, dl, b+668, l3)
	a = m.M
	Hm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Hm {
		goto em
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Hn
	if Hn != 0 {
		goto em
	}
	Fn2144(m, dl)
	a = m.M
em:
	if adP != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	adQ = *(*int32)(unsafe.Add(a, uint32(n7+8)))
	if bb == adQ {
		goto pd
	}
	adR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, adR, 16881853)
	a = m.M
	goto a
o6:
	Hf = He + 1
	goto o7
o9:
	if bb != 0 {
		goto pe
	}
	n2 = 0
pf:
	if !(uint32(n2) < 4294967284) {
		adL = Fn4137(m)
		a = m.M
		dk = 0
		goto bD
	}
	n3 = n2 + 12
	dj = Fn4698(m, l3, n3)
	a = m.M
	if dj != 0 {
		goto pg
	}
	adM = Fn4137(m)
	a = m.M
	dk = 0
	goto bD
pe:
	n2 = bb<<2 + -4
	goto pf
pg:
	if n3 == 0 {
		goto ph
	}
	base.MemoryFill(m, dj, int32(0), n3)
ph:
	*(*int32)(unsafe.Add(a, uint32(dj+4))) = dj + 8
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = dj
	goto bD
T:
	adT = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	adU = Fn2158(m, l1, adT, b+684)
	a = m.M
	if 0 <= adU {
		goto pi
	}
	c = -1
	goto b
en:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Hp = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Hp {
		goto T
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Hq
	if Hq != 0 {
		goto T
	}
	Fn2144(m, hE)
	a = m.M
	goto T
pa:
	if n4 == 0 {
		goto T
	}
	hE = n4
	goto en
pd:
	adS = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dk+8+hD))) = adS
	Ho = Hh + -1
	if Ho != 0 {
		Hg = n7
		hD = hD + 4
		Hh = Ho
		goto pb
	}
	hE = n7
	goto en
pi:
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Hr != 0 {
		n9 = Hr
		goto eo
	}
	Hs = 0
	Ht = 0
	hF = *(*int32)(unsafe.Add(a, _consts[5]))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[6])))
	if hG == Ht {
		goto pj
	}
	adV = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[6]))) = adV
	adW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[7]))) = adW + -1
	Fn2197(m, hG)
	a = m.M
	bc = hG
pk:
	*(*int32)(unsafe.Add(a, uint32(bc+12))) = 0
	Hv = *(*int32)(unsafe.Add(a, _consts[5]))
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv+3836)))
	Hx = Hw + 4
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	n8 = bc + -8
	*(*int32)(unsafe.Add(a, uint32(Hy))) = n8
	Hz = bc + -4
	adX = *(*int32)(unsafe.Add(a, uint32(Hz)))
	*(*int32)(unsafe.Add(a, uint32(Hz))) = Hy | adX&3
	*(*int32)(unsafe.Add(a, uint32(bc+16))) = Hs
	*(*int32)(unsafe.Add(a, uint32(bc+8))) = Hs
	HA = Hv + 3824
	adY = *(*int32)(unsafe.Add(a, uint32(HA)))
	*(*int32)(unsafe.Add(a, uint32(HA))) = adY + 1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Hw
	*(*int32)(unsafe.Add(a, uint32(Hx))) = n8
	hH = bc
pl:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hH
	if hH != 0 {
		n9 = hH
		goto eo
	}
	c = -1
	goto b
eo:
	HB = *(*int32)(unsafe.Add(a, uint32(n9+4)))
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(HB+87))))
	if adZ&2 != 0 {
		goto pm
	}
	ad0 = *(*int32)(unsafe.Add(a, _consts[0]))
	HC = *(*int32)(unsafe.Add(a, uint32(HB+12)))
	HD = Fn12692(m, HC, 46)
	a = m.M
	if HD != 0 {
		goto pn
	}
	HE = HC
po:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = HE
	ad1 = Fn4103(m, ad0, 16853022, b+464)
	a = m.M
	goto a
pp:
	hH = Ht
	goto pl
pj:
	Hu = Fn4220(m, 20187664)
	a = m.M
	if Hu == 0 {
		goto pp
	}
	bc = Hu
	goto pk
pm:
	bd = *(*int32)(unsafe.Add(a, uint32(n9+8)))
	if uint32(bd) < 1073741825 {
		goto pq
	}
	ad2 = Fn4137(m)
	a = m.M
	dn = 0
bE:
	if dn == 0 {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bd < 1 {
		goto pr
	}
	HF = oc
	hI = 0
	HG = bd
ps:
	ad5 = *(*int32)(unsafe.Add(a, uint32(HF+12)))
	do = *(*int32)(unsafe.Add(a, uint32(ad5+hI)))
	HH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < HH {
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = HH + 1
pt:
	HI = 0
	od = m.G0
	HJ = *(*int32)(unsafe.Add(a, _consts[1]))
	HK = *(*int32)(unsafe.Add(a, uint32(HJ+788)))
	if uint32(HK) <= uint32(od) {
		oe = HI
		goto ep
	}
	if uint32(od) < uint32(HK+-16384) {
		oe = HI
		goto ep
	}
	ad6 = Fn3723(m, HJ, 16930838)
	a = m.M
	oe = base.B2i32(ad6 != 0)
ep:
	m.G0 = od
	if oe != 0 {
		goto a
	}
	ad7 = Fn3586(m, l0, do, b+668, l3)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < HL {
		goto eq
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = HM
	if HM != 0 {
		goto eq
	}
	Fn2144(m, do)
	a = m.M
eq:
	if ad7 != 0 {
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ad8 = *(*int32)(unsafe.Add(a, uint32(of+8)))
	if bd == ad8 {
		goto pu
	}
	ad9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ad9, 16883434)
	a = m.M
	goto a
pn:
	HE = HD + 1
	goto po
pq:
	if bd != 0 {
		goto pv
	}
	oa = 0
pw:
	if !(uint32(oa) < 4294967284) {
		ad3 = Fn4137(m)
		a = m.M
		dn = 0
		goto bE
	}
	ob = oa + 12
	dm = Fn4698(m, l3, ob)
	a = m.M
	if dm != 0 {
		goto px
	}
	ad4 = Fn4137(m)
	a = m.M
	dn = 0
	goto bE
pv:
	oa = bd<<2 + -4
	goto pw
px:
	if ob == 0 {
		goto py
	}
	base.MemoryFill(m, dm, int32(0), ob)
py:
	*(*int32)(unsafe.Add(a, uint32(dm+4))) = dm + 8
	*(*int32)(unsafe.Add(a, uint32(dm))) = bd
	dn = dm
	goto bE
U:
	aeb = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	aec = Fn2158(m, l1, aeb, b+684)
	a = m.M
	if 0 <= aec {
		goto pz
	}
	c = -1
	goto b
er:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	HO = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < HO {
		goto U
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = HP
	if HP != 0 {
		goto U
	}
	Fn2144(m, hJ)
	a = m.M
	goto U
pr:
	if oc == 0 {
		goto U
	}
	hJ = oc
	goto er
pu:
	aea = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dn+8+hI))) = aea
	HN = HG + -1
	if HN != 0 {
		HF = of
		hI = hI + 4
		HG = HN
		goto ps
	}
	hJ = of
	goto er
pz:
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if HQ != 0 {
		oh = HQ
		goto es
	}
	HR = 0
	HS = 0
	hK = *(*int32)(unsafe.Add(a, _consts[5]))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[6])))
	if hL == HS {
		goto pA
	}
	aed = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[6]))) = aed
	aee = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[7]))) = aee + -1
	Fn2197(m, hL)
	a = m.M
	be = hL
pB:
	*(*int32)(unsafe.Add(a, uint32(be+12))) = 0
	HU = *(*int32)(unsafe.Add(a, _consts[5]))
	HV = *(*int32)(unsafe.Add(a, uint32(HU+3836)))
	HW = HV + 4
	HX = *(*int32)(unsafe.Add(a, uint32(HW)))
	og = be + -8
	*(*int32)(unsafe.Add(a, uint32(HX))) = og
	HY = be + -4
	aef = *(*int32)(unsafe.Add(a, uint32(HY)))
	*(*int32)(unsafe.Add(a, uint32(HY))) = HX | aef&3
	*(*int32)(unsafe.Add(a, uint32(be+16))) = HR
	*(*int32)(unsafe.Add(a, uint32(be+8))) = HR
	HZ = HU + 3824
	aeg = *(*int32)(unsafe.Add(a, uint32(HZ)))
	*(*int32)(unsafe.Add(a, uint32(HZ))) = aeg + 1
	*(*int32)(unsafe.Add(a, uint32(og))) = HV
	*(*int32)(unsafe.Add(a, uint32(HW))) = og
	hM = be
pC:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hM
	if hM != 0 {
		oh = hM
		goto es
	}
	c = -1
	goto b
es:
	H0 = *(*int32)(unsafe.Add(a, uint32(oh+4)))
	aeh = int32(*(*uint8)(unsafe.Add(a, uint32(H0+87))))
	if aeh&2 != 0 {
		goto pD
	}
	aei = *(*int32)(unsafe.Add(a, _consts[0]))
	H1 = *(*int32)(unsafe.Add(a, uint32(H0+12)))
	H2 = Fn12692(m, H1, 46)
	a = m.M
	if H2 != 0 {
		goto pE
	}
	H3 = H1
pF:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = H3
	aej = Fn4103(m, aei, 16854712, b+480)
	a = m.M
	goto a
pG:
	hM = HS
	goto pC
pA:
	HT = Fn4220(m, 20187664)
	a = m.M
	if HT == 0 {
		goto pG
	}
	be = HT
	goto pB
pD:
	bf = *(*int32)(unsafe.Add(a, uint32(oh+8)))
	if uint32(bf) < 1073741825 {
		goto pH
	}
	aek = Fn4137(m)
	a = m.M
	dq = 0
bF:
	if dq == 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bf < 1 {
		goto pI
	}
	H4 = ok
	hN = 0
	H5 = bf
pJ:
	aen = *(*int32)(unsafe.Add(a, uint32(H4+12)))
	dr = *(*int32)(unsafe.Add(a, uint32(aen+hN)))
	H6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < H6 {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = H6 + 1
pK:
	H7 = 0
	ol = m.G0
	H8 = *(*int32)(unsafe.Add(a, _consts[1]))
	H9 = *(*int32)(unsafe.Add(a, uint32(H8+788)))
	if uint32(H9) <= uint32(ol) {
		om = H7
		goto et
	}
	if uint32(ol) < uint32(H9+-16384) {
		om = H7
		goto et
	}
	aeo = Fn3723(m, H8, 16930838)
	a = m.M
	om = base.B2i32(aeo != 0)
et:
	m.G0 = ol
	if om != 0 {
		goto a
	}
	aep = Fn3543(m, l0, dr, b+668, l3)
	a = m.M
	Ia = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Ia {
		goto eu
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Ib
	if Ib != 0 {
		goto eu
	}
	Fn2144(m, dr)
	a = m.M
eu:
	if aep != 0 {
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aeq = *(*int32)(unsafe.Add(a, uint32(on+8)))
	if bf == aeq {
		goto pL
	}
	aer = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aer, 16885155)
	a = m.M
	goto a
pE:
	H3 = H2 + 1
	goto pF
pH:
	if bf != 0 {
		goto pM
	}
	oi = 0
pN:
	if !(uint32(oi) < 4294967284) {
		ael = Fn4137(m)
		a = m.M
		dq = 0
		goto bF
	}
	oj = oi + 12
	dp = Fn4698(m, l3, oj)
	a = m.M
	if dp != 0 {
		goto pO
	}
	aem = Fn4137(m)
	a = m.M
	dq = 0
	goto bF
pM:
	oi = bf<<2 + -4
	goto pN
pO:
	if oj == 0 {
		goto pP
	}
	base.MemoryFill(m, dp, int32(0), oj)
pP:
	*(*int32)(unsafe.Add(a, uint32(dp+4))) = dp + 8
	*(*int32)(unsafe.Add(a, uint32(dp))) = bf
	dq = dp
	goto bF
V:
	aet = *(*int32)(unsafe.Add(a, uint32(l0+732)))
	aeu = Fn2158(m, l1, aet, b+684)
	a = m.M
	if 0 <= aeu {
		goto pQ
	}
	c = -1
	goto b
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Id = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Id {
		goto V
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Ie
	if Ie != 0 {
		goto V
	}
	Fn2144(m, hO)
	a = m.M
	goto V
pI:
	if ok == 0 {
		goto V
	}
	hO = ok
	goto ev
pL:
	aes = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dq+8+hN))) = aes
	Ic = H5 + -1
	if Ic != 0 {
		H4 = on
		hN = hN + 4
		H5 = Ic
		goto pJ
	}
	hO = on
	goto ev
pQ:
	If = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if If != 0 {
		op = If
		goto pR
	}
	Ig = 0
	Ih = 0
	hP = *(*int32)(unsafe.Add(a, _consts[5]))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[6])))
	if hQ == Ih {
		goto pS
	}
	aev = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[6]))) = aev
	aew = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[7]))) = aew + -1
	Fn2197(m, hQ)
	a = m.M
	bg = hQ
pT:
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = 0
	Ij = *(*int32)(unsafe.Add(a, _consts[5]))
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij+3836)))
	Il = Ik + 4
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	oo = bg + -8
	*(*int32)(unsafe.Add(a, uint32(Im))) = oo
	In = bg + -4
	aex = *(*int32)(unsafe.Add(a, uint32(In)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Im | aex&3
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = Ig
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = Ig
	Io = Ij + 3824
	aey = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(Io))) = aey + 1
	*(*int32)(unsafe.Add(a, uint32(oo))) = Ik
	*(*int32)(unsafe.Add(a, uint32(Il))) = oo
	hR = bg
pU:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hR
	if hR == 0 {
		c = -1
		goto b
	}
	op = hR
pR:
	Ip = *(*int32)(unsafe.Add(a, uint32(op+4)))
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(Ip+87))))
	if aez&2 != 0 {
		goto pV
	}
	aeA = *(*int32)(unsafe.Add(a, _consts[0]))
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip+12)))
	Ir = Fn12692(m, Iq, 46)
	a = m.M
	if Ir != 0 {
		goto pW
	}
	Is = Iq
pX:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = Is
	aeB = Fn4103(m, aeA, 16851364, b+496)
	a = m.M
	goto a
pY:
	hR = Ih
	goto pU
pS:
	Ii = Fn4220(m, 20187664)
	a = m.M
	if Ii == 0 {
		goto pY
	}
	bg = Ii
	goto pT
pV:
	bh = *(*int32)(unsafe.Add(a, uint32(op+8)))
	if uint32(bh) < 1073741825 {
		goto pZ
	}
	aeC = Fn4137(m)
	a = m.M
	dt = 0
bG:
	if dt == 0 {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bh < 1 {
		goto p0
	}
	It = os
	hS = 0
	Iu = bh
p1:
	aeF = *(*int32)(unsafe.Add(a, uint32(It+12)))
	du = *(*int32)(unsafe.Add(a, uint32(aeF+hS)))
	Iv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Iv {
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = Iv + 1
p2:
	Iw = 0
	ot = m.G0
	Ix = *(*int32)(unsafe.Add(a, _consts[1]))
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix+788)))
	if uint32(Iy) <= uint32(ot) {
		ou = Iw
		goto ew
	}
	if uint32(ot) < uint32(Iy+-16384) {
		ou = Iw
		goto ew
	}
	aeG = Fn3723(m, Ix, 16930838)
	a = m.M
	ou = base.B2i32(aeG != 0)
ew:
	m.G0 = ot
	if ou != 0 {
		goto a
	}
	aeH = Fn3543(m, l0, du, b+668, l3)
	a = m.M
	Iz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Iz {
		goto ex
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = IA
	if IA != 0 {
		goto ex
	}
	Fn2144(m, du)
	a = m.M
ex:
	if aeH != 0 {
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aeI = *(*int32)(unsafe.Add(a, uint32(ov+8)))
	if bh == aeI {
		goto p3
	}
	aeJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aeJ, 16881745)
	a = m.M
	goto a
pW:
	Is = Ir + 1
	goto pX
pZ:
	if bh != 0 {
		goto p4
	}
	oq = 0
p5:
	if !(uint32(oq) < 4294967284) {
		aeD = Fn4137(m)
		a = m.M
		dt = 0
		goto bG
	}
	or = oq + 12
	ds = Fn4698(m, l3, or)
	a = m.M
	if ds != 0 {
		goto p6
	}
	aeE = Fn4137(m)
	a = m.M
	dt = 0
	goto bG
p4:
	oq = bh<<2 + -4
	goto p5
p6:
	if or == 0 {
		goto p7
	}
	base.MemoryFill(m, ds, int32(0), or)
p7:
	*(*int32)(unsafe.Add(a, uint32(ds+4))) = ds + 8
	*(*int32)(unsafe.Add(a, uint32(ds))) = bh
	dt = ds
	goto bG
W:
	aeL = *(*int32)(unsafe.Add(a, uint32(b)+672))
	aeM = *(*int32)(unsafe.Add(a, uint32(b)+676))
	aeN = *(*int32)(unsafe.Add(a, uint32(b)+680))
	IE = 48
	IF = 4
	ee = *(*int32)(unsafe.Add(a, uint32(l3+IF)))
	IG = *(*int32)(unsafe.Add(a, uint32(ee+IF)))
	IH = IG + IE
	aeO = *(*int32)(unsafe.Add(a, uint32(ee)))
	if uint32(aeO) < uint32(IH) {
		goto p8
	}
	aeP = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	IJ = ee
	IK = IG
	IL = IH
	IM = aeP
p9:
	*(*int32)(unsafe.Add(a, uint32(IJ+4))) = IL
	IN = IM + IK
	if IN != 0 {
		goto qa
	}
qb:
	aeQ = Fn4137(m)
	a = m.M
	n = aeQ
qc:
	if n == 0 {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = dt
	*(*int32)(unsafe.Add(a, uint32(n+12))) = dq
	*(*int32)(unsafe.Add(a, uint32(n+8))) = dn
	*(*int32)(unsafe.Add(a, uint32(n+4))) = dk
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	*(*int32)(unsafe.Add(a, uint32(n+44))) = aeL
	*(*int32)(unsafe.Add(a, uint32(n+40))) = aeM
	*(*int32)(unsafe.Add(a, uint32(n+36))) = aeN
	*(*int32)(unsafe.Add(a, uint32(n+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	c = 0
	goto b
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	IC = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < IC {
		goto W
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = ID
	if ID != 0 {
		goto W
	}
	Fn2144(m, hT)
	a = m.M
	goto W
p0:
	if os == 0 {
		goto W
	}
	hT = os
	goto ey
p3:
	aeK = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dt+8+hS))) = aeK
	IB = Iu + -1
	if IB != 0 {
		It = ov
		hS = hS + 4
		Iu = IB
		goto p1
	}
	hT = ov
	goto ey
qd:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
qa:
	aeR = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	IO = *(*int32)(unsafe.Add(a, uint32(aeR+8)))
	if IO == 0 {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = IO
qe:
	n = IN
	goto qc
p8:
	N = Fn2362(m, 8208)
	a = m.M
	if N == 0 {
		goto qb
	}
	II = 8
	*(*int32)(unsafe.Add(a, uint32(N+II))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = 8192
	ow = N + 16
	*(*int32)(unsafe.Add(a, uint32(N+12))) = ow
	*(*int32)(unsafe.Add(a, uint32(ee+II))) = N
	ox = (N+23)&-8 - ow
	*(*int32)(unsafe.Add(a, uint32(N+4))) = ox
	IJ = N
	IK = ox
	IL = ox + IE
	IM = ow
	goto p9
o0:
	agb = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	agc = *(*int32)(unsafe.Add(a, _consts[1]))
	KD = Fn586(m, agc, l1, agb)
	a = m.M
	switch KD + 1 {
	case 0:
		c = KD
		goto b
	case 1:
		goto qf
	default:
	}
	o6 = -1
	agd = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	age = Fn2158(m, l1, agd, b+684)
	a = m.M
	if age < 0 {
		c = o6
		goto b
	}
	agf = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if agf != 0 {
		goto qg
	}
	agg = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, agg, 16789730)
	a = m.M
	c = o6
	goto b
o1:
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if IQ != 0 {
		oz = IQ
		goto ez
	}
	IR = 0
	IS = 0
	hU = *(*int32)(unsafe.Add(a, _consts[5]))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[6])))
	if hV == IS {
		goto qh
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[6]))) = aeW
	aeX = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[7]))) = aeX + -1
	Fn2197(m, hV)
	a = m.M
	bi = hV
qi:
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = 0
	IU = *(*int32)(unsafe.Add(a, _consts[5]))
	IV = *(*int32)(unsafe.Add(a, uint32(IU+3836)))
	IW = IV + 4
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	oy = bi + -8
	*(*int32)(unsafe.Add(a, uint32(IX))) = oy
	IY = bi + -4
	aeY = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IY))) = IX | aeY&3
	*(*int32)(unsafe.Add(a, uint32(bi+16))) = IR
	*(*int32)(unsafe.Add(a, uint32(bi+8))) = IR
	IZ = IU + 3824
	aeZ = *(*int32)(unsafe.Add(a, uint32(IZ)))
	*(*int32)(unsafe.Add(a, uint32(IZ))) = aeZ + 1
	*(*int32)(unsafe.Add(a, uint32(oy))) = IV
	*(*int32)(unsafe.Add(a, uint32(IW))) = oy
	hW = bi
qj:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hW
	if hW != 0 {
		oz = hW
		goto ez
	}
	c = -1
	goto b
ez:
	I0 = *(*int32)(unsafe.Add(a, uint32(oz+4)))
	ae0 = int32(*(*uint8)(unsafe.Add(a, uint32(I0+87))))
	if ae0&2 != 0 {
		goto qk
	}
	ae1 = *(*int32)(unsafe.Add(a, _consts[0]))
	I1 = *(*int32)(unsafe.Add(a, uint32(I0+12)))
	I2 = Fn12692(m, I1, 46)
	a = m.M
	if I2 != 0 {
		goto ql
	}
	I3 = I1
qm:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = I3
	ae2 = Fn4103(m, ae1, 16851623, b+512)
	a = m.M
	goto a
qn:
	hW = IS
	goto qj
qh:
	IT = Fn4220(m, 20187664)
	a = m.M
	if IT == 0 {
		goto qn
	}
	bi = IT
	goto qi
qk:
	bj = *(*int32)(unsafe.Add(a, uint32(oz+8)))
	if uint32(bj) < 1073741825 {
		goto qo
	}
	ae3 = Fn4137(m)
	a = m.M
	dw = 0
bH:
	if dw == 0 {
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bj < 1 {
		goto qp
	}
	I4 = oC
	hX = 0
	I5 = bj
qq:
	ae6 = *(*int32)(unsafe.Add(a, uint32(I4+12)))
	dx = *(*int32)(unsafe.Add(a, uint32(ae6+hX)))
	I6 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < I6 {
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = I6 + 1
qr:
	I7 = 0
	oD = m.G0
	I8 = *(*int32)(unsafe.Add(a, _consts[1]))
	I9 = *(*int32)(unsafe.Add(a, uint32(I8+788)))
	if uint32(I9) <= uint32(oD) {
		oE = I7
		goto eA
	}
	if uint32(oD) < uint32(I9+-16384) {
		oE = I7
		goto eA
	}
	ae7 = Fn3723(m, I8, 16931628)
	a = m.M
	oE = base.B2i32(ae7 != 0)
eA:
	m.G0 = oD
	if oE != 0 {
		goto a
	}
	ae8 = Fn3543(m, l0, dx, b+668, l3)
	a = m.M
	Ja = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Ja {
		goto eB
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Jb
	if Jb != 0 {
		goto eB
	}
	Fn2144(m, dx)
	a = m.M
eB:
	if ae8 != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ae9 = *(*int32)(unsafe.Add(a, uint32(oF+8)))
	if bj == ae9 {
		goto qs
	}
	afa = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, afa, 16882009)
	a = m.M
	goto a
ql:
	I3 = I2 + 1
	goto qm
qo:
	if bj != 0 {
		goto qt
	}
	oA = 0
qu:
	if !(uint32(oA) < 4294967284) {
		ae4 = Fn4137(m)
		a = m.M
		dw = 0
		goto bH
	}
	oB = oA + 12
	dv = Fn4698(m, l3, oB)
	a = m.M
	if dv != 0 {
		goto qv
	}
	ae5 = Fn4137(m)
	a = m.M
	dw = 0
	goto bH
qt:
	oA = bj<<2 + -4
	goto qu
qv:
	if oB == 0 {
		goto qw
	}
	base.MemoryFill(m, dv, int32(0), oB)
qw:
	*(*int32)(unsafe.Add(a, uint32(dv+4))) = dv + 8
	*(*int32)(unsafe.Add(a, uint32(dv))) = bj
	dw = dv
	goto bH
X:
	afc = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	afd = Fn2158(m, l1, afc, b+684)
	a = m.M
	if 0 <= afd {
		goto qx
	}
	c = -1
	goto b
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Jd = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Jd {
		goto X
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Je
	if Je != 0 {
		goto X
	}
	Fn2144(m, hY)
	a = m.M
	goto X
qp:
	if oC == 0 {
		goto X
	}
	hY = oC
	goto eC
qs:
	afb = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dw+8+hX))) = afb
	Jc = I5 + -1
	if Jc != 0 {
		I4 = oF
		hX = hX + 4
		I5 = Jc
		goto qq
	}
	hY = oF
	goto eC
qx:
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Jf != 0 {
		oH = Jf
		goto eD
	}
	Jg = 0
	Jh = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[5]))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[6])))
	if h0 == Jh {
		goto qy
	}
	afe = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[6]))) = afe
	aff = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[7]))) = aff + -1
	Fn2197(m, h0)
	a = m.M
	bk = h0
qz:
	*(*int32)(unsafe.Add(a, uint32(bk+12))) = 0
	Jj = *(*int32)(unsafe.Add(a, _consts[5]))
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj+3836)))
	Jl = Jk + 4
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
	oG = bk + -8
	*(*int32)(unsafe.Add(a, uint32(Jm))) = oG
	Jn = bk + -4
	afg = *(*int32)(unsafe.Add(a, uint32(Jn)))
	*(*int32)(unsafe.Add(a, uint32(Jn))) = Jm | afg&3
	*(*int32)(unsafe.Add(a, uint32(bk+16))) = Jg
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = Jg
	Jo = Jj + 3824
	afh = *(*int32)(unsafe.Add(a, uint32(Jo)))
	*(*int32)(unsafe.Add(a, uint32(Jo))) = afh + 1
	*(*int32)(unsafe.Add(a, uint32(oG))) = Jk
	*(*int32)(unsafe.Add(a, uint32(Jl))) = oG
	h1 = bk
qA:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h1
	if h1 != 0 {
		oH = h1
		goto eD
	}
	c = -1
	goto b
eD:
	Jp = *(*int32)(unsafe.Add(a, uint32(oH+4)))
	afi = int32(*(*uint8)(unsafe.Add(a, uint32(Jp+87))))
	if afi&2 != 0 {
		goto qB
	}
	afj = *(*int32)(unsafe.Add(a, _consts[0]))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp+12)))
	Jr = Fn12692(m, Jq, 46)
	a = m.M
	if Jr != 0 {
		goto qC
	}
	Js = Jq
qD:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = Js
	afk = Fn4103(m, afj, 16853072, b+528)
	a = m.M
	goto a
qE:
	h1 = Jh
	goto qA
qy:
	Ji = Fn4220(m, 20187664)
	a = m.M
	if Ji == 0 {
		goto qE
	}
	bk = Ji
	goto qz
qB:
	bl = *(*int32)(unsafe.Add(a, uint32(oH+8)))
	if uint32(bl) < 1073741825 {
		goto qF
	}
	afl = Fn4137(m)
	a = m.M
	dz = 0
bI:
	if dz == 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bl < 1 {
		goto qG
	}
	Jt = oK
	h2 = 0
	Ju = bl
qH:
	afo = *(*int32)(unsafe.Add(a, uint32(Jt+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(afo+h2)))
	Jv = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Jv {
		goto qI
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = Jv + 1
qI:
	Jw = 0
	oL = m.G0
	Jx = *(*int32)(unsafe.Add(a, _consts[1]))
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx+788)))
	if uint32(Jy) <= uint32(oL) {
		oM = Jw
		goto eE
	}
	if uint32(oL) < uint32(Jy+-16384) {
		oM = Jw
		goto eE
	}
	afp = Fn3723(m, Jx, 16931628)
	a = m.M
	oM = base.B2i32(afp != 0)
eE:
	m.G0 = oL
	if oM != 0 {
		goto a
	}
	afq = Fn3586(m, l0, dA, b+668, l3)
	a = m.M
	Jz = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Jz {
		goto eF
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = JA
	if JA != 0 {
		goto eF
	}
	Fn2144(m, dA)
	a = m.M
eF:
	if afq != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+684))
	afr = *(*int32)(unsafe.Add(a, uint32(oN+8)))
	if bl == afr {
		goto qJ
	}
	afs = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, afs, 16883485)
	a = m.M
	goto a
qC:
	Js = Jr + 1
	goto qD
qF:
	if bl != 0 {
		goto qK
	}
	oI = 0
qL:
	if !(uint32(oI) < 4294967284) {
		afm = Fn4137(m)
		a = m.M
		dz = 0
		goto bI
	}
	oJ = oI + 12
	dy = Fn4698(m, l3, oJ)
	a = m.M
	if dy != 0 {
		goto qM
	}
	afn = Fn4137(m)
	a = m.M
	dz = 0
	goto bI
qK:
	oI = bl<<2 + -4
	goto qL
qM:
	if oJ == 0 {
		goto qN
	}
	base.MemoryFill(m, dy, int32(0), oJ)
qN:
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = dy + 8
	*(*int32)(unsafe.Add(a, uint32(dy))) = bl
	dz = dy
	goto bI
Y:
	afu = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	afv = Fn2158(m, l1, afu, b+684)
	a = m.M
	if 0 <= afv {
		goto qO
	}
	c = -1
	goto b
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	JC = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < JC {
		goto Y
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = JD
	if JD != 0 {
		goto Y
	}
	Fn2144(m, h3)
	a = m.M
	goto Y
qG:
	if oK == 0 {
		goto Y
	}
	h3 = oK
	goto eG
qJ:
	aft = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dz+8+h2))) = aft
	JB = Ju + -1
	if JB != 0 {
		Jt = oN
		h2 = h2 + 4
		Ju = JB
		goto qH
	}
	h3 = oN
	goto eG
qO:
	JE = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if JE != 0 {
		oP = JE
		goto eH
	}
	JF = 0
	JG = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[5]))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[6])))
	if h5 == JG {
		goto qP
	}
	afw = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[6]))) = afw
	afx = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[7]))) = afx + -1
	Fn2197(m, h5)
	a = m.M
	bm = h5
qQ:
	*(*int32)(unsafe.Add(a, uint32(bm+12))) = 0
	JI = *(*int32)(unsafe.Add(a, _consts[5]))
	JJ = *(*int32)(unsafe.Add(a, uint32(JI+3836)))
	JK = JJ + 4
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	oO = bm + -8
	*(*int32)(unsafe.Add(a, uint32(JL))) = oO
	JM = bm + -4
	afy = *(*int32)(unsafe.Add(a, uint32(JM)))
	*(*int32)(unsafe.Add(a, uint32(JM))) = JL | afy&3
	*(*int32)(unsafe.Add(a, uint32(bm+16))) = JF
	*(*int32)(unsafe.Add(a, uint32(bm+8))) = JF
	JN = JI + 3824
	afz = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(JN))) = afz + 1
	*(*int32)(unsafe.Add(a, uint32(oO))) = JJ
	*(*int32)(unsafe.Add(a, uint32(JK))) = oO
	h6 = bm
qR:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h6
	if h6 != 0 {
		oP = h6
		goto eH
	}
	c = -1
	goto b
eH:
	JO = *(*int32)(unsafe.Add(a, uint32(oP+4)))
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(JO+87))))
	if afA&2 != 0 {
		goto qS
	}
	afB = *(*int32)(unsafe.Add(a, _consts[0]))
	JP = *(*int32)(unsafe.Add(a, uint32(JO+12)))
	JQ = Fn12692(m, JP, 46)
	a = m.M
	if JQ != 0 {
		goto qT
	}
	JR = JP
qU:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = JR
	afC = Fn4103(m, afB, 16854813, b+544)
	a = m.M
	goto a
qV:
	h6 = JG
	goto qR
qP:
	JH = Fn4220(m, 20187664)
	a = m.M
	if JH == 0 {
		goto qV
	}
	bm = JH
	goto qQ
qS:
	bn = *(*int32)(unsafe.Add(a, uint32(oP+8)))
	if uint32(bn) < 1073741825 {
		goto qW
	}
	afD = Fn4137(m)
	a = m.M
	dC = 0
bJ:
	if dC == 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bn < 1 {
		goto qX
	}
	JS = oS
	h7 = 0
	JT = bn
qY:
	afG = *(*int32)(unsafe.Add(a, uint32(JS+12)))
	dD = *(*int32)(unsafe.Add(a, uint32(afG+h7)))
	JU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < JU {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = JU + 1
qZ:
	JV = 0
	oT = m.G0
	JW = *(*int32)(unsafe.Add(a, _consts[1]))
	JX = *(*int32)(unsafe.Add(a, uint32(JW+788)))
	if uint32(JX) <= uint32(oT) {
		oU = JV
		goto eI
	}
	if uint32(oT) < uint32(JX+-16384) {
		oU = JV
		goto eI
	}
	afH = Fn3723(m, JW, 16931628)
	a = m.M
	oU = base.B2i32(afH != 0)
eI:
	m.G0 = oT
	if oU != 0 {
		goto a
	}
	afI = Fn3543(m, l0, dD, b+668, l3)
	a = m.M
	JY = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < JY {
		goto eJ
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = JZ
	if JZ != 0 {
		goto eJ
	}
	Fn2144(m, dD)
	a = m.M
eJ:
	if afI != 0 {
		goto a
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+684))
	afJ = *(*int32)(unsafe.Add(a, uint32(oV+8)))
	if bn == afJ {
		goto q0
	}
	afK = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, afK, 16885258)
	a = m.M
	goto a
qT:
	JR = JQ + 1
	goto qU
qW:
	if bn != 0 {
		goto q1
	}
	oQ = 0
q2:
	if !(uint32(oQ) < 4294967284) {
		afE = Fn4137(m)
		a = m.M
		dC = 0
		goto bJ
	}
	oR = oQ + 12
	dB = Fn4698(m, l3, oR)
	a = m.M
	if dB != 0 {
		goto q3
	}
	afF = Fn4137(m)
	a = m.M
	dC = 0
	goto bJ
q1:
	oQ = bn<<2 + -4
	goto q2
q3:
	if oR == 0 {
		goto q4
	}
	base.MemoryFill(m, dB, int32(0), oR)
q4:
	*(*int32)(unsafe.Add(a, uint32(dB+4))) = dB + 8
	*(*int32)(unsafe.Add(a, uint32(dB))) = bn
	dC = dB
	goto bJ
Z:
	afM = *(*int32)(unsafe.Add(a, uint32(l0+732)))
	afN = Fn2158(m, l1, afM, b+684)
	a = m.M
	if 0 <= afN {
		goto q5
	}
	c = -1
	goto b
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	J1 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < J1 {
		goto Z
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = J2
	if J2 != 0 {
		goto Z
	}
	Fn2144(m, h8)
	a = m.M
	goto Z
qX:
	if oS == 0 {
		goto Z
	}
	h8 = oS
	goto eK
q0:
	afL = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dC+8+h7))) = afL
	J0 = JT + -1
	if J0 != 0 {
		JS = oV
		h7 = h7 + 4
		JT = J0
		goto qY
	}
	h8 = oV
	goto eK
q5:
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if J3 != 0 {
		oX = J3
		goto q6
	}
	J4 = 0
	J5 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[5]))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[6])))
	if ia == J5 {
		goto q7
	}
	afO = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[6]))) = afO
	afP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[7]))) = afP + -1
	Fn2197(m, ia)
	a = m.M
	bo = ia
q8:
	*(*int32)(unsafe.Add(a, uint32(bo+12))) = 0
	J7 = *(*int32)(unsafe.Add(a, _consts[5]))
	J8 = *(*int32)(unsafe.Add(a, uint32(J7+3836)))
	J9 = J8 + 4
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)))
	oW = bo + -8
	*(*int32)(unsafe.Add(a, uint32(Ka))) = oW
	Kb = bo + -4
	afQ = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Kb))) = Ka | afQ&3
	*(*int32)(unsafe.Add(a, uint32(bo+16))) = J4
	*(*int32)(unsafe.Add(a, uint32(bo+8))) = J4
	Kc = J7 + 3824
	afR = *(*int32)(unsafe.Add(a, uint32(Kc)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = afR + 1
	*(*int32)(unsafe.Add(a, uint32(oW))) = J8
	*(*int32)(unsafe.Add(a, uint32(J9))) = oW
	ib = bo
q9:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ib
	if ib == 0 {
		c = -1
		goto b
	}
	oX = ib
q6:
	Kd = *(*int32)(unsafe.Add(a, uint32(oX+4)))
	afS = int32(*(*uint8)(unsafe.Add(a, uint32(Kd+87))))
	if afS&2 != 0 {
		goto ra
	}
	afT = *(*int32)(unsafe.Add(a, _consts[0]))
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd+12)))
	Kf = Fn12692(m, Ke, 46)
	a = m.M
	if Kf != 0 {
		goto rb
	}
	Kg = Ke
rc:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = Kg
	afU = Fn4103(m, afT, 16851415, b+560)
	a = m.M
	goto a
rd:
	ib = J5
	goto q9
q7:
	J6 = Fn4220(m, 20187664)
	a = m.M
	if J6 == 0 {
		goto rd
	}
	bo = J6
	goto q8
ra:
	bp = *(*int32)(unsafe.Add(a, uint32(oX+8)))
	if uint32(bp) < 1073741825 {
		goto re
	}
	afV = Fn4137(m)
	a = m.M
	dF = 0
bK:
	if dF == 0 {
		goto a
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bp < 1 {
		goto rf
	}
	Kh = o0
	ic = 0
	Ki = bp
rg:
	afY = *(*int32)(unsafe.Add(a, uint32(Kh+12)))
	dG = *(*int32)(unsafe.Add(a, uint32(afY+ic)))
	Kj = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Kj {
		goto rh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = Kj + 1
rh:
	Kk = 0
	o1 = m.G0
	Kl = *(*int32)(unsafe.Add(a, _consts[1]))
	Km = *(*int32)(unsafe.Add(a, uint32(Kl+788)))
	if uint32(Km) <= uint32(o1) {
		o2 = Kk
		goto eL
	}
	if uint32(o1) < uint32(Km+-16384) {
		o2 = Kk
		goto eL
	}
	afZ = Fn3723(m, Kl, 16931628)
	a = m.M
	o2 = base.B2i32(afZ != 0)
eL:
	m.G0 = o1
	if o2 != 0 {
		goto a
	}
	af0 = Fn3543(m, l0, dG, b+668, l3)
	a = m.M
	Kn = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Kn {
		goto eM
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Ko
	if Ko != 0 {
		goto eM
	}
	Fn2144(m, dG)
	a = m.M
eM:
	if af0 != 0 {
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	af1 = *(*int32)(unsafe.Add(a, uint32(o3+8)))
	if bp == af1 {
		goto ri
	}
	af2 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, af2, 16881797)
	a = m.M
	goto a
rb:
	Kg = Kf + 1
	goto rc
re:
	if bp != 0 {
		goto rj
	}
	oY = 0
rk:
	if !(uint32(oY) < 4294967284) {
		afW = Fn4137(m)
		a = m.M
		dF = 0
		goto bK
	}
	oZ = oY + 12
	dE = Fn4698(m, l3, oZ)
	a = m.M
	if dE != 0 {
		goto rl
	}
	afX = Fn4137(m)
	a = m.M
	dF = 0
	goto bK
rj:
	oY = bp<<2 + -4
	goto rk
rl:
	if oZ == 0 {
		goto rm
	}
	base.MemoryFill(m, dE, int32(0), oZ)
rm:
	*(*int32)(unsafe.Add(a, uint32(dE+4))) = dE + 8
	*(*int32)(unsafe.Add(a, uint32(dE))) = bp
	dF = dE
	goto bK
aa:
	af4 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	af5 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	af6 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Ks = 48
	Kt = 4
	ef = *(*int32)(unsafe.Add(a, uint32(l3+Kt)))
	Ku = *(*int32)(unsafe.Add(a, uint32(ef+Kt)))
	Kv = Ku + Ks
	af7 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if uint32(af7) < uint32(Kv) {
		goto rn
	}
	af8 = *(*int32)(unsafe.Add(a, uint32(ef+12)))
	Kx = ef
	Ky = Ku
	Kz = Kv
	KA = af8
ro:
	*(*int32)(unsafe.Add(a, uint32(Kx+4))) = Kz
	KB = KA + Ky
	if KB != 0 {
		goto rp
	}
rq:
	af9 = Fn4137(m)
	a = m.M
	o = af9
rr:
	if o == 0 {
		goto rs
	}
	*(*int32)(unsafe.Add(a, uint32(o+16))) = dF
	*(*int32)(unsafe.Add(a, uint32(o+12))) = dC
	*(*int32)(unsafe.Add(a, uint32(o+8))) = dz
	*(*int32)(unsafe.Add(a, uint32(o+4))) = dw
	*(*int32)(unsafe.Add(a, uint32(o))) = 19
	*(*int32)(unsafe.Add(a, uint32(o+44))) = af4
	*(*int32)(unsafe.Add(a, uint32(o+40))) = af5
	*(*int32)(unsafe.Add(a, uint32(o+36))) = af6
	*(*int32)(unsafe.Add(a, uint32(o+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	c = 0
	goto b
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Kq = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Kq {
		goto aa
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = Kr
	if Kr != 0 {
		goto aa
	}
	Fn2144(m, id)
	a = m.M
	goto aa
rf:
	if o0 == 0 {
		goto aa
	}
	id = o0
	goto eN
ri:
	af3 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dF+8+ic))) = af3
	Kp = Ki + -1
	if Kp != 0 {
		Kh = o3
		ic = ic + 4
		Ki = Kp
		goto rg
	}
	id = o3
	goto eN
rs:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
rp:
	aga = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	KC = *(*int32)(unsafe.Add(a, uint32(aga+8)))
	if KC == 0 {
		goto rt
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = KC
rt:
	o = KB
	goto rr
rn:
	O = Fn2362(m, 8208)
	a = m.M
	if O == 0 {
		goto rq
	}
	Kw = 8
	*(*int32)(unsafe.Add(a, uint32(O+Kw))) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = 8192
	o4 = O + 16
	*(*int32)(unsafe.Add(a, uint32(O+12))) = o4
	*(*int32)(unsafe.Add(a, uint32(ef+Kw))) = O
	o5 = (O+23)&-8 - o4
	*(*int32)(unsafe.Add(a, uint32(O+4))) = o5
	Kx = O
	Ky = o5
	Kz = o5 + Ks
	KA = o4
	goto ro
qf:
	agv = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	agw = *(*int32)(unsafe.Add(a, _consts[1]))
	KS = Fn586(m, agw, l1, agv)
	a = m.M
	switch KS + 1 {
	case 0:
		c = KS
		goto b
	case 1:
		goto ru
	default:
	}
	pb = -1
	agx = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	agy = Fn2158(m, l1, agx, b+684)
	a = m.M
	if agy < 0 {
		c = pb
		goto b
	}
	KT = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if KT != 0 {
		pd = KT
		goto rv
	}
	KU = 0
	KV = 0
	ii = *(*int32)(unsafe.Add(a, _consts[5]))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[6])))
	if ij == KV {
		goto rw
	}
	agz = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[6]))) = agz
	agA = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[7]))) = agA + -1
	Fn2197(m, ij)
	a = m.M
	bq = ij
rx:
	*(*int32)(unsafe.Add(a, uint32(bq+12))) = 0
	KX = *(*int32)(unsafe.Add(a, _consts[5]))
	KY = *(*int32)(unsafe.Add(a, uint32(KX+3836)))
	KZ = KY + 4
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	pc = bq + -8
	*(*int32)(unsafe.Add(a, uint32(K0))) = pc
	K1 = bq + -4
	agB = *(*int32)(unsafe.Add(a, uint32(K1)))
	*(*int32)(unsafe.Add(a, uint32(K1))) = K0 | agB&3
	*(*int32)(unsafe.Add(a, uint32(bq+16))) = KU
	*(*int32)(unsafe.Add(a, uint32(bq+8))) = KU
	K2 = KX + 3824
	agC = *(*int32)(unsafe.Add(a, uint32(K2)))
	*(*int32)(unsafe.Add(a, uint32(K2))) = agC + 1
	*(*int32)(unsafe.Add(a, uint32(pc))) = KY
	*(*int32)(unsafe.Add(a, uint32(KZ))) = pc
	ik = bq
ry:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ik
	if ik == 0 {
		c = pb
		goto b
	}
	pd = ik
rv:
	K3 = *(*int32)(unsafe.Add(a, uint32(pd+4)))
	agD = int32(*(*uint8)(unsafe.Add(a, uint32(K3+87))))
	if agD&2 != 0 {
		goto rz
	}
	agE = *(*int32)(unsafe.Add(a, _consts[0]))
	K4 = *(*int32)(unsafe.Add(a, uint32(K3+12)))
	K5 = Fn12692(m, K4, 46)
	a = m.M
	if K5 != 0 {
		goto rA
	}
	K6 = K4
rB:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = K6
	agF = Fn4103(m, agE, 16854400, b+576)
	a = m.M
	goto a
qg:
	KE = 0
	o7 = m.G0
	KF = *(*int32)(unsafe.Add(a, _consts[1]))
	KG = *(*int32)(unsafe.Add(a, uint32(KF+788)))
	if uint32(KG) <= uint32(o7) {
		o8 = KE
		goto eO
	}
	if uint32(o7) < uint32(KG+-16384) {
		o8 = KE
		goto eO
	}
	agh = Fn3723(m, KF, 16930929)
	a = m.M
	o8 = base.B2i32(agh != 0)
eO:
	m.G0 = o7
	if o8 != 0 {
		goto a
	}
	agi = *(*int32)(unsafe.Add(a, uint32(b)+684))
	agj = Fn3546(m, l0, agi, b+668, l3)
	a = m.M
	if agj != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ie == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	KH = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < KH {
		goto bL
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = KI
	if KI != 0 {
		goto bL
	}
	Fn2144(m, ie)
	a = m.M
bL:
	agk = *(*int32)(unsafe.Add(a, uint32(l0+848)))
	agl = Fn2158(m, l1, agk, b+684)
	a = m.M
	if agl < 0 {
		c = o6
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dH == 0 {
		goto rC
	}
	if dH != 20198636 {
		goto rD
	}
rC:
	if dH == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	KJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < KJ {
		goto bM
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = KK
	if KK != 0 {
		goto bM
	}
	Fn2144(m, dH)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
ab:
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+668))
	agp = *(*int32)(unsafe.Add(a, uint32(b)+664))
	agq = *(*int32)(unsafe.Add(a, uint32(b)+680))
	agr = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ags = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if KQ != 0 {
		goto rE
	}
	agt = 0
	agu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, agu, 16789694)
	a = m.M
	ih = agt
eP:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ih
	KR = 0
	if ih == KR {
		goto a
	}
	c = KR
	goto b
rD:
	KL = 0
	o9 = m.G0
	KM = *(*int32)(unsafe.Add(a, _consts[1]))
	KN = *(*int32)(unsafe.Add(a, uint32(KM+788)))
	if uint32(KN) <= uint32(o9) {
		pa = KL
		goto eQ
	}
	if uint32(o9) < uint32(KN+-16384) {
		pa = KL
		goto eQ
	}
	agm = Fn3723(m, KM, 16930929)
	a = m.M
	pa = base.B2i32(agm != 0)
eQ:
	m.G0 = o9
	if pa != 0 {
		goto a
	}
	agn = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ago = Fn3546(m, l0, agn, b+664, l3)
	a = m.M
	if ago != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ig == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	KO = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < KO {
		goto ab
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = KP
	if KP != 0 {
		goto ab
	}
	Fn2144(m, ig)
	a = m.M
	goto ab
rE:
	P = Fn4698(m, l3, 48)
	a = m.M
	if P == 0 {
		ih = 0
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 20
	*(*int32)(unsafe.Add(a, uint32(P+44))) = ags
	*(*int32)(unsafe.Add(a, uint32(P+40))) = agr
	*(*int32)(unsafe.Add(a, uint32(P+36))) = agq
	*(*int32)(unsafe.Add(a, uint32(P+32))) = d
	*(*int32)(unsafe.Add(a, uint32(P+8))) = agp
	*(*int32)(unsafe.Add(a, uint32(P+4))) = KQ
	ih = P
	goto eP
ru:
	ag6 = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	ag7 = *(*int32)(unsafe.Add(a, _consts[1]))
	LC = Fn586(m, ag7, l1, ag6)
	a = m.M
	switch LC + 1 {
	case 0:
		c = LC
		goto b
	case 1:
		goto rF
	default:
	}
	eh = -1
	ag8 = *(*int32)(unsafe.Add(a, uint32(l0+844)))
	ag9 = Fn2158(m, l1, ag8, b+684)
	a = m.M
	if ag9 < 0 {
		c = eh
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dM == 0 {
		goto rG
	}
	if dM != 20198636 {
		goto rH
	}
rG:
	if dM == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	LD = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < LD {
		goto bN
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = LE
	if LE != 0 {
		goto bN
	}
	Fn2144(m, dM)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
ac:
	ahf = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	ahg = Fn2158(m, l1, ahf, b+684)
	a = m.M
	if ahg < 0 {
		c = eh
		goto b
	}
	LM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if LM != 0 {
		pu = LM
		goto rI
	}
	LN = 0
	LO = 0
	ir = *(*int32)(unsafe.Add(a, _consts[5]))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[6])))
	if is == LO {
		goto rJ
	}
	ahh = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[6]))) = ahh
	ahi = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[7]))) = ahi + -1
	Fn2197(m, is)
	a = m.M
	bt = is
rK:
	*(*int32)(unsafe.Add(a, uint32(bt+12))) = 0
	LQ = *(*int32)(unsafe.Add(a, _consts[5]))
	LR = *(*int32)(unsafe.Add(a, uint32(LQ+3836)))
	LS = LR + 4
	LT = *(*int32)(unsafe.Add(a, uint32(LS)))
	pt = bt + -8
	*(*int32)(unsafe.Add(a, uint32(LT))) = pt
	LU = bt + -4
	ahj = *(*int32)(unsafe.Add(a, uint32(LU)))
	*(*int32)(unsafe.Add(a, uint32(LU))) = LT | ahj&3
	*(*int32)(unsafe.Add(a, uint32(bt+16))) = LN
	*(*int32)(unsafe.Add(a, uint32(bt+8))) = LN
	LV = LQ + 3824
	ahk = *(*int32)(unsafe.Add(a, uint32(LV)))
	*(*int32)(unsafe.Add(a, uint32(LV))) = ahk + 1
	*(*int32)(unsafe.Add(a, uint32(pt))) = LR
	*(*int32)(unsafe.Add(a, uint32(LS))) = pt
	it = bt
rL:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = it
	if it == 0 {
		c = eh
		goto b
	}
	pu = it
rI:
	LW = *(*int32)(unsafe.Add(a, uint32(pu+4)))
	ahl = int32(*(*uint8)(unsafe.Add(a, uint32(LW+87))))
	if ahl&2 != 0 {
		goto rM
	}
	ahm = *(*int32)(unsafe.Add(a, _consts[0]))
	LX = *(*int32)(unsafe.Add(a, uint32(LW+12)))
	LY = Fn12692(m, LX, 46)
	a = m.M
	if LY != 0 {
		goto rN
	}
	LZ = LX
rO:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = LZ
	ahn = Fn4103(m, ahm, 16854450, b+592)
	a = m.M
	goto a
rP:
	ik = KV
	goto ry
rw:
	KW = Fn4220(m, 20187664)
	a = m.M
	if KW == 0 {
		goto rP
	}
	bq = KW
	goto rx
rz:
	br = *(*int32)(unsafe.Add(a, uint32(pd+8)))
	if uint32(br) < 1073741825 {
		goto rQ
	}
	agG = Fn4137(m)
	a = m.M
	dJ = 0
bO:
	if dJ == 0 {
		goto a
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if br < 1 {
		goto rR
	}
	K7 = pg
	il = 0
	K8 = br
rS:
	agJ = *(*int32)(unsafe.Add(a, uint32(K7+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(agJ+il)))
	K9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < K9 {
		goto rT
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = K9 + 1
rT:
	La = 0
	ph = m.G0
	Lb = *(*int32)(unsafe.Add(a, _consts[1]))
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb+788)))
	if uint32(Lc) <= uint32(ph) {
		pi = La
		goto eR
	}
	if uint32(ph) < uint32(Lc+-16384) {
		pi = La
		goto eR
	}
	agK = Fn3723(m, Lb, 16930897)
	a = m.M
	pi = base.B2i32(agK != 0)
eR:
	m.G0 = ph
	if pi != 0 {
		goto a
	}
	agL = Fn3587(m, l0, dK, b+664, l3)
	a = m.M
	Ld = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Ld {
		goto eS
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Le
	if Le != 0 {
		goto eS
	}
	Fn2144(m, dK)
	a = m.M
eS:
	if agL != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+684))
	agM = *(*int32)(unsafe.Add(a, uint32(pj+8)))
	if br == agM {
		goto rU
	}
	agN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, agN, 16884837)
	a = m.M
	goto a
rA:
	K6 = K5 + 1
	goto rB
rQ:
	if br != 0 {
		goto rV
	}
	pe = 0
rW:
	if !(uint32(pe) < 4294967284) {
		agH = Fn4137(m)
		a = m.M
		dJ = 0
		goto bO
	}
	pf = pe + 12
	dI = Fn4698(m, l3, pf)
	a = m.M
	if dI != 0 {
		goto rX
	}
	agI = Fn4137(m)
	a = m.M
	dJ = 0
	goto bO
rV:
	pe = br<<2 + -4
	goto rW
rX:
	if pf == 0 {
		goto rY
	}
	base.MemoryFill(m, dI, int32(0), pf)
rY:
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = dI + 8
	*(*int32)(unsafe.Add(a, uint32(dI))) = br
	dJ = dI
	goto bO
ad:
	agP = *(*int32)(unsafe.Add(a, uint32(l0+768)))
	agQ = Fn2158(m, l1, agP, b+684)
	a = m.M
	if agQ < 0 {
		c = pb
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dL == 0 {
		goto rZ
	}
	if dL != 20198636 {
		goto r0
	}
rZ:
	if dL == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Li = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Li {
		goto bP
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Lj
	if Lj != 0 {
		goto bP
	}
	Fn2144(m, dL)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
ae:
	agY = *(*int32)(unsafe.Add(a, uint32(b)+672))
	agZ = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ag0 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	ag1 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Lr = 48
	Ls = 4
	eg = *(*int32)(unsafe.Add(a, uint32(l3+Ls)))
	Lt = *(*int32)(unsafe.Add(a, uint32(eg+Ls)))
	Lu = Lt + Lr
	ag2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if uint32(ag2) < uint32(Lu) {
		goto r1
	}
	ag3 = *(*int32)(unsafe.Add(a, uint32(eg+12)))
	Lw = eg
	Lx = Lt
	Ly = Lu
	Lz = ag3
r2:
	*(*int32)(unsafe.Add(a, uint32(Lw+4))) = Ly
	LA = Lz + Lx
	if LA != 0 {
		goto r3
	}
r4:
	ag4 = Fn4137(m)
	a = m.M
	D = ag4
r5:
	if D == 0 {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(D+8))) = ag1
	*(*int32)(unsafe.Add(a, uint32(D+4))) = dJ
	*(*int32)(unsafe.Add(a, uint32(D))) = 21
	*(*int32)(unsafe.Add(a, uint32(D+44))) = agY
	*(*int32)(unsafe.Add(a, uint32(D+40))) = agZ
	*(*int32)(unsafe.Add(a, uint32(D+36))) = ag0
	*(*int32)(unsafe.Add(a, uint32(D+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	c = 0
	goto b
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Lg = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < Lg {
		goto ad
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = Lh
	if Lh != 0 {
		goto ad
	}
	Fn2144(m, im)
	a = m.M
	goto ad
rR:
	if pg == 0 {
		goto ad
	}
	im = pg
	goto eT
rU:
	agO = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(dJ+8+il))) = agO
	Lf = K8 + -1
	if Lf != 0 {
		K7 = pj
		il = il + 4
		K8 = Lf
		goto rS
	}
	im = pj
	goto eT
r0:
	Lk = 0
	pk = m.G0
	Ll = *(*int32)(unsafe.Add(a, _consts[1]))
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll+788)))
	if uint32(Lm) <= uint32(pk) {
		pl = Lk
		goto eU
	}
	if uint32(pk) < uint32(Lm+-16384) {
		pl = Lk
		goto eU
	}
	agR = Fn3723(m, Ll, 16930897)
	a = m.M
	pl = base.B2i32(agR != 0)
eU:
	m.G0 = pk
	if pl != 0 {
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+684))
	agS = m.G0
	in = agS - 16
	m.G0 = in
	agT = *(*int32)(unsafe.Add(a, uint32(pm+4)))
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(agT+87))))
	if agU&1 != 0 {
		goto r7
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = pm
	agV = *(*int32)(unsafe.Add(a, _consts[3]))
	agW = Fn4103(m, agV, 16983642, in)
	a = m.M
	pn = -1
eV:
	m.G0 = in + 16
	if pn != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if io == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Lp = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Lp {
		goto ae
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Lq
	if Lq != 0 {
		goto ae
	}
	Fn2144(m, io)
	a = m.M
	goto ae
r7:
	Ln = -1
	Lo = Fn1655(m, pm)
	a = m.M
	if Lo != Ln {
		goto r8
	}
	agX = Fn4117(m)
	a = m.M
	if agX != 0 {
		pn = Ln
		goto eV
	}
r8:
	*(*int32)(unsafe.Add(a, uint32(b+668))) = Lo
	pn = 0
	goto eV
r6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
r3:
	ag5 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	LB = *(*int32)(unsafe.Add(a, uint32(ag5+8)))
	if LB == 0 {
		goto r9
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = LB
r9:
	D = LA
	goto r5
r1:
	Q = Fn2362(m, 8208)
	a = m.M
	if Q == 0 {
		goto r4
	}
	Lv = 8
	*(*int32)(unsafe.Add(a, uint32(Q+Lv))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = 8192
	po = Q + 16
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = po
	*(*int32)(unsafe.Add(a, uint32(eg+Lv))) = Q
	pp = (Q+23)&-8 - po
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = pp
	Lw = Q
	Lx = pp
	Ly = pp + Lr
	Lz = po
	goto r2
rF:
	ahZ = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	ah0 = *(*int32)(unsafe.Add(a, _consts[1]))
	MI = Fn586(m, ah0, l1, ahZ)
	a = m.M
	switch MI + 1 {
	case 0:
		c = MI
		goto b
	case 1:
		goto sa
	default:
	}
	ah1 = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	ah2 = Fn2158(m, l1, ah1, b+684)
	a = m.M
	if 0 <= ah2 {
		goto sb
	}
	c = -1
	goto b
rH:
	LF = 0
	pq = m.G0
	LG = *(*int32)(unsafe.Add(a, _consts[1]))
	LH = *(*int32)(unsafe.Add(a, uint32(LG+788)))
	if uint32(LH) <= uint32(pq) {
		pr = LF
		goto eW
	}
	if uint32(pq) < uint32(LH+-16384) {
		pr = LF
		goto eW
	}
	aha = Fn3723(m, LG, 16932349)
	a = m.M
	pr = base.B2i32(aha != 0)
eW:
	m.G0 = pq
	if pr != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ps = b + 668
	ahb = base.B2i32(bs == 20198636)
	if bs == 20198636 {
		goto eX
	}
	ahc = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if ahc == 20225472 {
		goto eX
	}
	ahd = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ahd, 16859658)
	a = m.M
	ip = -1
bQ:
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iq == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	LK = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < LK {
		goto ac
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = LL
	if LL != 0 {
		goto ac
	}
	Fn2144(m, iq)
	a = m.M
	goto ac
eX:
	if ahb != 0 {
		LI = 0
		*(*int32)(unsafe.Add(a, uint32(ps))) = LI
		ip = LI
		goto bQ
	}
	ahe = Fn4699(m, l3, bs)
	a = m.M
	if !(0 <= ahe) {
		*(*int32)(unsafe.Add(a, uint32(ps))) = 0
		ip = -1
		goto bQ
	}
	LJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < LJ {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = LJ + 1
sc:
	*(*int32)(unsafe.Add(a, uint32(ps))) = bs
	ip = 0
	goto bQ
sd:
	it = LO
	goto rL
rJ:
	LP = Fn4220(m, 20187664)
	a = m.M
	if LP == 0 {
		goto sd
	}
	bt = LP
	goto rK
rM:
	bu = *(*int32)(unsafe.Add(a, uint32(pu+8)))
	if uint32(bu) < 1073741825 {
		goto se
	}
	aho = Fn4137(m)
	a = m.M
	dO = 0
bR:
	if dO == 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bu < 1 {
		goto sf
	}
	L0 = px
	iu = 0
	L3 = bu
sg:
	ahr = *(*int32)(unsafe.Add(a, uint32(L0+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(ahr+iu)))
	L4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < L4 {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = L4 + 1
sh:
	L5 = 0
	py = m.G0
	L6 = *(*int32)(unsafe.Add(a, _consts[1]))
	L7 = *(*int32)(unsafe.Add(a, uint32(L6+788)))
	if uint32(L7) <= uint32(py) {
		pz = L5
		goto eY
	}
	if uint32(py) < uint32(L7+-16384) {
		pz = L5
		goto eY
	}
	ahs = Fn3723(m, L6, 16932349)
	a = m.M
	pz = base.B2i32(ahs != 0)
eY:
	m.G0 = py
	if pz != 0 {
		goto a
	}
	aht = Fn3587(m, l0, dP, b+656, l3)
	a = m.M
	Ma = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Ma {
		goto eZ
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Mb
	if Mb != 0 {
		goto eZ
	}
	Fn2144(m, dP)
	a = m.M
eZ:
	if aht != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ahu = *(*int32)(unsafe.Add(a, uint32(pA+8)))
	if bu == ahu {
		goto si
	}
	ahv = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ahv, 16884888)
	a = m.M
	goto a
rN:
	LZ = LY + 1
	goto rO
se:
	if bu != 0 {
		goto sj
	}
	pv = 0
sk:
	if !(uint32(pv) < 4294967284) {
		ahp = Fn4137(m)
		a = m.M
		dO = 0
		goto bR
	}
	pw = pv + 12
	dN = Fn4698(m, l3, pw)
	a = m.M
	if dN != 0 {
		goto sl
	}
	ahq = Fn4137(m)
	a = m.M
	dO = 0
	goto bR
sj:
	pv = bu<<2 + -4
	goto sk
sl:
	if pw == 0 {
		goto sm
	}
	base.MemoryFill(m, dN, int32(0), pw)
sm:
	*(*int32)(unsafe.Add(a, uint32(dN+4))) = dN + 8
	*(*int32)(unsafe.Add(a, uint32(dN))) = bu
	dO = dN
	goto bR
af:
	ahx = *(*int32)(unsafe.Add(a, uint32(l0+824)))
	ahy = Fn2158(m, l1, ahx, b+684)
	a = m.M
	if ahy < 0 {
		c = eh
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dQ == 0 {
		goto sn
	}
	if dQ != 20198636 {
		goto so
	}
sn:
	if dQ == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Mf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Mf {
		goto bS
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Mg
	if Mg != 0 {
		goto bS
	}
	Fn2144(m, dQ)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
ag:
	ahG = *(*int32)(unsafe.Add(a, uint32(l0+768)))
	ahH = Fn2158(m, l1, ahG, b+684)
	a = m.M
	if ahH < 0 {
		c = eh
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if dR == 0 {
		goto sp
	}
	if dR != 20198636 {
		goto sq
	}
sp:
	if dR == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Mo = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Mo {
		goto bT
	}
	Mp = Mo + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Mp
	if Mp != 0 {
		goto bT
	}
	Fn2144(m, dR)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
ah:
	ahP = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ahQ = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ahR = *(*int32)(unsafe.Add(a, uint32(b)+680))
	ahS = *(*int32)(unsafe.Add(a, uint32(b)+660))
	ahT = *(*int32)(unsafe.Add(a, uint32(b)+664))
	ahU = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Mx = 48
	My = 4
	ei = *(*int32)(unsafe.Add(a, uint32(l3+My)))
	Mz = *(*int32)(unsafe.Add(a, uint32(ei+My)))
	MA = Mz + Mx
	ahV = *(*int32)(unsafe.Add(a, uint32(ei)))
	if uint32(ahV) < uint32(MA) {
		goto sr
	}
	ahW = *(*int32)(unsafe.Add(a, uint32(ei+12)))
	MC = ei
	MD = Mz
	ME = MA
	MF = ahW
ss:
	*(*int32)(unsafe.Add(a, uint32(MC+4))) = ME
	MG = MF + MD
	if MG != 0 {
		goto st
	}
su:
	ahX = Fn4137(m)
	a = m.M
	p = ahX
sv:
	if p == 0 {
		goto sw
	}
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ahS
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ahT
	*(*int32)(unsafe.Add(a, uint32(p+8))) = dO
	*(*int32)(unsafe.Add(a, uint32(p+4))) = ahU
	*(*int32)(unsafe.Add(a, uint32(p))) = 22
	*(*int32)(unsafe.Add(a, uint32(p+44))) = ahP
	*(*int32)(unsafe.Add(a, uint32(p+40))) = ahQ
	*(*int32)(unsafe.Add(a, uint32(p+36))) = ahR
	*(*int32)(unsafe.Add(a, uint32(p+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	c = 0
	goto b
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Md = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < Md {
		goto af
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = Me
	if Me != 0 {
		goto af
	}
	Fn2144(m, iv)
	a = m.M
	goto af
sf:
	if px == 0 {
		goto af
	}
	iv = px
	goto e0
si:
	ahw = *(*int32)(unsafe.Add(a, uint32(b)+656))
	*(*int32)(unsafe.Add(a, uint32(dO+8+iu))) = ahw
	Mc = L3 + -1
	if Mc != 0 {
		L0 = pA
		iu = iu + 4
		L3 = Mc
		goto sg
	}
	iv = pA
	goto e0
so:
	Mh = 0
	pB = m.G0
	Mi = *(*int32)(unsafe.Add(a, _consts[1]))
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi+788)))
	if uint32(Mj) <= uint32(pB) {
		pC = Mh
		goto e1
	}
	if uint32(pB) < uint32(Mj+-16384) {
		pC = Mh
		goto e1
	}
	ahz = Fn3723(m, Mi, 16932349)
	a = m.M
	pC = base.B2i32(ahz != 0)
e1:
	m.G0 = pB
	if pC != 0 {
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ahA = m.G0
	iw = ahA - 16
	m.G0 = iw
	ahB = *(*int32)(unsafe.Add(a, uint32(pD+4)))
	ahC = int32(*(*uint8)(unsafe.Add(a, uint32(ahB+87))))
	if ahC&1 != 0 {
		goto sx
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = pD
	ahD = *(*int32)(unsafe.Add(a, _consts[3]))
	ahE = Fn4103(m, ahD, 16983642, iw)
	a = m.M
	pE = -1
e2:
	m.G0 = iw + 16
	if pE != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ix == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Mm = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < Mm {
		goto ag
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = Mn
	if Mn != 0 {
		goto ag
	}
	Fn2144(m, ix)
	a = m.M
	goto ag
sx:
	Mk = -1
	Ml = Fn1655(m, pD)
	a = m.M
	if Ml != Mk {
		goto sy
	}
	ahF = Fn4117(m)
	a = m.M
	if ahF != 0 {
		pE = Mk
		goto e2
	}
sy:
	*(*int32)(unsafe.Add(a, uint32(b+664))) = Ml
	pE = 0
	goto e2
sq:
	Mq = 0
	pF = m.G0
	Mr = *(*int32)(unsafe.Add(a, _consts[1]))
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr+788)))
	if uint32(Ms) <= uint32(pF) {
		pG = Mq
		goto e3
	}
	if uint32(pF) < uint32(Ms+-16384) {
		pG = Mq
		goto e3
	}
	ahI = Fn3723(m, Mr, 16932349)
	a = m.M
	pG = base.B2i32(ahI != 0)
e3:
	m.G0 = pF
	if pG != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ahJ = m.G0
	iy = ahJ - 16
	m.G0 = iy
	ahK = *(*int32)(unsafe.Add(a, uint32(pH+4)))
	ahL = int32(*(*uint8)(unsafe.Add(a, uint32(ahK+87))))
	if ahL&1 != 0 {
		goto sz
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = pH
	ahM = *(*int32)(unsafe.Add(a, _consts[3]))
	ahN = Fn4103(m, ahM, 16983642, iy)
	a = m.M
	pI = -1
e4:
	m.G0 = iy + 16
	if pI != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iz == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	Mv = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Mv {
		goto ah
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Mw
	if Mw != 0 {
		goto ah
	}
	Fn2144(m, iz)
	a = m.M
	goto ah
sz:
	Mt = -1
	Mu = Fn1655(m, pH)
	a = m.M
	if Mu != Mt {
		goto sA
	}
	ahO = Fn4117(m)
	a = m.M
	if ahO != 0 {
		pI = Mt
		goto e4
	}
sA:
	*(*int32)(unsafe.Add(a, uint32(b+660))) = Mu
	pI = 0
	goto e4
sw:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
st:
	ahY = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	MH = *(*int32)(unsafe.Add(a, uint32(ahY+8)))
	if MH == 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = MH
sB:
	p = MG
	goto sv
sr:
	R = Fn2362(m, 8208)
	a = m.M
	if R == 0 {
		goto su
	}
	MB = 8
	*(*int32)(unsafe.Add(a, uint32(R+MB))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = 8192
	pJ = R + 16
	*(*int32)(unsafe.Add(a, uint32(R+12))) = pJ
	*(*int32)(unsafe.Add(a, uint32(ei+MB))) = R
	pK = (R+23)&-8 - pJ
	*(*int32)(unsafe.Add(a, uint32(R+4))) = pK
	MC = R
	MD = pK
	ME = pK + Mx
	MF = pJ
	goto ss
sa:
	aiv = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	aiw = *(*int32)(unsafe.Add(a, _consts[1]))
	Nk = Fn586(m, aiw, l1, aiv)
	a = m.M
	switch Nk + 1 {
	case 0:
		c = Nk
		goto b
	case 1:
		goto sC
	default:
	}
	aix = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	aiy = Fn2158(m, l1, aix, b+684)
	a = m.M
	if 0 <= aiy {
		goto sD
	}
	c = -1
	goto b
sb:
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if MJ != 0 {
		pM = MJ
		goto sE
	}
	MK = 0
	ML = 0
	iA = *(*int32)(unsafe.Add(a, _consts[5]))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[6])))
	if iB == ML {
		goto sF
	}
	ah3 = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[6]))) = ah3
	ah4 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[7]))) = ah4 + -1
	Fn2197(m, iB)
	a = m.M
	bv = iB
sG:
	*(*int32)(unsafe.Add(a, uint32(bv+12))) = 0
	MN = *(*int32)(unsafe.Add(a, _consts[5]))
	MO = *(*int32)(unsafe.Add(a, uint32(MN+3836)))
	MP = MO + 4
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	pL = bv + -8
	*(*int32)(unsafe.Add(a, uint32(MQ))) = pL
	MR = bv + -4
	ah5 = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MR))) = MQ | ah5&3
	*(*int32)(unsafe.Add(a, uint32(bv+16))) = MK
	*(*int32)(unsafe.Add(a, uint32(bv+8))) = MK
	MS = MN + 3824
	ah6 = *(*int32)(unsafe.Add(a, uint32(MS)))
	*(*int32)(unsafe.Add(a, uint32(MS))) = ah6 + 1
	*(*int32)(unsafe.Add(a, uint32(pL))) = MO
	*(*int32)(unsafe.Add(a, uint32(MP))) = pL
	iC = bv
sH:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iC
	if iC == 0 {
		c = -1
		goto b
	}
	pM = iC
sE:
	MT = *(*int32)(unsafe.Add(a, uint32(pM+4)))
	ah7 = int32(*(*uint8)(unsafe.Add(a, uint32(MT+87))))
	if ah7&2 != 0 {
		goto sI
	}
	ah8 = *(*int32)(unsafe.Add(a, _consts[0]))
	MU = *(*int32)(unsafe.Add(a, uint32(MT+12)))
	MV = Fn12692(m, MU, 46)
	a = m.M
	if MV != 0 {
		goto sJ
	}
	MW = MU
sK:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = MW
	ah9 = Fn4103(m, ah8, 16854556, b+608)
	a = m.M
	goto a
sL:
	iC = ML
	goto sH
sF:
	MM = Fn4220(m, 20187664)
	a = m.M
	if MM == 0 {
		goto sL
	}
	bv = MM
	goto sG
sI:
	bw = *(*int32)(unsafe.Add(a, uint32(pM+8)))
	if uint32(bw) < 1073741825 {
		goto sM
	}
	aia = Fn4137(m)
	a = m.M
	dT = 0
bU:
	if dT == 0 {
		goto a
	}
	if bw < 1 {
		goto e5
	}
	MX = bw
	iD = 0
sN:
	aid = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aie = *(*int32)(unsafe.Add(a, uint32(aid+12)))
	q = *(*int32)(unsafe.Add(a, uint32(aie+iD)))
	MY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < MY {
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = MY + 1
sO:
	MZ = 0
	pP = m.G0
	M0 = *(*int32)(unsafe.Add(a, _consts[1]))
	M1 = *(*int32)(unsafe.Add(a, uint32(M0+788)))
	if uint32(M1) <= uint32(pP) {
		pQ = MZ
		goto e6
	}
	if uint32(pP) < uint32(M1+-16384) {
		pQ = MZ
		goto e6
	}
	aif = Fn3723(m, M0, 16932554)
	a = m.M
	pQ = base.B2i32(aif != 0)
e6:
	m.G0 = pP
	if pQ != 0 {
		goto a
	}
	pR = b + 668
	aig = base.B2i32(q == 20198636)
	if q == 20198636 {
		goto e7
	}
	aih = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aih == 20225472 {
		goto e7
	}
	aii = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aii, 16859658)
	a = m.M
	iE = -1
bV:
	M4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < M4 {
		goto e8
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = M5
	if M5 != 0 {
		goto e8
	}
	Fn2144(m, q)
	a = m.M
e8:
	if iE != 0 {
		goto a
	}
	aik = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ail = *(*int32)(unsafe.Add(a, uint32(aik+8)))
	if bw == ail {
		goto sP
	}
	aim = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aim, 16884996)
	a = m.M
	goto a
sJ:
	MW = MV + 1
	goto sK
sM:
	if bw != 0 {
		goto sQ
	}
	pN = 0
sR:
	if !(uint32(pN) < 4294967284) {
		aib = Fn4137(m)
		a = m.M
		dT = 0
		goto bU
	}
	pO = pN + 12
	dS = Fn4698(m, l3, pO)
	a = m.M
	if dS != 0 {
		goto sS
	}
	aic = Fn4137(m)
	a = m.M
	dT = 0
	goto bU
sQ:
	pN = bw<<2 + -4
	goto sR
sS:
	if pO == 0 {
		goto sT
	}
	base.MemoryFill(m, dS, int32(0), pO)
sT:
	*(*int32)(unsafe.Add(a, uint32(dS+4))) = dS + 8
	*(*int32)(unsafe.Add(a, uint32(dS))) = bw
	dT = dS
	goto bU
e5:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iF == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	M7 = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < M7 {
		goto bW
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = M8
	if M8 != 0 {
		goto bW
	}
	Fn2144(m, iF)
	a = m.M
bW:
	aio = *(*int32)(unsafe.Add(a, uint32(b)+672))
	aip = *(*int32)(unsafe.Add(a, uint32(b)+676))
	aiq = *(*int32)(unsafe.Add(a, uint32(b)+680))
	M9 = 48
	Na = 4
	ej = *(*int32)(unsafe.Add(a, uint32(l3+Na)))
	Nb = *(*int32)(unsafe.Add(a, uint32(ej+Na)))
	Nc = Nb + M9
	air = *(*int32)(unsafe.Add(a, uint32(ej)))
	if uint32(air) < uint32(Nc) {
		goto sU
	}
	ais = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	Ne = ej
	Nf = Nb
	Ng = Nc
	Nh = ais
sV:
	*(*int32)(unsafe.Add(a, uint32(Ne+4))) = Ng
	Ni = Nh + Nf
	if Ni != 0 {
		goto sW
	}
sX:
	ait = Fn4137(m)
	a = m.M
	T = ait
sY:
	if T == 0 {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = dT
	*(*int32)(unsafe.Add(a, uint32(T))) = 23
	*(*int32)(unsafe.Add(a, uint32(T+44))) = aio
	*(*int32)(unsafe.Add(a, uint32(T+40))) = aip
	*(*int32)(unsafe.Add(a, uint32(T+36))) = aiq
	*(*int32)(unsafe.Add(a, uint32(T+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	c = 0
	goto b
e7:
	if aig != 0 {
		M2 = 0
		*(*int32)(unsafe.Add(a, uint32(pR))) = M2
		iE = M2
		goto bV
	}
	aij = Fn4699(m, l3, q)
	a = m.M
	if !(0 <= aij) {
		*(*int32)(unsafe.Add(a, uint32(pR))) = 0
		iE = -1
		goto bV
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < M3 {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = M3 + 1
s0:
	*(*int32)(unsafe.Add(a, uint32(pR))) = q
	iE = 0
	goto bV
sP:
	ain = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dT+8+iD))) = ain
	M6 = MX + -1
	if M6 != 0 {
		MX = M6
		iD = iD + 4
		goto sN
	}
	goto e5
sZ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
sW:
	aiu = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Nj = *(*int32)(unsafe.Add(a, uint32(aiu+8)))
	if Nj == 0 {
		goto s1
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = Nj
s1:
	T = Ni
	goto sY
sU:
	S = Fn2362(m, 8208)
	a = m.M
	if S == 0 {
		goto sX
	}
	Nd = 8
	*(*int32)(unsafe.Add(a, uint32(S+Nd))) = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = 8192
	pS = S + 16
	*(*int32)(unsafe.Add(a, uint32(S+12))) = pS
	*(*int32)(unsafe.Add(a, uint32(ej+Nd))) = S
	pT = (S+23)&-8 - pS
	*(*int32)(unsafe.Add(a, uint32(S+4))) = pT
	Ne = S
	Nf = pT
	Ng = pT + M9
	Nh = pS
	goto sV
sC:
	ai1 = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	ai2 = *(*int32)(unsafe.Add(a, _consts[1]))
	NW = Fn586(m, ai2, l1, ai1)
	a = m.M
	switch NW + 1 {
	case 0:
		c = NW
		goto b
	case 1:
		goto s2
	default:
	}
	NX = -1
	ai3 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ai4 = Fn2158(m, l1, ai3, b+684)
	a = m.M
	if ai4 < 0 {
		c = NX
		goto b
	}
	ai5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if ai5 != 0 {
		goto s3
	}
	ai6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ai6, 16860313)
	a = m.M
	c = NX
	goto b
sD:
	Nl = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if Nl != 0 {
		pV = Nl
		goto s4
	}
	Nm = 0
	Nn = 0
	iG = *(*int32)(unsafe.Add(a, _consts[5]))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[6])))
	if iH == Nn {
		goto s5
	}
	aiz = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[6]))) = aiz
	aiA = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[7]))) = aiA + -1
	Fn2197(m, iH)
	a = m.M
	bx = iH
s6:
	*(*int32)(unsafe.Add(a, uint32(bx+12))) = 0
	Np = *(*int32)(unsafe.Add(a, _consts[5]))
	Nq = *(*int32)(unsafe.Add(a, uint32(Np+3836)))
	Nr = Nq + 4
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)))
	pU = bx + -8
	*(*int32)(unsafe.Add(a, uint32(Ns))) = pU
	Nt = bx + -4
	aiB = *(*int32)(unsafe.Add(a, uint32(Nt)))
	*(*int32)(unsafe.Add(a, uint32(Nt))) = Ns | aiB&3
	*(*int32)(unsafe.Add(a, uint32(bx+16))) = Nm
	*(*int32)(unsafe.Add(a, uint32(bx+8))) = Nm
	Nu = Np + 3824
	aiC = *(*int32)(unsafe.Add(a, uint32(Nu)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = aiC + 1
	*(*int32)(unsafe.Add(a, uint32(pU))) = Nq
	*(*int32)(unsafe.Add(a, uint32(Nr))) = pU
	iI = bx
s7:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iI
	if iI == 0 {
		c = -1
		goto b
	}
	pV = iI
s4:
	Nv = *(*int32)(unsafe.Add(a, uint32(pV+4)))
	aiD = int32(*(*uint8)(unsafe.Add(a, uint32(Nv+87))))
	if aiD&2 != 0 {
		goto s8
	}
	aiE = *(*int32)(unsafe.Add(a, _consts[0]))
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv+12)))
	Nx = Fn12692(m, Nw, 46)
	a = m.M
	if Nx != 0 {
		goto s9
	}
	Ny = Nw
ta:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = Ny
	aiF = Fn4103(m, aiE, 16854504, b+624)
	a = m.M
	goto a
tb:
	iI = Nn
	goto s7
s5:
	No = Fn4220(m, 20187664)
	a = m.M
	if No == 0 {
		goto tb
	}
	bx = No
	goto s6
s8:
	by = *(*int32)(unsafe.Add(a, uint32(pV+8)))
	if uint32(by) < 1073741825 {
		goto tc
	}
	aiG = Fn4137(m)
	a = m.M
	dV = 0
bX:
	if dV == 0 {
		goto a
	}
	if by < 1 {
		goto e9
	}
	iJ = 0
	Nz = by
td:
	aiJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aiK = *(*int32)(unsafe.Add(a, uint32(aiJ+12)))
	r = *(*int32)(unsafe.Add(a, uint32(aiK+iJ)))
	NA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < NA {
		goto te
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = NA + 1
te:
	NB = 0
	pY = m.G0
	NC = *(*int32)(unsafe.Add(a, _consts[1]))
	ND = *(*int32)(unsafe.Add(a, uint32(NC+788)))
	if uint32(ND) <= uint32(pY) {
		pZ = NB
		goto fa
	}
	if uint32(pY) < uint32(ND+-16384) {
		pZ = NB
		goto fa
	}
	aiL = Fn3723(m, NC, 16932520)
	a = m.M
	pZ = base.B2i32(aiL != 0)
fa:
	m.G0 = pY
	if pZ != 0 {
		goto a
	}
	p0 = b + 668
	aiM = base.B2i32(r == 20198636)
	if r == 20198636 {
		goto fb
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aiN == 20225472 {
		goto fb
	}
	aiO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aiO, 16859658)
	a = m.M
	iK = -1
bY:
	NG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < NG {
		goto fc
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = NH
	if NH != 0 {
		goto fc
	}
	Fn2144(m, r)
	a = m.M
fc:
	if iK != 0 {
		goto a
	}
	aiQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aiR = *(*int32)(unsafe.Add(a, uint32(aiQ+8)))
	if by == aiR {
		goto tf
	}
	aiS = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aiS, 16884943)
	a = m.M
	goto a
s9:
	Ny = Nx + 1
	goto ta
tc:
	if by != 0 {
		goto tg
	}
	pW = 0
th:
	if !(uint32(pW) < 4294967284) {
		aiH = Fn4137(m)
		a = m.M
		dV = 0
		goto bX
	}
	pX = pW + 12
	dU = Fn4698(m, l3, pX)
	a = m.M
	if dU != 0 {
		goto ti
	}
	aiI = Fn4137(m)
	a = m.M
	dV = 0
	goto bX
tg:
	pW = by<<2 + -4
	goto th
ti:
	if pX == 0 {
		goto tj
	}
	base.MemoryFill(m, dU, int32(0), pX)
tj:
	*(*int32)(unsafe.Add(a, uint32(dU+4))) = dU + 8
	*(*int32)(unsafe.Add(a, uint32(dU))) = by
	dV = dU
	goto bX
e9:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iL == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	NJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < NJ {
		goto bZ
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = NK
	if NK != 0 {
		goto bZ
	}
	Fn2144(m, iL)
	a = m.M
bZ:
	aiU = *(*int32)(unsafe.Add(a, uint32(b)+672))
	aiV = *(*int32)(unsafe.Add(a, uint32(b)+676))
	aiW = *(*int32)(unsafe.Add(a, uint32(b)+680))
	NL = 48
	NM = 4
	ek = *(*int32)(unsafe.Add(a, uint32(l3+NM)))
	NN = *(*int32)(unsafe.Add(a, uint32(ek+NM)))
	NO = NN + NL
	aiX = *(*int32)(unsafe.Add(a, uint32(ek)))
	if uint32(aiX) < uint32(NO) {
		goto tk
	}
	aiY = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	NQ = ek
	NR = NN
	NS = NO
	NT = aiY
tl:
	*(*int32)(unsafe.Add(a, uint32(NQ+4))) = NS
	NU = NT + NR
	if NU != 0 {
		goto tm
	}
tn:
	aiZ = Fn4137(m)
	a = m.M
	V = aiZ
to:
	if V == 0 {
		goto tp
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = dV
	*(*int32)(unsafe.Add(a, uint32(V))) = 24
	*(*int32)(unsafe.Add(a, uint32(V+44))) = aiU
	*(*int32)(unsafe.Add(a, uint32(V+40))) = aiV
	*(*int32)(unsafe.Add(a, uint32(V+36))) = aiW
	*(*int32)(unsafe.Add(a, uint32(V+32))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	c = 0
	goto b
fb:
	if aiM != 0 {
		NE = 0
		*(*int32)(unsafe.Add(a, uint32(p0))) = NE
		iK = NE
		goto bY
	}
	aiP = Fn4699(m, l3, r)
	a = m.M
	if !(0 <= aiP) {
		*(*int32)(unsafe.Add(a, uint32(p0))) = 0
		iK = -1
		goto bY
	}
	NF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < NF {
		goto tq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = NF + 1
tq:
	*(*int32)(unsafe.Add(a, uint32(p0))) = r
	iK = 0
	goto bY
tf:
	aiT = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(dV+8+iJ))) = aiT
	NI = Nz + -1
	if NI != 0 {
		iJ = iJ + 4
		Nz = NI
		goto td
	}
	goto e9
tp:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
tm:
	ai0 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	NV = *(*int32)(unsafe.Add(a, uint32(ai0+8)))
	if NV == 0 {
		goto tr
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = NV
tr:
	V = NU
	goto to
tk:
	U = Fn2362(m, 8208)
	a = m.M
	if U == 0 {
		goto tn
	}
	NP = 8
	*(*int32)(unsafe.Add(a, uint32(U+NP))) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = 8192
	p1 = U + 16
	*(*int32)(unsafe.Add(a, uint32(U+12))) = p1
	*(*int32)(unsafe.Add(a, uint32(ek+NP))) = U
	p2 = (U+23)&-8 - p1
	*(*int32)(unsafe.Add(a, uint32(U+4))) = p2
	NQ = U
	NR = p2
	NS = p2 + NL
	NT = p1
	goto tl
s2:
	ajf = *(*int32)(unsafe.Add(a, uint32(l0+432)))
	ajg = *(*int32)(unsafe.Add(a, _consts[1]))
	N5 = Fn586(m, ajg, l1, ajf)
	a = m.M
	switch N5 + 1 {
	case 0:
		c = N5
		goto b
	case 1:
		goto ts
	default:
	}
	ajh = *(*int32)(unsafe.Add(a, uint32(b)+672))
	aji = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ajj = *(*int32)(unsafe.Add(a, uint32(b)+680))
	N6 = 48
	N7 = 4
	el = *(*int32)(unsafe.Add(a, uint32(l3+N7)))
	N8 = *(*int32)(unsafe.Add(a, uint32(el+N7)))
	N9 = N8 + N6
	ajk = *(*int32)(unsafe.Add(a, uint32(el)))
	if uint32(ajk) < uint32(N9) {
		goto tt
	}
	ajl = *(*int32)(unsafe.Add(a, uint32(el+12)))
	Ob = el
	Oc = N8
	Od = N9
	Oe = ajl
tu:
	*(*int32)(unsafe.Add(a, uint32(Ob+4))) = Od
	Of = Oe + Oc
	if Of != 0 {
		goto tv
	}
tw:
	ajm = Fn4137(m)
	a = m.M
	ac = ajm
tx:
	if ac != 0 {
		goto ty
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
s3:
	NY = 0
	p3 = m.G0
	NZ = *(*int32)(unsafe.Add(a, _consts[1]))
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ+788)))
	if uint32(N0) <= uint32(p3) {
		p4 = NY
		goto fd
	}
	if uint32(p3) < uint32(N0+-16384) {
		p4 = NY
		goto fd
	}
	ai7 = Fn3723(m, NZ, 16931457)
	a = m.M
	p4 = base.B2i32(ai7 != 0)
fd:
	m.G0 = p3
	if p4 != 0 {
		goto a
	}
	ai8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ai9 = Fn3546(m, l0, ai8, b+668, l3)
	a = m.M
	if ai9 != 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if iM == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	N1 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < N1 {
		goto b0
	}
	N2 = N1 + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = N2
	if N2 != 0 {
		goto b0
	}
	Fn2144(m, iM)
	a = m.M
b0:
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	aja = *(*int32)(unsafe.Add(a, uint32(b)+680))
	ajb = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ajc = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if N3 != 0 {
		goto tz
	}
	ajd = 0
	aje = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aje, 16860278)
	a = m.M
	iN = ajd
fe:
	*(*int32)(unsafe.Add(a, uint32(l2))) = iN
	N4 = 0
	if iN == N4 {
		goto a
	}
	c = N4
	goto b
tz:
	ab = Fn4698(m, l3, 48)
	a = m.M
	if ab == 0 {
		iN = 0
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 25
	*(*int32)(unsafe.Add(a, uint32(ab+44))) = ajc
	*(*int32)(unsafe.Add(a, uint32(ab+40))) = ajb
	*(*int32)(unsafe.Add(a, uint32(ab+36))) = aja
	*(*int32)(unsafe.Add(a, uint32(ab+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = N3
	iN = ab
	goto fe
ts:
	ajo = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	ajp = *(*int32)(unsafe.Add(a, _consts[1]))
	Oh = Fn586(m, ajp, l1, ajo)
	a = m.M
	switch Oh + 1 {
	case 0:
		c = Oh
		goto b
	case 1:
		goto tA
	default:
	}
	ajq = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ajr = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ajs = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Oi = 48
	Oj = 4
	em = *(*int32)(unsafe.Add(a, uint32(l3+Oj)))
	Ok = *(*int32)(unsafe.Add(a, uint32(em+Oj)))
	Ol = Ok + Oi
	ajt = *(*int32)(unsafe.Add(a, uint32(em)))
	if uint32(ajt) < uint32(Ol) {
		goto tB
	}
	aju = *(*int32)(unsafe.Add(a, uint32(em+12)))
	On = em
	Oo = Ok
	Op = Ol
	Oq = aju
tC:
	*(*int32)(unsafe.Add(a, uint32(On+4))) = Op
	Or = Oq + Oo
	if Or != 0 {
		goto tD
	}
tE:
	ajv = Fn4137(m)
	a = m.M
	ad = ajv
tF:
	if ad != 0 {
		goto tG
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
ty:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 26
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+44))) = ajh
	*(*int32)(unsafe.Add(a, uint32(ac+40))) = aji
	*(*int32)(unsafe.Add(a, uint32(ac+36))) = ajj
	*(*int32)(unsafe.Add(a, uint32(ac+32))) = d
	c = 0
	goto b
tv:
	ajn = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Og = *(*int32)(unsafe.Add(a, uint32(ajn+8)))
	if Og == 0 {
		goto tH
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = Og
tH:
	ac = Of
	goto tx
tt:
	W = Fn2362(m, 8208)
	a = m.M
	if W == 0 {
		goto tw
	}
	Oa = 8
	*(*int32)(unsafe.Add(a, uint32(W+Oa))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 8192
	p5 = W + 16
	*(*int32)(unsafe.Add(a, uint32(W+12))) = p5
	*(*int32)(unsafe.Add(a, uint32(el+Oa))) = W
	p6 = (W+23)&-8 - p5
	*(*int32)(unsafe.Add(a, uint32(W+4))) = p6
	Ob = W
	Oc = p6
	Od = p6 + N6
	Oe = p5
	goto tu
tA:
	ajx = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	ajy = *(*int32)(unsafe.Add(a, _consts[1]))
	Ot = Fn586(m, ajy, l1, ajx)
	a = m.M
	switch Ot + 1 {
	case 0:
		c = Ot
		goto b
	case 1:
		goto tI
	default:
	}
	ajz = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ajA = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ajB = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Ou = 48
	Ov = 4
	en = *(*int32)(unsafe.Add(a, uint32(l3+Ov)))
	Ow = *(*int32)(unsafe.Add(a, uint32(en+Ov)))
	Ox = Ow + Ou
	ajC = *(*int32)(unsafe.Add(a, uint32(en)))
	if uint32(ajC) < uint32(Ox) {
		goto tJ
	}
	ajD = *(*int32)(unsafe.Add(a, uint32(en+12)))
	Oz = en
	OA = Ow
	OB = Ox
	OC = ajD
tK:
	*(*int32)(unsafe.Add(a, uint32(Oz+4))) = OB
	OD = OC + OA
	if OD != 0 {
		goto tL
	}
tM:
	ajE = Fn4137(m)
	a = m.M
	ae = ajE
tN:
	if ae != 0 {
		goto tO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
tG:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 27
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	*(*int32)(unsafe.Add(a, uint32(ad+44))) = ajq
	*(*int32)(unsafe.Add(a, uint32(ad+40))) = ajr
	*(*int32)(unsafe.Add(a, uint32(ad+36))) = ajs
	*(*int32)(unsafe.Add(a, uint32(ad+32))) = d
	c = 0
	goto b
tD:
	ajw = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Os = *(*int32)(unsafe.Add(a, uint32(ajw+8)))
	if Os == 0 {
		goto tP
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = Os
tP:
	ad = Or
	goto tF
tB:
	X = Fn2362(m, 8208)
	a = m.M
	if X == 0 {
		goto tE
	}
	Om = 8
	*(*int32)(unsafe.Add(a, uint32(X+Om))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = 8192
	p7 = X + 16
	*(*int32)(unsafe.Add(a, uint32(X+12))) = p7
	*(*int32)(unsafe.Add(a, uint32(em+Om))) = X
	p8 = (X+23)&-8 - p7
	*(*int32)(unsafe.Add(a, uint32(X+4))) = p8
	On = X
	Oo = p8
	Op = p8 + Oi
	Oq = p7
	goto tC
tI:
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = l1
	ajG = *(*int32)(unsafe.Add(a, _consts[0]))
	ajH = Fn4103(m, ajG, 16980409, b+640)
	a = m.M
	goto a
tO:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 28
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	*(*int32)(unsafe.Add(a, uint32(ae+44))) = ajz
	*(*int32)(unsafe.Add(a, uint32(ae+40))) = ajA
	*(*int32)(unsafe.Add(a, uint32(ae+36))) = ajB
	*(*int32)(unsafe.Add(a, uint32(ae+32))) = d
	c = 0
	goto b
tL:
	ajF = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	OE = *(*int32)(unsafe.Add(a, uint32(ajF+8)))
	if OE == 0 {
		goto tQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = OE
tQ:
	ae = OD
	goto tN
tJ:
	Y = Fn2362(m, 8208)
	a = m.M
	if Y == 0 {
		goto tM
	}
	Oy = 8
	*(*int32)(unsafe.Add(a, uint32(Y+Oy))) = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = 8192
	p9 = Y + 16
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = p9
	*(*int32)(unsafe.Add(a, uint32(en+Oy))) = Y
	qa = (Y+23)&-8 - p9
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = qa
	Oz = Y
	OA = qa
	OB = qa + Ou
	OC = p9
	goto tK
fj:
	OF = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < OF {
		c = -1
		goto b
	}
	qb = -1
	OG = OF + qb
	*(*int32)(unsafe.Add(a, uint32(iO))) = OG
	if OG != 0 {
		c = qb
		goto b
	}
	Fn2144(m, iO)
	a = m.M
	c = qb
	goto b
}
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a1, b, a2, a3, F, a4, l, T, U, a5, c, a6, s, a7, a8 int32
	var a9, ba, bb, V, bc, W, bd, be, X, bf, bg, G, bh, t, Y, Z int32
	var bi, bj, h, aa, ab, n, ac, ad, bk, d, bl, u, bm, bn, bo, bp int32
	var bq, ae, br, af, bs, bt, ag, bu, bv, H, bw, v, ah, ai, bx, by int32
	var aj, ak, al, w, x, bz, bA, am, i, an, ao, ap, aq, I, ar, bB int32
	var as, bC, y, J, at, bD, bE, au, av, aw, bF, j, bG, bH, z, bI int32
	var bJ, ax, ay, q, az, aA, K, aB, bK, bL, aC, L, g, aD, N, O int32
	var aE, aF, aG, aH, aI, bM, bN, aJ, k, bO, bP, aK, P, aL, A, aM int32
	var bQ, o, aN, p, aO, aP, bR, e, bS, B, bT, bU, bV, bW, bX, aQ int32
	var bY, aR, bZ, b0, aS, b1, b2, aT, aU, Q, b3, b4, b5, aV, C, aW int32
	var aX, aY, b6, b7, b8, r, D, E, aZ, R, a0, f int32
	_, _, _, _, _, _, _, _, _, _ = bb, bf, bq, bu, bF, bH, bJ, bP, bX, b1
	S = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+884)))
	a3 = Fn2158(m, l1, a2, b+28)
	a = m.M
	if S <= a3 {
		goto n
	}
	f = -1
b:
	m.G0 = b + 32
	return f
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, a4, 16915700)
		a = m.M
		f = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(T) <= uint32(b) {
		G = F
		goto g
	}
	if uint32(b) < uint32(T+-16384) {
		G = F
		goto g
	}
	U = 16933101
	a5 = m.G0
	c = a5 - 112
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(c) < uint32(a6) {
		goto o
	}
	s = l + 44
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a7 != 0 {
		W = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	a9 = base.I32_div_s(a8-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = Fn4108(m, l, ba, 16857192, c+16)
	a = m.M
	V = -1
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + V
	W = V
p:
	m.G0 = c + 112
	if W != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = bg
g:
	bh = Fn3594(m, l0, G, b+24, l3)
	a = m.M
	if bh != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+748)))
	bj = Fn2158(m, l1, bi, b+28)
	a = m.M
	if 0 <= bj {
		goto q
	}
	f = -1
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		goto r
	}
	f = -1
	goto b
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	be = base.I32_div_s(bd-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	X = c + 32
	bf = Fn12657(m, X, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto s
	}
	if h != 20198636 {
		goto t
	}
s:
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	by = Fn2158(m, l1, bx, b+28)
	a = m.M
	if 0 <= by {
		goto u
	}
	f = -1
	goto b
t:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(ac) <= uint32(b) {
		H = h
		goto h
	}
	if uint32(b) < uint32(ac+-16384) {
		H = h
		goto h
	}
	ad = 16933101
	bk = m.G0
	d = bk - 112
	m.G0 = d
	bl = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(d) < uint32(bl) {
		goto v
	}
	u = n + 44
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if bm != 0 {
		af = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	bn = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	bo = base.I32_div_s(bn-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = Fn4108(m, n, bp, 16857192, d+16)
	a = m.M
	ae = -1
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = br + ae
	af = ae
w:
	m.G0 = d + 112
	if af != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = bv
h:
	bw = Fn3546(m, l0, H, b+20, l3)
	a = m.M
	if bw != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
	goto c
v:
	bs = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	bt = base.I32_div_s(bs-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	ag = d + 32
	bu = Fn12657(m, ag, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aj != 0 {
		J = aj
		goto i
	}
	ak = 0
	al = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if x == al {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = bA + -1
	Fn2197(m, x)
	a = m.M
	i = x
y:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = i + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	ar = i + -4
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bB&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ak
	as = an + 3824
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bC + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = I
	y = i
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if y != 0 {
		J = y
		goto i
	}
	f = -1
	goto b
i:
	at = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bD&2 != 0 {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = Fn12692(m, au, 46)
	a = m.M
	if av != 0 {
		goto B
	}
	aw = au
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	bF = Fn4103(m, bE, 16851934, b)
	a = m.M
	goto a
D:
	y = al
	goto z
x:
	am = Fn4220(m, 20187664)
	a = m.M
	if am == 0 {
		goto D
	}
	i = am
	goto y
A:
	j = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if uint32(j) < 1073741825 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = Fn1132(m, bG)
	a = m.M
	goto a
B:
	aw = av + 1
	goto C
E:
	if j != 0 {
		goto F
	}
	z = 0
G:
	if !(uint32(z) < 4294967284) {
		bI = *(*int32)(unsafe.Add(a, _consts[1]))
		bJ = Fn1132(m, bI)
		a = m.M
		goto a
	}
	ax = z + 12
	ay = 4
	q = *(*int32)(unsafe.Add(a, uint32(l3+ay)))
	az = *(*int32)(unsafe.Add(a, uint32(q+ay)))
	aA = z + 19
	K = aA & -8
	aB = az + K
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bK) < uint32(aB) {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aE = q
	aF = az
	aG = aB
	aH = bL
I:
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = aG
	aI = aH + aF
	if aI != 0 {
		goto J
	}
K:
	bM = Fn4137(m)
	a = m.M
	k = bM
L:
	if k != 0 {
		goto M
	}
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = Fn1132(m, bO)
	a = m.M
	goto a
F:
	z = j<<2 + -4
	goto G
M:
	if ax == 0 {
		goto N
	}
	base.MemoryFill(m, k, int32(0), ax)
N:
	aK = k + 8
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aK
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		goto O
	}
	aL = P
	A = 0
	aM = j
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	o = *(*int32)(unsafe.Add(a, uint32(bQ+A)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
Q:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(p+788)))
	if uint32(aO) <= uint32(b) {
		goto j
	}
	if uint32(b) < uint32(aO+-16384) {
		goto j
	}
	aP = 16933101
	bR = m.G0
	e = bR - 112
	m.G0 = e
	bS = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if uint32(e) < uint32(bS) {
		goto R
	}
	B = p + 44
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if bT != 0 {
		aR = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	bU = *(*int32)(unsafe.Add(a, uint32(p+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aP
	bV = base.I32_div_s(bU-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = Fn4108(m, p, bW, 16857192, e+16)
	a = m.M
	aQ = -1
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bY + aQ
	aR = aQ
S:
	m.G0 = e + 112
	if aR != 0 {
		goto a
	}
j:
	b2 = Fn3543(m, l0, o, b+16, l3)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	if b2 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if j == b3 {
		goto T
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, b4, 16882326)
	a = m.M
	goto a
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	if aJ == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = aJ
U:
	k = aI
	goto L
H:
	aC = 8192
	if uint32(aA) < uint32(aC) {
		goto V
	}
	L = K
W:
	g = Fn2362(m, L+16)
	a = m.M
	if g == 0 {
		goto K
	}
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(g+aD))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	N = g + 16
	*(*int32)(unsafe.Add(a, uint32(g+12))) = N
	*(*int32)(unsafe.Add(a, uint32(q+aD))) = g
	O = (g+23)&-8 - N
	*(*int32)(unsafe.Add(a, uint32(g+4))) = O
	aE = g
	aF = O
	aG = O + K
	aH = N
	goto I
V:
	L = aC
	goto W
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aY != 0 {
		goto X
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, b8, 16915657)
	a = m.M
	D = b7
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	if D != 0 {
		f = 0
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto d
	}
	Fn2144(m, C)
	a = m.M
	goto d
O:
	if P == 0 {
		goto d
	}
	C = P
	goto m
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(p+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aP
	b0 = base.I32_div_s(bZ-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aS = e + 32
	b1 = Fn12657(m, aS, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aK+A))) = b5
	aV = aM + -1
	if aV != 0 {
		aL = Q
		A = A + 4
		aM = aV
		goto P
	}
	C = Q
	goto m
X:
	r = Fn4698(m, l3, 12)
	a = m.M
	if r == 0 {
		D = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	*(*int32)(unsafe.Add(a, uint32(r+8))) = k
	*(*int32)(unsafe.Add(a, uint32(r+4))) = b6
	D = r
	goto l
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		f = -1
		goto b
	}
	R = -1
	a0 = aZ + R
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		f = R
		goto b
	}
	Fn2144(m, E)
	a = m.M
	f = R
	goto b
}
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b0, b, b1, b2, U, b3, k, aw, ax, b4, d, b5, x, b6, b7 int32
	var b8, b9, ca, ay, cb, az, cc, cd, aA, ce, cf, u, cg, ch, ci, cj int32
	var ck, y, cl, cm, cn, z, aB, co, aC, cp, aD, A, aE, aF, B, cq int32
	var cr, V, cs, l, aG, aH, ct, e, cu, C, cv, cw, cx, cy, cz, aI int32
	var cA, aJ, cB, cC, aK, cD, cE, v, cF, D, cG, cH, cI, cJ, aL, aM int32
	var cK, W, E, aN, aO, cL, cM, n, aP, aQ, aR, X, aS, aT, cN, Y int32
	var Z, cO, F, cP, cQ, cR, cS, aU, aV, cT, aa, G, aW, aX, cU, cV int32
	var o, aY, aZ, cW, a0, ab, a1, a2, cX, ac, ad, cY, H, cZ, c0, c1 int32
	var c2, a3, a4, c3, ae, I, a5, a6, c4, c5, a7, J, c6, c7, p, a8 int32
	var a9, ba, af, bb, bc, c8, ag, c9, da, K, bd, be, db, dc, q, bf int32
	var bg, bh, ah, bi, bj, dd, ai, h, aj, de, df, dg, bk, dh, bl, L int32
	var N, bm, bn, di, dj, bo, bp, bq, O, P, dk, dl, br, i, bs, bt int32
	var bu, bv, ak, bw, dm, bx, dn, Q, al, by, do, dp, bz, bA, bB, dq int32
	var j, dr, am, ds, an, r, dt, s, ao, R, bC, bD, du, t, bE, bF int32
	var ap, bG, bH, dv, aq, dw, bI, bJ, ar, dx, dy, dz, bK, S, bL, bM int32
	var dA, dB, dC, dD, dE, bN, bO, w, bP, bQ, dF, dG, g, bR, as, at int32
	var bS, bT, bU, bV, bW, dH, dI, bX, f, dJ, dK, T, bY, au, bZ, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ca, ce, cj, cz, cD, cJ, cS, c2, dq, dr, ds, dt, dK
	av = 0
	b0 = m.G0
	b = b0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	if l1 != 20198636 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = av
b:
	m.G0 = b + 64
	return c
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	b2 = Fn2158(m, l1, b1, b+60)
	a = m.M
	if !(0 <= b2) {
		c = -1
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		b3 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, b3, 16868268)
		a = m.M
		c = -1
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(k+788)))
	if uint32(aw) <= uint32(b) {
		u = U
		goto p
	}
	if uint32(b) < uint32(aw+-16384) {
		u = U
		goto p
	}
	ax = 16931550
	b4 = m.G0
	d = b4 - 112
	m.G0 = d
	b5 = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if uint32(d) < uint32(b5) {
		goto D
	}
	x = k + 44
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b6 != 0 {
		az = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	b8 = base.I32_div_s(b7-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b8
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ca = Fn4108(m, k, b9, 16857192, d+16)
	a = m.M
	ay = -1
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cb + ay
	az = ay
E:
	m.G0 = d + 112
	if az != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = cf
p:
	cg = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+87))))
	if ch&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	cj = Fn4103(m, ci, 16983642, b)
	a = m.M
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		goto G
	}
	c = -1
	goto b
D:
	cc = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	cd = base.I32_div_s(cc-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	aA = d + 32
	ce = Fn12657(m, aA, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ck = m.G0
	y = ck - 16
	m.G0 = y
	cl = Fn1653(m, u, y+12)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cm == 0 {
		z = cl
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cn, 16791302)
	a = m.M
	z = -1
H:
	m.G0 = y + 16
	if z != -1 {
		goto I
	}
	aB = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(co+88)))
	if aC == aB {
		aD = aB
		goto J
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = cp
J:
	if aD != 0 {
		goto a
	}
I:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto h
	}
	Fn2144(m, A)
	a = m.M
h:
	B = -1
	cq = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	cr = Fn2158(m, l1, cq, b+60)
	a = m.M
	if cr < 0 {
		c = B
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		cs = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, cs, 16868213)
		a = m.M
		c = B
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(aG) <= uint32(b) {
		v = V
		goto q
	}
	if uint32(b) < uint32(aG+-16384) {
		v = V
		goto q
	}
	aH = 16931550
	ct = m.G0
	e = ct - 112
	m.G0 = e
	cu = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(e) < uint32(cu) {
		goto K
	}
	C = l + 44
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if cv != 0 {
		aJ = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	cw = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aH
	cx = base.I32_div_s(cw-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[2]))
	cz = Fn4108(m, l, cy, 16857192, e+16)
	a = m.M
	aI = -1
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cA + aI
	aJ = aI
L:
	m.G0 = e + 112
	if aJ != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = cE
q:
	cF = m.G0
	D = cF - 16
	m.G0 = D
	cG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+87))))
	if cH&1 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = Fn4103(m, cI, 16983642, D)
	a = m.M
	W = -1
r:
	m.G0 = D + 16
	if W != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto i
	}
	Fn2144(m, E)
	a = m.M
i:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	cM = Fn2158(m, l1, cL, b+60)
	a = m.M
	if cM < 0 {
		c = B
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto N
	}
	if n != 20198636 {
		goto O
	}
N:
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	cV = Fn2158(m, l1, cU, b+60)
	a = m.M
	if cV < 0 {
		c = B
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto P
	}
	if o != 20198636 {
		goto Q
	}
P:
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = Fn586(m, c5, l1, c4)
	a = m.M
	switch a7 + 1 {
	case 0:
		c = a7
		goto b
	case 1:
		goto R
	default:
	}
	J = -1
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+952)))
	c7 = Fn2158(m, l1, c6, b+60)
	a = m.M
	if c7 < 0 {
		c = J
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto S
	}
	if p != 20198636 {
		goto T
	}
S:
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
e:
	db = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	dc = Fn2158(m, l1, db, b+60)
	a = m.M
	if dc < 0 {
		c = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto U
	}
	if q != 20198636 {
		goto V
	}
U:
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto m
	}
	Fn2144(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
f:
	di = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	dj = Fn2158(m, l1, di, b+60)
	a = m.M
	if dj < 0 {
		c = J
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo != 0 {
		al = bo
		goto W
	}
	bp = 0
	bq = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	if P == bq {
		goto X
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7]))) = dl + -1
	Fn2197(m, P)
	a = m.M
	i = P
Y:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+3836)))
	bu = bt + 4
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ak = i + -8
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak
	bw = i + -4
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv | dm&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bp
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bp
	bx = bs + 3824
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu))) = ak
	Q = i
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	if Q == 0 {
		c = J
		goto b
	}
	al = Q
W:
	by = *(*int32)(unsafe.Add(a, uint32(al+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(by+87))))
	if do&2 != 0 {
		goto aa
	}
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	bA = Fn12692(m, bz, 46)
	a = m.M
	if bA != 0 {
		goto ab
	}
	bB = bz
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	dq = Fn4103(m, dp, 16851567, b+16)
	a = m.M
	goto a
K:
	cB = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	cC = base.I32_div_s(cB-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	aK = e + 32
	cD = Fn12657(m, aK, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = -1
	aM = Fn1655(m, v)
	a = m.M
	if aM != aL {
		goto ad
	}
	cK = Fn4117(m)
	a = m.M
	if cK != 0 {
		W = aL
		goto r
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = aM
	W = 0
	goto r
O:
	aR = 0
	X = m.G0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+788)))
	if uint32(aT) <= uint32(X) {
		Y = aR
		goto s
	}
	if uint32(X) < uint32(aT+-16384) {
		Y = aR
		goto s
	}
	cN = Fn3723(m, aS, 16931550)
	a = m.M
	Y = base.B2i32(cN != 0)
s:
	m.G0 = X
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cO = m.G0
	F = cO - 16
	m.G0 = F
	cP = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+87))))
	if cQ&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z
	cR = *(*int32)(unsafe.Add(a, _consts[3]))
	cS = Fn4103(m, cR, 16983642, F)
	a = m.M
	aa = -1
t:
	m.G0 = F + 16
	if aa != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto c
	}
	Fn2144(m, G)
	a = m.M
	goto c
ae:
	aU = -1
	aV = Fn1655(m, Z)
	a = m.M
	if aV != aU {
		goto af
	}
	cT = Fn4117(m)
	a = m.M
	if cT != 0 {
		aa = aU
		goto t
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aV
	aa = 0
	goto t
Q:
	a0 = 0
	ab = m.G0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+788)))
	if uint32(a2) <= uint32(ab) {
		ac = a0
		goto u
	}
	if uint32(ab) < uint32(a2+-16384) {
		ac = a0
		goto u
	}
	cX = Fn3723(m, a1, 16931550)
	a = m.M
	ac = base.B2i32(cX != 0)
u:
	m.G0 = ab
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cY = m.G0
	H = cY - 16
	m.G0 = H
	cZ = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&1 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	c2 = Fn4103(m, c1, 16983642, H)
	a = m.M
	ae = -1
v:
	m.G0 = H + 16
	if ae != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto d
	}
	Fn2144(m, I)
	a = m.M
	goto d
ag:
	a3 = -1
	a4 = Fn1655(m, ad)
	a = m.M
	if a4 != a3 {
		goto ah
	}
	c3 = Fn4117(m)
	a = m.M
	if c3 != 0 {
		ae = a3
		goto v
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a4
	ae = 0
	goto v
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = Fn4103(m, dJ, 16980530, b+32)
	a = m.M
	goto a
T:
	ba = 0
	af = m.G0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+788)))
	if uint32(bc) <= uint32(af) {
		ag = ba
		goto w
	}
	if uint32(af) < uint32(bc+-16384) {
		ag = ba
		goto w
	}
	c8 = Fn3723(m, bb, 16931589)
	a = m.M
	ag = base.B2i32(c8 != 0)
w:
	m.G0 = af
	if ag != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	da = Fn3546(m, l0, c9, b+44, l3)
	a = m.M
	if da != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto e
	}
	Fn2144(m, K)
	a = m.M
	goto e
V:
	bh = 0
	ah = m.G0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+788)))
	if uint32(bj) <= uint32(ah) {
		ai = bh
		goto x
	}
	if uint32(ah) < uint32(bj+-16384) {
		ai = bh
		goto x
	}
	dd = Fn3723(m, bi, 16931589)
	a = m.M
	ai = base.B2i32(dd != 0)
x:
	m.G0 = ah
	if ai != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = b + 40
	de = base.B2i32(h == 20198636)
	if h == 20198636 {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if df == 20225472 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dg, 16859658)
	a = m.M
	L = -1
n:
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto f
	}
	Fn2144(m, N)
	a = m.M
	goto f
y:
	if de != 0 {
		bk = 0
		*(*int32)(unsafe.Add(a, uint32(aj))) = bk
		L = bk
		goto n
	}
	dh = Fn4699(m, l3, h)
	a = m.M
	if !(0 <= dh) {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 0
		L = -1
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bl + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	L = 0
	goto n
aj:
	Q = bq
	goto Z
X:
	br = Fn4220(m, 20187664)
	a = m.M
	if br == 0 {
		goto aj
	}
	i = br
	goto Y
aa:
	j = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if uint32(j) < 1073741825 {
		goto ak
	}
	dr = Fn4137(m)
	a = m.M
	s = 0
o:
	if s == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j < 1 {
		goto al
	}
	R = 0
	bC = ao
	bD = j
am:
	du = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	t = *(*int32)(unsafe.Add(a, uint32(du+R)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
an:
	bF = 0
	ap = m.G0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+788)))
	if uint32(bH) <= uint32(ap) {
		aq = bF
		goto z
	}
	if uint32(ap) < uint32(bH+-16384) {
		aq = bF
		goto z
	}
	dv = Fn3723(m, bG, 16931589)
	a = m.M
	aq = base.B2i32(dv != 0)
z:
	m.G0 = ap
	if aq != 0 {
		goto a
	}
	dw = Fn3543(m, l0, t, b+36, l3)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto A
	}
	Fn2144(m, t)
	a = m.M
A:
	if dw != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dx = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if j == dx {
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, dy, 16881952)
	a = m.M
	goto a
ab:
	bB = bA + 1
	goto ac
ak:
	if j != 0 {
		goto ap
	}
	am = 0
aq:
	if !(uint32(am) < 4294967284) {
		ds = Fn4137(m)
		a = m.M
		s = 0
		goto o
	}
	an = am + 12
	r = Fn4698(m, l3, an)
	a = m.M
	if r != 0 {
		goto ar
	}
	dt = Fn4137(m)
	a = m.M
	s = 0
	goto o
ap:
	am = j<<2 + -4
	goto aq
ar:
	if an == 0 {
		goto as
	}
	base.MemoryFill(m, r, int32(0), an)
as:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	s = r
	goto o
g:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bN = 32
	bO = 4
	w = *(*int32)(unsafe.Add(a, uint32(l3+bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	bQ = bP + bN
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(dF) < uint32(bQ) {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w+12)))
	bS = w
	bT = bP
	bU = bQ
	bV = dG
au:
	*(*int32)(unsafe.Add(a, uint32(bS+4))) = bU
	bW = bV + bT
	if bW != 0 {
		goto av
	}
aw:
	dH = Fn4137(m)
	a = m.M
	f = dH
ax:
	if f == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = s
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dD
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dE
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+28))) = dA
	*(*int32)(unsafe.Add(a, uint32(f+24))) = dB
	*(*int32)(unsafe.Add(a, uint32(f+20))) = dC
	*(*int32)(unsafe.Add(a, uint32(f+16))) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	c = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto g
	}
	Fn2144(m, S)
	a = m.M
	goto g
al:
	if ao == 0 {
		goto g
	}
	S = ao
	goto B
ao:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(s+8+R))) = dz
	bK = bD + -1
	if bK != 0 {
		R = R + 4
		bC = ar
		bD = bK
		goto am
	}
	S = ar
	goto B
ay:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
av:
	dI = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	if bX == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = bX
az:
	f = bW
	goto ax
at:
	g = Fn2362(m, 8208)
	a = m.M
	if g == 0 {
		goto aw
	}
	bR = 8
	*(*int32)(unsafe.Add(a, uint32(g+bR))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 8192
	as = g + 16
	*(*int32)(unsafe.Add(a, uint32(g+12))) = as
	*(*int32)(unsafe.Add(a, uint32(w+bR))) = g
	at = (g+23)&-8 - as
	*(*int32)(unsafe.Add(a, uint32(g+4))) = at
	bS = g
	bT = at
	bU = at + bN
	bV = as
	goto au
G:
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		c = -1
		goto b
	}
	au = -1
	bZ = bY + au
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		c = au
		goto b
	}
	Fn2144(m, T)
	a = m.M
	c = au
	goto b
}
func Fn5643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gq, B1, b, kW, d8, gr, gs, kX, B2, kY, d9, kZ, k0, k1, k2, k3 int32
	var ea, k4, k5, k6, B3, gt, B4, k7, gu, ar, b1, B5, k8, B6, k9, B7 int32
	var B8, B9, la, Ca, Cb, as, Cc, lb, a4, Cd, lc, Ce, ld, Cf, le, Cg int32
	var Ch, Ci, Cj, lf, lg, a5, lh, li, b2, Ck, lj, gv, gw, Cl, lk, gx int32
	var Cm, ll, gy, Cn, gz, at, b3, Co, lm, Cp, ln, Cq, Cr, Cs, lo, Ct int32
	var Cu, au, Cv, lp, Cw, lq, lr, a6, ls, lt, b4, Cx, lu, gA, gB, Cy int32
	var lv, gC, Cz, CA, CB, lw, gD, CC, gE, av, b5, CD, lx, CE, ly, CF int32
	var CG, CH, lz, CI, CJ, aw, CK, lA, CL, lB, lC, a7, lD, lE, b6, CM int32
	var lF, gF, gG, CN, lG, gH, CO, CP, CQ, lH, gI, CR, gJ, ax, b7, CS int32
	var lI, CT, lJ, CU, CV, CW, lK, CX, CY, ay, CZ, lL, C0, lM, lN, a8 int32
	var lO, lP, b8, C1, lQ, gK, gL, C2, lR, gM, C3, C4, lS, lT, C5, b9 int32
	var lU, gN, lV, ca, C6, C7, lW, cb, C8, eb, C9, lX, lY, Da, lZ, Db int32
	var Dc, l2, cc, l3, Dd, De, Df, l4, W, Dg, l5, a9, l6, Dh, v, Di int32
	var Dj, Dk, l7, Dl, Dm, Dn, l8, l9, Do, Dp, Dq, gO, ma, gP, mb, ba int32
	var mc, md, cd, Dr, me, gQ, gR, Ds, mf, gS, Dt, Du, mg, mh, Dv, ce int32
	var mi, gT, mj, cf, Dw, Dx, mk, cg, Dy, ec, Dz, ml, mm, DA, mn, DB int32
	var DC, mo, ch, mp, DD, DE, DF, mq, X, DG, mr, ms, DH, DI, mt, mu int32
	var mv, bb, mw, mx, ci, DJ, my, gU, gV, DK, mz, gW, DL, DM, DN, DO int32
	var mA, mB, DP, cj, mC, gX, mD, ck, DQ, DR, mE, cl, DS, ed, DT, mF int32
	var mG, DU, mH, DV, DW, mI, cm, mJ, DX, DY, DZ, mK, az, D0, mL, J int32
	var gY, mM, D1, f, D2, mN, D3, gZ, D4, D5, D6, D7, D8, D9, Ea, mO int32
	var Eb, mP, Ec, mQ, Ed, Ee, Ef, Eg, ee, g0, Eh, Ei, ef, Ej, mR, cn int32
	var g1, mS, bc, mT, mU, co, Ek, mV, g2, g3, El, mW, g4, Em, En, Eo int32
	var mX, g5, Ep, g6, aA, cp, Eq, mY, Er, mZ, Es, Et, Eu, m0, Ev, Ew int32
	var aB, Ex, m1, m2, Ey, m3, Ez, m4, EA, eg, g7, EB, EC, eh, ED, m5 int32
	var cq, g8, m6, bd, m7, m8, cr, EE, m9, g9, ha, EF, na, hb, EG, EH int32
	var EI, EJ, EK, EL, nb, hc, EM, hd, aC, cs, EN, nc, EO, nd, EP, EQ int32
	var ER, ne, ES, ET, aD, EU, Y, EV, EW, EX, EY, EZ, he, E0, E1, E2 int32
	var E3, ei, nf, ct, E4, E5, p, ng, ej, nh, ni, nj, nk, nl, E6, j int32
	var Z, hf, hg, hh, E7, E8, nm, nn, no, np, nq, E9, nr, be, ns, nt int32
	var cu, Fa, nu, hi, hj, Fb, hk, nv, Fc, Fd, nw, Fe, nx, ny, Ff, nz int32
	var Fg, nA, Fh, nB, bf, nC, nD, cv, Fi, nE, hl, hm, Fj, nF, hn, nG int32
	var ek, nH, Fk, Fl, Fm, nI, Fn, nJ, el, bg, nK, Fo, Fp, Fq, nL, nM int32
	var nN, nO, Fr, Fs, nP, nQ, Ft, cw, nR, ho, nS, cx, Fu, Fv, nT, cy int32
	var Fw, em, Fx, nU, nV, Fy, nW, Fz, FA, nX, cz, nY, FB, FC, FD, nZ int32
	var K, hp, n0, FE, FF, n1, FG, L, N, en, n2, FH, n3, n4, n5, FI int32
	var n6, n7, n8, c, bh, hq, eo, hr, hs, ht, ep, n9, eq, er, es, FJ int32
	var O, FK, oa, ob, oc, FL, od, FM, FN, FO, oe, FP, FQ, FR, FS, FT int32
	var of, og, FU, oh, FV, FW, aa, oi, oj, ok, ol, bi, om, on, cA, FX int32
	var oo, hu, hv, FY, op, hw, FZ, F0, oq, or, F1, cB, os, hx, ot, cC int32
	var F2, F3, ou, cD, F4, et, F5, ov, ow, F6, ox, F7, F8, oy, cE, oz int32
	var F9, Ga, Gb, oA, ab, Gc, Gd, oB, oC, oD, bj, oE, oF, cF, Ge, oG int32
	var hy, hz, Gf, oH, hA, Gg, Gh, Gi, Gj, Gk, oI, Gl, Gm, Gn, Go, oJ int32
	var oK, oL, Gp, eu, hB, oM, Gq, oN, oO, Gr, oP, Gs, Gt, oQ, oR, ev int32
	var ew, Gu, Gv, oS, aE, oT, oU, oV, oW, hC, oX, Gw, oY, Gx, hD, oZ int32
	var bk, o0, o1, cG, Gy, o2, hE, hF, Gz, o3, hG, o4, o5, o6, GA, ex int32
	var cH, o7, GB, o8, aF, GC, o9, pa, ac, pb, ey, ez, GD, GE, pc, q int32
	var pd, pe, pf, GF, pg, ph, pi, pj, pk, hH, pl, GG, pm, GH, cI, pn int32
	var po, pp, pq, hI, eA, pr, eB, eC, GI, ps, GJ, pt, GK, pu, GL, eD int32
	var pv, pw, px, hJ, hK, py, GM, pz, pA, hL, bl, pB, pC, cJ, GN, pD int32
	var hM, hN, GO, pE, hO, GP, eE, eF, GQ, GR, pF, ad, pG, pH, pI, pJ int32
	var pK, hP, pL, GS, pM, GT, hQ, pN, bm, pO, pP, cK, GU, pQ, hR, hS int32
	var GV, pR, hT, pS, pT, pU, GW, eG, hU, pV, GX, pW, aG, GY, pX, hV int32
	var GZ, eH, eI, G1, G2, pY, ae, pZ, p0, p1, p2, p3, hW, p4, G3, p5 int32
	var G4, r, G5, p6, p7, p8, hX, p9, G6, G7, qa, hY, qb, hZ, h0, G8 int32
	var G9, Ha, qc, qd, Hb, h1, qe, qf, qg, qh, eJ, eK, qi, h2, qj, Hc int32
	var qk, eL, ql, qm, h3, qn, Hd, bn, aH, qo, He, qp, h4, h5, Hf, h6 int32
	var qq, h7, w, qr, qs, qt, qu, h8, qv, Hg, qw, Hh, h9, qx, bo, qy int32
	var qz, cL, Hi, qA, ia, ib, Hj, qB, ic, qC, qD, qE, Hk, cM, cN, qF int32
	var Hl, qG, e, Hm, id, eM, Hn, qH, Ho, eN, ie, qI, ig, ih, qJ, qK int32
	var qL, ii, qM, Hp, qN, ij, ik, eO, Hq, Hr, il, im, x, Hs, Ht, eP int32
	var eQ, Hu, Hv, qO, qP, in, cO, qQ, qR, qS, qT, qU, io, qV, Hw, qW int32
	var Hx, y, qX, qY, ip, eR, qZ, eS, q0, eT, Hy, Hz, HA, HB, eU, q1 int32
	var q2, q3, iq, ir, q4, HC, q5, q6, q7, HD, HE, q8, q9, ra, af, is int32
	var eV, HF, HG, eW, eX, rb, rc, rd, re, eY, it, iu, rf, HH, rg, eZ int32
	var rh, ri, rj, rk, HI, rl, rm, rn, ro, rp, rq, rr, HJ, rs, rt, ru int32
	var rv, rw, HK, cP, cQ, rx, HL, ry, ag, HM, iv, HN, rz, rA, z, HO int32
	var HP, e0, e1, HQ, HR, rB, rC, iw, cR, rD, rE, rF, rG, rH, ix, rI int32
	var HS, rJ, HT, A, rK, rL, iy, e2, rM, e3, rN, e4, HU, HV, HW, HX int32
	var e5, rO, rP, rQ, iz, iA, rR, HY, rS, rT, rU, rV, rW, rX, bp, rY int32
	var rZ, cS, HZ, r0, iB, iC, H0, r1, iD, r2, r3, r4, H1, bq, cT, r5 int32
	var H2, r6, e6, H3, iE, r7, r8, H4, r9, cU, H5, sa, B, H6, H7, e7 int32
	var e8, H8, H9, sb, sc, iF, cV, sd, se, sf, sg, sh, iG, si, Ia, sj int32
	var Ib, h, sk, sl, sm, iH, e9, sn, fa, iI, fb, Ic, Id, Ie, If, fc int32
	var so, sp, sq, iJ, iK, sr, Ig, ss, st, iL, fd, su, sv, Ih, Ii, Ij int32
	var sw, sx, Ik, C, Il, Im, In, sy, Io, fe, sz, ff, sA, sB, Ip, iM int32
	var Iq, sC, Ir, Is, It, Iu, Iv, iN, cW, sD, sE, br, sF, sG, sH, bs int32
	var sI, sJ, cX, Iw, sK, iO, iP, Ix, sL, iQ, sM, sN, sO, Iy, fg, sP int32
	var sQ, Iz, sR, ah, IA, sS, sT, sU, IB, cY, sV, iR, sW, cZ, IC, ID int32
	var sX, c0, IE, fh, IF, sY, sZ, IG, s0, IH, II, s1, c1, s2, IJ, IK int32
	var IL, s3, ai, IM, IN, aj, s4, s5, s6, IO, c2, s7, iS, s8, c3, IP int32
	var IQ, s9, c4, IR, fi, IS, ta, tb, IT, tc, IU, IV, td, c5, te, IW int32
	var IX, IY, tf, ak, tg, th, IZ, I0, c6, ti, tj, I1, k, fj, tk, I2 int32
	var I3, I4, tl, I5, c7, I6, tm, iT, fk, I7, tn, I8, to, iU, fl, I9 int32
	var tp, fm, Ja, tq, D, tr, ts, g, tt, tu, c8, Jb, Jc, Jd, tv, tw int32
	var E, Je, Jf, fn, fo, Jg, Jh, tx, ty, iV, c9, tz, tA, tB, tC, tD int32
	var iW, tE, Ji, tF, Jj, i, tG, tH, iX, fp, tI, fq, tJ, fr, Jk, Jl int32
	var Jm, Jn, fs, tK, tL, tM, iY, iZ, tN, Jo, tO, tP, tQ, Jp, Jq, Jr int32
	var tR, Js, ft, tS, fu, tT, tU, Jt, i0, Ju, tV, Jv, Jw, Jx, Jy, Jz int32
	var i1, da, tW, tX, bt, tY, tZ, t0, bu, t1, t2, db, JA, t3, i2, i3 int32
	var JB, t4, i4, JC, JD, t5, JE, JF, t6, t7, JG, dc, t8, i5, t9, dd int32
	var JH, JI, ua, de, JJ, fv, JK, ub, uc, JL, ud, JM, JN, ue, df, uf int32
	var JO, JP, JQ, ug, al, JR, JS, am, uh, ui, uj, JT, dg, uk, i6, ul int32
	var dh, JU, JV, um, di, JW, fw, JX, un, uo, JY, up, JZ, J0, uq, dj int32
	var ur, J1, J2, J3, us, an, ut, uu, J4, J5, dk, uv, uw, J6, l, fx int32
	var ux, J7, J8, J9, uy, Ka, dl, Kb, uz, i7, fy, Kc, uA, Kd, uB, i8 int32
	var fz, Ke, uC, fA, Kf, uD, F, uE, uF, bv, uG, uH, uI, bw, uJ, uK int32
	var dm, Kg, uL, i9, ja, Kh, jb, uM, Ki, Kj, uN, bx, uO, jc, uP, Kk int32
	var Kl, uQ, jd, uR, n, Km, Kn, uS, uT, P, uU, uV, Ko, Kp, Kq, uW int32
	var uX, uY, uZ, u0, u1, Kr, o, fB, u2, Ks, Kt, Ku, u3, Kv, dn, Kw int32
	var u4, je, fC, Kx, u5, Ky, u6, jf, fD, Kz, u7, fE, KA, u8, Q, u9 int32
	var va, vb, vc, vd, by, ve, vf, do, KB, vg, jg, jh, KC, vh, ji, vi int32
	var jj, KD, vj, KE, KF, KG, vk, KH, vl, vm, vn, KI, fF, vo, vp, KJ int32
	var vq, vr, KK, vs, KL, vt, bz, jk, vu, KM, KN, vv, KO, KP, vw, vx int32
	var KQ, vy, d, jl, KR, vz, vA, vB, fG, vC, vD, jm, vE, vF, vG, vH int32
	var vI, vJ, KS, KT, KU, dp, dq, vK, vL, vM, vN, s, t, KV, KW, KX int32
	var ao, vO, KY, jn, vP, KZ, jo, K0, K1, K2, vQ, K3, K4, K5, vR, K6 int32
	var K7, dr, fH, vS, vT, vU, vV, K8, vW, vX, K9, La, Lb, Lc, Ld, Le int32
	var Lf, vY, ds, jp, Lg, Lh, Li, vZ, v0, jq, v1, v2, jr, Lj, Lk, js int32
	var bA, bB, Ll, v3, jt, ju, Lm, v4, jv, Ln, v5, jw, Lo, jx, aI, dt int32
	var Lp, v6, Lq, v7, Lr, Ls, Lt, v8, Lu, Lv, aJ, Lw, v9, bC, Lx, wa int32
	var G, Ly, Lz, jy, LA, bD, wb, LB, wc, LC, LD, wd, we, jz, wf, wg int32
	var LE, fI, LF, LG, LH, LI, aK, wh, wi, bE, wj, wk, du, LJ, wl, jA int32
	var jB, LK, jC, wm, LL, LM, LN, wn, jD, LO, jE, aL, dv, LP, wo, LQ int32
	var wp, LR, LS, LT, wq, LU, LV, aM, LW, wr, ws, bF, LX, wt, H, LY int32
	var LZ, jF, L0, bG, wu, L2, wv, L4, L6, ww, wx, jG, wy, wz, L7, fJ int32
	var L8, L9, Ma, Mb, aN, wA, wB, bH, wC, wD, dw, Mc, wE, jH, jI, Md int32
	var jJ, wF, Me, Mf, wG, wH, Mg, dx, wI, jK, wJ, dy, Mh, Mi, wK, dz int32
	var Mj, fK, Mk, wL, wM, Ml, wN, Mm, Mn, wO, dA, wP, Mo, Mp, Mq, wQ int32
	var aO, Mr, Ms, wR, R, Mt, Mu, Mv, fL, Mw, wS, wT, wU, wV, Mx, jL int32
	var jM, wW, My, fM, wX, wY, Mz, wZ, S, w0, w1, w2, MA, w3, MB, w4 int32
	var MC, w5, I, MD, ME, jN, MF, bI, w6, MG, w7, MH, MI, w8, w9, jO int32
	var xa, xb, MJ, fN, MK, ML, MM, MN, aP, xc, xd, bJ, xe, xf, dB, MO int32
	var xg, jP, jQ, MP, jR, xh, MQ, MR, jS, MS, MT, jT, xi, MU, jU, MV int32
	var xj, jV, xk, xl, jW, xm, MW, xn, jX, MX, jY, aQ, dC, MY, xo, MZ int32
	var xp, M0, M1, M2, xq, M3, M4, aR, xr, fO, xs, M5, M6, M7, xt, M8 int32
	var bK, M9, fP, Na, Nb, Nc, xu, Nd, xv, dD, Ne, Nf, xw, xx, jZ, xy int32
	var Ng, xz, fQ, Nh, xA, xB, xC, xD, j0, xE, fR, xF, Ni, xG, xH, xI int32
	var xJ, xK, Nj, j1, bL, Nk, xL, j2, Nl, j3, aS, dE, Nm, xM, Nn, xN int32
	var No, Np, Nq, xO, Nr, Ns, aT, xP, fS, xQ, Nt, Nu, Nv, xR, fT, Nw int32
	var xS, Nx, xT, Ny, xU, Nz, NA, bM, NB, fU, NC, ND, NE, xV, NF, xW int32
	var dF, NG, NH, xX, xY, j4, xZ, NI, x0, fV, NJ, x1, x2, x3, x4, j5 int32
	var x5, fW, x6, NK, x7, x8, x9, ya, yb, NL, j6, bN, yc, yd, NM, dG int32
	var ye, j7, yf, dH, NN, NO, yg, dI, NP, fX, NQ, yh, yi, NR, yj, NS int32
	var NT, yk, dJ, yl, NU, NV, NW, ym, aU, NX, yn, fY, yo, NY, NZ, N0 int32
	var yp, N1, fZ, N2, yq, T, N3, N4, N5, f0, N6, yr, ys, yt, yu, N7 int32
	var j8, j9, yv, N8, f1, yw, yx, N9, yy, U, yz, yA, yB, Oa, yC, Ob int32
	var yD, Oc, Od, Oe, Of, yE, Og, yF, dK, Oh, Oi, yG, yH, ka, yI, Oj int32
	var yJ, f2, Ok, yK, yL, yM, yN, kb, yO, f3, yP, Ol, yQ, yR, yS, yT int32
	var yU, Om, kc, bO, yV, f4, yW, On, Oo, Op, yX, bP, Oq, f5, Or, Os int32
	var Ot, yY, Ou, yZ, dL, Ov, Ow, y0, y1, kd, y2, Ox, y3, f6, Oy, y4 int32
	var y5, y6, y7, ke, y8, f7, y9, Oz, za, zb, zc, zd, ze, OA, kf, bQ int32
	var zf, bR, kg, kh, OB, zg, OC, ki, kj, OD, zh, OE, OF, OG, zi, OH int32
	var zj, kk, zk, zl, zm, OI, zn, zo, zp, OJ, f8, dM, zq, OK, zr, f9 int32
	var OL, zs, kl, zt, km, zu, OM, zv, ga, zw, zx, zy, dN, aV, aW, ON int32
	var OO, OP, zz, OQ, zA, OR, zB, OS, kn, zC, zD, OT, OU, zE, OV, OW int32
	var OX, zF, zG, zH, zI, OY, ko, gb, zJ, kp, zK, OZ, zL, gc, zM, zN int32
	var zO, kq, zP, zQ, zR, O0, gd, zS, zT, O1, zU, V, O2, zV, zW, dO int32
	var dP, O3, O4, O5, zX, O6, zY, O7, zZ, O8, kr, z0, z1, O9, Pa, z2 int32
	var Pb, Pc, Pd, z3, z4, z5, z6, Pe, ks, ge, z7, kt, z8, Pf, z9, gf int32
	var Aa, Ab, Ac, ku, Ad, Ae, Pg, dQ, Af, kv, Ag, dR, Ph, Pi, Ah, dS int32
	var Pj, gg, Pk, Ai, Aj, Pl, Ak, Pm, Pn, Al, dT, Am, Po, Pp, Pq, An int32
	var ap, Pr, Ps, dU, Ao, Pt, Pu, Ap, Pv, Aq, Pw, Px, Py, Ar, As, At int32
	var Au, bS, Av, Aw, dV, Pz, Ax, kw, kx, PA, Ay, ky, PB, PC, Az, gh int32
	var AA, AB, PD, PE, PF, AC, AD, PG, dW, PH, AE, AF, AG, AH, bT, AI int32
	var AJ, dX, PI, AK, kz, kA, PJ, AL, kB, AM, bU, AN, kC, AO, PK, PL int32
	var AP, kD, AQ, aX, PM, PN, AR, AS, bV, kE, PO, AT, PP, PQ, PR, PS int32
	var PT, dY, AU, AV, bW, AW, AX, AY, bX, AZ, A0, dZ, PU, A1, kF, kG int32
	var PV, A2, kH, PW, A3, kI, PX, kJ, aY, d0, PY, A4, PZ, A5, P0, P1 int32
	var P2, A6, P3, P4, aZ, P5, A7, kK, P6, P7, P8, A8, kL, P9, kM, a0 int32
	var d1, Qa, A9, Qb, Ba, Qc, Qd, Qe, Bb, Qf, Qg, a1, Bc, Qh, Qi, Qj int32
	var a2, Qk, Ql, Qm, Qn, Qo, kN, Qp, Qq, Qr, Qs, u, Bd, Be, kO, d2 int32
	var Qt, Bf, Qu, Bg, Qv, Qw, Qx, Bh, Qy, Qz, a3, QA, QB, Bi, gi, QC int32
	var QD, QE, Bj, Bk, bY, Bl, Bm, d3, QF, Bn, kP, kQ, QG, Bo, kR, Bp int32
	var Bq, bZ, Br, Bs, d4, QH, Bt, kS, kT, QI, Bu, kU, QJ, QK, QL, QM int32
	var QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, Q2 int32
	var Bv, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh int32
	var Ri, Rj, Rk, d5, Bw, Bx, By, Bz, BA, Rl, BB, Rm, BC, Rn, Ro, BD int32
	var Rp, BE, Rq, BF, kV, Rr, gj, BG, BH, Rs, BI, gk, BJ, BK, BL, gl int32
	var BM, BN, Rt, Ru, Rv, BO, BP, Rw, Rx, BQ, gm, gn, BR, BS, b0 int32
	var Ry, aq, BT, BU, BV, BW, BX, BY, BZ int64
	var Rz, RA, d6, d7, gp, B0 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cj, CA, CP, C4, C8, Du, Dy, DM, DS, D3, D6, D8, D9, En, EH, E1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Fd, Fw, FT, F0, F4, Gh, IE, IR, JD, JJ, JW, Kj, LC, LI, LM, L4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mb, Mf, Mj, MH, MN, MR, Nh, NJ, NP, Ok, Oy, Pj, PC, P7, Qq, QK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = QM, QO, QQ, QS, QU, QW, QY, Q0, Q4, Q6, Q8, Ra, Rc, Re, Rg, Ri
	_ = Rk
	gq = 0
	B1 = m.G0
	b = B1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1+140))) = gq
	*(*int32)(unsafe.Add(a, uint32(l1+148))) = gq
	kW = 8
	d8 = *(*int32)(unsafe.Add(a, uint32(l1+kW)))
	*(*int64)(unsafe.Add(a, uint32(d8+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(d8+kW)))
	if gr < 1 {
		goto dj
	}
	gs = gr<<2 + -4
	kX = gr + 1
dk:
	B2 = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	kY = B2 + gs
	d9 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if d9 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kZ {
		goto Y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = k0
	if k0 != 0 {
		goto Y
	}
	Fn2144(m, d9)
	a = m.M
Y:
	k1 = kX + -1
	if 1 < uint32(k1) {
		gs = gs + -4
		kX = k1
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d8+8))) = 0
dj:
	k2 = Fn2167(m, l1, 20296572)
	a = m.M
	if k2 == 0 {
		goto g
	}
	k3 = l1 + 28
	ea = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k2
	if ea == 0 {
		goto Z
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < k4 {
		goto Z
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = k5
	if k5 != 0 {
		goto Z
	}
	Fn2144(m, ea)
	a = m.M
Z:
	k6 = l1 + 92
b:
	B3 = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	gt = *(*int32)(unsafe.Add(a, uint32(k6)))
	if B3-gt < 1 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = gt + 1
	B4 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	k7 = B4 + gt
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k7
	lb = k7
dm:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	switch a4 + -40 {
	case 0:
		goto dn
	case 1:
		goto do
	default:
	case 6:
		goto a
	case 8:
		goto dp
	case 9:
		goto dq
	case 10:
		goto dr
	case 26:
		goto ds
	case 27:
		goto dt
	case 30:
		goto du
	case 31:
		goto dv
	case 33:
		goto dw
	case 34:
		goto dx
	case 35:
		goto dy
	case 36:
		goto dz
	case 37:
		goto dA
	case 38:
		goto dB
	case 40:
		goto dC
	case 41:
		goto dD
	case 42:
		goto dE
	case 43:
		goto dF
	case 44:
		goto dG
	case 45:
		goto dH
	case 46:
		goto dI
	case 48:
		goto dJ
	case 53:
		goto dK
	case 57:
		goto dL
	case 58:
		goto dM
	case 59:
		goto dN
	case 60:
		goto dO
	case 61:
		goto dP
	case 63:
		goto dQ
	case 64:
		goto dR
	case 65:
		goto dS
	case 66:
		goto dT
	case 68:
		goto dU
	case 71:
		goto dV
	case 72:
		goto dW
	case 73:
		goto dX
	case 74:
		goto dY
	case 75:
		goto dZ
	case 76:
		goto d0
	case 77:
		goto d1
	case 85:
		goto d2
	case 88:
		goto d3
	case 89:
		goto d4
	case 90:
		goto d5
	case 91:
		goto d6
	case 92:
		goto d7
	case 93:
		goto d8
	case 94:
		goto d9
	case 95:
		goto ea
	case 96:
		goto eb
	case 97:
		goto ec
	case 98:
		goto ed
	case 99:
		goto ee
	case 100:
		goto ef
	case 101:
		goto eg
	case 102:
		goto eh
	case 103:
		goto ei
	case 104:
		goto ej
	case 105:
		goto ek
	case 106:
		goto el
	case 107:
		goto em
	case 108:
		goto en
	case 109:
		goto eo
	case 110:
		goto ep
	case 111:
		goto eq
	case 112:
		goto er
	}
	if 94 < uint32((a4+-32)&255) {
		goto aa
	}
	if a4 == 39 {
		goto aa
	}
	if a4 == 92 {
		goto aa
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	QK = Fn4103(m, QJ, 17022216, b)
	a = m.M
g:
	BQ = l1 + 28
	gm = *(*int32)(unsafe.Add(a, uint32(BQ)))
	if gm != 0 {
		goto es
	}
	b0 = 0
v:
	m.G0 = b + 160
	return b0
a:
	BA = 0
	Rl = *(*int32)(unsafe.Add(a, _consts[1]))
	BB = *(*int32)(unsafe.Add(a, uint32(Rl+88)))
	if BB == BA {
		BC = BA
		goto et
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(BB+4)))
	BC = Rm
et:
	if BC != 0 {
		goto g
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	Ro = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	BD = Rn - Ro
	if BD < 1 {
		goto eu
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = BD
	BE = b + 32
	Rq = m.G0
	BF = 16
	kV = Rq - BF
	m.G0 = kV
	*(*int32)(unsafe.Add(a, uint32(kV)+12)) = BE
	Rr = *(*int32)(unsafe.Add(a, _consts[1]))
	gj = Fn868(m, Rr, Rp, 16890720, BE)
	a = m.M
	m.G0 = kV + BF
	if gj == 0 {
		goto g
	}
	BG = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < BG {
		goto a9
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = BH
	if BH != 0 {
		goto a9
	}
	Fn2144(m, gj)
	a = m.M
a9:
	Rs = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = Rs
eu:
	BI = l1 + 28
	gk = *(*int32)(unsafe.Add(a, uint32(BI)))
	if gk == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(BI))) = 0
	BJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < BJ {
		goto ab
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = BK
	if BK != 0 {
		goto ab
	}
	Fn2144(m, gk)
	a = m.M
ab:
	BL = 8
	gl = *(*int32)(unsafe.Add(a, uint32(l1+BL)))
	BM = gl + BL
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	Rt = *(*int32)(unsafe.Add(a, uint32(gl+20)))
	if Rt < BN {
		goto ev
	}
	Ru = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Rv = *(*int32)(unsafe.Add(a, uint32(gl+16)))
	if Rv != 0 {
		goto ew
	}
	BO = 16785995
ex:
	Fn4116(m, Ru, BO)
	a = m.M
	b0 = 0
	goto v
w:
	Bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Bw {
		goto ba
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Bx
	if Bx != 0 {
		goto ba
	}
	Fn2144(m, s)
	a = m.M
ba:
	if t == 0 {
		goto ac
	}
	By = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < By {
		goto ac
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Bz
	if Bz != 0 {
		goto ac
	}
	Fn2144(m, t)
	a = m.M
ac:
	if d5 == 0 {
		goto b
	}
	goto a
Q:
	d5 = 1
	goto w
ad:
	Rj = *(*int32)(unsafe.Add(a, _consts[1]))
	Rk = Fn1132(m, Rj)
	a = m.M
	goto a
ae:
	Rh = *(*int32)(unsafe.Add(a, _consts[1]))
	Ri = Fn1132(m, Rh)
	a = m.M
	goto a
af:
	Rf = *(*int32)(unsafe.Add(a, _consts[1]))
	Rg = Fn1132(m, Rf)
	a = m.M
	goto a
ag:
	Rd = *(*int32)(unsafe.Add(a, _consts[1]))
	Re = Fn1132(m, Rd)
	a = m.M
	goto a
bb:
	Rb = *(*int32)(unsafe.Add(a, _consts[1]))
	Rc = Fn1132(m, Rb)
	a = m.M
	goto a
ah:
	Q9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Ra = Fn1132(m, Q9)
	a = m.M
	goto a
ai:
	Q7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q8 = Fn1132(m, Q7)
	a = m.M
	goto a
aj:
	Q5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q6 = Fn1132(m, Q5)
	a = m.M
	goto a
ak:
	Q3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q4 = Fn1132(m, Q3)
	a = m.M
	goto a
ey:
	Q1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q2 = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	if Q2 != 0 {
		goto ez
	}
	Bv = 16785995
eA:
	Fn4116(m, Q1, Bv)
	a = m.M
	goto a
al:
	QZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Q0 = Fn1132(m, QZ)
	a = m.M
	goto a
am:
	QX = *(*int32)(unsafe.Add(a, _consts[1]))
	QY = Fn1132(m, QX)
	a = m.M
	goto a
an:
	QV = *(*int32)(unsafe.Add(a, _consts[1]))
	QW = Fn1132(m, QV)
	a = m.M
	goto a
ao:
	QT = *(*int32)(unsafe.Add(a, _consts[1]))
	QU = Fn1132(m, QT)
	a = m.M
	goto a
ap:
	QR = *(*int32)(unsafe.Add(a, _consts[1]))
	QS = Fn1132(m, QR)
	a = m.M
	goto a
aq:
	QP = *(*int32)(unsafe.Add(a, _consts[1]))
	QQ = Fn1132(m, QP)
	a = m.M
	goto a
aa:
	QN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	QO = Fn4103(m, QN, 17022080, b+16)
	a = m.M
	goto g
ar:
	QL = *(*int32)(unsafe.Add(a, _consts[1]))
	QM = Fn1132(m, QL)
	a = m.M
	goto a
ec:
	Bp = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < Bp {
		goto eB
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = Bp + 1
eB:
	Bq = 8
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+Bq)))
	Br = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	Bs = bZ + Bq
	d4 = *(*int32)(unsafe.Add(a, uint32(Bs)))
	QH = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	if d4 != QH {
		Bu = Br
		kU = d4
		goto eC
	}
	Bt = int32(uint32(d4)>>3) + 6
	if uint32(d4^2147483647) < uint32(Bt) {
		goto ad
	}
	kS = Bt + d4
	if 536870911 < uint32(kS) {
		goto ad
	}
	kT = Fn2364(m, Br, kS<<2)
	a = m.M
	if kT == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+24))) = kS
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = kT
	QI = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	Bu = kT
	kU = QI
eC:
	*(*int32)(unsafe.Add(a, uint32(Bs))) = kU + 1
	*(*int32)(unsafe.Add(a, uint32(Bu+kU<<2))) = 20150632
	goto b
eb:
	Bj = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < Bj {
		goto eD
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = Bj + 1
eD:
	Bk = 8
	bY = *(*int32)(unsafe.Add(a, uint32(l1+Bk)))
	Bl = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	Bm = bY + Bk
	d3 = *(*int32)(unsafe.Add(a, uint32(Bm)))
	QF = *(*int32)(unsafe.Add(a, uint32(bY+24)))
	if d3 != QF {
		Bo = Bl
		kR = d3
		goto eE
	}
	Bn = int32(uint32(d3)>>3) + 6
	if uint32(d3^2147483647) < uint32(Bn) {
		goto ae
	}
	kP = Bn + d3
	if 536870911 < uint32(kP) {
		goto ae
	}
	kQ = Fn2364(m, Bl, kP<<2)
	a = m.M
	if kQ == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bY+24))) = kP
	*(*int32)(unsafe.Add(a, uint32(bY+12))) = kQ
	QG = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	Bo = kQ
	kR = QG
eE:
	*(*int32)(unsafe.Add(a, uint32(Bm))) = kR + 1
	*(*int32)(unsafe.Add(a, uint32(Bo+kR<<2))) = 20150616
	goto b
d7:
	QE = Fn5691(m, l0, l1, 4)
	a = m.M
	if 0 <= QE {
		goto b
	}
	goto a
d6:
	QD = Fn5691(m, l0, l1, 2)
	a = m.M
	if 0 <= QD {
		goto b
	}
	goto a
d5:
	QC = Fn5691(m, l0, l1, 1)
	a = m.M
	if 0 <= QC {
		goto b
	}
	goto a
eo:
	P8 = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	A8 = l1 + 92
	kL = *(*int32)(unsafe.Add(a, uint32(A8)))
	if P8-kL < 8 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(A8))) = kL + 8
	P9 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P9 + kL
eG:
	Bc = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if Bc < 0 {
		goto bc
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if Bc <= Qh {
		goto eH
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qi, 16921251)
	a = m.M
	goto a
d3:
	PW = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	A3 = l1 + 92
	kI = *(*int32)(unsafe.Add(a, uint32(A3)))
	if PW-kI < 1 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(A3))) = kI + 1
	PX = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	A7 = PX + kI
eJ:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(A7))))
	if uint32(kK) < 6 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kK
	P6 = *(*int32)(unsafe.Add(a, _consts[3]))
	P7 = Fn4103(m, P6, 16958601, b+112)
	a = m.M
	goto a
dE:
	AM = 8
	bU = *(*int32)(unsafe.Add(a, uint32(l1+AM)))
	AN = bU + AM
	kC = *(*int32)(unsafe.Add(a, uint32(AN)))
	AO = *(*int32)(unsafe.Add(a, uint32(bU+20)))
	if AO < kC {
		goto eL
	}
	PK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	PL = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	if PL != 0 {
		goto eM
	}
	AP = 16785995
eN:
	Fn4116(m, PK, AP)
	a = m.M
	goto a
dD:
	Az = 8
	gh = *(*int32)(unsafe.Add(a, uint32(l1+Az)))
	AA = gh + Az
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	PD = *(*int32)(unsafe.Add(a, uint32(gh+20)))
	if PD < AB {
		goto eO
	}
	PE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	PF = *(*int32)(unsafe.Add(a, uint32(gh+16)))
	if PF != 0 {
		goto eP
	}
	AC = 16785995
eQ:
	Fn4116(m, PE, AC)
	a = m.M
	goto a
dC:
	Ad = b + 140
	Ae = l1 + 88
	Pg = *(*int32)(unsafe.Add(a, uint32(Ae)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	Af = l1 + 100
	kv = Pg
eR:
	if kv <= dQ {
		goto bd
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dR = dQ
eS:
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(Ag+dR))))
	if Ph != 10 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dR + 1
	Pi = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	Ah = dR - dQ
	dS = Fn2364(m, Pi, Ah+2)
	a = m.M
	if dS != 0 {
		goto eU
	}
	Pj = Fn4137(m)
	a = m.M
	ap = -1
x:
	if ap < 0 {
		goto a
	}
	if ap != 0 {
		goto eV
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Pr, 16950429)
	a = m.M
	goto a
d1:
	zP = 0
	zQ = l1 + 140
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	if zP < zR {
		goto eW
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, O0, 16987151)
	a = m.M
	goto a
dZ:
	zy = 8
	dN = *(*int32)(unsafe.Add(a, uint32(l1+zy)))
	aV = *(*int32)(unsafe.Add(a, uint32(dN+zy)))
	aW = aV + -2
	if aV < aW {
		goto eX
	}
	ON = *(*int32)(unsafe.Add(a, uint32(dN+20)))
	if ON < aW {
		goto eY
	}
eX:
	OO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	OP = *(*int32)(unsafe.Add(a, uint32(dN+16)))
	if OP != 0 {
		goto eZ
	}
	zz = 16785995
e0:
	Fn4116(m, OO, zz)
	a = m.M
	kq = -1
be:
	if 0 <= kq {
		goto b
	}
	goto a
dq:
	zn = 0
	zo = l1 + 140
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	if zn < zp {
		goto e1
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, OJ, 16987151)
	a = m.M
	goto a
dp:
	zf = 8
	bR = *(*int32)(unsafe.Add(a, uint32(l1+zf)))
	kg = *(*int32)(unsafe.Add(a, uint32(bR+zf)))
	kh = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	if kh < 1 {
		goto bf
	}
	OB = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	zg = OB + kh<<2
	OC = *(*int32)(unsafe.Add(a, uint32(zg+-4)))
	if OC != kg {
		goto bf
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(l1+140))) = ki
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(bR+16))) = base.B2i32(ki != kj)
	if ki == kj {
		zh = kj
		goto e2
	}
	OD = *(*int32)(unsafe.Add(a, uint32(zg+-8)))
	zh = OD
e2:
	*(*int32)(unsafe.Add(a, uint32(bR+20))) = zh
	goto b
en:
	yV = 8
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(f4+yV)))
	On = *(*int32)(unsafe.Add(a, uint32(f4+20)))
	if On < yW {
		goto e3
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Op = *(*int32)(unsafe.Add(a, uint32(f4+16)))
	if Op != 0 {
		goto e4
	}
	yX = 16785995
e5:
	Fn4116(m, Oo, yX)
	a = m.M
	goto a
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	yc = b + 140
	yd = l1 + 88
	NM = *(*int32)(unsafe.Add(a, uint32(yd)))
	dG = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	ye = l1 + 100
	j7 = NM
e6:
	if j7 <= dG {
		goto bg
	}
	yf = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dH = dG
e7:
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(yf+dH))))
	if NN != 10 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dH + 1
	NO = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	yg = dH - dG
	dI = Fn2364(m, NO, yg+2)
	a = m.M
	if dI != 0 {
		goto e9
	}
	NP = Fn4137(m)
	a = m.M
	aU = -1
y:
	if aU < 0 {
		goto a
	}
	if 1 < uint32(aU) {
		goto fa
	}
	NX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, NX, 16950429)
	a = m.M
	goto a
dY:
	Nk = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	xL = l1 + 92
	j2 = *(*int32)(unsafe.Add(a, uint32(xL)))
	if Nk-j2 < 4 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(xL))) = j2 + 4
	Nl = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Nl + j2
fc:
	xP = 8
	fS = *(*int32)(unsafe.Add(a, uint32(l1+xP)))
	xQ = *(*int32)(unsafe.Add(a, uint32(fS+xP)))
	Nt = *(*int32)(unsafe.Add(a, uint32(fS+20)))
	if Nt < xQ {
		goto fd
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Nv = *(*int32)(unsafe.Add(a, uint32(fS+16)))
	if Nv != 0 {
		goto fe
	}
	xR = 16785995
ff:
	Fn4116(m, Nu, xR)
	a = m.M
	goto a
dX:
	MW = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	xn = l1 + 92
	jX = *(*int32)(unsafe.Add(a, uint32(xn)))
	if MW-jX < 1 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(xn))) = jX + 1
	MX = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = MX + jX
fh:
	xr = 8
	fO = *(*int32)(unsafe.Add(a, uint32(l1+xr)))
	xs = *(*int32)(unsafe.Add(a, uint32(fO+xr)))
	M5 = *(*int32)(unsafe.Add(a, uint32(fO+20)))
	if M5 < xs {
		goto fi
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	M7 = *(*int32)(unsafe.Add(a, uint32(fO+16)))
	if M7 != 0 {
		goto fj
	}
	xt = 16785995
fk:
	Fn4116(m, M6, xt)
	a = m.M
	goto a
dn:
	jS = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	MS = *(*int32)(unsafe.Add(a, uint32(l1+144)))
	if MS <= jS {
		goto fl
	}
	MT = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	xj = MT
	jV = jS
fm:
	xk = 1
	*(*int32)(unsafe.Add(a, uint32(l1+140))) = jV + xk
	xl = 8
	jW = *(*int32)(unsafe.Add(a, uint32(l1+xl)))
	xm = *(*int32)(unsafe.Add(a, uint32(jW+xl)))
	*(*int32)(unsafe.Add(a, uint32(jW+20))) = xm
	*(*int32)(unsafe.Add(a, uint32(jW+16))) = xk
	*(*int32)(unsafe.Add(a, uint32(xj+jV<<2))) = xm
	goto b
dQ:
	wG = b + 140
	wH = l1 + 88
	Mg = *(*int32)(unsafe.Add(a, uint32(wH)))
	dx = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	wI = l1 + 100
	jK = Mg
fn:
	if jK <= dx {
		goto bh
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dy = dx
fo:
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(wJ+dy))))
	if Mh != 10 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dy + 1
	Mi = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	wK = dy - dx
	dz = Fn2364(m, Mi, wK+2)
	a = m.M
	if dz != 0 {
		goto fq
	}
	Mj = Fn4137(m)
	a = m.M
	aO = -1
z:
	if aO < 0 {
		goto a
	}
	if 1 < uint32(aO) {
		goto fr
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Mr, 16950429)
	a = m.M
	goto a
dT:
	LN = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	wn = l1 + 92
	jD = *(*int32)(unsafe.Add(a, uint32(wn)))
	if LN-jD < 4 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(wn))) = jD + 4
	LO = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	wr = LO + jD
ft:
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	bF = ws | ws>>31
	LX = m.G0
	wt = 16
	H = LX - wt
	m.G0 = H
	LY = *(*int32)(unsafe.Add(a, uint32(l1+wt)))
	if uint32(LY) <= uint32(bF) {
		goto fu
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jF = *(*int32)(unsafe.Add(a, uint32(LZ+bF<<2)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = jF
	if jF != 0 {
		aN = jF
		goto as
	}
fu:
	L0 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if L0 == 0 {
		goto bi
	}
	bG = Fn1651(m, bF)
	a = m.M
	if bG == 0 {
		goto bj
	}
	wu = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	L2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(L2) <= uint32(bF) {
		goto fv
	}
	wv = 12
	L4 = Fn1822(m, wu, bG, H+wv)
	a = m.M
	L6 = *(*int32)(unsafe.Add(a, uint32(l1+wv)))
	ww = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(L6+bF<<2))) = ww
	jG = ww
fw:
	wy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wy {
		fJ = jG
		goto bk
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wz
	if wz != 0 {
		fJ = jG
		goto bk
	}
	Fn2144(m, bG)
	a = m.M
	L7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fJ = L7
bk:
	if fJ != 0 {
		aN = fJ
		goto as
	}
	L8 = Fn4117(m)
	a = m.M
	if L8 == 0 {
		goto bi
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aN = L9
as:
	m.G0 = H + 16
	if aN == 0 {
		goto a
	}
	wA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < wA {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = wA + 1
fx:
	wB = 8
	bH = *(*int32)(unsafe.Add(a, uint32(l1+wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	wD = bH + wB
	dw = *(*int32)(unsafe.Add(a, uint32(wD)))
	Mc = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	if dw != Mc {
		jJ = dw
		wF = wC
		goto fy
	}
	wE = int32(uint32(dw)>>3) + 6
	if uint32(dw^2147483647) < uint32(wE) {
		goto at
	}
	jH = wE + dw
	if 536870911 < uint32(jH) {
		goto at
	}
	jI = Fn2364(m, wC, jH<<2)
	a = m.M
	if jI == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH+24))) = jH
	*(*int32)(unsafe.Add(a, uint32(bH+12))) = jI
	Md = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	jJ = Md
	wF = jI
fy:
	*(*int32)(unsafe.Add(a, uint32(wD))) = jJ + 1
	*(*int32)(unsafe.Add(a, uint32(wF+jJ<<2))) = aN
	goto b
dR:
	Ln = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	v5 = l1 + 92
	jw = *(*int32)(unsafe.Add(a, uint32(v5)))
	if Ln-jw < 1 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(v5))) = jw + 1
	Lo = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	v9 = Lo + jw
fA:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v9))))
	Lx = m.G0
	wa = 16
	G = Lx - wa
	m.G0 = G
	Ly = *(*int32)(unsafe.Add(a, uint32(l1+wa)))
	if uint32(Ly) <= uint32(bC) {
		goto fB
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jy = *(*int32)(unsafe.Add(a, uint32(Lz+bC<<2)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jy
	if jy != 0 {
		aK = jy
		goto au
	}
fB:
	LA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if LA == 0 {
		goto bl
	}
	bD = Fn1651(m, bC)
	a = m.M
	if bD == 0 {
		goto bm
	}
	wb = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	LB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(LB) <= uint32(bC) {
		goto fC
	}
	wc = 12
	LC = Fn1822(m, wb, bD, G+wc)
	a = m.M
	LD = *(*int32)(unsafe.Add(a, uint32(l1+wc)))
	wd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(LD+bC<<2))) = wd
	jz = wd
fD:
	wf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wf {
		fI = jz
		goto bn
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wg
	if wg != 0 {
		fI = jz
		goto bn
	}
	Fn2144(m, bD)
	a = m.M
	LE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fI = LE
bn:
	if fI != 0 {
		aK = fI
		goto au
	}
	LF = Fn4117(m)
	a = m.M
	if LF == 0 {
		goto bl
	}
	LG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aK = LG
au:
	m.G0 = G + 16
	if aK == 0 {
		goto a
	}
	wh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wh {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = wh + 1
fE:
	wi = 8
	bE = *(*int32)(unsafe.Add(a, uint32(l1+wi)))
	wj = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	wk = bE + wi
	du = *(*int32)(unsafe.Add(a, uint32(wk)))
	LJ = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	if du != LJ {
		jC = du
		wm = wj
		goto fF
	}
	wl = int32(uint32(du)>>3) + 6
	if uint32(du^2147483647) < uint32(wl) {
		goto av
	}
	jA = wl + du
	if 536870911 < uint32(jA) {
		goto av
	}
	jB = Fn2364(m, wj, jA<<2)
	a = m.M
	if jB == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bE+24))) = jA
	*(*int32)(unsafe.Add(a, uint32(bE+12))) = jB
	LK = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	jC = LK
	wm = jB
fF:
	*(*int32)(unsafe.Add(a, uint32(wk))) = jC + 1
	*(*int32)(unsafe.Add(a, uint32(wm+jC<<2))) = aK
	goto b
dr:
	vY = 8
	ds = *(*int32)(unsafe.Add(a, uint32(l1+vY)))
	jp = *(*int32)(unsafe.Add(a, uint32(ds+vY)))
	Lg = *(*int32)(unsafe.Add(a, uint32(ds+20)))
	if Lg < jp {
		goto fG
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Li = *(*int32)(unsafe.Add(a, uint32(ds+16)))
	if Li != 0 {
		goto fH
	}
	vZ = 16785995
fI:
	Fn4116(m, Lh, vZ)
	a = m.M
	goto a
dM:
	vt = 8
	bz = *(*int32)(unsafe.Add(a, uint32(l1+vt)))
	jk = *(*int32)(unsafe.Add(a, uint32(bz+vt)))
	vu = *(*int32)(unsafe.Add(a, uint32(bz+20)))
	if vu <= jk+-2 {
		goto fJ
	}
	KM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	KN = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	if KN != 0 {
		goto fK
	}
	vv = 16785995
fL:
	Fn4116(m, KM, vv)
	a = m.M
	goto a
dP:
	vl = 0
	vm = l1 + 140
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	if vl < vn {
		goto fM
	}
	KI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, KI, 16987151)
	a = m.M
	goto a
dL:
	vi = 8
	jj = *(*int32)(unsafe.Add(a, uint32(l1+vi)))
	KD = *(*int32)(unsafe.Add(a, uint32(jj+vi)))
	vj = KD + -1
	KE = *(*int32)(unsafe.Add(a, uint32(jj+20)))
	if KE < vj {
		goto fN
	}
	KF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	KG = *(*int32)(unsafe.Add(a, uint32(jj+16)))
	if KG != 0 {
		goto fO
	}
	vk = 16785995
fP:
	Fn4116(m, KF, vk)
	a = m.M
	goto a
em:
	uN = 8
	bx = *(*int32)(unsafe.Add(a, uint32(l1+uN)))
	uO = bx + uN
	jc = *(*int32)(unsafe.Add(a, uint32(uO)))
	uP = *(*int32)(unsafe.Add(a, uint32(bx+20)))
	if uP < jc {
		goto fQ
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Kl = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	if Kl != 0 {
		goto fR
	}
	uQ = 16785995
fS:
	Fn4116(m, Kk, uQ)
	a = m.M
	goto a
dN:
	t6 = b + 140
	t7 = l1 + 88
	JG = *(*int32)(unsafe.Add(a, uint32(t7)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	t8 = l1 + 100
	i5 = JG
fT:
	if i5 <= dc {
		goto bo
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dd = dc
fU:
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(t9+dd))))
	if JH != 10 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dd + 1
	JI = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	ua = dd - dc
	de = Fn2364(m, JI, ua+2)
	a = m.M
	if de != 0 {
		goto fW
	}
	JJ = Fn4137(m)
	a = m.M
	al = -1
A:
	if al < 0 {
		goto a
	}
	if 1 < uint32(al) {
		goto fX
	}
	JR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, JR, 16950429)
	a = m.M
	goto a
el:
	JF = Fn5686(m, l0, l1, 1)
	a = m.M
	if 0 <= JF {
		goto b
	}
	goto a
d4:
	t5 = 0
	JE = Fn5686(m, l0, l1, t5)
	a = m.M
	if t5 <= JE {
		goto b
	}
	goto a
dS:
	sM = 0
	sN = l1 + 140
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	if sM < sO {
		goto fY
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Iy, 16987151)
	a = m.M
	goto a
dV:
	r2 = 0
	r3 = l1 + 140
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	if r2 < r4 {
		goto fZ
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, H1, 16987151)
	a = m.M
	goto a
ek:
	ru = 0
	rv = l1 + 140
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	if ru < rw {
		goto f0
	}
	HK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, HK, 16987151)
	a = m.M
	goto a
ej:
	qC = 0
	qD = l1 + 140
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	if qC < qE {
		goto f1
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Hk, 16987151)
	a = m.M
	goto a
ei:
	h7 = 0
	w = Fn2624(m, 20213584, h7)
	a = m.M
	if w == h7 {
		h9 = h7
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(w+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(w+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(w+20))) = w + 32
	*(*int32)(unsafe.Add(a, uint32(w+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(w+8))) = 0
	qr = *(*int32)(unsafe.Add(a, _consts[5]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+3836)))
	qt = qs + 4
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	h8 = w + -8
	*(*int32)(unsafe.Add(a, uint32(qu))) = h8
	qv = w + -4
	Hg = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qu | Hg&3
	qw = qr + 3824
	Hh = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = Hh + 1
	*(*int32)(unsafe.Add(a, uint32(h8))) = qs
	*(*int32)(unsafe.Add(a, uint32(qt))) = h8
	h9 = w
f2:
	if h9 == 0 {
		goto a
	}
	qx = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l1+qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	qz = bo + qx
	cL = *(*int32)(unsafe.Add(a, uint32(qz)))
	Hi = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	if cL != Hi {
		qB = qy
		ic = cL
		goto f3
	}
	qA = int32(uint32(cL)>>3) + 6
	if uint32(cL^2147483647) < uint32(qA) {
		goto al
	}
	ia = qA + cL
	if 536870911 < uint32(ia) {
		goto al
	}
	ib = Fn2364(m, qy, ia<<2)
	a = m.M
	if ib == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bo+24))) = ia
	*(*int32)(unsafe.Add(a, uint32(bo+12))) = ib
	Hj = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	qB = ib
	ic = Hj
f3:
	*(*int32)(unsafe.Add(a, uint32(qz))) = ic + 1
	*(*int32)(unsafe.Add(a, uint32(qB+ic<<2))) = h9
	goto b
dO:
	pS = 0
	pT = l1 + 140
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	if pS < pU {
		goto f4
	}
	GW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, GW, 16987151)
	a = m.M
	goto a
d2:
	GP = 0
	eE = *(*int32)(unsafe.Add(a, _consts[5]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[11])))
	if eF == GP {
		goto f5
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[11]))) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[12]))) = GR + -1
	Fn2197(m, eF)
	a = m.M
	ad = eF
f6:
	pG = 0
	pH = *(*int32)(unsafe.Add(a, _consts[5]))
	pI = *(*int32)(unsafe.Add(a, uint32(pH+3836)))
	pJ = pI + 4
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	hP = ad + -8
	*(*int32)(unsafe.Add(a, uint32(pK))) = hP
	pL = ad + -4
	GS = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pK | GS&3
	*(*int32)(unsafe.Add(a, uint32(ad+28))) = pG
	*(*int32)(unsafe.Add(a, uint32(ad+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(ad+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = pG
	pM = pH + 3824
	GT = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = GT + 1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pI
	*(*int32)(unsafe.Add(a, uint32(pJ))) = hP
	hQ = ad
f7:
	if hQ == 0 {
		goto a
	}
	pN = 8
	bm = *(*int32)(unsafe.Add(a, uint32(l1+pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	pP = bm + pN
	cK = *(*int32)(unsafe.Add(a, uint32(pP)))
	GU = *(*int32)(unsafe.Add(a, uint32(bm+24)))
	if cK != GU {
		pR = pO
		hT = cK
		goto f8
	}
	pQ = int32(uint32(cK)>>3) + 6
	if uint32(cK^2147483647) < uint32(pQ) {
		goto an
	}
	hR = pQ + cK
	if 536870911 < uint32(hR) {
		goto an
	}
	hS = Fn2364(m, pO, hR<<2)
	a = m.M
	if hS == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bm+24))) = hR
	*(*int32)(unsafe.Add(a, uint32(bm+12))) = hS
	GV = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	pR = hS
	hT = GV
f8:
	*(*int32)(unsafe.Add(a, uint32(pP))) = hT + 1
	*(*int32)(unsafe.Add(a, uint32(pR+hT<<2))) = hQ
	goto b
dU:
	o4 = 0
	o5 = l1 + 140
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	if o4 < o6 {
		goto f9
	}
	GA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, GA, 16987151)
	a = m.M
	goto a
dK:
	oQ = 0
	oR = 0
	ev = *(*int32)(unsafe.Add(a, _consts[5]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[6])))
	if ew == oR {
		goto ga
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[6]))) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[7]))) = Gv + -1
	Fn2197(m, ew)
	a = m.M
	aE = ew
gb:
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = 0
	oT = *(*int32)(unsafe.Add(a, _consts[5]))
	oU = *(*int32)(unsafe.Add(a, uint32(oT+3836)))
	oV = oU + 4
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	hC = aE + -8
	*(*int32)(unsafe.Add(a, uint32(oW))) = hC
	oX = aE + -4
	Gw = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oW | Gw&3
	*(*int32)(unsafe.Add(a, uint32(aE+16))) = oQ
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = oQ
	oY = oT + 3824
	Gx = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = Gx + 1
	*(*int32)(unsafe.Add(a, uint32(hC))) = oU
	*(*int32)(unsafe.Add(a, uint32(oV))) = hC
	hD = aE
gc:
	if hD == 0 {
		goto a
	}
	oZ = 8
	bk = *(*int32)(unsafe.Add(a, uint32(l1+oZ)))
	o0 = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	o1 = bk + oZ
	cG = *(*int32)(unsafe.Add(a, uint32(o1)))
	Gy = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	if cG != Gy {
		o3 = o0
		hG = cG
		goto gd
	}
	o2 = int32(uint32(cG)>>3) + 6
	if uint32(cG^2147483647) < uint32(o2) {
		goto ap
	}
	hE = o2 + cG
	if 536870911 < uint32(hE) {
		goto ap
	}
	hF = Fn2364(m, o0, hE<<2)
	a = m.M
	if hF == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bk+24))) = hE
	*(*int32)(unsafe.Add(a, uint32(bk+12))) = hF
	Gz = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	o3 = hF
	hG = Gz
gd:
	*(*int32)(unsafe.Add(a, uint32(o1))) = hG + 1
	*(*int32)(unsafe.Add(a, uint32(o3+hG<<2))) = hD
	goto b
d0:
	oJ = 0
	oK = l1 + 140
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	if oJ < oL {
		goto ge
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Gp, 16987151)
	a = m.M
	goto a
ea:
	Go = Fn5685(m, l0, l1, 3)
	a = m.M
	if 0 <= Go {
		goto b
	}
	goto a
d9:
	Gn = Fn5685(m, l0, l1, 2)
	a = m.M
	if 0 <= Gn {
		goto b
	}
	goto a
d8:
	Gm = Fn5685(m, l0, l1, 1)
	a = m.M
	if 0 <= Gm {
		goto b
	}
	goto a
do:
	oI = 0
	Gl = Fn5685(m, l0, l1, oI)
	a = m.M
	if oI <= Gl {
		goto b
	}
	goto a
eg:
	Gk = Fn5684(m, l0, l1, 8)
	a = m.M
	if 0 <= Gk {
		goto b
	}
	goto a
dJ:
	Gj = Fn5684(m, l0, l1, 4)
	a = m.M
	if 0 <= Gj {
		goto b
	}
	goto a
ef:
	Gi = Fn5684(m, l0, l1, 1)
	a = m.M
	if 0 <= Gi {
		goto b
	}
	goto a
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	oq = b + 140
	or = l1 + 88
	F1 = *(*int32)(unsafe.Add(a, uint32(or)))
	cB = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	os = l1 + 100
	hx = F1
gf:
	if hx <= cB {
		goto bp
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cC = cB
gg:
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(ot+cC))))
	if F2 != 10 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cC + 1
	F3 = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	ou = cC - cB
	cD = Fn2364(m, F3, ou+2)
	a = m.M
	if cD != 0 {
		goto gi
	}
	F4 = Fn4137(m)
	a = m.M
	ab = -1
B:
	if ab < 0 {
		goto a
	}
	if ab != 0 {
		goto gj
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Gc, 16950429)
	a = m.M
	goto a
dF:
	nP = b + 140
	nQ = l1 + 88
	Ft = *(*int32)(unsafe.Add(a, uint32(nQ)))
	cw = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	nR = l1 + 100
	ho = Ft
gk:
	if ho <= cw {
		goto bq
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cx = cw
gl:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(nS+cx))))
	if Fu != 10 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cx + 1
	Fv = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	nT = cx - cw
	cy = Fn2364(m, Fv, nT+2)
	a = m.M
	if cy != 0 {
		goto gn
	}
	Fw = Fn4137(m)
	a = m.M
	K = -1
C:
	if K < 0 {
		goto a
	}
	if uint32(K) < 3 {
		goto br
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(hp+K+-2))))
	if n0 != FE {
		goto br
	}
	switch n0 + -34 {
	case 0, 5:
		goto gp
	default:
	}
br:
	FF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, FF, 16948615)
	a = m.M
	goto a
dG:
	Fs = Fn5683(m, l0, l1, 4)
	a = m.M
	if 0 <= Fs {
		goto b
	}
	goto a
dH:
	Fr = Fn5683(m, l0, l1, 1)
	a = m.M
	if 0 <= Fr {
		goto b
	}
	goto a
er:
	nG = 8
	ek = *(*int32)(unsafe.Add(a, uint32(l1+nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(ek+nG)))
	Fk = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	if Fk < nH {
		goto gq
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fm = *(*int32)(unsafe.Add(a, uint32(ek+16)))
	if Fm != 0 {
		goto gr
	}
	nI = 16785995
gs:
	Fn4116(m, Fl, nI)
	a = m.M
	goto a
eq:
	nw = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if nw != 0 {
		goto gt
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Fe, 16889551)
	a = m.M
	goto a
ep:
	EL = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	nb = l1 + 92
	hc = *(*int32)(unsafe.Add(a, uint32(nb)))
	if EL-hc < 8 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(nb))) = hc + 8
	EM = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Y = EM + hc
gv:
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(Y+4))))
	if EV != 0 {
		goto R
	}
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	if EW != 0 {
		goto R
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(Y+6))))
	if EX != 0 {
		goto R
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(Y+7))))
	if EY != 0 {
		goto R
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+3))))
	he = EZ << 24
	if -1 < he {
		goto gw
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2147483647
	E0 = *(*int32)(unsafe.Add(a, _consts[4]))
	E1 = Fn4103(m, E0, 16841648, b+48)
	a = m.M
	goto a
eh:
	EK = Fn5681(m, l0, l1, 8)
	a = m.M
	if 0 <= EK {
		goto b
	}
	goto a
ds:
	EJ = Fn5681(m, l0, l1, 4)
	a = m.M
	if 0 <= EJ {
		goto b
	}
	goto a
dt:
	EI = Fn5681(m, l0, l1, 1)
	a = m.M
	if 0 <= EI {
		goto b
	}
	goto a
dv:
	Eo = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	mX = l1 + 92
	g5 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if Eo-g5 < 8 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(mX))) = g5 + 8
	Ep = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	m1 = Ep + g5
gy:
	aq = *(*int64)(unsafe.Add(a, uint32(m1)))
	BT = 56
	BU = 65280
	BV = 40
	BW = 16711680
	BX = 24
	BY = 4278190080
	BZ = 8
	B0 = base.F64_reinterpret_i64(aq<<(uint(BT)%64) | aq&BU<<(uint(BV)%64) | (aq&BW<<(uint(BX)%64) | aq&BY<<(uint(BZ)%64)) | (int64(uint64(aq)>>(uint(BZ)%64))&BY | int64(uint64(aq)>>(uint(BX)%64))&BW | (int64(uint64(aq)>>(uint(BV)%64))&BU | int64(uint64(aq)>>(uint(BT)%64)))))
	if base.F64_ne(B0, float64(-1)) != 0 {
		goto gz
	}
	m2 = 0
	Ey = *(*int32)(unsafe.Add(a, _consts[1]))
	m3 = *(*int32)(unsafe.Add(a, uint32(Ey+88)))
	if m3 == m2 {
		m4 = m2
		goto gA
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(m3+4)))
	m4 = Ez
gA:
	if m4 != 0 {
		goto a
	}
gz:
	EA = 0
	eg = *(*int32)(unsafe.Add(a, _consts[5]))
	g7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[13])))
	if g7 == EA {
		goto gB
	}
	EB = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[13]))) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[14]))) = EC + -1
	cq = g7
bs:
	Fn2197(m, cq)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(cq+8))) = B0
	g8 = cq
gC:
	if g8 == 0 {
		goto a
	}
	m6 = 8
	bd = *(*int32)(unsafe.Add(a, uint32(l1+m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	m8 = bd + m6
	cr = *(*int32)(unsafe.Add(a, uint32(m8)))
	EE = *(*int32)(unsafe.Add(a, uint32(bd+24)))
	if cr != EE {
		na = m7
		hb = cr
		goto gD
	}
	m9 = int32(uint32(cr)>>3) + 6
	if uint32(cr^2147483647) < uint32(m9) {
		goto aw
	}
	g9 = m9 + cr
	if 536870911 < uint32(g9) {
		goto aw
	}
	ha = Fn2364(m, m7, g9<<2)
	a = m.M
	if ha == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bd+24))) = g9
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = ha
	EF = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	na = ha
	hb = EF
gD:
	*(*int32)(unsafe.Add(a, uint32(m8))) = hb + 1
	*(*int32)(unsafe.Add(a, uint32(na+hb<<2))) = g8
	goto b
du:
	mA = b + 156
	mB = l1 + 88
	DP = *(*int32)(unsafe.Add(a, uint32(mB)))
	cj = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	mC = l1 + 100
	gX = DP
gE:
	if gX <= cj {
		goto bt
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	ck = cj
gF:
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(mD+ck))))
	if DQ != 10 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ck + 1
	DR = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	mE = ck - cj
	cl = Fn2364(m, DR, mE+2)
	a = m.M
	if cl != 0 {
		goto gH
	}
	DS = Fn4137(m)
	a = m.M
	az = -1
D:
	if az < 0 {
		goto a
	}
	if 1 < uint32(az) {
		goto gI
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, D0, 16950429)
	a = m.M
	goto a
ee:
	DO = Fn5680(m, l0, l1, 4)
	a = m.M
	if 0 <= DO {
		goto b
	}
	goto a
ed:
	DN = Fn5680(m, l0, l1, 1)
	a = m.M
	if 0 <= DN {
		goto b
	}
	goto a
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mg = b + 140
	mh = l1 + 88
	Dv = *(*int32)(unsafe.Add(a, uint32(mh)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	mi = l1 + 100
	gT = Dv
gJ:
	if gT <= ce {
		goto bu
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cf = ce
gK:
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(mj+cf))))
	if Dw != 10 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cf + 1
	Dx = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	mk = cf - ce
	cg = Fn2364(m, Dx, mk+2)
	a = m.M
	if cg != 0 {
		goto gM
	}
	Dy = Fn4137(m)
	a = m.M
	X = -1
E:
	if X < 0 {
		goto a
	}
	if 1 < uint32(X) {
		goto gN
	}
	DG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DG, 16950429)
	a = m.M
	goto a
dw:
	lS = b + 156
	lT = l1 + 88
	C5 = *(*int32)(unsafe.Add(a, uint32(lT)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	lU = l1 + 100
	gN = C5
gO:
	if gN <= b9 {
		goto bv
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	ca = b9
gP:
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(lV+ca))))
	if C6 != 10 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ca + 1
	C7 = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	lW = ca - b9
	cb = Fn2364(m, C7, lW+2)
	a = m.M
	if cb != 0 {
		goto gR
	}
	C8 = Fn4137(m)
	a = m.M
	W = -1
F:
	if W < 0 {
		goto a
	}
	if 1 < uint32(W) {
		goto gS
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Dg, 16950429)
	a = m.M
	goto a
dA:
	CQ = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	lH = l1 + 92
	gI = *(*int32)(unsafe.Add(a, uint32(lH)))
	if CQ-gI < 2 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(lH))) = gI + 2
	CR = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	lL = CR + gI
gU:
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(lL))))
	lM = Fn1648(m, C0)
	a = m.M
	if lM == 0 {
		goto a
	}
	lN = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	lP = a8 + lN
	b8 = *(*int32)(unsafe.Add(a, uint32(lP)))
	C1 = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	if b8 != C1 {
		lR = lO
		gM = b8
		goto gV
	}
	lQ = int32(uint32(b8)>>3) + 6
	if uint32(b8^2147483647) < uint32(lQ) {
		goto ax
	}
	gK = lQ + b8
	if 536870911 < uint32(gK) {
		goto ax
	}
	gL = Fn2364(m, lO, gK<<2)
	a = m.M
	if gL == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a8+24))) = gK
	*(*int32)(unsafe.Add(a, uint32(a8+12))) = gL
	C2 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	lR = gL
	gM = C2
gV:
	*(*int32)(unsafe.Add(a, uint32(lP))) = gM + 1
	*(*int32)(unsafe.Add(a, uint32(lR+gM<<2))) = lM
	goto b
dy:
	CB = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	lw = l1 + 92
	gD = *(*int32)(unsafe.Add(a, uint32(lw)))
	if CB-gD < 1 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = gD + 1
	CC = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	lA = CC + gD
gX:
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	lB = Fn1648(m, CL)
	a = m.M
	if lB == 0 {
		goto a
	}
	lC = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	lE = a7 + lC
	b6 = *(*int32)(unsafe.Add(a, uint32(lE)))
	CM = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	if b6 != CM {
		lG = lD
		gH = b6
		goto gY
	}
	lF = int32(uint32(b6)>>3) + 6
	if uint32(b6^2147483647) < uint32(lF) {
		goto ay
	}
	gF = lF + b6
	if 536870911 < uint32(gF) {
		goto ay
	}
	gG = Fn2364(m, lD, gF<<2)
	a = m.M
	if gG == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a7+24))) = gF
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = gG
	CN = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	lG = gG
	gH = CN
gY:
	*(*int32)(unsafe.Add(a, uint32(lE))) = gH + 1
	*(*int32)(unsafe.Add(a, uint32(lG+gH<<2))) = lB
	goto b
dx:
	Cm = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	ll = l1 + 92
	gy = *(*int32)(unsafe.Add(a, uint32(ll)))
	if Cm-gy < 4 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = gy + 4
	Cn = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	lp = Cn + gy
g0:
	Cw = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = Fn1648(m, Cw)
	a = m.M
	if lq == 0 {
		goto a
	}
	lr = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	lt = a6 + lr
	b4 = *(*int32)(unsafe.Add(a, uint32(lt)))
	Cx = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	if b4 != Cx {
		lv = ls
		gC = b4
		goto g1
	}
	lu = int32(uint32(b4)>>3) + 6
	if uint32(b4^2147483647) < uint32(lu) {
		goto az
	}
	gA = lu + b4
	if 536870911 < uint32(gA) {
		goto az
	}
	gB = Fn2364(m, ls, gA<<2)
	a = m.M
	if gB == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a6+24))) = gA
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = gB
	Cy = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	lv = gB
	gC = Cy
g1:
	*(*int32)(unsafe.Add(a, uint32(lt))) = gC + 1
	*(*int32)(unsafe.Add(a, uint32(lv+gC<<2))) = lq
	goto b
dB:
	lf = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < lf {
		goto g2
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = lf + 1
g2:
	lg = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	li = a5 + lg
	b2 = *(*int32)(unsafe.Add(a, uint32(li)))
	Ck = *(*int32)(unsafe.Add(a, uint32(a5+24)))
	if b2 != Ck {
		lk = lh
		gx = b2
		goto g3
	}
	lj = int32(uint32(b2)>>3) + 6
	if uint32(b2^2147483647) < uint32(lj) {
		goto ar
	}
	gv = lj + b2
	if 536870911 < uint32(gv) {
		goto ar
	}
	gw = Fn2364(m, lh, gv<<2)
	a = m.M
	if gw == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a5+24))) = gv
	*(*int32)(unsafe.Add(a, uint32(a5+12))) = gw
	Cl = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	lk = gw
	gx = Cl
g3:
	*(*int32)(unsafe.Add(a, uint32(li))) = gx + 1
	*(*int32)(unsafe.Add(a, uint32(lk+gx<<2))) = 20198636
	goto b
g4:
	Cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lc = 0
	Ce = *(*int32)(unsafe.Add(a, _consts[1]))
	ld = *(*int32)(unsafe.Add(a, uint32(Ce+88)))
	if ld == lc {
		le = lc
		goto g5
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(ld+4)))
	le = Cf
g5:
	Cg = Fn4118(m, le, Cd)
	a = m.M
	if Cg == 0 {
		goto g
	}
	Ch = 0
	Ci = *(*int32)(unsafe.Add(a, _consts[16]))
	Cj = Fn4103(m, Ci, 16787642, Ch)
	a = m.M
	goto g
dl:
	gu = b + 136
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b1 <= 2147483646 {
		goto g6
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, B5, 17032977)
	a = m.M
	as = -1
h:
	if as < 0 {
		goto g4
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	lb = Cc
	goto dm
g6:
	k8 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if k8 < 0 {
		goto bw
	}
	if k8 <= b1 {
		goto g7
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, B6, 16921336)
	a = m.M
	as = -1
	goto h
bw:
	B8 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if B8 != 0 {
		goto g8
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, B9, 16950429)
	a = m.M
	as = -1
	goto h
g7:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	k9 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = k9
	if k9-b1 < ar {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b1 + ar
	B7 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = B7 + b1
	as = ar
	goto h
g8:
	la = Fn5693(m, l0, l1, ar)
	a = m.M
	if !(0 <= la) {
		as = -1
		goto h
	}
	if !(uint32(ar) <= uint32(la)) {
		Ca = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Ca, 16950429)
		a = m.M
		as = -1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ar
	Cb = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = Cb
	as = ar
	goto h
gZ:
	gz = b + 140
	at = 4
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b3 <= 2147483643 {
		goto g9
	}
	Co = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Co, 17032977)
	a = m.M
	au = -1
i:
	if au < 0 {
		goto a
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lp = Cv
	goto g0
g9:
	lm = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if lm < 0 {
		goto bx
	}
	if lm <= b3 {
		goto ha
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Cp, 16921336)
	a = m.M
	au = -1
	goto i
bx:
	Cr = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Cr != 0 {
		goto hb
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Cs, 16950429)
	a = m.M
	au = -1
	goto i
ha:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	ln = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = ln
	if ln-b3 < at {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b3 + at
	Cq = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = Cq + b3
	au = at
	goto i
hb:
	lo = Fn5693(m, l0, l1, at)
	a = m.M
	if !(0 <= lo) {
		au = -1
		goto i
	}
	if !(uint32(at) <= uint32(lo)) {
		Ct = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Ct, 16950429)
		a = m.M
		au = -1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = at
	Cu = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = Cu
	au = at
	goto i
az:
	Cz = *(*int32)(unsafe.Add(a, _consts[1]))
	CA = Fn1132(m, Cz)
	a = m.M
	goto a
gW:
	gE = b + 140
	av = 1
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b5 <= 2147483646 {
		goto hc
	}
	CD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, CD, 17032977)
	a = m.M
	aw = -1
j:
	if aw < 0 {
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lA = CK
	goto gX
hc:
	lx = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if lx < 0 {
		goto by
	}
	if lx <= b5 {
		goto hd
	}
	CE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, CE, 16921336)
	a = m.M
	aw = -1
	goto j
by:
	CG = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if CG != 0 {
		goto he
	}
	CH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, CH, 16950429)
	a = m.M
	aw = -1
	goto j
hd:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	ly = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = ly
	if ly-b5 < av {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b5 + av
	CF = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = CF + b5
	aw = av
	goto j
he:
	lz = Fn5693(m, l0, l1, av)
	a = m.M
	if !(0 <= lz) {
		aw = -1
		goto j
	}
	if !(uint32(av) <= uint32(lz)) {
		CI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, CI, 16950429)
		a = m.M
		aw = -1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = av
	CJ = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = CJ
	aw = av
	goto j
ay:
	CO = *(*int32)(unsafe.Add(a, _consts[1]))
	CP = Fn1132(m, CO)
	a = m.M
	goto a
gT:
	gJ = b + 140
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b7 <= 2147483645 {
		goto hf
	}
	CS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, CS, 17032977)
	a = m.M
	ay = -1
k:
	if ay < 0 {
		goto a
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lL = CZ
	goto gU
hf:
	lI = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if lI < 0 {
		goto bz
	}
	if lI <= b7 {
		goto hg
	}
	CT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, CT, 16921336)
	a = m.M
	ay = -1
	goto k
bz:
	CV = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if CV != 0 {
		goto hh
	}
	CW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, CW, 16950429)
	a = m.M
	ay = -1
	goto k
hg:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	lJ = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = lJ
	if lJ-b7 < ax {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b7 + ax
	CU = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = CU + b7
	ay = ax
	goto k
hh:
	lK = Fn5693(m, l0, l1, ax)
	a = m.M
	if !(0 <= lK) {
		ay = -1
		goto k
	}
	if !(uint32(ax) <= uint32(lK)) {
		CX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, CX, 16950429)
		a = m.M
		ay = -1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ax
	CY = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = CY
	ay = ax
	goto k
ax:
	C3 = *(*int32)(unsafe.Add(a, _consts[1]))
	C4 = Fn1132(m, C3)
	a = m.M
	goto a
hi:
	Db = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Db != 0 {
		goto hj
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Dc, 16950429)
	a = m.M
	W = -1
	goto F
bv:
	lY = *(*int32)(unsafe.Add(a, uint32(lU)))
	if lY < 0 {
		goto hi
	}
	if lY <= b9 {
		goto hk
	}
	Da = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Da, 16921336)
	a = m.M
	W = -1
	goto F
gQ:
	lX = ca + 1
	if lX != gN {
		ca = lX
		goto gP
	}
	goto bv
gR:
	eb = lW + 1
	if eb == 0 {
		goto hl
	}
	base.MemoryCopy(m, cb, lV+b9, eb)
hl:
	C9 = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+eb))) = uint8(C9)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cb
	*(*int32)(unsafe.Add(a, uint32(lS))) = cb
	W = eb
	goto F
hk:
	*(*int32)(unsafe.Add(a, uint32(lU))) = -1
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lZ
	gN = lZ
	goto gO
hj:
	l2 = -1
	cc = Fn5693(m, l0, l1, l2)
	a = m.M
	if cc < 0 {
		l4 = l2
		goto bA
	}
	if cc == 0 {
		goto hm
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cc+-1))))
	if Dd == 10 {
		goto hn
	}
hm:
	De = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, De, 16950429)
	a = m.M
	W = -1
	goto F
bA:
	W = l4
	goto F
hn:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cc
	Df = Fn5696(m, l1, l3, cc, lS)
	a = m.M
	l4 = Df
	goto bA
gS:
	l5 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = l5
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l6 = b + 140
	Dh = m.G0
	v = Dh - 128
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = -1
	Fn12665(m, v, 0)
	a = m.M
	Ry = Fn12667(m, v, 10, 1, 2147483648)
	a = m.M
	if l6 == l5 {
		goto ho
	}
	Di = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Dj = *(*int32)(unsafe.Add(a, uint32(v)+40))
	Dk = *(*int32)(unsafe.Add(a, uint32(v)+104))
	*(*int32)(unsafe.Add(a, uint32(l6))) = a9 + (Di - Dj) + Dk
ho:
	m.G0 = v + 128
	l7 = base.I32_wrap_i64(Ry)
	Dl = *(*int32)(unsafe.Add(a, _consts[17]))
	if Dl != 0 {
		goto hp
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(Dm))))
	switch Dn {
	case 0, 10:
		goto hq
	default:
	}
hp:
	l8 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = l8
	l9 = Fn1686(m, a9, l8, 10)
	a = m.M
	if l9 != 0 {
		gP = l9
		goto aA
	}
	Do = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Do, 16791066)
	a = m.M
	goto a
aA:
	mb = 8
	ba = *(*int32)(unsafe.Add(a, uint32(l1+mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	md = ba + mb
	cd = *(*int32)(unsafe.Add(a, uint32(md)))
	Dr = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	if cd != Dr {
		mf = mc
		gS = cd
		goto hr
	}
	me = int32(uint32(cd)>>3) + 6
	if uint32(cd^2147483647) < uint32(me) {
		goto aB
	}
	gQ = me + cd
	if 536870911 < uint32(gQ) {
		goto aB
	}
	gR = Fn2364(m, mc, gQ<<2)
	a = m.M
	if gR == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ba+24))) = gQ
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = gR
	Ds = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	mf = gR
	gS = Ds
hr:
	*(*int32)(unsafe.Add(a, uint32(md))) = gS + 1
	*(*int32)(unsafe.Add(a, uint32(mf+gS<<2))) = gP
	goto b
hq:
	if W != 3 {
		goto aC
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if Dp != 48 {
		goto aC
	}
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(a9+1))))
	if Dq&254 != 48 {
		goto aC
	}
	if l7 != 0 {
		goto hs
	}
	gO = 20150632
ht:
	if gO != 0 {
		gP = gO
		goto aA
	}
	goto a
aC:
	ma = Fn1648(m, l7)
	a = m.M
	if ma == 0 {
		goto a
	}
	gP = ma
	goto aA
hs:
	gO = 20150616
	goto ht
aB:
	Dt = *(*int32)(unsafe.Add(a, _consts[1]))
	Du = Fn1132(m, Dt)
	a = m.M
	goto a
hu:
	DB = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if DB != 0 {
		goto hv
	}
	DC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DC, 16950429)
	a = m.M
	X = -1
	goto E
bu:
	mm = *(*int32)(unsafe.Add(a, uint32(mi)))
	if mm < 0 {
		goto hu
	}
	if mm <= ce {
		goto hw
	}
	DA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DA, 16921336)
	a = m.M
	X = -1
	goto E
gL:
	ml = cf + 1
	if ml != gT {
		cf = ml
		goto gK
	}
	goto bu
gM:
	ec = mk + 1
	if ec == 0 {
		goto hx
	}
	base.MemoryCopy(m, cg, mj+ce, ec)
hx:
	Dz = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+ec))) = uint8(Dz)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cg
	*(*int32)(unsafe.Add(a, uint32(mg))) = cg
	X = ec
	goto E
hw:
	*(*int32)(unsafe.Add(a, uint32(mi))) = -1
	mn = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mn
	gT = mn
	goto gJ
hv:
	mo = -1
	ch = Fn5693(m, l0, l1, mo)
	a = m.M
	if ch < 0 {
		mq = mo
		goto bB
	}
	if ch == 0 {
		goto hy
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(mp+ch+-1))))
	if DD == 10 {
		goto hz
	}
hy:
	DE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DE, 16950429)
	a = m.M
	X = -1
	goto E
bB:
	X = mq
	goto E
hz:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ch
	DF = Fn5696(m, l1, mp, ch, mg)
	a = m.M
	mq = DF
	goto bB
gN:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ms = mr + X + -2
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	if DH != 76 {
		goto hA
	}
	DI = 0
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(DI)
hA:
	mt = 0
	mu = Fn1686(m, mr, mt, 10)
	a = m.M
	if mu == mt {
		goto a
	}
	mv = 8
	bb = *(*int32)(unsafe.Add(a, uint32(l1+mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	mx = bb + mv
	ci = *(*int32)(unsafe.Add(a, uint32(mx)))
	DJ = *(*int32)(unsafe.Add(a, uint32(bb+24)))
	if ci != DJ {
		mz = mw
		gW = ci
		goto hB
	}
	my = int32(uint32(ci)>>3) + 6
	if uint32(ci^2147483647) < uint32(my) {
		goto aD
	}
	gU = my + ci
	if 536870911 < uint32(gU) {
		goto aD
	}
	gV = Fn2364(m, mw, gU<<2)
	a = m.M
	if gV == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bb+24))) = gU
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = gV
	DK = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	mz = gV
	gW = DK
hB:
	*(*int32)(unsafe.Add(a, uint32(mx))) = gW + 1
	*(*int32)(unsafe.Add(a, uint32(mz+gW<<2))) = mu
	goto b
aD:
	DL = *(*int32)(unsafe.Add(a, _consts[1]))
	DM = Fn1132(m, DL)
	a = m.M
	goto a
hC:
	DV = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if DV != 0 {
		goto hD
	}
	DW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DW, 16950429)
	a = m.M
	az = -1
	goto D
bt:
	mG = *(*int32)(unsafe.Add(a, uint32(mC)))
	if mG < 0 {
		goto hC
	}
	if mG <= cj {
		goto hE
	}
	DU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DU, 16921336)
	a = m.M
	az = -1
	goto D
gG:
	mF = ck + 1
	if mF != gX {
		ck = mF
		goto gF
	}
	goto bt
gH:
	ed = mE + 1
	if ed == 0 {
		goto hF
	}
	base.MemoryCopy(m, cl, mD+cj, ed)
hF:
	DT = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+ed))) = uint8(DT)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cl
	*(*int32)(unsafe.Add(a, uint32(mA))) = cl
	az = ed
	goto D
hE:
	*(*int32)(unsafe.Add(a, uint32(mC))) = -1
	mH = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mH
	gX = mH
	goto gE
hD:
	mI = -1
	cm = Fn5693(m, l0, l1, mI)
	a = m.M
	if cm < 0 {
		mK = mI
		goto bC
	}
	if cm == 0 {
		goto hG
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(mJ+cm+-1))))
	if DX == 10 {
		goto hH
	}
hG:
	DY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, DY, 16950429)
	a = m.M
	az = -1
	goto D
bC:
	az = mK
	goto D
hH:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cm
	DZ = Fn5696(m, l1, mJ, cm, mA)
	a = m.M
	mK = DZ
	goto bC
gI:
	mL = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = mL
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gY = b + 140
	mM = *(*int32)(unsafe.Add(a, _consts[4]))
	D1 = m.G0
	f = D1 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, _consts[17])) = mL
	Rz = Fn5202(m, J, f+44)
	a = m.M
	D2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if D2 != J {
		d6 = Rz
		goto hI
	}
	RA = Fn5194(m, J, f+44)
	a = m.M
	d6 = RA
hI:
	mN = *(*int32)(unsafe.Add(a, _consts[17]))
	if mN != 48 {
		goto hJ
	}
	D3 = Fn4137(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
bD:
	d7 = float64(-1)
aE:
	if gY == 0 {
		gp = d7
		goto bE
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(gY))) = Ea
	gp = d7
bE:
	m.G0 = f + 48
	if base.F64_ne(gp, float64(-1)) != 0 {
		goto hK
	}
	mO = 0
	Eb = *(*int32)(unsafe.Add(a, _consts[1]))
	mP = *(*int32)(unsafe.Add(a, uint32(Eb+88)))
	if mP == mO {
		mQ = mO
		goto hL
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(mP+4)))
	mQ = Ec
hL:
	if mQ != 0 {
		goto a
	}
hK:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(Ed))))
	switch Ee {
	case 0, 10:
		goto hM
	default:
	}
	Ef = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Ef, 16802143)
	a = m.M
	goto a
hJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if gY != 0 {
		goto bF
	}
	if gZ == J {
		goto hN
	}
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if D4 == 0 {
		goto bF
	}
hN:
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	D5 = *(*int32)(unsafe.Add(a, _consts[3]))
	D6 = Fn4103(m, D5, 17045176, f)
	a = m.M
	gp = float64(-1)
	goto bE
bF:
	if gZ == J {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
		D7 = *(*int32)(unsafe.Add(a, _consts[3]))
		D8 = Fn4103(m, D7, 17045176, f+16)
		a = m.M
		goto bD
	}
	if mN != 68 {
		d7 = d6
		goto aE
	}
	if mM == 0 {
		d7 = d6
		goto aE
	}
	if base.F64_ge(base.F64_abs(d6), float64(1)) == 0 {
		d7 = d6
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	D9 = Fn4103(m, mM, 17045130, f+32)
	a = m.M
	goto bD
hM:
	Eg = 0
	ee = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[13])))
	if g0 == Eg {
		goto hO
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[13]))) = Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[14]))) = Ei + -1
	cn = g0
bG:
	Fn2197(m, cn)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(cn+8))) = gp
	g1 = cn
hP:
	if g1 == 0 {
		goto a
	}
	mS = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l1+mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	mU = bc + mS
	co = *(*int32)(unsafe.Add(a, uint32(mU)))
	Ek = *(*int32)(unsafe.Add(a, uint32(bc+24)))
	if co != Ek {
		mW = mT
		g4 = co
		goto hQ
	}
	mV = int32(uint32(co)>>3) + 6
	if uint32(co^2147483647) < uint32(mV) {
		goto aF
	}
	g2 = mV + co
	if 536870911 < uint32(g2) {
		goto aF
	}
	g3 = Fn2364(m, mT, g2<<2)
	a = m.M
	if g3 == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bc+24))) = g2
	*(*int32)(unsafe.Add(a, uint32(bc+12))) = g3
	El = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	mW = g3
	g4 = El
hQ:
	*(*int32)(unsafe.Add(a, uint32(mU))) = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(mW+g4<<2))) = g1
	goto b
hO:
	ef = Fn2372(m, 16)
	a = m.M
	if ef == 0 {
		Ej = Fn4137(m)
		a = m.M
		g1 = Ej
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(ef+4))) = 20182860
	mR = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < mR {
		cn = ef
		goto bG
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = mR + 1
	cn = ef
	goto bG
aF:
	Em = *(*int32)(unsafe.Add(a, _consts[1]))
	En = Fn1132(m, Em)
	a = m.M
	goto a
gx:
	g6 = b + 140
	aA = 8
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if cp <= 2147483639 {
		goto hR
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Eq, 17032977)
	a = m.M
	aB = -1
l:
	if aB < 0 {
		goto a
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m1 = Ex
	goto gy
hR:
	mY = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if mY < 0 {
		goto bH
	}
	if mY <= cp {
		goto hS
	}
	Er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Er, 16921336)
	a = m.M
	aB = -1
	goto l
bH:
	Et = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Et != 0 {
		goto hT
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Eu, 16950429)
	a = m.M
	aB = -1
	goto l
hS:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	mZ = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = mZ
	if mZ-cp < aA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cp + aA
	Es = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = Es + cp
	aB = aA
	goto l
hT:
	m0 = Fn5693(m, l0, l1, aA)
	a = m.M
	if !(0 <= m0) {
		aB = -1
		goto l
	}
	if !(uint32(aA) <= uint32(m0)) {
		Ev = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Ev, 16950429)
		a = m.M
		aB = -1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aA
	Ew = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = Ew
	aB = aA
	goto l
gB:
	eh = Fn2372(m, 16)
	a = m.M
	if eh == 0 {
		ED = Fn4137(m)
		a = m.M
		g8 = ED
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(eh+4))) = 20182860
	m5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < m5 {
		cq = eh
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = m5 + 1
	cq = eh
	goto bs
aw:
	EG = *(*int32)(unsafe.Add(a, _consts[1]))
	EH = Fn1132(m, EG)
	a = m.M
	goto a
gu:
	hd = b + 140
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if cs <= 2147483639 {
		goto hU
	}
	EN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, EN, 17032977)
	a = m.M
	aD = -1
m:
	if aD < 0 {
		goto a
	}
	EU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Y = EU
	goto gv
hU:
	nc = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if nc < 0 {
		goto bI
	}
	if nc <= cs {
		goto hV
	}
	EO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, EO, 16921336)
	a = m.M
	aD = -1
	goto m
bI:
	EQ = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if EQ != 0 {
		goto hW
	}
	ER = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ER, 16950429)
	a = m.M
	aD = -1
	goto m
hV:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	nd = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = nd
	if nd-cs < aC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cs + aC
	EP = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = EP + cs
	aD = aC
	goto m
hW:
	ne = Fn5693(m, l0, l1, aC)
	a = m.M
	if !(0 <= ne) {
		aD = -1
		goto m
	}
	if !(uint32(aC) <= uint32(ne)) {
		ES = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, ES, 16950429)
		a = m.M
		aD = -1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aC
	ET = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = ET
	aD = aC
	goto m
gw:
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	ei = E2 | E3<<16 | he | he>>31
	nf = 1048576
	if uint32(ei) < uint32(nf) {
		goto hX
	}
	ct = nf
hY:
	if -1 < ct {
		goto hZ
	}
	E4 = 0
	E5 = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, E5, 16907705)
	a = m.M
	j = E4
G:
	if j == 0 {
		goto a
	}
	hf = ct
	hh = 0
	Z = hf
	hg = hh
h0:
	E7 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	E8 = Fn5682(m, l0, l1, E7+hg, Z-hg)
	a = m.M
	if -1 < E8 {
		goto h1
	}
	nm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nm {
		goto a
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = nn
	if nn != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
hX:
	ct = ei
	goto hY
hZ:
	p = Fn2147(m, 20152128)
	a = m.M
	if p == 0 {
		j = 0
		goto G
	}
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(p+24))) = ng
	ej = Fn740(m, ng, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+28))) = ej
	if ej != 0 {
		goto h2
	}
	nh = *(*int32)(unsafe.Add(a, uint32(p)))
	if nh <= 1073741823 {
		goto h3
	}
	j = 0
	goto G
h2:
	nj = 16
	nk = ej + nj
	*(*int32)(unsafe.Add(a, uint32(p+20))) = nk
	*(*int32)(unsafe.Add(a, uint32(p+nj))) = nk
	nl = 8
	E6 = *(*int32)(unsafe.Add(a, uint32(ej+nl)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = E6
	*(*int32)(unsafe.Add(a, uint32(p+nl))) = ct
	j = p
	goto G
h3:
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ni
	if ni != 0 {
		j = 0
		goto G
	}
	Fn2144(m, p)
	a = m.M
	j = 0
	goto G
h4:
	nr = 8
	be = *(*int32)(unsafe.Add(a, uint32(l1+nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(be+12)))
	nt = be + nr
	cu = *(*int32)(unsafe.Add(a, uint32(nt)))
	Fa = *(*int32)(unsafe.Add(a, uint32(be+24)))
	if cu != Fa {
		hk = cu
		nv = ns
		goto h5
	}
	nu = int32(uint32(cu)>>3) + 6
	if uint32(cu^2147483647) < uint32(nu) {
		goto aG
	}
	hi = nu + cu
	if 536870911 < uint32(hi) {
		goto aG
	}
	hj = Fn2364(m, ns, hi<<2)
	a = m.M
	if hj == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(be+24))) = hi
	*(*int32)(unsafe.Add(a, uint32(be+12))) = hj
	Fb = *(*int32)(unsafe.Add(a, uint32(be+8)))
	hk = Fb
	nv = hj
h5:
	*(*int32)(unsafe.Add(a, uint32(nt))) = hk + 1
	*(*int32)(unsafe.Add(a, uint32(nv+hk<<2))) = j
	goto b
h1:
	if ei <= Z {
		goto h4
	}
	no = ei - Z
	if Z < no {
		goto h6
	}
	np = no
h7:
	nq = np + Z
	E9 = Fn644(m, j, nq)
	a = m.M
	if 0 <= E9 {
		hf = nq
		hh = Z
		Z = hf
		hg = hh
		goto h0
	}
	goto a
h6:
	np = Z
	goto h7
aG:
	Fc = *(*int32)(unsafe.Add(a, _consts[1]))
	Fd = Fn1132(m, Fc)
	a = m.M
	goto a
gt:
	nx = Fn572(m, nw)
	a = m.M
	if nx != 0 {
		goto h8
	}
	ny = 0
	Ff = *(*int32)(unsafe.Add(a, _consts[1]))
	nz = *(*int32)(unsafe.Add(a, uint32(Ff+88)))
	if nz == ny {
		nA = ny
		goto h9
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(nz+4)))
	nA = Fg
h9:
	if nA != 0 {
		goto a
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Fh, 16811635)
	a = m.M
	goto a
h8:
	nB = 8
	bf = *(*int32)(unsafe.Add(a, uint32(l1+nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	nD = bf + nB
	cv = *(*int32)(unsafe.Add(a, uint32(nD)))
	Fi = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	if cv != Fi {
		nF = nC
		hn = cv
		goto ia
	}
	nE = int32(uint32(cv)>>3) + 6
	if uint32(cv^2147483647) < uint32(nE) {
		goto aq
	}
	hl = nE + cv
	if 536870911 < uint32(hl) {
		goto aq
	}
	hm = Fn2364(m, nC, hl<<2)
	a = m.M
	if hm == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bf+24))) = hl
	*(*int32)(unsafe.Add(a, uint32(bf+12))) = hm
	Fj = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	nF = hm
	hn = Fj
ia:
	*(*int32)(unsafe.Add(a, uint32(nD))) = hn + 1
	*(*int32)(unsafe.Add(a, uint32(nF+hn<<2))) = nx
	goto b
gq:
	Fn = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	nJ = nH + -1
	el = *(*int32)(unsafe.Add(a, uint32(Fn+nJ<<2)))
	bg = Fn2001(m, el, 284)
	a = m.M
	if bg == 0 {
		goto a
	}
	nK = bg + 44
	Fo = *(*int32)(unsafe.Add(a, uint32(nK)))
	if Fo != 0 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = 1
	Fp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp+12)))
	*(*int32)(unsafe.Add(a, uint32(Fq+nJ<<2))) = bg
	nL = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nL {
		goto b
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = nM
	if nM != 0 {
		goto b
	}
	Fn2144(m, el)
	a = m.M
	goto b
gr:
	nI = 16944404
	goto gs
ib:
	nN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nN {
		goto b
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nO
	if nO != 0 {
		goto b
	}
	Fn2144(m, bg)
	a = m.M
	goto b
ic:
	Fz = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Fz != 0 {
		goto id
	}
	FA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, FA, 16950429)
	a = m.M
	K = -1
	goto C
bq:
	nV = *(*int32)(unsafe.Add(a, uint32(nR)))
	if nV < 0 {
		goto ic
	}
	if nV <= cw {
		goto ie
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Fy, 16921336)
	a = m.M
	K = -1
	goto C
gm:
	nU = cx + 1
	if nU != ho {
		cx = nU
		goto gl
	}
	goto bq
gn:
	em = nT + 1
	if em == 0 {
		goto ig
	}
	base.MemoryCopy(m, cy, nS+cw, em)
ig:
	Fx = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+em))) = uint8(Fx)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cy
	*(*int32)(unsafe.Add(a, uint32(nP))) = cy
	K = em
	goto C
ie:
	*(*int32)(unsafe.Add(a, uint32(nR))) = -1
	nW = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nW
	ho = nW
	goto gk
id:
	nX = -1
	cz = Fn5693(m, l0, l1, nX)
	a = m.M
	if cz < 0 {
		nZ = nX
		goto bJ
	}
	if cz == 0 {
		goto ih
	}
	nY = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(nY+cz+-1))))
	if FB == 10 {
		goto ii
	}
ih:
	FC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, FC, 16950429)
	a = m.M
	K = -1
	goto C
bJ:
	K = nZ
	goto C
ii:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cz
	FD = Fn5696(m, l1, nY, cz, nP)
	a = m.M
	nZ = FD
	goto bJ
gp:
	n1 = 0
	FG = m.G0
	L = FG - 32
	m.G0 = L
	N = Fn756(m, hp+1, K+-3, n1, L+28, L+24)
	a = m.M
	if N == n1 {
		goto bK
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if en != -1 {
		goto ij
	}
	c = N
c:
	m.G0 = L + 32
	if c == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if eo == 0 {
		eq = hq
		er = eo
		goto aH
	}
	if eo != hq&255 {
		eq = hq
		er = eo
		goto aH
	}
	hr = bh + 1
	hs = 16841825
ik:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if ep == 0 {
		eq = ht
		er = ep
		goto aH
	}
	n9 = 1
	if ep == ht&255 {
		hr = hr + n9
		hs = hs + n9
		goto ik
	}
	eq = ht
	er = ep
aH:
	if er-eq&255 != 0 {
		goto il
	}
	ok = c
im:
	ol = 8
	bi = *(*int32)(unsafe.Add(a, uint32(l1+ol)))
	om = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	on = bi + ol
	cA = *(*int32)(unsafe.Add(a, uint32(on)))
	FX = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	if cA != FX {
		op = om
		hw = cA
		goto in
	}
	oo = int32(uint32(cA)>>3) + 6
	if uint32(cA^2147483647) < uint32(oo) {
		goto aI
	}
	hu = oo + cA
	if 536870911 < uint32(hu) {
		goto aI
	}
	hv = Fn2364(m, om, hu<<2)
	a = m.M
	if hv == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bi+24))) = hu
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = hv
	FY = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	op = hv
	hw = FY
in:
	*(*int32)(unsafe.Add(a, uint32(on))) = hw + 1
	*(*int32)(unsafe.Add(a, uint32(op+hw<<2))) = ok
	goto b
bK:
	c = 0
	goto c
ij:
	n2 = *(*int32)(unsafe.Add(a, _consts[21]))
	if en < 256 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	FH = Fn3415(m, n2, 1, 17053085, L)
	a = m.M
	if FH <= -1 {
		goto ip
	}
	c = N
	goto c
bL:
	Fn2144(m, N)
	a = m.M
	goto bK
io:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = en
	FI = Fn3415(m, n2, 1, 17053174, L+16)
	a = m.M
	if FI <= -1 {
		goto iq
	}
	c = N
	goto c
ip:
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n4 {
		c = n3
		goto c
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n5
	if n5 == 0 {
		goto bL
	}
	c = n3
	goto c
iq:
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n7 {
		c = n6
		goto c
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n8
	if n8 != 0 {
		c = n6
		goto c
	}
	goto bL
il:
	es = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	FJ = m.G0
	O = FJ - 48
	m.G0 = O
	if c != 0 {
		goto ir
	}
	Fn4147(m, 16960939, 3475)
	a = m.M
	aa = 0
n:
	m.G0 = O + 48
	oi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oi {
		goto bM
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oj
	if oj != 0 {
		goto bM
	}
	Fn2144(m, c)
	a = m.M
bM:
	if aa == 0 {
		goto a
	}
	ok = aa
	goto im
ir:
	FK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	oa = *(*int32)(unsafe.Add(a, uint32(FK+84)))
	if oa&134217728 == 0 {
		goto is
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ob != 0 {
		goto it
	}
	oc = 0
	FL = Fn3078(m, bh, es)
	a = m.M
	if FL < oc {
		goto iu
	}
	od = 20275416
iv:
	aa = od
	goto n
is:
	if oa&268435456 == 0 {
		goto iw
	}
	FN = 0
	FO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, FO, 16948094)
	a = m.M
	aa = FN
	goto n
it:
	FM = Fn3079(m, c+16, ob, bh, es)
	a = m.M
	aa = FM
	goto n
iu:
	od = oc
	goto iv
iw:
	oe = 0
	FP = Fn516(m, c, O+4, oe)
	a = m.M
	if !(-1 < FP) {
		FQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
		FR = *(*int32)(unsafe.Add(a, uint32(FQ+12)))
		*(*int32)(unsafe.Add(a, uint32(O))) = FR
		FS = *(*int32)(unsafe.Add(a, _consts[0]))
		FT = Fn4103(m, FS, 16944078, O)
		a = m.M
		aa = oe
		goto n
	}
	of = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if of != 0 {
		goto ix
	}
	Fn515(m, O+4)
	a = m.M
	og = 0
	FU = Fn3078(m, bh, es)
	a = m.M
	if FU < og {
		goto iy
	}
	oh = 20275416
iz:
	aa = oh
	goto n
ix:
	FV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	FW = Fn3079(m, FV, of, bh, es)
	a = m.M
	Fn515(m, O+4)
	a = m.M
	aa = FW
	goto n
iy:
	oh = og
	goto iz
aI:
	FZ = *(*int32)(unsafe.Add(a, _consts[1]))
	F0 = Fn1132(m, FZ)
	a = m.M
	goto a
iA:
	F7 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if F7 != 0 {
		goto iB
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, F8, 16950429)
	a = m.M
	ab = -1
	goto B
bp:
	ow = *(*int32)(unsafe.Add(a, uint32(os)))
	if ow < 0 {
		goto iA
	}
	if ow <= cB {
		goto iC
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, F6, 16921336)
	a = m.M
	ab = -1
	goto B
gh:
	ov = cC + 1
	if ov != hx {
		cC = ov
		goto gg
	}
	goto bp
gi:
	et = ou + 1
	if et == 0 {
		goto iD
	}
	base.MemoryCopy(m, cD, ot+cB, et)
iD:
	F5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cD+et))) = uint8(F5)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cD
	*(*int32)(unsafe.Add(a, uint32(oq))) = cD
	ab = et
	goto B
iC:
	*(*int32)(unsafe.Add(a, uint32(os))) = -1
	ox = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ox
	hx = ox
	goto gf
iB:
	oy = -1
	cE = Fn5693(m, l0, l1, oy)
	a = m.M
	if cE < 0 {
		oA = oy
		goto bN
	}
	if cE == 0 {
		goto iE
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(oz+cE+-1))))
	if F9 == 10 {
		goto iF
	}
iE:
	Ga = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Ga, 16950429)
	a = m.M
	ab = -1
	goto B
bN:
	ab = oA
	goto B
iF:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cE
	Gb = Fn5696(m, l1, oz, cE, oq)
	a = m.M
	oA = Gb
	goto bN
gj:
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oB = 0
	oC = Fn3135(m, Gd, ab+-1, oB, oB)
	a = m.M
	if oC == 0 {
		goto a
	}
	oD = 8
	bj = *(*int32)(unsafe.Add(a, uint32(l1+oD)))
	oE = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	oF = bj + oD
	cF = *(*int32)(unsafe.Add(a, uint32(oF)))
	Ge = *(*int32)(unsafe.Add(a, uint32(bj+24)))
	if cF != Ge {
		oH = oE
		hA = cF
		goto iG
	}
	oG = int32(uint32(cF)>>3) + 6
	if uint32(cF^2147483647) < uint32(oG) {
		goto aJ
	}
	hy = oG + cF
	if 536870911 < uint32(hy) {
		goto aJ
	}
	hz = Fn2364(m, oE, hy<<2)
	a = m.M
	if hz == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj+24))) = hy
	*(*int32)(unsafe.Add(a, uint32(bj+12))) = hz
	Gf = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	oH = hz
	hA = Gf
iG:
	*(*int32)(unsafe.Add(a, uint32(oF))) = hA + 1
	*(*int32)(unsafe.Add(a, uint32(oH+hA<<2))) = oC
	goto b
aJ:
	Gg = *(*int32)(unsafe.Add(a, _consts[1]))
	Gh = Fn1132(m, Gg)
	a = m.M
	goto a
ge:
	eu = oL + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = eu
	hB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(hB+16))) = base.B2i32(eu != oM)
	Gq = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	oN = Gq + eu<<2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	if eu == oM {
		oP = oJ
		goto iH
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(oN+-4)))
	oP = Gr
iH:
	*(*int32)(unsafe.Add(a, uint32(hB+20))) = oP
	if oO < 0 {
		goto a
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(hB+8)))
	Gt = Fn5685(m, l0, l1, Gs-oO)
	a = m.M
	if 0 <= Gt {
		goto b
	}
	goto a
iI:
	hD = oR
	goto gc
ga:
	oS = Fn4220(m, 20187664)
	a = m.M
	if oS == 0 {
		goto iI
	}
	aE = oS
	goto gb
f9:
	ex = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = ex
	cH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(cH+16))) = base.B2i32(ex != o7)
	GB = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	o8 = GB + ex<<2
	aF = *(*int32)(unsafe.Add(a, uint32(o8)))
	if ex == o7 {
		o9 = o4
		goto iJ
	}
	GC = *(*int32)(unsafe.Add(a, uint32(o8+-4)))
	o9 = GC
iJ:
	*(*int32)(unsafe.Add(a, uint32(cH+20))) = o9
	if aF < 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	ac = pa - aF
	if -1 < ac {
		goto iK
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	cI = 0
bO:
	if cI == 0 {
		goto a
	}
	if ac < 1 {
		goto bP
	}
	pn = ac & 3
	po = 12
	pp = *(*int32)(unsafe.Add(a, uint32(cI+po)))
	pq = *(*int32)(unsafe.Add(a, uint32(cH+po)))
	if 4294967292 < uint32(aF-pa) {
		pv = 0
		pw = aF
		goto iL
	}
	hI = 0
	eA = hI
	pr = hI
iM:
	eB = pp + eA
	eC = pq + aF<<2 + eA
	GI = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = GI
	ps = 4
	GJ = *(*int32)(unsafe.Add(a, uint32(eC+ps)))
	*(*int32)(unsafe.Add(a, uint32(eB+ps))) = GJ
	pt = 8
	GK = *(*int32)(unsafe.Add(a, uint32(eC+pt)))
	*(*int32)(unsafe.Add(a, uint32(eB+pt))) = GK
	pu = 12
	GL = *(*int32)(unsafe.Add(a, uint32(eC+pu)))
	*(*int32)(unsafe.Add(a, uint32(eB+pu))) = GL
	eD = pr + -4
	if hI-ac&2147483644 != eD {
		eA = eA + 16
		pr = eD
		goto iM
	}
	if pn == 0 {
		goto bP
	}
	pv = 0 - eD
	pw = aF - eD
iL:
	px = 2
	hJ = pq + pw<<(uint(px)%32)
	hK = pp + pv<<(uint(px)%32)
	py = pn
iN:
	GM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = GM
	pz = 4
	pA = py + -1
	if pA != 0 {
		hJ = hJ + pz
		hK = hK + pz
		py = pA
		goto iN
	}
bP:
	hL = 8
	*(*int32)(unsafe.Add(a, uint32(cH+hL))) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(l1+hL)))
	pB = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	pC = bl + hL
	cJ = *(*int32)(unsafe.Add(a, uint32(pC)))
	GN = *(*int32)(unsafe.Add(a, uint32(bl+24)))
	if cJ != GN {
		pE = pB
		hO = cJ
		goto iO
	}
	pD = int32(uint32(cJ)>>3) + 6
	if uint32(cJ^2147483647) < uint32(pD) {
		goto ao
	}
	hM = pD + cJ
	if 536870911 < uint32(hM) {
		goto ao
	}
	hN = Fn2364(m, pB, hM<<2)
	a = m.M
	if hN == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bl+24))) = hM
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = hN
	GO = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	pE = hN
	hO = GO
iO:
	*(*int32)(unsafe.Add(a, uint32(pC))) = hO + 1
	*(*int32)(unsafe.Add(a, uint32(pE+hO<<2))) = cI
	goto b
iK:
	pb = 0
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[6])))
	if ez == pb {
		goto iP
	}
	GD = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[6]))) = GD
	GE = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7]))) = GE + -1
	Fn2197(m, ez)
	a = m.M
	q = ez
iQ:
	if ac != 0 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
iS:
	ph = *(*int32)(unsafe.Add(a, _consts[5]))
	pi = *(*int32)(unsafe.Add(a, uint32(ph+3836)))
	pj = pi + 4
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	hH = q + -8
	*(*int32)(unsafe.Add(a, uint32(pk))) = hH
	pl = q + -4
	GG = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pk | GG&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ac
	pm = ph + 3824
	GH = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = GH + 1
	*(*int32)(unsafe.Add(a, uint32(hH))) = pi
	*(*int32)(unsafe.Add(a, uint32(pj))) = hH
	cI = q
	goto bO
bQ:
	cI = pg
	goto bO
iP:
	pc = Fn4220(m, 20187664)
	a = m.M
	if pc == 0 {
		pg = pb
		goto bQ
	}
	q = pc
	goto iQ
iR:
	pd = Fn2363(m, ac, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = pd
	if pd != 0 {
		goto iS
	}
	pe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < pe {
		goto bR
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pf
	if pf != 0 {
		goto bR
	}
	Fn2144(m, q)
	a = m.M
bR:
	GF = Fn4137(m)
	a = m.M
	pg = GF
	goto bQ
f5:
	pF = Fn4220(m, 20190240)
	a = m.M
	if pF != 0 {
		ad = pF
		goto f6
	}
	Fn1777(m, 20193444)
	a = m.M
	hQ = 0
	goto f7
f4:
	eG = pU + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = eG
	hU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(hU+16))) = base.B2i32(eG != pV)
	GX = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	pW = GX + eG<<2
	aG = *(*int32)(unsafe.Add(a, uint32(pW)))
	if eG == pV {
		pX = pS
		goto iT
	}
	GY = *(*int32)(unsafe.Add(a, uint32(pW+-4)))
	pX = GY
iT:
	*(*int32)(unsafe.Add(a, uint32(hU+20))) = pX
	if aG < 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU+8)))
	GZ = 0
	eH = *(*int32)(unsafe.Add(a, _consts[5]))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[11])))
	if eI == GZ {
		goto iU
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[11]))) = G1
	G2 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[12]))) = G2 + -1
	Fn2197(m, eI)
	a = m.M
	ae = eI
iV:
	pZ = 0
	p0 = *(*int32)(unsafe.Add(a, _consts[5]))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0+3836)))
	p2 = p1 + 4
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	hW = ae + -8
	*(*int32)(unsafe.Add(a, uint32(p3))) = hW
	p4 = ae + -4
	G3 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p3 | G3&3
	*(*int32)(unsafe.Add(a, uint32(ae+28))) = pZ
	*(*int32)(unsafe.Add(a, uint32(ae+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = pZ
	p5 = p0 + 3824
	G4 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = G4 + 1
	*(*int32)(unsafe.Add(a, uint32(hW))) = p1
	*(*int32)(unsafe.Add(a, uint32(p2))) = hW
	r = ae
iW:
	if r == 0 {
		goto a
	}
	if (hV-aG)&1 == 0 {
		goto iX
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, G5, 16972475)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < p6 {
		goto a
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = p7
	if p7 != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
iU:
	pY = Fn4220(m, 20190240)
	a = m.M
	if pY != 0 {
		ae = pY
		goto iV
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto iW
iX:
	p8 = aG + 1
	if hV <= p8 {
		goto iY
	}
	hX = aG << 2
	p9 = p8
iZ:
	G6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6+12)))
	qa = G7 + hX
	hY = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = 4
	hZ = *(*int32)(unsafe.Add(a, uint32(qa+qb)))
	h0 = *(*int32)(unsafe.Add(a, uint32(r+qb)))
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+87))))
	if G8&32 != 0 {
		goto i0
	}
	if h0 == 20193232 {
		goto i1
	}
	G9 = Fn2627(m, h0, 20193232)
	a = m.M
	if G9 == 0 {
		goto i2
	}
i1:
	Ha = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Ha, 16792923)
	a = m.M
	h1 = -1
bS:
	if h1 <= -1 {
		goto i3
	}
	qe = p9 + 2
	if !(hV <= qe) {
		hX = hX + 8
		p9 = qe
		goto iZ
	}
iY:
	qh = 8
	eJ = *(*int32)(unsafe.Add(a, uint32(l1+qh)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+qh)))
	if eK <= aG {
		bn = eK
		aH = eJ
		goto i4
	}
	qi = eK
	h2 = eK<<2 + -4
i5:
	qj = qi + -1
	Hc = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	qk = Hc + h2
	eL = *(*int32)(unsafe.Add(a, uint32(qk)))
	if eL == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(qk))) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ql {
		goto aK
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = qm
	if qm != 0 {
		goto aK
	}
	Fn2144(m, eL)
	a = m.M
aK:
	if aG < qj {
		qi = qj
		h2 = h2 + -4
		goto i5
	}
	h3 = 8
	*(*int32)(unsafe.Add(a, uint32(eJ+h3))) = aG
	qn = *(*int32)(unsafe.Add(a, uint32(l1+h3)))
	Hd = *(*int32)(unsafe.Add(a, uint32(qn+h3)))
	bn = Hd
	aH = qn
i4:
	qo = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	He = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	if bn != He {
		h6 = bn
		qq = qo
		goto i6
	}
	qp = int32(uint32(bn)>>3) + 6
	if uint32(bn^2147483647) < uint32(qp) {
		goto am
	}
	h4 = qp + bn
	if 536870911 < uint32(h4) {
		goto am
	}
	h5 = Fn2364(m, qo, h4<<2)
	a = m.M
	if h5 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aH+24))) = h4
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = h5
	Hf = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	h6 = Hf
	qq = h5
i6:
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = h6 + 1
	*(*int32)(unsafe.Add(a, uint32(qq+h6<<2))) = r
	goto b
i3:
	qf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qf {
		goto a
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qg
	if qg != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
i0:
	qc = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < qc {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = qc + 1
i7:
	qd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < qd {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qd + 1
i8:
	Hb = Fn1792(m, r, hY, hZ)
	a = m.M
	h1 = Hb
	goto bS
i2:
	Fn4147(m, 16960634, 2799)
	a = m.M
	h1 = -1
	goto bS
f1:
	cM = qE + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(cN+16))) = base.B2i32(cM != qF)
	Hl = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	qG = Hl + cM<<2
	e = *(*int32)(unsafe.Add(a, uint32(qG)))
	if cM == qF {
		id = qC
		goto i9
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(qG+-4)))
	id = Hm
i9:
	*(*int32)(unsafe.Add(a, uint32(cN+20))) = id
	if e < 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	if eM < e {
		goto ja
	}
	if id < e {
		goto jb
	}
ja:
	Hn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cM != 0 {
		goto jc
	}
	qH = 16785995
jd:
	Fn4116(m, Hn, qH)
	a = m.M
	goto a
jb:
	Ho = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	eN = *(*int32)(unsafe.Add(a, uint32(Ho+e<<2+-4)))
	ie = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	if ie == 20213584 {
		il = eM
		im = cN
		goto je
	}
	qI = 20213584
	ig = *(*int32)(unsafe.Add(a, uint32(ie+172)))
	if ig != 0 {
		goto jf
	}
	ih = ie
jg:
	if ih != qI {
		goto jh
	}
	ik = 1
bT:
	if ik == 0 {
		goto ji
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Hq = *(*int32)(unsafe.Add(a, uint32(eO+20)))
	if e < Hq {
		goto ey
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	il = Hr
	im = eO
je:
	x = il - e
	if x != 0 {
		goto jj
	}
	y = 20309452
aL:
	if y == 0 {
		goto a
	}
	if x < 1 {
		goto bU
	}
	qX = x & 3
	qY = *(*int32)(unsafe.Add(a, uint32(im+12)))
	if 4294967292 < uint32(e-il) {
		q1 = e
		q2 = 0
		goto jk
	}
	ip = 0
	eR = ip
	qZ = ip
jl:
	eS = y + eR
	q0 = 16
	eT = qY + e<<2 + eR
	Hy = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS+q0))) = Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(eT+4)))
	*(*int32)(unsafe.Add(a, uint32(eS+20))) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(eT+8)))
	*(*int32)(unsafe.Add(a, uint32(eS+24))) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(eT+12)))
	*(*int32)(unsafe.Add(a, uint32(eS+28))) = HB
	eU = qZ + -4
	if ip-x&2147483644 != eU {
		eR = eR + q0
		qZ = eU
		goto jl
	}
	if qX == 0 {
		goto bU
	}
	q1 = e - eU
	q2 = 0 - eU
jk:
	q3 = 2
	iq = qY + q1<<(uint(q3)%32)
	ir = y + q2<<(uint(q3)%32) + 16
	q4 = qX
jm:
	HC = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = HC
	q5 = 4
	q6 = q4 + -1
	if q6 != 0 {
		iq = iq + q5
		ir = ir + q5
		q4 = q6
		goto jm
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(im+8))) = e
	q7 = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	if q7 == 20213584 {
		goto bV
	}
	HD = Fn2627(m, q7, 20213584)
	a = m.M
	if HD != 0 {
		goto bV
	}
	Fn4147(m, 16960608, 3172)
	a = m.M
	q8 = -1
jn:
	q9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < q9 {
		goto bW
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ra
	if ra != 0 {
		goto bW
	}
	Fn2144(m, y)
	a = m.M
bW:
	if 0 <= q8 {
		goto b
	}
	goto a
jc:
	qH = 16944404
	goto jd
ji:
	af = Fn2167(m, eN, 20283900)
	a = m.M
	if af == 0 {
		goto a
	}
	if uint32(eM) <= uint32(e) {
		goto bX
	}
	is = e << 2
	eV = e
jo:
	HF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	HG = *(*int32)(unsafe.Add(a, uint32(HF+12)))
	eW = *(*int32)(unsafe.Add(a, uint32(HG+is)))
	eX = Fn862(m, af, eW)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < rb {
		goto bY
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = rc
	if rc != 0 {
		goto bY
	}
	Fn2144(m, eW)
	a = m.M
bY:
	if eX != 0 {
		goto jp
	}
	rd = eV + 1
	re = 8
	eY = *(*int32)(unsafe.Add(a, uint32(l1+re)))
	it = *(*int32)(unsafe.Add(a, uint32(eY+re)))
	if it <= rd {
		rl = eY
		goto jq
	}
	iu = it<<2 + -4
	rf = it + -1
jr:
	HH = *(*int32)(unsafe.Add(a, uint32(eY+12)))
	rg = HH + iu
	eZ = *(*int32)(unsafe.Add(a, uint32(rg)))
	if eZ == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(rg))) = 0
	rh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rh {
		goto aM
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ri
	if ri != 0 {
		goto aM
	}
	Fn2144(m, eZ)
	a = m.M
aM:
	rj = rf + -1
	if eV < rj {
		iu = iu + -4
		rf = rj
		goto jr
	}
	rk = 8
	*(*int32)(unsafe.Add(a, uint32(eY+rk))) = rd
	HI = *(*int32)(unsafe.Add(a, uint32(l1+rk)))
	rl = HI
jq:
	*(*int32)(unsafe.Add(a, uint32(rl+8))) = e
	rm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rm {
		goto a
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rn
	if rn != 0 {
		goto a
	}
	Fn2144(m, af)
	a = m.M
	goto a
aN:
	ik = ij
	goto bT
jf:
	qK = 0
	qL = *(*int32)(unsafe.Add(a, uint32(ig+8)))
	if qL < 1 {
		ij = qK
		goto aN
	}
	ii = ig + 16
	qM = qL
js:
	Hp = *(*int32)(unsafe.Add(a, uint32(ii)))
	if Hp == qI {
		goto jt
	}
	qN = qM + -1
	if qN == 0 {
		ij = qK
		goto aN
	}
	ii = ii + 4
	qM = qN
	goto js
ju:
	ij = 0
	goto aN
jh:
	qJ = *(*int32)(unsafe.Add(a, uint32(ih+128)))
	if qJ != 0 {
		ih = qJ
		goto jg
	}
	goto ju
jt:
	ik = 1
	goto bT
jj:
	if !(-1 < x) {
		Fn4147(m, 16960884, 40)
		a = m.M
		y = 0
		goto aL
	}
	if 20 < uint32(x) {
		goto jv
	}
	Hs = 0
	Ht = *(*int32)(unsafe.Add(a, _consts[5]))
	eP = Ht + x<<3
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[22])))
	if eQ == Hs {
		goto bZ
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[22]))) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23]))) = Hv + -1
	Fn2197(m, eQ)
	a = m.M
	in = eQ
jw:
	*(*int32)(unsafe.Add(a, uint32(in+12))) = -1
	cO = in
jx:
	qQ = x << 2
	if qQ == 0 {
		goto jy
	}
	base.MemoryFill(m, cO+16, int32(0), qQ)
jy:
	qR = *(*int32)(unsafe.Add(a, _consts[5]))
	qS = *(*int32)(unsafe.Add(a, uint32(qR+3836)))
	qT = qS + 4
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	io = cO + -8
	*(*int32)(unsafe.Add(a, uint32(qU))) = io
	qV = cO + -4
	Hw = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qU | Hw&3
	qW = qR + 3824
	Hx = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = Hx + 1
	*(*int32)(unsafe.Add(a, uint32(io))) = qS
	*(*int32)(unsafe.Add(a, uint32(qT))) = io
	y = cO
	goto aL
b0:
	y = 0
	goto aL
jz:
	qP = Fn4137(m)
	a = m.M
	if qP != 0 {
		cO = qP
		goto jx
	}
	goto b0
bZ:
	qO = Fn4222(m, 20216096, x)
	a = m.M
	if qO != 0 {
		in = qO
		goto jw
	}
	goto b0
jv:
	if 536870907 < uint32(x) {
		goto jz
	}
	goto bZ
bV:
	HE = Fn2453(m, eN, y)
	a = m.M
	q8 = HE
	goto jn
bX:
	rr = 8
	HJ = *(*int32)(unsafe.Add(a, uint32(l1+rr)))
	*(*int32)(unsafe.Add(a, uint32(HJ+rr))) = e
	rs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rs {
		goto b
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rt
	if rt != 0 {
		goto b
	}
	Fn2144(m, af)
	a = m.M
	goto b
jp:
	ro = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ro {
		goto b1
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = rp
	if rp != 0 {
		goto b1
	}
	Fn2144(m, eX)
	a = m.M
b1:
	rq = eV + 1
	if eM != rq {
		is = is + 4
		eV = rq
		goto jo
	}
	goto bX
f0:
	cP = rw + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(cQ+16))) = base.B2i32(cP != rx)
	HL = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	ry = HL + cP<<2
	ag = *(*int32)(unsafe.Add(a, uint32(ry)))
	if cP == rx {
		iv = ru
		goto jA
	}
	HM = *(*int32)(unsafe.Add(a, uint32(ry+-4)))
	iv = HM
jA:
	*(*int32)(unsafe.Add(a, uint32(cQ+20))) = iv
	if ag < 0 {
		goto a
	}
	if iv <= ag {
		goto jB
	}
	HN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cP != 0 {
		goto jC
	}
	rz = 16785995
jD:
	Fn4116(m, HN, rz)
	a = m.M
	goto a
jB:
	rA = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	z = rA - ag
	if z != 0 {
		goto jE
	}
	A = 20309452
aO:
	if A == 0 {
		goto a
	}
	if z < 1 {
		goto b2
	}
	rK = z & 3
	rL = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if 4294967292 < uint32(ag-rA) {
		rO = 0
		rP = ag
		goto jF
	}
	iy = 0
	e2 = iy
	rM = iy
jG:
	e3 = A + e2
	rN = 16
	e4 = rL + ag<<2 + e2
	HU = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3+rN))) = HU
	HV = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	*(*int32)(unsafe.Add(a, uint32(e3+20))) = HV
	HW = *(*int32)(unsafe.Add(a, uint32(e4+8)))
	*(*int32)(unsafe.Add(a, uint32(e3+24))) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(e4+12)))
	*(*int32)(unsafe.Add(a, uint32(e3+28))) = HX
	e5 = rM + -4
	if iy-z&2147483644 != e5 {
		e2 = e2 + rN
		rM = e5
		goto jG
	}
	if rK == 0 {
		goto b2
	}
	rO = 0 - e5
	rP = ag - e5
jF:
	rQ = 2
	iz = rL + rP<<(uint(rQ)%32)
	iA = A + rO<<(uint(rQ)%32) + 16
	rR = rK
jH:
	HY = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = HY
	rS = 4
	rT = rR + -1
	if rT != 0 {
		iz = iz + rS
		iA = iA + rS
		rR = rT
		goto jH
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = ag
	rU = Fn2461(m, A)
	a = m.M
	rV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rV {
		goto b3
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rW
	if rW != 0 {
		goto b3
	}
	Fn2144(m, A)
	a = m.M
b3:
	if rU == 0 {
		goto a
	}
	rX = 8
	bp = *(*int32)(unsafe.Add(a, uint32(l1+rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	rZ = bp + rX
	cS = *(*int32)(unsafe.Add(a, uint32(rZ)))
	HZ = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	if cS != HZ {
		r1 = rY
		iD = cS
		goto jI
	}
	r0 = int32(uint32(cS)>>3) + 6
	if uint32(cS^2147483647) < uint32(r0) {
		goto ak
	}
	iB = r0 + cS
	if 536870911 < uint32(iB) {
		goto ak
	}
	iC = Fn2364(m, rY, iB<<2)
	a = m.M
	if iC == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bp+24))) = iB
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = iC
	H0 = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	r1 = iC
	iD = H0
jI:
	*(*int32)(unsafe.Add(a, uint32(rZ))) = iD + 1
	*(*int32)(unsafe.Add(a, uint32(r1+iD<<2))) = rU
	goto b
jC:
	rz = 16944404
	goto jD
jE:
	if !(-1 < z) {
		Fn4147(m, 16960884, 40)
		a = m.M
		A = 0
		goto aO
	}
	if 20 < uint32(z) {
		goto jJ
	}
	HO = 0
	HP = *(*int32)(unsafe.Add(a, _consts[5]))
	e0 = HP + z<<3
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[22])))
	if e1 == HO {
		goto b4
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[22]))) = HQ
	HR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23]))) = HR + -1
	Fn2197(m, e1)
	a = m.M
	iw = e1
jK:
	*(*int32)(unsafe.Add(a, uint32(iw+12))) = -1
	cR = iw
jL:
	rD = z << 2
	if rD == 0 {
		goto jM
	}
	base.MemoryFill(m, cR+16, int32(0), rD)
jM:
	rE = *(*int32)(unsafe.Add(a, _consts[5]))
	rF = *(*int32)(unsafe.Add(a, uint32(rE+3836)))
	rG = rF + 4
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	ix = cR + -8
	*(*int32)(unsafe.Add(a, uint32(rH))) = ix
	rI = cR + -4
	HS = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rH | HS&3
	rJ = rE + 3824
	HT = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = HT + 1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rF
	*(*int32)(unsafe.Add(a, uint32(rG))) = ix
	A = cR
	goto aO
b5:
	A = 0
	goto aO
jN:
	rC = Fn4137(m)
	a = m.M
	if rC != 0 {
		cR = rC
		goto jL
	}
	goto b5
b4:
	rB = Fn4222(m, 20216096, z)
	a = m.M
	if rB != 0 {
		iw = rB
		goto jK
	}
	goto b5
jJ:
	if 536870907 < uint32(z) {
		goto jN
	}
	goto b4
fZ:
	bq = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(r3))) = bq
	cT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(cT+16))) = base.B2i32(bq != r5)
	H2 = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	r6 = H2 + bq<<2
	e6 = *(*int32)(unsafe.Add(a, uint32(r6)))
	if bq == r5 {
		iE = r2
		goto jO
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(r6+-4)))
	iE = H3
jO:
	*(*int32)(unsafe.Add(a, uint32(cT+20))) = iE
	if e6 < 0 {
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	r8 = r7 - e6
	if 0 < r8 {
		goto jP
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bq != 0 {
		goto jQ
	}
	r9 = 16785995
jR:
	Fn4116(m, H4, r9)
	a = m.M
	goto a
jP:
	cU = e6 + 1
	if iE <= cU {
		goto jS
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bq != 0 {
		goto jT
	}
	sa = 16785995
jU:
	Fn4116(m, H5, sa)
	a = m.M
	goto a
jQ:
	r9 = 16944404
	goto jR
jS:
	B = r7 - cU
	if B != 0 {
		goto jV
	}
	h = 20309452
aP:
	if h == 0 {
		goto a
	}
	if B < 1 {
		goto b6
	}
	sk = 3
	sl = B & sk
	sm = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	if uint32(r8+-2) < uint32(sk) {
		so = 0
		sp = cU
		goto jW
	}
	iH = 0
	e9 = iH
	sn = iH
jX:
	fa = h + e9
	iI = 16
	fb = sm + e6<<2 + e9
	Ic = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	*(*int32)(unsafe.Add(a, uint32(fa+iI))) = Ic
	Id = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	*(*int32)(unsafe.Add(a, uint32(fa+20))) = Id
	Ie = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	*(*int32)(unsafe.Add(a, uint32(fa+24))) = Ie
	If = *(*int32)(unsafe.Add(a, uint32(fb+iI)))
	*(*int32)(unsafe.Add(a, uint32(fa+28))) = If
	fc = sn + -4
	if iH-B&2147483644 != fc {
		e9 = e9 + iI
		sn = fc
		goto jX
	}
	if sl == 0 {
		goto b6
	}
	so = 0 - fc
	sp = cU - fc
jW:
	sq = 2
	iJ = sm + sp<<(uint(sq)%32)
	iK = h + so<<(uint(sq)%32) + 16
	sr = sl
jY:
	Ig = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = Ig
	ss = 4
	st = sr + -1
	if st != 0 {
		iJ = iJ + ss
		iK = iK + ss
		sr = st
		goto jY
	}
b6:
	iL = 8
	*(*int32)(unsafe.Add(a, uint32(cT+iL))) = cU
	fd = *(*int32)(unsafe.Add(a, uint32(l1+iL)))
	su = fd + iL
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	Ih = *(*int32)(unsafe.Add(a, uint32(fd+20)))
	if Ih < sv {
		goto jZ
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Ij = *(*int32)(unsafe.Add(a, uint32(fd+16)))
	if Ij != 0 {
		goto j0
	}
	sw = 16785995
j1:
	Fn4116(m, Ii, sw)
	a = m.M
	br = 0
S:
	sF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sF {
		goto b7
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = sG
	if sG != 0 {
		goto b7
	}
	Fn2144(m, h)
	a = m.M
b7:
	if br == 0 {
		goto a
	}
	sH = 8
	bs = *(*int32)(unsafe.Add(a, uint32(l1+sH)))
	sI = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	sJ = bs + sH
	cX = *(*int32)(unsafe.Add(a, uint32(sJ)))
	Iw = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	if cX != Iw {
		sL = sI
		iQ = cX
		goto j2
	}
	sK = int32(uint32(cX)>>3) + 6
	if uint32(cX^2147483647) < uint32(sK) {
		goto aj
	}
	iO = sK + cX
	if 536870911 < uint32(iO) {
		goto aj
	}
	iP = Fn2364(m, sI, iO<<2)
	a = m.M
	if iP == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bs+24))) = iO
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = iP
	Ix = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	sL = iP
	iQ = Ix
j2:
	*(*int32)(unsafe.Add(a, uint32(sJ))) = iQ + 1
	*(*int32)(unsafe.Add(a, uint32(sL+iQ<<2))) = br
	goto b
jT:
	sa = 16944404
	goto jU
jV:
	if !(-1 < B) {
		Fn4147(m, 16960884, 40)
		a = m.M
		h = 0
		goto aP
	}
	if 20 < uint32(B) {
		goto j3
	}
	H6 = 0
	H7 = *(*int32)(unsafe.Add(a, _consts[5]))
	e7 = H7 + B<<3
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[22])))
	if e8 == H6 {
		goto b8
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[22]))) = H8
	H9 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[23]))) = H9 + -1
	Fn2197(m, e8)
	a = m.M
	iF = e8
j4:
	*(*int32)(unsafe.Add(a, uint32(iF+12))) = -1
	cV = iF
j5:
	sd = B << 2
	if sd == 0 {
		goto j6
	}
	base.MemoryFill(m, cV+16, int32(0), sd)
j6:
	se = *(*int32)(unsafe.Add(a, _consts[5]))
	sf = *(*int32)(unsafe.Add(a, uint32(se+3836)))
	sg = sf + 4
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	iG = cV + -8
	*(*int32)(unsafe.Add(a, uint32(sh))) = iG
	si = cV + -4
	Ia = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sh | Ia&3
	sj = se + 3824
	Ib = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = Ib + 1
	*(*int32)(unsafe.Add(a, uint32(iG))) = sf
	*(*int32)(unsafe.Add(a, uint32(sg))) = iG
	h = cV
	goto aP
b9:
	h = 0
	goto aP
j7:
	sc = Fn4137(m)
	a = m.M
	if sc != 0 {
		cV = sc
		goto j5
	}
	goto b9
b8:
	sb = Fn4222(m, 20216096, B)
	a = m.M
	if sb != 0 {
		iF = sb
		goto j4
	}
	goto b9
j3:
	if 536870907 < uint32(B) {
		goto j7
	}
	goto b8
jZ:
	sx = sv + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = sx
	Ik = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	C = *(*int32)(unsafe.Add(a, uint32(Ik+sx<<2)))
	if C != 0 {
		goto j8
	}
	br = 0
	goto S
j0:
	sw = 16944404
	goto j1
j8:
	Il = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if Il != 0 {
		goto aQ
	}
	Im = *(*int32)(unsafe.Add(a, uint32(C+4)))
	In = *(*int32)(unsafe.Add(a, uint32(Im+84)))
	if -1 < In {
		goto aQ
	}
	sy = 0
	Io = m.G0
	fe = Io - 16
	m.G0 = fe
	sz = Fn2158(m, C, 20278512, fe+12)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ff == sy {
		goto aR
	}
	sA = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < sA {
		goto aR
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sB
	if sB != 0 {
		goto aR
	}
	Fn2144(m, ff)
	a = m.M
aR:
	m.G0 = fe + 16
	if sz < 0 {
		cW = sy
		goto ca
	}
	if sz != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	Ip = Fn873(m, 20280120, b+140, -2147483646, 0)
	a = m.M
	cW = Ip
ca:
	sD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < sD {
		br = cW
		goto S
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = sE
	if sE != 0 {
		br = cW
		goto S
	}
	Fn2144(m, C)
	a = m.M
	br = cW
	goto S
aQ:
	iM = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto j9
	}
	Iq = Fn865(m, iM, C)
	a = m.M
	iN = Iq
cb:
	cW = iN
	goto ca
j9:
	sC = 4
	Ir = *(*int32)(unsafe.Add(a, uint32(h+sC)))
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(Ir+87))))
	if Is&sC == 0 {
		It = 0
		Iu = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, iM, Iu, 16924592)
		a = m.M
		iN = It
		goto cb
	}
	Iv = Fn860(m, iM, C, h, 0)
	a = m.M
	iN = Iv
	goto cb
fY:
	fg = sO + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = fg
	sP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(sP+16))) = base.B2i32(fg != sQ)
	Iz = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	sR = Iz + fg<<2
	ah = *(*int32)(unsafe.Add(a, uint32(sR)))
	if fg == sQ {
		sS = sM
		goto ka
	}
	IA = *(*int32)(unsafe.Add(a, uint32(sR+-4)))
	sS = IA
ka:
	*(*int32)(unsafe.Add(a, uint32(sP+20))) = sS
	if ah < 0 {
		goto a
	}
	sT = b + 156
	sU = l1 + 88
	IB = *(*int32)(unsafe.Add(a, uint32(sU)))
	cY = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	sV = l1 + 100
	iR = IB
kb:
	if iR <= cY {
		goto cc
	}
	sW = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cZ = cY
kc:
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(sW+cZ))))
	if IC != 10 {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cZ + 1
	ID = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	sX = cZ - cY
	c0 = Fn2364(m, ID, sX+2)
	a = m.M
	if c0 != 0 {
		goto ke
	}
	IE = Fn4137(m)
	a = m.M
	ai = -1
H:
	if ai < 0 {
		goto a
	}
	if 1 < uint32(ai) {
		goto kf
	}
	IM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IM, 16950429)
	a = m.M
	goto a
kg:
	IH = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if IH != 0 {
		goto kh
	}
	II = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, II, 16950429)
	a = m.M
	ai = -1
	goto H
cc:
	sZ = *(*int32)(unsafe.Add(a, uint32(sV)))
	if sZ < 0 {
		goto kg
	}
	if sZ <= cY {
		goto ki
	}
	IG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IG, 16921336)
	a = m.M
	ai = -1
	goto H
kd:
	sY = cZ + 1
	if sY != iR {
		cZ = sY
		goto kc
	}
	goto cc
ke:
	fh = sX + 1
	if fh == 0 {
		goto kj
	}
	base.MemoryCopy(m, c0, sW+cY, fh)
kj:
	IF = 0
	*(*uint8)(unsafe.Add(a, uint32(c0+fh))) = uint8(IF)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = c0
	*(*int32)(unsafe.Add(a, uint32(sT))) = c0
	ai = fh
	goto H
ki:
	*(*int32)(unsafe.Add(a, uint32(sV))) = -1
	s0 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = s0
	iR = s0
	goto kb
kh:
	s1 = -1
	c1 = Fn5693(m, l0, l1, s1)
	a = m.M
	if c1 < 0 {
		s3 = s1
		goto cd
	}
	if c1 == 0 {
		goto kk
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(s2+c1+-1))))
	if IJ == 10 {
		goto kl
	}
kk:
	IK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IK, 16950429)
	a = m.M
	ai = -1
	goto H
cd:
	ai = s3
	goto H
kl:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = c1
	IL = Fn5696(m, l1, s2, c1, sT)
	a = m.M
	s3 = IL
	goto cd
kf:
	IN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aj = Fn3082(m, IN, ai+-1, 16798100)
	a = m.M
	if aj == 0 {
		goto a
	}
	s4 = 0
	s5 = b + 156
	s6 = l1 + 88
	IO = *(*int32)(unsafe.Add(a, uint32(s6)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	s7 = l1 + 100
	iS = IO
km:
	if iS <= c2 {
		goto ce
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	c3 = c2
kn:
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(s8+c3))))
	if IP != 10 {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = c3 + 1
	IQ = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	s9 = c3 - c2
	c4 = Fn2364(m, IQ, s9+2)
	a = m.M
	if c4 != 0 {
		goto kp
	}
	IR = Fn4137(m)
	a = m.M
	ak = -1
I:
	if ak < 0 {
		g = s4
		goto J
	}
	if 1 < uint32(ak) {
		goto kq
	}
	tg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tg {
		goto cf
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = th
	if th != 0 {
		goto cf
	}
	Fn2144(m, aj)
	a = m.M
cf:
	IZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IZ, 16950429)
	a = m.M
	goto a
J:
	tt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tt {
		goto cg
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tu
	if tu != 0 {
		goto cg
	}
	Fn2144(m, aj)
	a = m.M
cg:
	if g == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Jb = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	if Jb <= ah {
		goto kr
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Jd = *(*int32)(unsafe.Add(a, uint32(c8+16)))
	if Jd != 0 {
		goto ks
	}
	tv = 16785995
kt:
	Fn4116(m, Jc, tv)
	a = m.M
	bt = 0
T:
	tY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tY {
		goto ch
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = tZ
	if tZ != 0 {
		goto ch
	}
	Fn2144(m, g)
	a = m.M
ch:
	if bt == 0 {
		goto a
	}
	t0 = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l1+t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	t2 = bu + t0
	db = *(*int32)(unsafe.Add(a, uint32(t2)))
	JA = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	if db != JA {
		t4 = t1
		i4 = db
		goto ku
	}
	t3 = int32(uint32(db)>>3) + 6
	if uint32(db^2147483647) < uint32(t3) {
		goto aS
	}
	i2 = t3 + db
	if 536870911 < uint32(i2) {
		goto aS
	}
	i3 = Fn2364(m, t1, i2<<2)
	a = m.M
	if i3 == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bu+24))) = i2
	*(*int32)(unsafe.Add(a, uint32(bu+12))) = i3
	JB = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	t4 = i3
	i4 = JB
ku:
	*(*int32)(unsafe.Add(a, uint32(t2))) = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(t4+i4<<2))) = bt
	goto b
kv:
	IU = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if IU != 0 {
		goto kw
	}
	IV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IV, 16950429)
	a = m.M
	ak = -1
	goto I
ce:
	tb = *(*int32)(unsafe.Add(a, uint32(s7)))
	if tb < 0 {
		goto kv
	}
	if tb <= c2 {
		goto kx
	}
	IT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IT, 16921336)
	a = m.M
	ak = -1
	goto I
ko:
	ta = c3 + 1
	if ta != iS {
		c3 = ta
		goto kn
	}
	goto ce
kp:
	fi = s9 + 1
	if fi == 0 {
		goto ky
	}
	base.MemoryCopy(m, c4, s8+c2, fi)
ky:
	IS = 0
	*(*uint8)(unsafe.Add(a, uint32(c4+fi))) = uint8(IS)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = c4
	*(*int32)(unsafe.Add(a, uint32(s5))) = c4
	ak = fi
	goto I
kx:
	*(*int32)(unsafe.Add(a, uint32(s7))) = -1
	tc = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = tc
	iS = tc
	goto km
kw:
	td = -1
	c5 = Fn5693(m, l0, l1, td)
	a = m.M
	if c5 < 0 {
		tf = td
		goto ci
	}
	if c5 == 0 {
		goto kz
	}
	te = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(te+c5+-1))))
	if IW == 10 {
		goto kA
	}
kz:
	IX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, IX, 16950429)
	a = m.M
	ak = -1
	goto I
ci:
	ak = tf
	goto I
kA:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = c5
	IY = Fn5696(m, l1, te, c5, s5)
	a = m.M
	tf = IY
	goto ci
kq:
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c6 = Fn3082(m, I0, ak+-1, 16798100)
	a = m.M
	if c6 == 0 {
		g = s4
		goto J
	}
	ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ti
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	tj = b + 64
	I1 = m.G0
	k = I1 - 16
	m.G0 = k
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == ti {
		goto kB
	}
	tl = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = tl
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1 | tl
	I5 = Fn2179(m, fj, k+12, 20290032, k+8)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if -1 < I5 {
		goto kC
	}
	if c7&1 != 0 {
		goto cj
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	tm = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = tm
	if tm != 0 {
		goto cj
	}
	Fn2144(m, c7)
	a = m.M
cj:
	iT = 0
	fk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fk&1 != 0 {
		D = iT
		goto d
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(fk)))
	tn = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = tn
	if tn != 0 {
		D = iT
		goto d
	}
	Fn2144(m, fk)
	a = m.M
	D = iT
d:
	m.G0 = k + 16
	tr = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tr {
		g = D
		goto J
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ts
	if ts != 0 {
		g = D
		goto J
	}
	Fn2144(m, c6)
	a = m.M
	g = D
	goto J
kB:
	tk = *(*int32)(unsafe.Add(a, uint32(fj+88)))
	if tk == 0 {
		goto kD
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(tk+4)))
	if I2 != 0 {
		D = 0
		goto d
	}
kD:
	I3 = 0
	I4 = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, fj, I4, 16920368)
	a = m.M
	D = I3
	goto d
kC:
	I8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = tj
	to = -2
	iU = Fn875(m, fj, I8&to, c7&to, tj)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl&1 != 0 {
		goto ck
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(fl)))
	tp = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = tp
	if tp != 0 {
		goto ck
	}
	Fn2144(m, fl)
	a = m.M
ck:
	fm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fm&1 != 0 {
		D = iU
		goto d
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(fm)))
	tq = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = tq
	if tq != 0 {
		D = iU
		goto d
	}
	Fn2144(m, fm)
	a = m.M
	D = iU
	goto d
kr:
	tw = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	E = tw - ah
	if E != 0 {
		goto kE
	}
	i = 20309452
aT:
	if i != 0 {
		goto kF
	}
	bt = 0
	goto T
ks:
	tv = 16944404
	goto kt
kF:
	if E < 1 {
		goto cl
	}
	tG = E & 3
	tH = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	if 4294967292 < uint32(ah-tw) {
		tK = 0
		tL = ah
		goto kG
	}
	iX = 0
	fp = iX
	tI = iX
kH:
	fq = i + fp
	tJ = 16
	fr = tH + ah<<2 + fp
	Jk = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq+tJ))) = Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(fr+4)))
	*(*int32)(unsafe.Add(a, uint32(fq+20))) = Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(fr+8)))
	*(*int32)(unsafe.Add(a, uint32(fq+24))) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(fr+12)))
	*(*int32)(unsafe.Add(a, uint32(fq+28))) = Jn
	fs = tI + -4
	if iX-E&2147483644 != fs {
		fp = fp + tJ
		tI = fs
		goto kH
	}
	if tG == 0 {
		goto cl
	}
	tK = 0 - fs
	tL = ah - fs
kG:
	tM = 2
	iY = tH + tL<<(uint(tM)%32)
	iZ = i + tK<<(uint(tM)%32) + 16
	tN = tG
kI:
	Jo = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Jo
	tO = 4
	tP = tN + -1
	if tP != 0 {
		iY = iY + tO
		iZ = iZ + tO
		tN = tP
		goto kI
	}
cl:
	tQ = 8
	*(*int32)(unsafe.Add(a, uint32(c8+tQ))) = ah
	Jp = *(*int32)(unsafe.Add(a, uint32(i+tQ)))
	if Jp != 0 {
		goto aU
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq+84)))
	if -1 < Jr {
		goto aU
	}
	tR = 0
	Js = m.G0
	ft = Js - 16
	m.G0 = ft
	tS = Fn2158(m, g, 20278512, ft+12)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if fu == tR {
		goto aV
	}
	tT = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < tT {
		goto aV
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = tU
	if tU != 0 {
		goto aV
	}
	Fn2144(m, fu)
	a = m.M
aV:
	m.G0 = ft + 16
	if tS < 0 {
		da = tR
		goto cm
	}
	if tS != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	Jt = Fn873(m, 20280120, b+140, -2147483646, 0)
	a = m.M
	da = Jt
cm:
	tW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tW {
		bt = da
		goto T
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tX
	if tX != 0 {
		bt = da
		goto T
	}
	Fn2144(m, i)
	a = m.M
	bt = da
	goto T
kE:
	if !(-1 < E) {
		Fn4147(m, 16960884, 40)
		a = m.M
		i = 0
		goto aT
	}
	if 20 < uint32(E) {
		goto kJ
	}
	Je = 0
	Jf = *(*int32)(unsafe.Add(a, _consts[5]))
	fn = Jf + E<<3
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[22])))
	if fo == Je {
		goto cn
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[22]))) = Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[23]))) = Jh + -1
	Fn2197(m, fo)
	a = m.M
	iV = fo
kK:
	*(*int32)(unsafe.Add(a, uint32(iV+12))) = -1
	c9 = iV
kL:
	tz = E << 2
	if tz == 0 {
		goto kM
	}
	base.MemoryFill(m, c9+16, int32(0), tz)
kM:
	tA = *(*int32)(unsafe.Add(a, _consts[5]))
	tB = *(*int32)(unsafe.Add(a, uint32(tA+3836)))
	tC = tB + 4
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	iW = c9 + -8
	*(*int32)(unsafe.Add(a, uint32(tD))) = iW
	tE = c9 + -4
	Ji = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tD | Ji&3
	tF = tA + 3824
	Jj = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = Jj + 1
	*(*int32)(unsafe.Add(a, uint32(iW))) = tB
	*(*int32)(unsafe.Add(a, uint32(tC))) = iW
	i = c9
	goto aT
co:
	i = 0
	goto aT
kN:
	ty = Fn4137(m)
	a = m.M
	if ty != 0 {
		c9 = ty
		goto kL
	}
	goto co
cn:
	tx = Fn4222(m, 20216096, E)
	a = m.M
	if tx != 0 {
		iV = tx
		goto kK
	}
	goto co
kJ:
	if 536870907 < uint32(E) {
		goto kN
	}
	goto cn
aU:
	i0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto kO
	}
	Ju = Fn865(m, i0, g)
	a = m.M
	i1 = Ju
cp:
	da = i1
	goto cm
kO:
	tV = 4
	Jv = *(*int32)(unsafe.Add(a, uint32(i+tV)))
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(Jv+87))))
	if Jw&tV == 0 {
		Jx = 0
		Jy = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, i0, Jy, 16924592)
		a = m.M
		i1 = Jx
		goto cp
	}
	Jz = Fn860(m, i0, g, i, 0)
	a = m.M
	i1 = Jz
	goto cp
aS:
	JC = *(*int32)(unsafe.Add(a, _consts[1]))
	JD = Fn1132(m, JC)
	a = m.M
	goto a
kP:
	JM = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if JM != 0 {
		goto kQ
	}
	JN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, JN, 16950429)
	a = m.M
	al = -1
	goto A
bo:
	uc = *(*int32)(unsafe.Add(a, uint32(t8)))
	if uc < 0 {
		goto kP
	}
	if uc <= dc {
		goto kR
	}
	JL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, JL, 16921336)
	a = m.M
	al = -1
	goto A
fV:
	ub = dd + 1
	if ub != i5 {
		dd = ub
		goto fU
	}
	goto bo
fW:
	fv = ua + 1
	if fv == 0 {
		goto kS
	}
	base.MemoryCopy(m, de, t9+dc, fv)
kS:
	JK = 0
	*(*uint8)(unsafe.Add(a, uint32(de+fv))) = uint8(JK)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = de
	*(*int32)(unsafe.Add(a, uint32(t6))) = de
	al = fv
	goto A
kR:
	*(*int32)(unsafe.Add(a, uint32(t8))) = -1
	ud = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = ud
	i5 = ud
	goto fT
kQ:
	ue = -1
	df = Fn5693(m, l0, l1, ue)
	a = m.M
	if df < 0 {
		ug = ue
		goto cq
	}
	if df == 0 {
		goto kT
	}
	uf = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(uf+df+-1))))
	if JO == 10 {
		goto kU
	}
kT:
	JP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, JP, 16950429)
	a = m.M
	al = -1
	goto A
cq:
	al = ug
	goto A
kU:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = df
	JQ = Fn5696(m, l1, uf, df, t6)
	a = m.M
	ug = JQ
	goto cq
fX:
	JS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	am = Fn3050(m, JS, al+-1, 0, 16798100, 0)
	a = m.M
	if am == 0 {
		goto a
	}
	uh = 0
	ui = b + 140
	uj = l1 + 88
	JT = *(*int32)(unsafe.Add(a, uint32(uj)))
	dg = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	uk = l1 + 100
	i6 = JT
kV:
	if i6 <= dg {
		goto cr
	}
	ul = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dh = dg
kW:
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(ul+dh))))
	if JU != 10 {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dh + 1
	JV = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	um = dh - dg
	di = Fn2364(m, JV, um+2)
	a = m.M
	if di != 0 {
		goto kY
	}
	JW = Fn4137(m)
	a = m.M
	an = -1
K:
	if an < 0 {
		bv = uh
		goto L
	}
	if 1 < uint32(an) {
		goto kZ
	}
	ut = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ut {
		goto cs
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = uu
	if uu != 0 {
		goto cs
	}
	Fn2144(m, am)
	a = m.M
cs:
	J4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, J4, 16950429)
	a = m.M
	goto a
L:
	uG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < uG {
		goto ct
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = uH
	if uH != 0 {
		goto ct
	}
	Fn2144(m, am)
	a = m.M
ct:
	if bv == 0 {
		goto a
	}
	uI = 8
	bw = *(*int32)(unsafe.Add(a, uint32(l1+uI)))
	uJ = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	uK = bw + uI
	dm = *(*int32)(unsafe.Add(a, uint32(uK)))
	Kg = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	if dm != Kg {
		jb = dm
		uM = uJ
		goto k0
	}
	uL = int32(uint32(dm)>>3) + 6
	if uint32(dm^2147483647) < uint32(uL) {
		goto aW
	}
	i9 = uL + dm
	if 536870911 < uint32(i9) {
		goto aW
	}
	ja = Fn2364(m, uJ, i9<<2)
	a = m.M
	if ja == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bw+24))) = i9
	*(*int32)(unsafe.Add(a, uint32(bw+12))) = ja
	Kh = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	jb = Kh
	uM = ja
k0:
	*(*int32)(unsafe.Add(a, uint32(uK))) = jb + 1
	*(*int32)(unsafe.Add(a, uint32(uM+jb<<2))) = bv
	goto b
k1:
	JZ = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if JZ != 0 {
		goto k2
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, J0, 16950429)
	a = m.M
	an = -1
	goto K
cr:
	uo = *(*int32)(unsafe.Add(a, uint32(uk)))
	if uo < 0 {
		goto k1
	}
	if uo <= dg {
		goto k3
	}
	JY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, JY, 16921336)
	a = m.M
	an = -1
	goto K
kX:
	un = dh + 1
	if un != i6 {
		dh = un
		goto kW
	}
	goto cr
kY:
	fw = um + 1
	if fw == 0 {
		goto k4
	}
	base.MemoryCopy(m, di, ul+dg, fw)
k4:
	JX = 0
	*(*uint8)(unsafe.Add(a, uint32(di+fw))) = uint8(JX)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = di
	*(*int32)(unsafe.Add(a, uint32(ui))) = di
	an = fw
	goto K
k3:
	*(*int32)(unsafe.Add(a, uint32(uk))) = -1
	up = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = up
	i6 = up
	goto kV
k2:
	uq = -1
	dj = Fn5693(m, l0, l1, uq)
	a = m.M
	if dj < 0 {
		us = uq
		goto cu
	}
	if dj == 0 {
		goto k5
	}
	ur = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(ur+dj+-1))))
	if J1 == 10 {
		goto k6
	}
k5:
	J2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, J2, 16950429)
	a = m.M
	an = -1
	goto K
cu:
	an = us
	goto K
k6:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dj
	J3 = Fn5696(m, l1, ur, dj, ui)
	a = m.M
	us = J3
	goto cu
kZ:
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dk = Fn3050(m, J5, an+-1, 0, 16798100, 0)
	a = m.M
	if dk == 0 {
		bv = uh
		goto L
	}
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dk
	uw = b + 80
	J6 = m.G0
	l = J6 - 16
	m.G0 = l
	fx = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == uv {
		goto k7
	}
	uy = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = uy
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1 | uy
	Ka = Fn2179(m, fx, l+12, 20290032, l+8)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if -1 < Ka {
		goto k8
	}
	if dl&1 != 0 {
		goto cv
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(dl)))
	uz = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = uz
	if uz != 0 {
		goto cv
	}
	Fn2144(m, dl)
	a = m.M
cv:
	i7 = 0
	fy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fy&1 != 0 {
		F = i7
		goto e
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(fy)))
	uA = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = uA
	if uA != 0 {
		F = i7
		goto e
	}
	Fn2144(m, fy)
	a = m.M
	F = i7
e:
	m.G0 = l + 16
	uE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < uE {
		bv = F
		goto L
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = uF
	if uF != 0 {
		bv = F
		goto L
	}
	Fn2144(m, dk)
	a = m.M
	bv = F
	goto L
k7:
	ux = *(*int32)(unsafe.Add(a, uint32(fx+88)))
	if ux == 0 {
		goto k9
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(ux+4)))
	if J7 != 0 {
		F = 0
		goto e
	}
k9:
	J8 = 0
	J9 = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, fx, J9, 16920368)
	a = m.M
	F = J8
	goto e
k8:
	Kd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = uw
	uB = -2
	i8 = Fn875(m, fx, Kd&uB, dl&uB, uw)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fz&1 != 0 {
		goto cw
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(fz)))
	uC = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uC
	if uC != 0 {
		goto cw
	}
	Fn2144(m, fz)
	a = m.M
cw:
	fA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fA&1 != 0 {
		F = i8
		goto e
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(fA)))
	uD = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = uD
	if uD != 0 {
		F = i8
		goto e
	}
	Fn2144(m, fA)
	a = m.M
	F = i8
	goto e
aW:
	Ki = *(*int32)(unsafe.Add(a, _consts[1]))
	Kj = Fn1132(m, Ki)
	a = m.M
	goto a
fQ:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = jd
	uR = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	n = *(*int32)(unsafe.Add(a, uint32(uR+jd<<2)))
	if n == 0 {
		goto a
	}
	if uP < jd {
		goto la
	}
	Km = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Kn = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	if Kn != 0 {
		goto lb
	}
	uS = 16785995
lc:
	Fn4116(m, Km, uS)
	a = m.M
ld:
	uU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uU {
		goto a
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uV
	if uV != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
fR:
	uQ = 16944404
	goto fS
le:
	Ko = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if Ko != 20225472 {
		goto lf
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if Kp == 20225472 {
		goto lg
	}
lf:
	Kq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Kq, 16859507)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uW {
		goto cx
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uX
	if uX != 0 {
		goto cx
	}
	Fn2144(m, n)
	a = m.M
cx:
	uY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uY {
		goto a
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = uZ
	if uZ != 0 {
		goto a
	}
	Fn2144(m, P)
	a = m.M
	goto a
la:
	uT = jc + -2
	*(*int32)(unsafe.Add(a, uint32(bx+8))) = uT
	P = *(*int32)(unsafe.Add(a, uint32(uR+uT<<2)))
	if P != 0 {
		goto le
	}
	goto ld
lb:
	uS = 16944404
	goto lc
lg:
	u0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	u1 = b + 96
	Kr = m.G0
	o = Kr - 16
	m.G0 = o
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == u0 {
		goto lh
	}
	u3 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l1 | u3
	Kv = Fn2179(m, fB, o+12, 20290032, o+8)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if -1 < Kv {
		goto li
	}
	if dn&1 != 0 {
		goto cy
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(dn)))
	u4 = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = u4
	if u4 != 0 {
		goto cy
	}
	Fn2144(m, dn)
	a = m.M
cy:
	je = 0
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fC&1 != 0 {
		Q = je
		goto f
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(fC)))
	u5 = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = u5
	if u5 != 0 {
		Q = je
		goto f
	}
	Fn2144(m, fC)
	a = m.M
	Q = je
f:
	m.G0 = o + 16
	u9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u9 {
		goto cz
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = va
	if va != 0 {
		goto cz
	}
	Fn2144(m, n)
	a = m.M
cz:
	vb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < vb {
		goto cA
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = vc
	if vc != 0 {
		goto cA
	}
	Fn2144(m, P)
	a = m.M
cA:
	if Q == 0 {
		goto a
	}
	vd = 8
	by = *(*int32)(unsafe.Add(a, uint32(l1+vd)))
	ve = *(*int32)(unsafe.Add(a, uint32(by+12)))
	vf = by + vd
	do = *(*int32)(unsafe.Add(a, uint32(vf)))
	KB = *(*int32)(unsafe.Add(a, uint32(by+24)))
	if do != KB {
		vh = ve
		ji = do
		goto lj
	}
	vg = int32(uint32(do)>>3) + 6
	if uint32(do^2147483647) < uint32(vg) {
		goto ai
	}
	jg = vg + do
	if 536870911 < uint32(jg) {
		goto ai
	}
	jh = Fn2364(m, ve, jg<<2)
	a = m.M
	if jh == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(by+24))) = jg
	*(*int32)(unsafe.Add(a, uint32(by+12))) = jh
	KC = *(*int32)(unsafe.Add(a, uint32(by+8)))
	vh = jh
	ji = KC
lj:
	*(*int32)(unsafe.Add(a, uint32(vf))) = ji + 1
	*(*int32)(unsafe.Add(a, uint32(vh+ji<<2))) = Q
	goto b
lh:
	u2 = *(*int32)(unsafe.Add(a, uint32(fB+88)))
	if u2 == 0 {
		goto lk
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(u2+4)))
	if Ks != 0 {
		Q = 0
		goto f
	}
lk:
	Kt = 0
	Ku = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, fB, Ku, 16920368)
	a = m.M
	Q = Kt
	goto f
li:
	Ky = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u1
	u6 = -2
	jf = Fn875(m, fB, Ky&u6, dn&u6, u1)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fD&1 != 0 {
		goto cB
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(fD)))
	u7 = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = u7
	if u7 != 0 {
		goto cB
	}
	Fn2144(m, fD)
	a = m.M
cB:
	fE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fE&1 != 0 {
		Q = jf
		goto f
	}
	KA = *(*int32)(unsafe.Add(a, uint32(fE)))
	u8 = KA + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = u8
	if u8 != 0 {
		Q = jf
		goto f
	}
	Fn2144(m, fE)
	a = m.M
	Q = jf
	goto f
fN:
	KH = Fn5687(m, l0, l1, vj)
	a = m.M
	if 0 <= KH {
		goto b
	}
	goto a
fO:
	vk = 16944404
	goto fP
fM:
	fF = vn + -1
	*(*int32)(unsafe.Add(a, uint32(vm))) = fF
	vo = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	vp = 0
	*(*int32)(unsafe.Add(a, uint32(vo+16))) = base.B2i32(fF != vp)
	KJ = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	vq = KJ + fF<<2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	if fF == vp {
		vs = vl
		goto ll
	}
	KK = *(*int32)(unsafe.Add(a, uint32(vq+-4)))
	vs = KK
ll:
	*(*int32)(unsafe.Add(a, uint32(vo+20))) = vs
	if vr < 0 {
		goto a
	}
	KL = Fn5687(m, l0, l1, vr)
	a = m.M
	if 0 <= KL {
		goto b
	}
	goto a
fJ:
	if vu < jk {
		goto lm
	}
	KO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	KP = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	if KP != 0 {
		goto ln
	}
	vw = 16785995
lo:
	Fn4116(m, KO, vw)
	a = m.M
	goto a
fK:
	vv = 16944404
	goto fL
lm:
	vx = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = vx
	KQ = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	vy = KQ + vx<<2
	d = *(*int32)(unsafe.Add(a, uint32(vy)))
	if d == 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(vy+-4)))
	KR = Fn2158(m, jl, 20281420, b+140)
	a = m.M
	if -1 < KR {
		goto lp
	}
	vz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vz {
		goto a
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vA
	if vA != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
ln:
	vw = 16944404
	goto lo
lp:
	vB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if vB == 0 {
		goto lq
	}
	fG = Fn862(m, vB, d)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vC {
		goto cC
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vD
	if vD != 0 {
		goto cC
	}
	Fn2144(m, d)
	a = m.M
cC:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vE = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < vE {
		goto cD
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = vF
	if vF != 0 {
		goto cD
	}
	Fn2144(m, jm)
	a = m.M
cD:
	if fG == 0 {
		goto a
	}
	vG = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < vG {
		goto b
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = vH
	if vH != 0 {
		goto b
	}
	Fn2144(m, fG)
	a = m.M
	goto b
lq:
	vI = 0
	vJ = 4
	KS = *(*int32)(unsafe.Add(a, uint32(d+vJ)))
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(KS+87))))
	if KT&vJ != 0 {
		goto lr
	}
	s = d
	t = vI
U:
	if s == 20198636 {
		goto V
	}
	KV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(KV+87))))
	if KW&32 != 0 {
		goto ls
	}
	KX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, KX, 16782850)
	a = m.M
	d5 = 1
	goto w
lr:
	KU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if KU != 2 {
		s = d
		t = vI
		goto U
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+20)))
	dq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	vK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < vK {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = vK + 1
lt:
	vL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < vL {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = vL + 1
lu:
	vM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vM {
		s = dq
		t = dp
		goto U
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vN
	if vN != 0 {
		s = dq
		t = dp
		goto U
	}
	Fn2144(m, d)
	a = m.M
	s = dq
	t = dp
	goto U
V:
	if t == 0 {
		goto cE
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	La = int32(*(*uint8)(unsafe.Add(a, uint32(K9+87))))
	if La&32 != 0 {
		goto lv
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Lb, 16782845)
	a = m.M
	d5 = 1
	goto w
ls:
	ao = Fn2167(m, jl, 20277904)
	a = m.M
	if ao == 0 {
		goto Q
	}
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vO
	KY = Fn1785(m, s, b+148, b+156, b+152, vO)
	a = m.M
	if KY == 0 {
		goto cF
	}
lw:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	vP = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < vP {
		jo = jn
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = vP + 1
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jo = KZ
lx:
	K0 = *(*int32)(unsafe.Add(a, uint32(jo+4)))
	if K0 != 20225472 {
		vR = jo
		goto ly
	}
	K1 = 0
	K2 = *(*int32)(unsafe.Add(a, _consts[5]))
	vQ = b + 156
	K3 = *(*int32)(unsafe.Add(a, uint32(vQ)))
	K4 = Fn3053(m, K2, K3, K1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vQ))) = K4
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	vR = K5
ly:
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	K7 = Fn510(m, ao, vR, K6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if -1 < K7 {
		goto lz
	}
	if 1073741823 < fH {
		goto cG
	}
	vS = fH + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = vS
	if vS != 0 {
		goto cG
	}
	Fn2144(m, dr)
	a = m.M
cG:
	vT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vT {
		goto Q
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vU
	if vU != 0 {
		goto Q
	}
	Fn2144(m, ao)
	a = m.M
	goto Q
cF:
	vW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vW {
		goto V
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vX
	if vX != 0 {
		goto V
	}
	Fn2144(m, ao)
	a = m.M
	goto V
lz:
	if 1073741823 < fH {
		goto cH
	}
	vV = fH + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = vV
	if vV != 0 {
		goto cH
	}
	Fn2144(m, dr)
	a = m.M
cH:
	K8 = Fn1785(m, s, b+148, b+156, b+152, 0)
	a = m.M
	if K8 != 0 {
		goto lw
	}
	goto cF
cE:
	d5 = 0
	goto w
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
lA:
	Lc = Fn1785(m, t, b+148, b+156, b+152, 0)
	a = m.M
	if Lc == 0 {
		goto cE
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Le = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Lf = Fn2171(m, jl, Ld, Le)
	a = m.M
	if -1 < Lf {
		goto lA
	}
	d5 = 1
	goto w
fG:
	v0 = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	jq = *(*int32)(unsafe.Add(a, uint32(v0+jp<<2+-4)))
	v1 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < v1 {
		js = v0
		bA = ds
		bB = jp
		goto lB
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = v1 + 1
	v2 = 8
	jr = *(*int32)(unsafe.Add(a, uint32(l1+v2)))
	Lj = *(*int32)(unsafe.Add(a, uint32(jr+12)))
	Lk = *(*int32)(unsafe.Add(a, uint32(jr+v2)))
	js = Lj
	bA = jr
	bB = Lk
lB:
	Ll = *(*int32)(unsafe.Add(a, uint32(bA+24)))
	if bB != Ll {
		v4 = js
		jv = bB
		goto lC
	}
	v3 = int32(uint32(bB)>>3) + 6
	if uint32(bB^2147483647) < uint32(v3) {
		goto ah
	}
	jt = v3 + bB
	if 536870911 < uint32(jt) {
		goto ah
	}
	ju = Fn2364(m, js, jt<<2)
	a = m.M
	if ju == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bA+24))) = jt
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = ju
	Lm = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	v4 = ju
	jv = Lm
lC:
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = jv + 1
	*(*int32)(unsafe.Add(a, uint32(v4+jv<<2))) = jq
	goto b
fH:
	vZ = 16944404
	goto fI
fz:
	jx = b + 140
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dt <= 2147483646 {
		goto lD
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Lp, 17032977)
	a = m.M
	aJ = -1
o:
	if aJ < 0 {
		goto a
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	v9 = Lw
	goto fA
lD:
	v6 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if v6 < 0 {
		goto cI
	}
	if v6 <= dt {
		goto lE
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Lq, 16921336)
	a = m.M
	aJ = -1
	goto o
cI:
	Ls = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Ls != 0 {
		goto lF
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Lt, 16950429)
	a = m.M
	aJ = -1
	goto o
lE:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	v7 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = v7
	if v7-dt < aI {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dt + aI
	Lr = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = Lr + dt
	aJ = aI
	goto o
lF:
	v8 = Fn5693(m, l0, l1, aI)
	a = m.M
	if !(0 <= v8) {
		aJ = -1
		goto o
	}
	if !(uint32(aI) <= uint32(v8)) {
		Lu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Lu, 16950429)
		a = m.M
		aJ = -1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aI
	Lv = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = Lv
	aJ = aI
	goto o
bm:
	aK = 0
	goto au
bl:
	LH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	LI = Fn4103(m, LH, 16937109, G)
	a = m.M
	goto bm
fC:
	we = Fn1801(m, wb, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = we
	jz = we
	goto fD
av:
	LL = *(*int32)(unsafe.Add(a, _consts[1]))
	LM = Fn1132(m, LL)
	a = m.M
	goto a
fs:
	jE = b + 140
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(jE))) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dv <= 2147483643 {
		goto lG
	}
	LP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, LP, 17032977)
	a = m.M
	aM = -1
p:
	if aM < 0 {
		goto a
	}
	LW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wr = LW
	goto ft
lG:
	wo = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if wo < 0 {
		goto cJ
	}
	if wo <= dv {
		goto lH
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, LQ, 16921336)
	a = m.M
	aM = -1
	goto p
cJ:
	LS = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if LS != 0 {
		goto lI
	}
	LT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, LT, 16950429)
	a = m.M
	aM = -1
	goto p
lH:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	wp = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = wp
	if wp-dv < aL {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dv + aL
	LR = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = LR + dv
	aM = aL
	goto p
lI:
	wq = Fn5693(m, l0, l1, aL)
	a = m.M
	if !(0 <= wq) {
		aM = -1
		goto p
	}
	if !(uint32(aL) <= uint32(wq)) {
		LU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, LU, 16950429)
		a = m.M
		aM = -1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aL
	LV = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = LV
	aM = aL
	goto p
bj:
	aN = 0
	goto as
bi:
	Ma = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	Mb = Fn4103(m, Ma, 16937109, H)
	a = m.M
	goto bj
fv:
	wx = Fn1801(m, wu, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = wx
	jG = wx
	goto fw
at:
	Me = *(*int32)(unsafe.Add(a, _consts[1]))
	Mf = Fn1132(m, Me)
	a = m.M
	goto a
lJ:
	Mm = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Mm != 0 {
		goto lK
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Mn, 16950429)
	a = m.M
	aO = -1
	goto z
bh:
	wM = *(*int32)(unsafe.Add(a, uint32(wI)))
	if wM < 0 {
		goto lJ
	}
	if wM <= dx {
		goto lL
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Ml, 16921336)
	a = m.M
	aO = -1
	goto z
fp:
	wL = dy + 1
	if wL != jK {
		dy = wL
		goto fo
	}
	goto bh
fq:
	fK = wK + 1
	if fK == 0 {
		goto lM
	}
	base.MemoryCopy(m, dz, wJ+dx, fK)
lM:
	Mk = 0
	*(*uint8)(unsafe.Add(a, uint32(dz+fK))) = uint8(Mk)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = dz
	*(*int32)(unsafe.Add(a, uint32(wG))) = dz
	aO = fK
	goto z
lL:
	*(*int32)(unsafe.Add(a, uint32(wI))) = -1
	wN = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wN
	jK = wN
	goto fn
lK:
	wO = -1
	dA = Fn5693(m, l0, l1, wO)
	a = m.M
	if dA < 0 {
		wQ = wO
		goto cK
	}
	if dA == 0 {
		goto lN
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(wP+dA+-1))))
	if Mo == 10 {
		goto lO
	}
lN:
	Mp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Mp, 16950429)
	a = m.M
	aO = -1
	goto z
cK:
	aO = wQ
	goto z
lO:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dA
	Mq = Fn5696(m, l1, wP, dA, wG)
	a = m.M
	wQ = Mq
	goto cK
fr:
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wR = 0
	R = Fn1686(m, Ms, wR, 10)
	a = m.M
	if R == wR {
		goto a
	}
	if R != 0 {
		goto lP
	}
	Fn4147(m, 16960771, 714)
	a = m.M
cL:
	wZ = -1
lQ:
	S = wZ
cM:
	w0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < w0 {
		goto cN
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = w1
	if w1 != 0 {
		goto cN
	}
	Fn2144(m, R)
	a = m.M
cN:
	if S != -1 {
		goto lR
	}
	w2 = 0
	MA = *(*int32)(unsafe.Add(a, _consts[1]))
	w3 = *(*int32)(unsafe.Add(a, uint32(MA+88)))
	if w3 == w2 {
		w4 = w2
		goto lS
	}
	MB = *(*int32)(unsafe.Add(a, uint32(w3+4)))
	w4 = MB
lS:
	if w4 != 0 {
		goto a
	}
lR:
	MC = m.G0
	w5 = 16
	I = MC - w5
	m.G0 = I
	MD = *(*int32)(unsafe.Add(a, uint32(l1+w5)))
	if uint32(MD) <= uint32(S) {
		goto lT
	}
	ME = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jN = *(*int32)(unsafe.Add(a, uint32(ME+S<<2)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = jN
	if jN != 0 {
		aP = jN
		goto aX
	}
lT:
	MF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if MF == 0 {
		goto cO
	}
	bI = Fn1651(m, S)
	a = m.M
	if bI == 0 {
		goto cP
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	MG = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(MG) <= uint32(S) {
		goto lU
	}
	w7 = 12
	MH = Fn1822(m, w6, bI, I+w7)
	a = m.M
	MI = *(*int32)(unsafe.Add(a, uint32(l1+w7)))
	w8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(MI+S<<2))) = w8
	jO = w8
lV:
	xa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < xa {
		fN = jO
		goto cQ
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = xb
	if xb != 0 {
		fN = jO
		goto cQ
	}
	Fn2144(m, bI)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fN = MJ
cQ:
	if fN != 0 {
		aP = fN
		goto aX
	}
	MK = Fn4117(m)
	a = m.M
	if MK == 0 {
		goto cO
	}
	ML = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aP = ML
aX:
	m.G0 = I + 16
	if aP == 0 {
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < xc {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = xc + 1
lW:
	xd = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	xf = bJ + xd
	dB = *(*int32)(unsafe.Add(a, uint32(xf)))
	MO = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	if dB != MO {
		jR = dB
		xh = xe
		goto lX
	}
	xg = int32(uint32(dB)>>3) + 6
	if uint32(dB^2147483647) < uint32(xg) {
		goto aY
	}
	jP = xg + dB
	if 536870911 < uint32(jP) {
		goto aY
	}
	jQ = Fn2364(m, xe, jP<<2)
	a = m.M
	if jQ == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bJ+24))) = jP
	*(*int32)(unsafe.Add(a, uint32(bJ+12))) = jQ
	MP = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	jR = MP
	xh = jQ
lX:
	*(*int32)(unsafe.Add(a, uint32(xf))) = jR + 1
	*(*int32)(unsafe.Add(a, uint32(xh+jR<<2))) = aP
	goto b
lP:
	Mt = *(*int32)(unsafe.Add(a, uint32(R+4)))
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(Mt+87))))
	if Mu&1 == 0 {
		Mv = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, Mv, 16951298)
		a = m.M
		goto cL
	}
	fL = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if !(15 < uint32(fL)) {
		Mw = *(*int32)(unsafe.Add(a, uint32(R+12)))
		S = Mw * (1 - fL&3)
		goto cM
	}
	wS = 3
	wT = int32(uint32(fL) >> (uint(wS) % 32))
	wU = fL & wS
	wV = wT<<2 + R
	Mx = *(*int32)(unsafe.Add(a, uint32(wV+8)))
	jL = Mx
	jM = wV + 4
	wW = wT + -1
lY:
	if 3 < uint32(jL) {
		goto aZ
	}
	My = *(*int32)(unsafe.Add(a, uint32(jM)))
	fM = My | jL<<30
	wX = wW + -1
	if 0 < wX {
		jL = fM
		jM = jM + -4
		wW = wX
		goto lY
	}
	if fM < 0 {
		goto lZ
	}
	S = fM * (1 - wU)
	goto cM
aZ:
	Mz = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Mz, 16803312)
	a = m.M
	goto cL
lZ:
	if uint32(wU) < 2 {
		goto aZ
	}
	wY = -2147483648
	if fM == wY {
		wZ = wY
		goto lQ
	}
	goto aZ
cP:
	aP = 0
	goto aX
cO:
	MM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = S
	MN = Fn4103(m, MM, 16937109, I)
	a = m.M
	goto cP
lU:
	w9 = Fn1801(m, w6, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w9
	jO = w9
	goto lV
aY:
	MQ = *(*int32)(unsafe.Add(a, _consts[1]))
	MR = Fn1132(m, MQ)
	a = m.M
	goto a
fl:
	jT = jS<<1 + 20
	if 536870911 < uint32(jT) {
		goto bb
	}
	xi = l1 + 136
	MU = *(*int32)(unsafe.Add(a, uint32(xi)))
	jU = Fn2364(m, MU, jT<<2)
	a = m.M
	if jU == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l1+144))) = jT
	*(*int32)(unsafe.Add(a, uint32(xi))) = jU
	MV = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	xj = jU
	jV = MV
	goto fm
fg:
	jY = b + 140
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dC <= 2147483646 {
		goto l0
	}
	MY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, MY, 17032977)
	a = m.M
	aR = -1
q:
	if aR < 0 {
		goto a
	}
	goto fh
l0:
	xo = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if xo < 0 {
		goto cR
	}
	if xo <= dC {
		goto l1
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, MZ, 16921336)
	a = m.M
	aR = -1
	goto q
cR:
	M1 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if M1 != 0 {
		goto l2
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, M2, 16950429)
	a = m.M
	aR = -1
	goto q
l1:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	xp = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = xp
	if xp-dC < aQ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dC + aQ
	M0 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = M0 + dC
	aR = aQ
	goto q
l2:
	xq = Fn5693(m, l0, l1, aQ)
	a = m.M
	if !(0 <= xq) {
		aR = -1
		goto q
	}
	if !(uint32(aQ) <= uint32(xq)) {
		M3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, M3, 16950429)
		a = m.M
		aR = -1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aQ
	M4 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = M4
	aR = aQ
	goto q
fi:
	M8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(M8))))
	M9 = *(*int32)(unsafe.Add(a, uint32(fO+12)))
	fP = *(*int32)(unsafe.Add(a, uint32(M9+xs<<2+-4)))
	Na = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(Na) <= uint32(bK) {
		goto l3
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	j0 = Nb
l4:
	xE = bK << 2
	fR = *(*int32)(unsafe.Add(a, uint32(j0+xE)))
	xF = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < xF {
		xG = j0
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = xF + 1
	Ni = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	xG = Ni
l5:
	*(*int32)(unsafe.Add(a, uint32(xG+xE))) = fP
	if fR == 0 {
		goto l6
	}
	xH = 0
	xI = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < xI {
		j1 = xH
		goto a0
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = xJ
	if xJ != 0 {
		j1 = xH
		goto a0
	}
	Fn2144(m, fR)
	a = m.M
	bL = 0
M:
	if 0 <= bL {
		goto b
	}
	goto a
fj:
	xt = 16944404
	goto fk
l3:
	Nc = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(bK) <= uint32(Nc<<1) {
		goto l7
	}
	xu = l1 + 24
	Nd = *(*int32)(unsafe.Add(a, uint32(xu)))
	if Nd != 0 {
		goto cS
	}
	xv = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xu))) = xv
	if xv != 0 {
		goto cS
	}
	bL = -1
	goto M
l7:
	jZ = bK << 1
	if 536870911 < uint32(jZ) {
		goto l8
	}
	xy = l1 + 12
	Ng = *(*int32)(unsafe.Add(a, uint32(xy)))
	xz = bK << 3
	fQ = Fn2364(m, Ng, xz)
	a = m.M
	if fQ != 0 {
		goto l9
	}
l8:
	Nh = Fn4137(m)
	a = m.M
	bL = -1
	goto M
cS:
	dD = Fn1651(m, bK)
	a = m.M
	if dD == 0 {
		bL = -1
		goto M
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Nf = Fn1807(m, Ne, dD, fP)
	a = m.M
	xw = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xw {
		goto cT
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xx
	if xx != 0 {
		goto cT
	}
	Fn2144(m, dD)
	a = m.M
cT:
	bL = Nf >> 31
	goto M
l9:
	*(*int32)(unsafe.Add(a, uint32(xy))) = fQ
	xA = l1 + 16
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	if uint32(jZ) <= uint32(xB) {
		goto cU
	}
	xC = xB << 2
	xD = xz - xC
	if xD == 0 {
		goto cU
	}
	base.MemoryFill(m, fQ+xC, int32(0), xD)
cU:
	*(*int32)(unsafe.Add(a, uint32(xA))) = jZ
	j0 = fQ
	goto l4
a0:
	bL = j1
	goto M
l6:
	xK = l1 + 20
	Nj = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = Nj + 1
	j1 = 0
	goto a0
fb:
	j3 = b + 140
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dE <= 2147483643 {
		goto ma
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Nm, 17032977)
	a = m.M
	aT = -1
r:
	if aT < 0 {
		goto a
	}
	goto fc
ma:
	xM = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if xM < 0 {
		goto cV
	}
	if xM <= dE {
		goto mb
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Nn, 16921336)
	a = m.M
	aT = -1
	goto r
cV:
	Np = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Np != 0 {
		goto mc
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Nq, 16950429)
	a = m.M
	aT = -1
	goto r
mb:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	xN = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = xN
	if xN-dE < aS {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dE + aS
	No = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = No + dE
	aT = aS
	goto r
mc:
	xO = Fn5693(m, l0, l1, aS)
	a = m.M
	if !(0 <= xO) {
		aT = -1
		goto r
	}
	if !(uint32(aS) <= uint32(xO)) {
		Nr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Nr, 16950429)
		a = m.M
		aT = -1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aS
	Ns = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = Ns
	aT = aS
	goto r
fd:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(fT+3))))
	xS = Nw << 24
	if -1 < xS {
		goto md
	}
	Nx = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Nx, 16792708)
	a = m.M
	goto a
fe:
	xR = 16944404
	goto ff
md:
	xT = 2
	Ny = int32(*(*uint8)(unsafe.Add(a, uint32(fT+xT))))
	xU = 16
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(fT+1))))
	bM = Ny<<(uint(xU)%32) | Nz | NA<<8 | xS
	NB = *(*int32)(unsafe.Add(a, uint32(fS+12)))
	fU = *(*int32)(unsafe.Add(a, uint32(NB+xQ<<(uint(xT)%32)+-4)))
	NC = *(*int32)(unsafe.Add(a, uint32(l1+xU)))
	if uint32(NC) <= uint32(bM) {
		goto me
	}
	ND = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	j5 = ND
mf:
	x5 = bM << 2
	fW = *(*int32)(unsafe.Add(a, uint32(j5+x5)))
	x6 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < x6 {
		x7 = j5
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = x6 + 1
	NK = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x7 = NK
mg:
	*(*int32)(unsafe.Add(a, uint32(x7+x5))) = fU
	if fW == 0 {
		goto mh
	}
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < x9 {
		j6 = x8
		goto a1
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ya
	if ya != 0 {
		j6 = x8
		goto a1
	}
	Fn2144(m, fW)
	a = m.M
	bN = 0
N:
	if 0 <= bN {
		goto b
	}
	goto a
me:
	NE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(bM) <= uint32(NE<<1) {
		goto mi
	}
	xV = l1 + 24
	NF = *(*int32)(unsafe.Add(a, uint32(xV)))
	if NF != 0 {
		goto cW
	}
	xW = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xV))) = xW
	if xW != 0 {
		goto cW
	}
	bN = -1
	goto N
mi:
	j4 = bM << 1
	if 536870911 < uint32(j4) {
		goto mj
	}
	xZ = l1 + 12
	NI = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x0 = bM << 3
	fV = Fn2364(m, NI, x0)
	a = m.M
	if fV != 0 {
		goto mk
	}
mj:
	NJ = Fn4137(m)
	a = m.M
	bN = -1
	goto N
cW:
	dF = Fn1651(m, bM)
	a = m.M
	if dF == 0 {
		bN = -1
		goto N
	}
	NG = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	NH = Fn1807(m, NG, dF, fU)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xX {
		goto cX
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xY
	if xY != 0 {
		goto cX
	}
	Fn2144(m, dF)
	a = m.M
cX:
	bN = NH >> 31
	goto N
mk:
	*(*int32)(unsafe.Add(a, uint32(xZ))) = fV
	x1 = l1 + 16
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	if uint32(j4) <= uint32(x2) {
		goto cY
	}
	x3 = x2 << 2
	x4 = x0 - x3
	if x4 == 0 {
		goto cY
	}
	base.MemoryFill(m, fV+x3, int32(0), x4)
cY:
	*(*int32)(unsafe.Add(a, uint32(x1))) = j4
	j5 = fV
	goto mf
a1:
	bN = j6
	goto N
mh:
	yb = l1 + 20
	NL = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = NL + 1
	j6 = 0
	goto a1
ml:
	NS = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if NS != 0 {
		goto mm
	}
	NT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, NT, 16950429)
	a = m.M
	aU = -1
	goto y
bg:
	yi = *(*int32)(unsafe.Add(a, uint32(ye)))
	if yi < 0 {
		goto ml
	}
	if yi <= dG {
		goto mn
	}
	NR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, NR, 16921336)
	a = m.M
	aU = -1
	goto y
e8:
	yh = dH + 1
	if yh != j7 {
		dH = yh
		goto e7
	}
	goto bg
e9:
	fX = yg + 1
	if fX == 0 {
		goto mo
	}
	base.MemoryCopy(m, dI, yf+dG, fX)
mo:
	NQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dI+fX))) = uint8(NQ)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = dI
	*(*int32)(unsafe.Add(a, uint32(yc))) = dI
	aU = fX
	goto y
mn:
	*(*int32)(unsafe.Add(a, uint32(ye))) = -1
	yj = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = yj
	j7 = yj
	goto e6
mm:
	yk = -1
	dJ = Fn5693(m, l0, l1, yk)
	a = m.M
	if dJ < 0 {
		ym = yk
		goto cZ
	}
	if dJ == 0 {
		goto mp
	}
	yl = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(yl+dJ+-1))))
	if NU == 10 {
		goto mq
	}
mp:
	NV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, NV, 16950429)
	a = m.M
	aU = -1
	goto y
cZ:
	aU = ym
	goto y
mq:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dJ
	NW = Fn5696(m, l1, yl, dJ, yc)
	a = m.M
	ym = NW
	goto cZ
fa:
	yn = 8
	fY = *(*int32)(unsafe.Add(a, uint32(l1+yn)))
	yo = *(*int32)(unsafe.Add(a, uint32(fY+yn)))
	NY = *(*int32)(unsafe.Add(a, uint32(fY+20)))
	if NY < yo {
		goto mr
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N0 = *(*int32)(unsafe.Add(a, uint32(fY+16)))
	if N0 != 0 {
		goto ms
	}
	yp = 16785995
mt:
	Fn4116(m, NZ, yp)
	a = m.M
	goto a
mr:
	N1 = *(*int32)(unsafe.Add(a, uint32(fY+12)))
	fZ = *(*int32)(unsafe.Add(a, uint32(N1+yo<<2+-4)))
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yq = 0
	T = Fn1686(m, N2, yq, 10)
	a = m.M
	if T == yq {
		goto a
	}
	if T != 0 {
		goto mu
	}
	Fn4147(m, 16960771, 714)
	a = m.M
c0:
	yy = -1
mv:
	U = yy
c1:
	yz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yz {
		goto c2
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = yA
	if yA != 0 {
		goto c2
	}
	Fn2144(m, T)
	a = m.M
c2:
	if -1 < U {
		goto mw
	}
	yB = 0
	Oa = *(*int32)(unsafe.Add(a, _consts[1]))
	yC = *(*int32)(unsafe.Add(a, uint32(Oa+88)))
	if yC == yB {
		yD = yB
		goto mx
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(yC+4)))
	yD = Ob
mx:
	if yD != 0 {
		goto a
	}
	Oc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Oc, 16792738)
	a = m.M
	goto a
ms:
	yp = 16944404
	goto mt
mu:
	N3 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(N3+87))))
	if N4&1 == 0 {
		N5 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, N5, 16951298)
		a = m.M
		goto c0
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if !(15 < uint32(f0)) {
		N6 = *(*int32)(unsafe.Add(a, uint32(T+12)))
		U = N6 * (1 - f0&3)
		goto c1
	}
	yr = 3
	ys = int32(uint32(f0) >> (uint(yr) % 32))
	yt = f0 & yr
	yu = ys<<2 + T
	N7 = *(*int32)(unsafe.Add(a, uint32(yu+8)))
	j8 = N7
	j9 = yu + 4
	yv = ys + -1
my:
	if 3 < uint32(j8) {
		goto a2
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(j9)))
	f1 = N8 | j8<<30
	yw = yv + -1
	if 0 < yw {
		j8 = f1
		j9 = j9 + -4
		yv = yw
		goto my
	}
	if f1 < 0 {
		goto mz
	}
	U = f1 * (1 - yt)
	goto c1
a2:
	N9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, N9, 16803312)
	a = m.M
	goto c0
mz:
	if uint32(yt) < 2 {
		goto a2
	}
	yx = -2147483648
	if f1 == yx {
		yy = yx
		goto mv
	}
	goto a2
mw:
	Od = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(Od) <= uint32(U) {
		goto mA
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	kb = Oe
mB:
	yO = U << 2
	f3 = *(*int32)(unsafe.Add(a, uint32(kb+yO)))
	yP = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < yP {
		yQ = kb
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = yP + 1
	Ol = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	yQ = Ol
mC:
	*(*int32)(unsafe.Add(a, uint32(yQ+yO))) = fZ
	if f3 == 0 {
		goto mD
	}
	yR = 0
	yS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < yS {
		kc = yR
		goto a3
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = yT
	if yT != 0 {
		kc = yR
		goto a3
	}
	Fn2144(m, f3)
	a = m.M
	bO = 0
O:
	if 0 <= bO {
		goto b
	}
	goto a
mA:
	Of = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(U) <= uint32(Of<<1) {
		goto mE
	}
	yE = l1 + 24
	Og = *(*int32)(unsafe.Add(a, uint32(yE)))
	if Og != 0 {
		goto c3
	}
	yF = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yE))) = yF
	if yF != 0 {
		goto c3
	}
	bO = -1
	goto O
mE:
	ka = U << 1
	if 536870911 < uint32(ka) {
		goto mF
	}
	yI = l1 + 12
	Oj = *(*int32)(unsafe.Add(a, uint32(yI)))
	yJ = U << 3
	f2 = Fn2364(m, Oj, yJ)
	a = m.M
	if f2 != 0 {
		goto mG
	}
mF:
	Ok = Fn4137(m)
	a = m.M
	bO = -1
	goto O
c3:
	dK = Fn1651(m, U)
	a = m.M
	if dK == 0 {
		bO = -1
		goto O
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Oi = Fn1807(m, Oh, dK, fZ)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < yG {
		goto c4
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = yH
	if yH != 0 {
		goto c4
	}
	Fn2144(m, dK)
	a = m.M
c4:
	bO = Oi >> 31
	goto O
mG:
	*(*int32)(unsafe.Add(a, uint32(yI))) = f2
	yK = l1 + 16
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	if uint32(ka) <= uint32(yL) {
		goto c5
	}
	yM = yL << 2
	yN = yJ - yM
	if yN == 0 {
		goto c5
	}
	base.MemoryFill(m, f2+yM, int32(0), yN)
c5:
	*(*int32)(unsafe.Add(a, uint32(yK))) = ka
	kb = f2
	goto mB
a3:
	bO = kc
	goto O
mD:
	yU = l1 + 20
	Om = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = Om + 1
	kc = 0
	goto a3
e3:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Oq = *(*int32)(unsafe.Add(a, uint32(f4+12)))
	f5 = *(*int32)(unsafe.Add(a, uint32(Oq+yW<<2+-4)))
	Or = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(Or) <= uint32(bP) {
		goto mH
	}
	Os = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ke = Os
mI:
	y8 = bP << 2
	f7 = *(*int32)(unsafe.Add(a, uint32(ke+y8)))
	y9 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < y9 {
		za = ke
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = y9 + 1
	Oz = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	za = Oz
mJ:
	*(*int32)(unsafe.Add(a, uint32(za+y8))) = f5
	if f7 == 0 {
		goto mK
	}
	zb = 0
	zc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < zc {
		kf = zb
		goto a4
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = zd
	if zd != 0 {
		kf = zb
		goto a4
	}
	Fn2144(m, f7)
	a = m.M
	bQ = 0
P:
	if 0 <= bQ {
		goto b
	}
	goto a
e4:
	yX = 16944404
	goto e5
mH:
	Ot = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(bP) <= uint32(Ot<<1) {
		goto mL
	}
	yY = l1 + 24
	Ou = *(*int32)(unsafe.Add(a, uint32(yY)))
	if Ou != 0 {
		goto c6
	}
	yZ = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yY))) = yZ
	if yZ != 0 {
		goto c6
	}
	bQ = -1
	goto P
mL:
	kd = bP << 1
	if 536870911 < uint32(kd) {
		goto mM
	}
	y2 = l1 + 12
	Ox = *(*int32)(unsafe.Add(a, uint32(y2)))
	y3 = bP << 3
	f6 = Fn2364(m, Ox, y3)
	a = m.M
	if f6 != 0 {
		goto mN
	}
mM:
	Oy = Fn4137(m)
	a = m.M
	bQ = -1
	goto P
c6:
	dL = Fn1651(m, bP)
	a = m.M
	if dL == 0 {
		bQ = -1
		goto P
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Ow = Fn1807(m, Ov, dL, f5)
	a = m.M
	y0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < y0 {
		goto c7
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = y1
	if y1 != 0 {
		goto c7
	}
	Fn2144(m, dL)
	a = m.M
c7:
	bQ = Ow >> 31
	goto P
mN:
	*(*int32)(unsafe.Add(a, uint32(y2))) = f6
	y4 = l1 + 16
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	if uint32(kd) <= uint32(y5) {
		goto c8
	}
	y6 = y5 << 2
	y7 = y3 - y6
	if y7 == 0 {
		goto c8
	}
	base.MemoryFill(m, f6+y6, int32(0), y7)
c8:
	*(*int32)(unsafe.Add(a, uint32(y4))) = kd
	ke = f6
	goto mI
a4:
	bQ = kf
	goto P
mK:
	ze = l1 + 20
	OA = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = OA + 1
	kf = 0
	goto a4
bf:
	OE = *(*int32)(unsafe.Add(a, uint32(bR+20)))
	if OE < kg {
		goto mO
	}
	OF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	OG = *(*int32)(unsafe.Add(a, uint32(bR+16)))
	if OG != 0 {
		goto mP
	}
	zi = 16785995
mQ:
	Fn4116(m, OF, zi)
	a = m.M
	goto a
mO:
	OH = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	zj = kg + -1
	kk = *(*int32)(unsafe.Add(a, uint32(OH+zj<<2)))
	zk = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < zk {
		goto c9
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = zl
	if zl != 0 {
		goto c9
	}
	Fn2144(m, kk)
	a = m.M
c9:
	zm = 8
	OI = *(*int32)(unsafe.Add(a, uint32(l1+zm)))
	*(*int32)(unsafe.Add(a, uint32(OI+zm))) = zj
	goto b
mP:
	zi = 16944404
	goto mQ
e1:
	f8 = zp + -1
	*(*int32)(unsafe.Add(a, uint32(zo))) = f8
	dM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(dM+16))) = base.B2i32(f8 != zq)
	OK = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	zr = OK + f8<<2
	f9 = *(*int32)(unsafe.Add(a, uint32(zr)))
	if f8 == zq {
		zs = zn
		goto mR
	}
	OL = *(*int32)(unsafe.Add(a, uint32(zr+-4)))
	zs = OL
mR:
	*(*int32)(unsafe.Add(a, uint32(dM+20))) = zs
	if f9 < 0 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	if kl <= f9 {
		goto b
	}
	zt = kl
	km = kl<<2 + -4
mS:
	zu = zt + -1
	OM = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	zv = OM + km
	ga = *(*int32)(unsafe.Add(a, uint32(zv)))
	if ga == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(zv))) = 0
	zw = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < zw {
		goto a5
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = zx
	if zx != 0 {
		goto a5
	}
	Fn2144(m, ga)
	a = m.M
a5:
	if f9 < zu {
		zt = zu
		km = km + -4
		goto mS
	}
	*(*int32)(unsafe.Add(a, uint32(dM+8))) = f9
	goto b
eY:
	if (aV-aW)&1 == 0 {
		goto mT
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, OQ, 16978163)
	a = m.M
	kq = -1
	goto be
eZ:
	zz = 16944404
	goto e0
mT:
	zA = aV + -1
	if aV <= zA {
		ko = dN
		gb = aV
		zJ = 0
		goto mU
	}
	OR = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	zB = aW << 2
	OS = *(*int32)(unsafe.Add(a, uint32(OR+zB+-4)))
	kn = zB
	zC = zA
mV:
	zD = -1
	OT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	OU = *(*int32)(unsafe.Add(a, uint32(OT+12)))
	zE = OU + kn
	OV = *(*int32)(unsafe.Add(a, uint32(zE)))
	OW = *(*int32)(unsafe.Add(a, uint32(zE+4)))
	OX = Fn510(m, OS, OV, OW)
	a = m.M
	if OX <= zD {
		zG = zD
		goto mW
	}
	zF = zC + 2
	if zF < aV {
		kn = kn + 8
		zC = zF
		goto mV
	}
	zG = 0
mW:
	zH = 8
	zI = *(*int32)(unsafe.Add(a, uint32(l1+zH)))
	OY = *(*int32)(unsafe.Add(a, uint32(zI+zH)))
	ko = zI
	gb = OY
	zJ = zG
mU:
	if gb <= aW {
		goto mX
	}
	kp = gb<<2 + -4
	zK = gb + -1
mY:
	OZ = *(*int32)(unsafe.Add(a, uint32(ko+12)))
	zL = OZ + kp
	gc = *(*int32)(unsafe.Add(a, uint32(zL)))
	if gc == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(zL))) = 0
	zM = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < zM {
		goto a6
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = zN
	if zN != 0 {
		goto a6
	}
	Fn2144(m, gc)
	a = m.M
a6:
	zO = zK + -1
	if aW <= zO {
		kp = kp + -4
		zK = zO
		goto mY
	}
	*(*int32)(unsafe.Add(a, uint32(ko+8))) = aW
mX:
	kq = zJ
	goto be
eW:
	gd = zR + -1
	*(*int32)(unsafe.Add(a, uint32(zQ))) = gd
	zS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	zT = 0
	*(*int32)(unsafe.Add(a, uint32(zS+16))) = base.B2i32(gd != zT)
	O1 = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	zU = O1 + gd<<2
	V = *(*int32)(unsafe.Add(a, uint32(zU)))
	if gd == zT {
		zV = zP
		goto mZ
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(zU+-4)))
	zV = O2
mZ:
	*(*int32)(unsafe.Add(a, uint32(zS+20))) = zV
	if V < 0 {
		goto a
	}
	zW = 8
	dO = *(*int32)(unsafe.Add(a, uint32(l1+zW)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+zW)))
	if dP < V {
		goto m0
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(dO+20)))
	if O3 < V {
		goto m1
	}
m0:
	O4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O5 = *(*int32)(unsafe.Add(a, uint32(dO+16)))
	if O5 != 0 {
		goto m2
	}
	zX = 16785995
m3:
	Fn4116(m, O4, zX)
	a = m.M
	ku = -1
da:
	if 0 <= ku {
		goto b
	}
	goto a
m1:
	if (dP-V)&1 == 0 {
		goto m4
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, O6, 16978163)
	a = m.M
	ku = -1
	goto da
m2:
	zX = 16944404
	goto m3
m4:
	zY = V + 1
	if dP <= zY {
		ks = dO
		ge = dP
		z7 = 0
		goto m5
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	zZ = V << 2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7+zZ+-4)))
	kr = zZ
	z0 = zY
m6:
	z1 = -1
	O9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Pa = *(*int32)(unsafe.Add(a, uint32(O9+12)))
	z2 = Pa + kr
	Pb = *(*int32)(unsafe.Add(a, uint32(z2)))
	Pc = *(*int32)(unsafe.Add(a, uint32(z2+4)))
	Pd = Fn510(m, O8, Pb, Pc)
	a = m.M
	if Pd <= z1 {
		z4 = z1
		goto m7
	}
	z3 = z0 + 2
	if z3 < dP {
		kr = kr + 8
		z0 = z3
		goto m6
	}
	z4 = 0
m7:
	z5 = 8
	z6 = *(*int32)(unsafe.Add(a, uint32(l1+z5)))
	Pe = *(*int32)(unsafe.Add(a, uint32(z6+z5)))
	ks = z6
	ge = Pe
	z7 = z4
m5:
	if ge <= V {
		goto m8
	}
	kt = ge<<2 + -4
	z8 = ge + -1
m9:
	Pf = *(*int32)(unsafe.Add(a, uint32(ks+12)))
	z9 = Pf + kt
	gf = *(*int32)(unsafe.Add(a, uint32(z9)))
	if gf == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(z9))) = 0
	Aa = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Aa {
		goto a7
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Ab
	if Ab != 0 {
		goto a7
	}
	Fn2144(m, gf)
	a = m.M
a7:
	Ac = z8 + -1
	if V <= Ac {
		kt = kt + -4
		z8 = Ac
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(ks+8))) = V
m8:
	ku = z7
	goto da
na:
	Pm = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Pm != 0 {
		goto nb
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Pn, 16950429)
	a = m.M
	ap = -1
	goto x
bd:
	Aj = *(*int32)(unsafe.Add(a, uint32(Af)))
	if Aj < 0 {
		goto na
	}
	if Aj <= dQ {
		goto nc
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Pl, 16921336)
	a = m.M
	ap = -1
	goto x
eT:
	Ai = dR + 1
	if Ai != kv {
		dR = Ai
		goto eS
	}
	goto bd
eU:
	gg = Ah + 1
	if gg == 0 {
		goto nd
	}
	base.MemoryCopy(m, dS, Ag+dQ, gg)
nd:
	Pk = 0
	*(*uint8)(unsafe.Add(a, uint32(dS+gg))) = uint8(Pk)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = dS
	*(*int32)(unsafe.Add(a, uint32(Ad))) = dS
	ap = gg
	goto x
nc:
	*(*int32)(unsafe.Add(a, uint32(Af))) = -1
	Ak = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ak
	kv = Ak
	goto eR
nb:
	Al = -1
	dT = Fn5693(m, l0, l1, Al)
	a = m.M
	if dT < 0 {
		An = Al
		goto db
	}
	if dT == 0 {
		goto ne
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(Am+dT+-1))))
	if Po == 10 {
		goto nf
	}
ne:
	Pp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Pp, 16950429)
	a = m.M
	ap = -1
	goto x
db:
	ap = An
	goto x
nf:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dT
	Pq = Fn5696(m, l1, Am, dT, Ad)
	a = m.M
	An = Pq
	goto db
eV:
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dU = Fn3082(m, Ps, ap+-1, 16798100)
	a = m.M
	if dU != 0 {
		goto ng
	}
	Ao = 0
	Pt = *(*int32)(unsafe.Add(a, _consts[24]))
	Pu = *(*int32)(unsafe.Add(a, _consts[1]))
	Ap = *(*int32)(unsafe.Add(a, uint32(Pu+88)))
	if Ap == Ao {
		Aq = Ao
		goto nh
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(Ap+4)))
	Aq = Pv
nh:
	Pw = Fn4118(m, Aq, Pt)
	a = m.M
	if Pw == 0 {
		goto a
	}
	Px = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Px, 16839332)
	a = m.M
	goto a
ng:
	Py = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Ar = Fn862(m, Py, dU)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < As {
		goto dc
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = At
	if At != 0 {
		goto dc
	}
	Fn2144(m, dU)
	a = m.M
dc:
	if Ar == 0 {
		goto a
	}
	Au = 8
	bS = *(*int32)(unsafe.Add(a, uint32(l1+Au)))
	Av = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	Aw = bS + Au
	dV = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Pz = *(*int32)(unsafe.Add(a, uint32(bS+24)))
	if dV != Pz {
		Ay = Av
		ky = dV
		goto ni
	}
	Ax = int32(uint32(dV)>>3) + 6
	if uint32(dV^2147483647) < uint32(Ax) {
		goto a8
	}
	kw = Ax + dV
	if 536870911 < uint32(kw) {
		goto a8
	}
	kx = Fn2364(m, Av, kw<<2)
	a = m.M
	if kx == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bS+24))) = kw
	*(*int32)(unsafe.Add(a, uint32(bS+12))) = kx
	PA = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	Ay = kx
	ky = PA
ni:
	*(*int32)(unsafe.Add(a, uint32(Aw))) = ky + 1
	*(*int32)(unsafe.Add(a, uint32(Ay+ky<<2))) = Ar
	goto b
a8:
	PB = *(*int32)(unsafe.Add(a, _consts[1]))
	PC = Fn1132(m, PB)
	a = m.M
	goto a
eO:
	AD = AB + -1
	*(*int32)(unsafe.Add(a, uint32(AA))) = AD
	PG = *(*int32)(unsafe.Add(a, uint32(gh+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(PG+AD<<2)))
	if dW == 0 {
		goto a
	}
	PH = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	AE = Fn862(m, PH, dW)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < AF {
		goto dd
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = AG
	if AG != 0 {
		goto dd
	}
	Fn2144(m, dW)
	a = m.M
dd:
	if AE == 0 {
		goto a
	}
	AH = 8
	bT = *(*int32)(unsafe.Add(a, uint32(l1+AH)))
	AI = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	AJ = bT + AH
	dX = *(*int32)(unsafe.Add(a, uint32(AJ)))
	PI = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	if dX != PI {
		AL = AI
		kB = dX
		goto nj
	}
	AK = int32(uint32(dX)>>3) + 6
	if uint32(dX^2147483647) < uint32(AK) {
		goto ag
	}
	kz = AK + dX
	if 536870911 < uint32(kz) {
		goto ag
	}
	kA = Fn2364(m, AI, kz<<2)
	a = m.M
	if kA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bT+24))) = kz
	*(*int32)(unsafe.Add(a, uint32(bT+12))) = kA
	PJ = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	AL = kA
	kB = PJ
nj:
	*(*int32)(unsafe.Add(a, uint32(AJ))) = kB + 1
	*(*int32)(unsafe.Add(a, uint32(AL+kB<<2))) = AE
	goto b
eP:
	AC = 16944404
	goto eQ
eL:
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(AN))) = kD
	AQ = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(AQ+kD<<2)))
	if aX == 0 {
		goto a
	}
	if AO < kD {
		goto nk
	}
	PM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	PN = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	if PN != 0 {
		goto nl
	}
	AR = 16785995
nm:
	Fn4116(m, PM, AR)
	a = m.M
	bW = 0
W:
	AW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < AW {
		goto de
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = AX
	if AX != 0 {
		goto de
	}
	Fn2144(m, aX)
	a = m.M
de:
	if bW == 0 {
		goto a
	}
	AY = 8
	bX = *(*int32)(unsafe.Add(a, uint32(l1+AY)))
	AZ = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	A0 = bX + AY
	dZ = *(*int32)(unsafe.Add(a, uint32(A0)))
	PU = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	if dZ != PU {
		A2 = AZ
		kH = dZ
		goto nn
	}
	A1 = int32(uint32(dZ)>>3) + 6
	if uint32(dZ^2147483647) < uint32(A1) {
		goto af
	}
	kF = A1 + dZ
	if 536870911 < uint32(kF) {
		goto af
	}
	kG = Fn2364(m, AZ, kF<<2)
	a = m.M
	if kG == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bX+24))) = kF
	*(*int32)(unsafe.Add(a, uint32(bX+12))) = kG
	PV = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	A2 = kG
	kH = PV
nn:
	*(*int32)(unsafe.Add(a, uint32(A0))) = kH + 1
	*(*int32)(unsafe.Add(a, uint32(A2+kH<<2))) = bW
	goto b
eM:
	AP = 16944404
	goto eN
nk:
	AS = kC + -2
	*(*int32)(unsafe.Add(a, uint32(bU+8))) = AS
	bV = *(*int32)(unsafe.Add(a, uint32(AQ+AS<<2)))
	if bV != 0 {
		goto no
	}
	bW = 0
	goto W
nl:
	AR = 16944404
	goto nm
no:
	kE = *(*int32)(unsafe.Add(a, _consts[1]))
	if aX != 0 {
		goto np
	}
	PO = Fn865(m, kE, bV)
	a = m.M
	dY = PO
df:
	AU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < AU {
		bW = dY
		goto W
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = AV
	if AV != 0 {
		bW = dY
		goto W
	}
	Fn2144(m, bV)
	a = m.M
	bW = dY
	goto W
np:
	AT = 4
	PP = *(*int32)(unsafe.Add(a, uint32(aX+AT)))
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(PP+87))))
	if PQ&AT == 0 {
		PR = 0
		PS = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, kE, PS, 16924592)
		a = m.M
		dY = PR
		goto df
	}
	PT = Fn860(m, kE, bV, aX, 0)
	a = m.M
	dY = PT
	goto df
eI:
	kJ = b + 140
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if d0 <= 2147483646 {
		goto nq
	}
	PY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, PY, 17032977)
	a = m.M
	aZ = -1
s:
	if aZ < 0 {
		goto a
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	A7 = P5
	goto eJ
nq:
	A4 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if A4 < 0 {
		goto dg
	}
	if A4 <= d0 {
		goto nr
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, PZ, 16921336)
	a = m.M
	aZ = -1
	goto s
dg:
	P1 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if P1 != 0 {
		goto ns
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, P2, 16950429)
	a = m.M
	aZ = -1
	goto s
nr:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	A5 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = A5
	if A5-d0 < aY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d0 + aY
	P0 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = P0 + d0
	aZ = aY
	goto s
ns:
	A6 = Fn5693(m, l0, l1, aY)
	a = m.M
	if !(0 <= A6) {
		aZ = -1
		goto s
	}
	if !(uint32(aY) <= uint32(A6)) {
		P3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, P3, 16950429)
		a = m.M
		aZ = -1
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aY
	P4 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = P4
	aZ = aY
	goto s
eK:
	*(*int32)(unsafe.Add(a, uint32(l1+148))) = kK
	goto b
eF:
	kM = b + 140
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if d1 <= 2147483639 {
		goto nt
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qa, 17032977)
	a = m.M
	a1 = -1
t:
	if a1 < 0 {
		goto a
	}
	goto eG
nt:
	A9 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if A9 < 0 {
		goto dh
	}
	if A9 <= d1 {
		goto nu
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qb, 16921336)
	a = m.M
	a1 = -1
	goto t
dh:
	Qd = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Qd != 0 {
		goto nv
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qe, 16950429)
	a = m.M
	a1 = -1
	goto t
nu:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Ba = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Ba
	if Ba-d1 < a0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d1 + a0
	Qc = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = Qc + d1
	a1 = a0
	goto t
nv:
	Bb = Fn5693(m, l0, l1, a0)
	a = m.M
	if !(0 <= Bb) {
		a1 = -1
		goto t
	}
	if !(uint32(a0) <= uint32(Bb)) {
		Qf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Qf, 16950429)
		a = m.M
		a1 = -1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = a0
	Qg = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = Qg
	a1 = a0
	goto t
bc:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(a2+4))))
	if Qk != 0 {
		goto X
	}
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(a2+5))))
	if Ql != 0 {
		goto X
	}
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(a2+6))))
	if Qm != 0 {
		goto X
	}
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(a2+7))))
	if Qn != 0 {
		goto X
	}
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(a2+3))))
	kN = Qo << 24
	if -1 < kN {
		goto nw
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2147483647
	Qp = *(*int32)(unsafe.Add(a, _consts[4]))
	Qq = Fn4103(m, Qp, 16841491, b+128)
	a = m.M
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Qj = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Qj
	goto bc
nw:
	Qr = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(a2+2))))
	u = Qr | Qs<<16 | kN | kN>>31
	Bd = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	Be = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if Bd-Be < u {
		goto nx
	}
	Bi = Bd
	gi = Be + u
ny:
	*(*int32)(unsafe.Add(a, uint32(l1+104))) = Bi
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = gi
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = gi - u
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = gi
	goto b
nx:
	kO = b + 140
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if d2 <= u^2147483647 {
		goto nz
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qt, 17032977)
	a = m.M
	a3 = -1
u:
	if a3 < 0 {
		goto a
	}
	QA = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	QB = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	Bi = QA
	gi = QB
	goto ny
nz:
	Bf = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if Bf < 0 {
		goto di
	}
	if Bf <= d2 {
		goto nA
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qu, 16921336)
	a = m.M
	a3 = -1
	goto u
di:
	Qw = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Qw != 0 {
		goto nB
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, Qx, 16950429)
	a = m.M
	a3 = -1
	goto u
nA:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Bg = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Bg
	if Bg-d2 < u {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d2 + u
	Qv = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = Qv + d2
	a3 = u
	goto u
nB:
	Bh = Fn5693(m, l0, l1, u)
	a = m.M
	if !(0 <= Bh) {
		a3 = -1
		goto u
	}
	if !(uint32(u) <= uint32(Bh)) {
		Qy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, Qy, 16950429)
		a = m.M
		a3 = -1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = u
	Qz = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = Qz
	a3 = u
	goto u
ez:
	Bv = 16944404
	goto eA
ev:
	BP = BN + -1
	*(*int32)(unsafe.Add(a, uint32(BM))) = BP
	Rw = *(*int32)(unsafe.Add(a, uint32(gl+12)))
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw+BP<<2)))
	b0 = Rx
	goto v
ew:
	BO = 16944404
	goto ex
es:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(BQ))) = gn
	BR = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < BR {
		b0 = gn
		goto v
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = BS
	if BS != 0 {
		b0 = gn
		goto v
	}
	Fn2144(m, gm)
	a = m.M
	b0 = gn
	goto v
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fT, ly, b, E, fU, fV, U, lz, dW, lA, bT, bU, lB, aI, fW, lC int32
	var fX, dX, lD, lE, lF, lG, lH, fY, fZ, lI, j, f0, f1, f2, f3, f4 int32
	var f5, f6, lJ, bb, f7, dY, s, aa, ab, ac, ad, ae, af, lK, ag, L int32
	var N, O, P, Q, R, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, F, gl, gm, lL, dZ, lM, bV, bW, lN, aJ, gn, lO, gp, d0 int32
	var lP, lQ, lR, lS, lT, gq, gr, lU, lV, bX, lW, bY, gs, lX, V, lY int32
	var d1, lZ, bZ, b0, l4, aK, gt, l5, gu, d2, l6, l7, l8, l9, ma, b1 int32
	var mb, gv, mc, md, b2, o, me, aL, aM, bp, gw, gx, gy, mf, b3, b4 int32
	var gz, gA, bq, mg, b5, mh, W, gB, gC, mi, d3, mj, w, br, mk, ml int32
	var G, gD, d4, gE, mm, ah, mn, mo, ai, mp, mq, aj, mr, ms, ak, mt int32
	var mu, al, mv, mw, am, mx, my, mz, mA, mB, b6, mC, aN, d5, gF, mD int32
	var gG, d6, mE, mF, mG, mH, mI, d7, mJ, b7, gH, aO, gI, gJ, gK, mK int32
	var mL, mM, b8, mN, p, mO, gL, gM, gN, bs, mP, gO, mQ, mR, mS, mT int32
	var mU, b9, mV, gP, mW, ca, mX, gQ, gR, gS, bt, mY, gT, mZ, bc, m0 int32
	var gU, gV, m1, m2, cb, gW, d8, d9, gX, bd, gY, gZ, be, g0, g1, m3 int32
	var g2, g3, m4, g4, g5, g6, m5, g7, m6, g8, m7, ea, m8, cc, cd, m9 int32
	var aP, g9, na, ha, eb, nb, nc, nd, ne, nf, ce, ng, hb, nh, ni, cf int32
	var g, nj, S, hc, bu, cg, ec, hd, he, hf, nk, ch, ci, hg, hh, bv int32
	var nl, cj, nm, X, hi, hj, nn, ed, no, x, bw, np, nq, H, hk, ee int32
	var hl, nr, an, ns, nt, ao, nu, nv, ap, nw, nx, aq, ny, nz, ar, nA int32
	var nB, as, nC, nD, nE, nF, hm, nG, ck, aQ, hn, ho, hp, nH, nI, nJ int32
	var cl, nK, hq, hr, nL, cm, ef, aR, hs, ht, hu, nM, nN, nO, cn, nP int32
	var nQ, co, nR, aS, eg, hv, nS, hw, eh, nT, nU, nV, nW, nX, ei, nY int32
	var cp, hx, nZ, n0, cq, n1, at, n2, hy, ej, ek, hz, bf, hA, hB, bg int32
	var hC, hD, n3, hE, hF, n4, hG, hH, hI, n5, hJ, n6, hK, n7, el, n8 int32
	var cr, cs, n9, aT, hL, oa, hM, em, ob, oc, od, oe, of, ct, og, hN int32
	var oh, oi, cu, e, oj, hO, ok, cv, hP, hQ, ol, cw, bx, hR, hS, om int32
	var au, on, oo, by, cx, op, cy, oq, Y, hT, hU, or, en, os, y, bz int32
	var ot, ou, I, hV, eo, hW, aU, hX, hY, hZ, ov, ow, ox, cz, oy, oz int32
	var h0, oA, cA, h1, h2, oB, cB, ep, h3, oC, oD, aV, h4, h5, h6, oE int32
	var oF, oG, cC, oH, oI, oJ, h7, h8, h9, eq, av, oK, cD, oL, oM, oN int32
	var oO, oP, oQ, oR, oS, cE, cF, cG, bh, t, ia, oT, oU, ib, ic, id int32
	var ie, ig, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, q, o5, ih, ii int32
	var ij, ik, il, im, in, io, ip, o6, er, o7, cH, cI, o8, aW, iq, o9 int32
	var ir, es, pa, pb, pc, pd, pe, aX, is, pf, pg, aw, ph, pi, cJ, h int32
	var pj, it, pk, cK, iu, iv, pl, cL, bA, iw, ix, pm, ax, pn, po, bB int32
	var cM, pp, cN, pq, Z, iy, iz, pr, et, ps, z, bC, pt, pu, J, iA int32
	var eu, iB, aY, iC, iD, iE, pv, pw, px, cO, py, pz, iF, pA, cP, iG int32
	var iH, pB, cQ, ev, aZ, iI, iJ, iK, pC, pD, pE, cR, pF, bi, iL, ew int32
	var ex, bD, iM, iN, iO, pG, pH, ay, pI, az, aA, aB, pJ, pK, i, ey int32
	var iP, pL, pM, pN, ez, iQ, iR, iS, eA, cS, cT, K, iT, eB, pO, iU int32
	var iV, iW, bE, pP, iX, pQ, pR, pS, pT, pU, cU, pV, iY, pW, cV, pX int32
	var iZ, i0, i1, bF, pY, i2, pZ, bj, p0, bk, bl, p1, A, p2, i3, i4 int32
	var i5, i6, p3, eC, eD, cW, cX, p4, p5, p6, i7, i8, p7, cY, cZ, c0 int32
	var c1, c2, p8, p9, qa, qb, qc, r, qd, qe, qf, qg, qh, i9, ja, jb int32
	var jc, qi, eE, qj, c3, c4, qk, a0, jd, ql, je, eF, qm, qn, qo, qp int32
	var qq, bG, qr, jf, qs, qt, c5, c, jg, qu, jh, qv, c6, qw, ji, qx int32
	var c7, jj, jk, qy, c8, eG, jl, jm, qz, c9, eH, jn, qA, qB, qC, jo int32
	var eI, da, jp, qD, jq, qE, qF, jr, qG, qH, eJ, qI, db, dc, qJ, a1 int32
	var js, qK, jt, eK, qL, qM, qN, qO, qP, dd, qQ, ju, qR, qS, aC, qT int32
	var qU, aD, qV, de, jv, qW, qX, B, qY, eL, df, eM, a2, eN, jw, dg int32
	var jx, eO, dh, jy, eP, jz, qZ, q0, q1, q2, eQ, jA, jB, jC, jD, bH int32
	var jE, eR, jF, eS, jG, q3, q4, q5, q6, jH, jI, jJ, jK, jL, jM, q7 int32
	var q8, aE, q9, ra, jN, jO, jP, rb, bm, T, rc, rd, bI, re, rf, jQ int32
	var rg, di, rh, eT, ri, dj, dk, rj, a3, jR, rk, jS, eU, rl, rm, rn int32
	var ro, rp, dl, rq, jT, rr, rs, dm, jU, rt, ru, l, jV, jW, rv, bJ int32
	var rw, eV, rx, ry, dn, rz, jX, rA, jY, rB, bK, rC, eW, rD, rE, do int32
	var rF, jZ, rG, j0, C, dp, bn, eX, j1, j2, j3, j4, eY, j5, eZ, j6 int32
	var dq, dr, ds, dt, du, dv, dw, j7, dx, j8, k, d, j9, rH, rI, e0 int32
	var rJ, dy, dz, rK, a4, ka, rL, kb, e1, rM, rN, rO, rP, rQ, e2, kc int32
	var rR, rS, dA, D, rT, u, bo, rU, dB, rV, rW, aF, rX, rY, bL, rZ int32
	var r0, kd, r1, dC, ke, aG, r2, r3, r4, bM, r5, r6, kf, r7, dD, e3 int32
	var kg, kh, e4, r8, r9, e5, e6, ki, kj, kk, bN, kl, km, dE, sa, sb int32
	var kn, dF, sc, e7, ko, sd, se, e8, e9, sf, kp, kq, fa, sg, kr, ks int32
	var sh, fb, si, dG, dH, sj, a5, kt, sk, ku, fc, sl, sm, sn, so, sp int32
	var bO, sq, kv, sr, ss, dI, f, st, su, sv, bP, sw, sx, sy, sz, sA int32
	var sB, a6, sC, a7, fd, dJ, fe, sD, kw, sE, sF, kx, ky, sG, dK, sH int32
	var ff, fg, sI, dL, dM, sJ, a8, kz, sK, kA, fh, sL, sM, sN, sO, sP int32
	var fi, kB, kC, fj, bQ, sQ, sR, a9, kD, sS, kE, kF, fk, sT, sU, sV int32
	var sW, sX, sY, n, sZ, s0, fl, kG, s1, fm, kH, s2, fn, kI, s3, fo int32
	var kJ, s4, fp, kK, s5, fq, kL, s6, fr, kM, s7, fs, kN, s8, ft, kO int32
	var s9, fu, kP, ta, fv, kQ, tb, kR, tc, dN, td, kS, v, te, fw, dO int32
	var fx, ba, fy, kT, dP, kU, fz, dQ, kV, fA, kW, tf, tg, th, ti, fB int32
	var kX, kY, kZ, k0, bR, k1, fC, k2, fD, k3, tj, tk, tl, tm, k4, k5 int32
	var k6, k7, k8, k9, tn, dR, to, la, tp, lb, dS, fE, lc, tq, ld, tr int32
	var ts, le, tt, lf, fF, dT, tu, fG, tv, tw, dU, tx, lg, ty, tz, dV int32
	var lh, tA, aH int32
	var fH, li, fI, lj, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM int64
	var tN, tO, tP, tQ, tR, fJ, fK, lk, tS, tT, tU, tV, tW, ll, tX, tY int64
	var tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, fL int64
	var fM, lm, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur int64
	var us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, fN int64
	var fO, ln, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU int64
	var uV, uW, uX, uY, fP, fQ, lo, uZ, u0, u1, u2, u3, u4, u5, u6, u7 int64
	var fR, lp, u8, u9, lq, va, vb, lr, vc, vd, ve, vf, vg, vh, vi, vj int64
	var vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, ls, vy int64
	var vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO int64
	var vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4 int64
	var v5, v6, v7, v8, v9, wa, wb, wc, fS, wd, we, wf, lt, wg, wh, wi int64
	var wj, wk, wl, lu, wm, wn, wo, wp, wq, wr, ws, wt, lv, wu, wv, lw int64
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, bS, wH, wI, wJ, wK int64
	var wL, wM, wN, wO, wP, wQ, lx int64
	fT = 0
	ly = m.G0
	b = ly - 352
	m.G0 = b
	switch l2 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto aN
	case 7:
		goto aO
	case 8:
		goto aP
	case 9:
		goto aQ
	case 10:
		goto aR
	case 11:
		goto aS
	}
	E = Fn12723(m, 52)
	a = m.M
	if E == 0 {
		goto aT
	}
	fH = 0
	*(*int64)(unsafe.Add(a, uint32(E)+20)) = fH
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fU
	li = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = li
	*(*int64)(unsafe.Add(a, uint32(E))) = li
	*(*int64)(unsafe.Add(a, uint32(E)+28)) = fH
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = fH
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = fV
	*(*uint8)(unsafe.Add(a, uint32(E)+50)) = uint8(fV)
	*(*uint16)(unsafe.Add(a, uint32(E)+48)) = uint16(fU)
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	lz = *(*int32)(unsafe.Add(a, uint32(U)))
	if lz != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = -1
	dW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dW != lA {
		goto I
	}
	bT = 4
	bU = U + bT
	lB = m.G0
	aI = lB - 16
	m.G0 = aI
	fW = *(*int32)(unsafe.Add(a, uint32(bU)))
	lC = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	fX = fW << 1
	if uint32(bT) < uint32(fX) {
		goto aV
	}
	dX = bT
aW:
	Fn12063(m, aI+bT, fW, lC, dX, 4, 28)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if lD != 1 {
		goto aX
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn8633(m, lE, lF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 352
	return
aY:
	tA = m.G0
	aH = tA - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = lc
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = dS
	lx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = lx | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = lx | base.I64_extend_i32_u(aH+12)
	Fn8594(m, 16778292, aH+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	lh = 1
	Fn11121(m, lh, lh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	tz = m.G0
	dV = tz - 16
	m.G0 = dV
	*(*int64)(unsafe.Add(a, uint32(dV))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dV+15)
	Fn8594(m, 16780778, dV, 19830468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
aJ:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if st == 0 {
		goto a3
	}
	su = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(su)
	sv = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sv
m:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+44))
	if base.I32_wrap_i64(bS)&1 == 0 {
		goto a4
	}
	sF = *(*int32)(unsafe.Add(a, uint32(f)))
	if sF != 0 {
		goto a2
	}
	kx = base.I32_wrap_i64(int64(uint64(bS) >> 8))
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ky = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ky == 0 {
		goto a5
	}
	sG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dK = sG + ky*28
	sH = *(*int32)(unsafe.Add(a, uint32(dK+-28)))
	if sH == 8 {
		goto a6
	}
a5:
	ff = Fn12723(m, 1)
	a = m.M
	if ff == 0 {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(kx)
	fg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fg != sI {
		goto J
	}
	dL = 4
	dM = f + dL
	sJ = m.G0
	a8 = sJ - 16
	m.G0 = a8
	kz = *(*int32)(unsafe.Add(a, uint32(dM)))
	sK = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	kA = kz << 1
	if uint32(dL) < uint32(kA) {
		goto a7
	}
	fh = dL
a8:
	Fn12063(m, a8+dL, kz, sK, fh, 4, 28)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if sL != 1 {
		goto a9
	}
	sM = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	sN = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn8633(m, sM, sN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	D = b + 252
	rT = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rT
	wd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = we
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(u)+22)))
	wf = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+20)))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+21)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+23)))
	if rW == 0 {
		goto D
	}
	if dB&255 == 2 {
		goto ba
	}
	if bo < 0 {
		goto K
	}
	if dB&1 != 0 {
		goto D
	}
K:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 0 {
		goto bb
	}
	lt = 4294967296
bc:
	r2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r2
	wg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(D))) = wh
	kq = 1
	fa = 0
	lw = lt
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kq
	*(*int32)(unsafe.Add(a, uint32(l0))) = fa
	sg = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = sg
	ww = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = wx
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lw | wf
	goto c
aL:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+24))))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+21)))
	if eX == 2 {
		goto be
	}
	switch j0 {
	default:
	case 1:
		goto bf
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6, 8:
		goto P
	case 7, 9:
		goto Q
	case 10:
		goto R
	case 11:
		goto S
	}
	j3 = 1
	j4 = dp & j3
	if j4 != 0 {
		goto bg
	}
	eY = j3
bh:
	if j4 == 0 {
		dx = eY
		goto E
	}
	if eX&1 != 0 {
		dx = eY
		goto E
	}
bi:
	dx = 4
E:
	j8 = Fn12723(m, 52)
	a = m.M
	if j8 != 0 {
		k = dx
		d = j8
		goto b
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if jV == 2 {
		goto T
	}
	if jV&1 != 0 {
		goto T
	}
	Fn12075(m, b+40, l1, l3)
	a = m.M
	vR = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vS
	jW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jW == -1 {
		goto bj
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = rv
	vT = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = vW
	*(*int32)(unsafe.Add(a, uint32(l0))) = jW
	goto c
aO:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if jg == 2 {
		goto U
	}
	if jg&1 != 0 {
		goto U
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)))
	if qu != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jh != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
bm:
	Fn8672(m, 19631636, 43, 20089228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	pj = *(*int32)(unsafe.Add(a, uint32(h)))
	if pj != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	it = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if it != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
bp:
	Fn8672(m, 19631636, 43, 20089260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	oj = *(*int32)(unsafe.Add(a, uint32(e)))
	if oj != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	hO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hO != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
bs:
	Fn8672(m, 19631636, 43, 20089292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 17179869184
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	nj = *(*int32)(unsafe.Add(a, uint32(g)))
	if nj != 0 {
		goto V
	}
	S = b + 44
	hc = 0
	bu = hc
	cg = 4
	ec = hc
bt:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hd != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
W:
	hy = int32(uint32(bu) >> 1)
	if hy == 0 {
		goto bw
	}
	ej = bu*28 + -28
	ek = 0
	hz = hy
bx:
	bf = cg + ek
	hA = 8
	hB = bf + hA
	uq = *(*int64)(unsafe.Add(a, uint32(hB)))
	bg = cg + ej
	hC = bg + hA
	ur = *(*int64)(unsafe.Add(a, uint32(hC)))
	*(*int64)(unsafe.Add(a, uint32(hB))) = ur
	*(*int64)(unsafe.Add(a, uint32(hC))) = uq
	hD = 20
	n3 = *(*int32)(unsafe.Add(a, uint32(bg+hD)))
	hE = 16
	hF = bg + hE
	n4 = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = bf + hE
	us = *(*int64)(unsafe.Add(a, uint32(hG)))
	*(*int64)(unsafe.Add(a, uint32(hF))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(bf)))
	uu = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = uu
	*(*int64)(unsafe.Add(a, uint32(bg))) = ut
	*(*int32)(unsafe.Add(a, uint32(hG))) = n4
	*(*int32)(unsafe.Add(a, uint32(bf+hD))) = n3
	hH = 24
	hI = bg + hH
	n5 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = bf + hH
	n6 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = n6
	*(*int32)(unsafe.Add(a, uint32(hJ))) = n5
	hK = hz + -1
	if hK != 0 {
		ej = ej + -28
		ek = ek + 28
		hz = hK
		goto bx
	}
bw:
	Fn11681(m, b+40, b+232)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if n7 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	el = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if el != n8 {
		goto X
	}
	cr = 4
	cs = g + cr
	n9 = m.G0
	aT = n9 - 16
	m.G0 = aT
	hL = *(*int32)(unsafe.Add(a, uint32(cs)))
	oa = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	hM = hL << 1
	if uint32(cr) < uint32(hM) {
		goto bz
	}
	em = cr
bA:
	Fn12063(m, aT+cr, hL, oa, em, 4, 28)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if ob != 1 {
		goto bB
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	od = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn8633(m, oc, od)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17179869184
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	me = *(*int32)(unsafe.Add(a, uint32(o)))
	if me != 0 {
		goto Y
	}
	aL = b + 44
	aM = 0
	bp = 4
bC:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	gw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gw != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
Z:
	gW = int32(uint32(aM) >> 1)
	if gW == 0 {
		goto bF
	}
	d8 = aM*28 + -28
	d9 = 0
	gX = gW
bG:
	bd = bp + d9
	gY = 8
	gZ = bd + gY
	t0 = *(*int64)(unsafe.Add(a, uint32(gZ)))
	be = bp + d8
	g0 = be + gY
	t1 = *(*int64)(unsafe.Add(a, uint32(g0)))
	*(*int64)(unsafe.Add(a, uint32(gZ))) = t1
	*(*int64)(unsafe.Add(a, uint32(g0))) = t0
	g1 = 20
	m3 = *(*int32)(unsafe.Add(a, uint32(be+g1)))
	g2 = 16
	g3 = be + g2
	m4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = bd + g2
	t2 = *(*int64)(unsafe.Add(a, uint32(g4)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(bd)))
	t4 = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = t4
	*(*int64)(unsafe.Add(a, uint32(be))) = t3
	*(*int32)(unsafe.Add(a, uint32(g4))) = m4
	*(*int32)(unsafe.Add(a, uint32(bd+g1))) = m3
	g5 = 24
	g6 = be + g5
	m5 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = bd + g5
	m6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = m6
	*(*int32)(unsafe.Add(a, uint32(g7))) = m5
	g8 = gX + -1
	if g8 != 0 {
		d8 = d8 + -28
		d9 = d9 + 28
		gX = g8
		goto bG
	}
bF:
	Fn11642(m, b+40, b+188)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if m7 != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	ea = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ea != m8 {
		goto aa
	}
	cc = 4
	cd = o + cc
	m9 = m.G0
	aP = m9 - 16
	m.G0 = aP
	g9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	na = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ha = g9 << 1
	if uint32(cc) < uint32(ha) {
		goto bI
	}
	eb = cc
bJ:
	Fn12063(m, aP+cc, g9, na, eb, 4, 28)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if nb != 1 {
		goto bK
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Fn8633(m, nc, nd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn12073(m, b+40, l1, l3)
	a = m.M
	tB = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tC
	gs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gs == -1 {
		goto bL
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lX
	tD = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tG
	*(*int32)(unsafe.Add(a, uint32(l0))) = gs
	goto c
aT:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	lW = m.G0
	bY = lW - 16
	m.G0 = bY
	*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bY+15)
	Fn8594(m, 16780778, bY, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+21)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if f6 == 0 {
		gf = f0
		gg = f1
		gh = f2
		gi = f3
		gj = f4
		gk = f5
		goto bM
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	bb = 2
	f7 = f6 * 28
	dY = lJ + 24
	s = 1
	aa = bb
	ab = bb
	ac = bb
	ad = bb
	ae = bb
	af = bb
bN:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	switch lK {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	case 3:
		goto bR
	case 4:
		goto bS
	case 5:
		goto bT
	case 6:
		ag = s
		L = aa
		N = ab
		O = ac
		P = ad
		Q = ae
		R = af
		goto d
	default:
	}
	ag = 0
	L = aa
	N = ab
	O = ac
	P = ad
	Q = ae
	R = af
d:
	f8 = f7 + -28
	if f8 != 0 {
		f7 = f8
		dY = dY + 28
		s = ag
		aa = L
		ab = N
		ac = O
		ad = P
		ae = Q
		af = R
		goto bN
	}
	if L&255 == 2 {
		goto bU
	}
	f9 = L
bV:
	if N&255 == 2 {
		goto bW
	}
	ga = N
bX:
	if O&255 == 2 {
		goto bY
	}
	gb = O
bZ:
	if P&255 == 2 {
		goto b0
	}
	gc = P
b1:
	if Q&255 == 2 {
		goto b2
	}
	gd = Q
b3:
	if R&255 == 2 {
		goto b4
	}
	ge = R
b5:
	gf = f9
	gg = ga
	gh = gb
	gi = gc
	gj = gd
	gk = ge
bM:
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(gf)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(gg)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(gh)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(gi)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(gk)
	F = Fn12723(m, 52)
	a = m.M
	if F == 0 {
		goto b6
	}
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = fI
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = gl
	lj = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = lj
	*(*int64)(unsafe.Add(a, uint32(F))) = lj
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = fI
	*(*int64)(unsafe.Add(a, uint32(F)+36)) = fI
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = gm
	*(*uint8)(unsafe.Add(a, uint32(F)+50)) = uint8(gm)
	*(*uint16)(unsafe.Add(a, uint32(F)+48)) = uint16(gl)
	lL = *(*int32)(unsafe.Add(a, uint32(j)))
	if lL != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dZ != lM {
		goto ab
	}
	bV = 4
	bW = j + bV
	lN = m.G0
	aJ = lN - 16
	m.G0 = aJ
	gn = *(*int32)(unsafe.Add(a, uint32(bW)))
	lO = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gp = gn << 1
	if uint32(bV) < uint32(gp) {
		goto b8
	}
	d0 = bV
b9:
	Fn12063(m, aJ+bV, gn, lO, d0, 4, 28)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if lP != 1 {
		goto ca
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn8633(m, lQ, lR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fY = lH + dW*28
	*(*int32)(unsafe.Add(a, uint32(fY)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = 1
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dW + fZ
	lI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = lI + fZ
	goto a
aV:
	dX = fX
	goto aW
aX:
	lG = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dX
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = lG
	m.G0 = aI + 16
	goto I
bT:
	ag = s
	L = s
	N = ab
	O = ac
	P = ad
	Q = ae
	R = af
	goto d
bS:
	ag = s
	L = aa
	N = s
	O = ac
	P = ad
	Q = ae
	R = af
	goto d
bR:
	ag = s
	L = aa
	N = ab
	O = s
	P = ad
	Q = ae
	R = af
	goto d
bQ:
	ag = s
	L = aa
	N = ab
	O = ac
	P = s
	Q = ae
	R = af
	goto d
bP:
	ag = s
	L = aa
	N = ab
	O = ac
	P = ad
	Q = s
	R = af
	goto d
bO:
	ag = s
	L = aa
	N = ab
	O = ac
	P = ad
	Q = ae
	R = s
	goto d
bU:
	f9 = f0
	goto bV
bW:
	ga = f1
	goto bX
bY:
	gb = f2
	goto bZ
b0:
	gc = f3
	goto b1
b2:
	gd = f4
	goto b3
b4:
	ge = f5
	goto b5
b7:
	lV = m.G0
	bX = lV - 16
	m.G0 = bX
	*(*int64)(unsafe.Add(a, uint32(bX))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bX+15)
	Fn8594(m, 16780778, bX, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	lT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gq = lT + dZ*28
	*(*int32)(unsafe.Add(a, uint32(gq)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dZ + gr
	lU = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = lU + gr
	goto a
b8:
	d0 = gp
	goto b9
ca:
	lS = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(bW))) = d0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = lS
	m.G0 = aJ + 16
	goto ab
bL:
	tH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = tI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn12084(m, b+40, b+104)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	lY = *(*int32)(unsafe.Add(a, uint32(V)))
	if lY != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = -1
	d1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if d1 != lZ {
		goto ac
	}
	bZ = 4
	b0 = V + bZ
	l4 = m.G0
	aK = l4 - 16
	m.G0 = aK
	gt = *(*int32)(unsafe.Add(a, uint32(b0)))
	l5 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	gu = gt << 1
	if uint32(bZ) < uint32(gu) {
		goto cc
	}
	d2 = bZ
cd:
	Fn12063(m, aK+bZ, gt, l5, d2, 4, 28)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if l6 != 1 {
		goto ce
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn8633(m, l7, l8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	md = m.G0
	b2 = md - 16
	m.G0 = b2
	*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(b2+15)
	Fn8594(m, 16780778, b2, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ma = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b1 = ma + d1*28
	mb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b1)+24)) = mb
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b1)+16)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b1))) = tL
	gv = 1
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d1 + gv
	mc = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = mc + gv
	goto a
cc:
	d2 = gu
	goto cd
ce:
	l9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(b0))) = d2
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = l9
	m.G0 = aK + 16
	goto ac
Y:
	m2 = m.G0
	cb = m2 - 16
	m.G0 = cb
	*(*int64)(unsafe.Add(a, uint32(cb))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cb+15)
	Fn8594(m, 16780778, cb, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	goto Y
bD:
	gx = -1
	gy = gw + gx
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = gy
	mf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b3 = mf + gy*28
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	tM = *(*int64)(unsafe.Add(a, uint32(b3)+20))
	tN = *(*int64)(unsafe.Add(a, uint32(b3)+12))
	tO = *(*int64)(unsafe.Add(a, uint32(b3)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = tM
	if b4 == gx {
		goto bE
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(aL))) = tR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	gz = b4 + -7
	if uint32(b4) < uint32(gz) {
		goto cg
	}
	gA = gz
ch:
	switch gA {
	default:
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	case 4:
		goto cl
	case 5:
		goto cm
	case 6:
		goto cn
	case 7:
		goto co
	case 8:
		goto cp
	}
	my = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = my
	tS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = tU
cq:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if mz == -1 {
		goto Z
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mA
	tV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tW
	ll = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ll
	if base.I32_wrap_i64(ll) == 0 {
		goto cr
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aM != mB {
		d7 = bp
		goto ad
	}
	b6 = b + 188
	mC = m.G0
	aN = mC - 16
	m.G0 = aN
	d5 = 4
	gF = *(*int32)(unsafe.Add(a, uint32(b6)))
	mD = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	gG = gF << 1
	if uint32(d5) < uint32(gG) {
		goto cs
	}
	d6 = d5
ct:
	Fn12063(m, aN+d5, gF, mD, d6, 4, 28)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if mE != 1 {
		goto cu
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Fn8633(m, mF, mG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if m1 == 0 {
		aM = gU
		bp = gV
		goto bC
	}
	goto cf
cr:
	p = b + 40
	Fn11599(m, p)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(p)))
	switch mO {
	default:
	case 1:
		goto cv
	case 2:
		goto cw
	case 4:
		goto cx
	case 5:
		goto cy
	case 6:
		goto cz
	case 7:
		goto cA
	}
h:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12726(m, m0)
	a = m.M
	gU = aM
	gV = bp
	goto ae
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	aO = b + 40
	gI = *(*int32)(unsafe.Add(a, uint32(aO)))
	gJ = gI + -7
	if uint32(gI) < uint32(gJ) {
		goto cB
	}
	gK = gJ
cC:
	switch gK {
	case 0:
		goto cD
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	default:
	}
n:
	goto Z
cp:
	mw = m.G0
	am = mw - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 177
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 19830216
	mx = 1
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(mx)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 19830304
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 12
	Fn11145(m, am+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	mu = m.G0
	al = mu - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 19830116
	mv = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+28)) = uint16(mv)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 19830200
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = al + 12
	Fn11145(m, al+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ms = m.G0
	ak = ms - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 153
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 19830024
	mt = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(mt)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 19830100
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + 12
	Fn11145(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	mq = m.G0
	aj = mq - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 19829924
	mr = 1
	*(*uint16)(unsafe.Add(a, uint32(aj)+28)) = uint16(mr)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 19830008
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = aj + 12
	Fn11145(m, aj+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	mo = m.G0
	ai = mo - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 19829824
	mp = 1
	*(*uint16)(unsafe.Add(a, uint32(ai)+28)) = uint16(mp)
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = 19829908
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ai + 12
	Fn11145(m, ai+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	mm = m.G0
	ah = mm - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 169
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 19829724
	mn = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+28)) = uint16(mn)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 19829808
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 12
	Fn11145(m, ah+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	bq = b + 160
	mg = m.G0
	b5 = mg - 16
	m.G0 = b5
	mh = *(*int32)(unsafe.Add(a, uint32(aL)))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(mh) <= uint32(W) {
		goto cH
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if W != 0 {
		goto cI
	}
	Fn12725(m, gB)
	a = m.M
cJ:
	G = Fn12722(m, 52)
	a = m.M
	if G == 0 {
		goto cK
	}
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(G)+20)) = fK
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = gD
	lk = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = lk
	*(*int64)(unsafe.Add(a, uint32(G))) = lk
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = fK
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = fK
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = d4
	*(*uint8)(unsafe.Add(a, uint32(G)+50)) = uint8(d4)
	*(*uint16)(unsafe.Add(a, uint32(G)+48)) = uint16(gD)
	*(*int32)(unsafe.Add(a, uint32(bq))) = d4
	gE = G
cL:
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = gE
	m.G0 = b5 + 16
	goto cq
cg:
	gA = 0
	goto ch
cK:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8838(m, b5+4, d3, W)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	w = Fn12722(m, 52)
	a = m.M
	if w == 0 {
		goto cM
	}
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = fJ
	br = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = fJ
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = fJ
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 0
	mk = 257
	*(*uint16)(unsafe.Add(a, uint32(w)+49)) = uint16(mk)
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	ml = mj ^ br
	*(*uint8)(unsafe.Add(a, uint32(w)+48)) = uint8(ml)
	gE = w
	goto cL
cH:
	if W == 0 {
		goto cJ
	}
	mi = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	d3 = mi
	goto af
cI:
	gC = Fn12728(m, gB, W)
	a = m.M
	if gC != 0 {
		d3 = gC
		goto af
	}
	Fn8633(m, 1, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	tX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	tY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b7 = d7 + aM*28
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b7))) = tZ
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = tY
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = tX
	gH = aM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gH
	gU = gH
	gV = d7
	goto ae
cN:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	d7 = mI
	goto ad
cs:
	d6 = gG
	goto ct
cu:
	mH = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = d6
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = mH
	m.G0 = aN + 16
	goto cN
o:
	mN = *(*int32)(unsafe.Add(a, uint32(aO+b8)))
	Fn12725(m, mN)
	a = m.M
	goto n
cG:
	mM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if mM == 0 {
		goto n
	}
	b8 = 8
	goto o
cF:
	mL = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if mL == 0 {
		goto n
	}
	b8 = 8
	goto o
cE:
	mK = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if mK == 0 {
		goto n
	}
	b8 = 8
	goto o
cD:
	Fn11599(m, aO)
	a = m.M
	Fn12085(m, aO)
	a = m.M
	b8 = 24
	goto o
cB:
	gK = 0
	goto cC
e:
	Fn12725(m, bc)
	a = m.M
	goto h
cz:
	gQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gR == 0 {
		goto cO
	}
	gS = gR
	bt = gQ
cP:
	Fn11599(m, bt)
	a = m.M
	Fn12085(m, bt)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bt+24)))
	Fn12725(m, mY)
	a = m.M
	gT = gS + -1
	if gT != 0 {
		gS = gT
		bt = bt + 28
		goto cP
	}
cO:
	mZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if mZ == 0 {
		goto h
	}
	bc = gQ
	goto e
cy:
	gP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gP == 0 {
		goto ag
	}
	mW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if mW == 0 {
		goto ag
	}
	Fn12725(m, gP)
	a = m.M
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn11599(m, ca)
	a = m.M
	Fn12085(m, ca)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	Fn12725(m, mX)
	a = m.M
	bc = ca
	goto e
cx:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn11599(m, b9)
	a = m.M
	Fn12085(m, b9)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	Fn12725(m, mV)
	a = m.M
	bc = b9
	goto e
cw:
	mT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mT == 0 {
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bc = mU
	goto e
cv:
	mR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mR == 0 {
		goto h
	}
	mS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bc = mS
	goto e
cA:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gM == 0 {
		goto cQ
	}
	gN = gM
	bs = gL
cR:
	Fn11599(m, bs)
	a = m.M
	Fn12085(m, bs)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	Fn12725(m, mP)
	a = m.M
	gO = gN + -1
	if gO != 0 {
		gN = gO
		bs = bs + 28
		goto cR
	}
cQ:
	mQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if mQ == 0 {
		goto h
	}
	bc = gL
	goto e
bH:
	ni = m.G0
	cf = ni - 16
	m.G0 = cf
	*(*int64)(unsafe.Add(a, uint32(cf))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cf+15)
	Fn8594(m, 16780778, cf, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	nf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ce = nf + ea*28
	ng = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ce)+24)) = ng
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ce)+16)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ce))) = t7
	hb = 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ea + hb
	nh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = nh + hb
	goto a
bI:
	eb = ha
	goto bJ
bK:
	ne = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(cd))) = eb
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ne
	m.G0 = aP + 16
	goto aa
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	n1 = m.G0
	at = n1 - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 16779454
	n2 = 1
	*(*uint16)(unsafe.Add(a, uint32(at)+28)) = uint16(n2)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = 19779332
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = at + 12
	Fn11145(m, at+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	n0 = m.G0
	cq = n0 - 16
	m.G0 = cq
	*(*int64)(unsafe.Add(a, uint32(cq))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cq+15)
	Fn8594(m, 16780778, cq, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	goto V
bu:
	he = -1
	hf = hd + he
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hf
	nk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ch = nk + hf*28
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	t8 = *(*int64)(unsafe.Add(a, uint32(ch)+20))
	t9 = *(*int64)(unsafe.Add(a, uint32(ch)+12))
	ua = *(*int64)(unsafe.Add(a, uint32(ch)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t8
	if ci == he {
		goto bv
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(S))) = ud
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ci
	hg = ci + -7
	if uint32(ci) < uint32(hg) {
		goto cU
	}
	hh = hg
cV:
	switch hh {
	default:
	case 1:
		goto cW
	case 2:
		goto cX
	case 3:
		goto cY
	case 4:
		goto cZ
	case 5:
		goto c0
	case 6:
		goto c1
	case 7:
		goto c2
	case 8:
		goto c3
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nD
	ue = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ug
c4:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if nE == -1 {
		goto W
	}
	nF = *(*int32)(unsafe.Add(a, uint32(g)))
	if nF != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	hm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hm != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
c7:
	Fn8672(m, 19631636, 43, 20089324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	uk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(S))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = um
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	if ef != 15 {
		goto cS
	}
	aR = b + 40
	hs = *(*int32)(unsafe.Add(a, uint32(aR)))
	ht = hs + -7
	if uint32(hs) < uint32(ht) {
		goto c9
	}
	hu = ht
da:
	switch hu {
	case 0:
		goto db
	case 1:
		goto dc
	case 2:
		goto dd
	case 3:
		goto de
	default:
	}
p:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bu != nQ {
		ei = cg
		goto ah
	}
	co = b + 232
	nR = m.G0
	aS = nR - 16
	m.G0 = aS
	eg = 4
	hv = *(*int32)(unsafe.Add(a, uint32(co)))
	nS = *(*int32)(unsafe.Add(a, uint32(co)+4))
	hw = hv << 1
	if uint32(eg) < uint32(hw) {
		goto df
	}
	eh = eg
dg:
	Fn12063(m, aS+eg, hv, nS, eh, 4, 28)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if nT != 1 {
		goto dh
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn8633(m, nU, nV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	hq = -1
	hr = hm + hq
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hr
	nL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = nL + hr*28
	ef = *(*int32)(unsafe.Add(a, uint32(cm)))
	uh = *(*int64)(unsafe.Add(a, uint32(cm)+20))
	ui = *(*int64)(unsafe.Add(a, uint32(cm)+12))
	uj = *(*int64)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ui
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uh
	if ef != hq {
		goto c8
	}
	goto c7
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	aQ = b + 40
	hn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ho = hn + -7
	if uint32(hn) < uint32(ho) {
		goto di
	}
	hp = ho
dj:
	switch hp {
	case 0:
		goto dk
	case 1:
		goto dl
	case 2:
		goto dm
	case 3:
		goto dn
	default:
	}
q:
	goto W
c3:
	nB = m.G0
	as = nB - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 171
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 19782228
	nC = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(nC)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 19782316
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn11145(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	nz = m.G0
	ar = nz - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 19782128
	nA = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+28)) = uint16(nA)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 19782212
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ar + 12
	Fn11145(m, ar+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	nx = m.G0
	aq = nx - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 19782036
	ny = 1
	*(*uint16)(unsafe.Add(a, uint32(aq)+28)) = uint16(ny)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = 19782112
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = aq + 12
	Fn11145(m, aq+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	nv = m.G0
	ap = nv - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 157
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 19781940
	nw = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+28)) = uint16(nw)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 19782020
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ap + 12
	Fn11145(m, ap+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	nt = m.G0
	ao = nt - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 157
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 19781844
	nu = 1
	*(*uint16)(unsafe.Add(a, uint32(ao)+28)) = uint16(nu)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 19781924
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 12
	Fn11145(m, ao+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	nr = m.G0
	an = nr - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 163
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 19781744
	ns = 1
	*(*uint16)(unsafe.Add(a, uint32(an)+28)) = uint16(ns)
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = 19781828
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = an + 12
	Fn11145(m, an+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	bv = b + 200
	nl = m.G0
	cj = nl - 16
	m.G0 = cj
	nm = *(*int32)(unsafe.Add(a, uint32(S)))
	X = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(nm) <= uint32(X) {
		goto do
	}
	hi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if X != 0 {
		goto dp
	}
	Fn12725(m, hi)
	a = m.M
dq:
	H = Fn12722(m, 52)
	a = m.M
	if H == 0 {
		goto dr
	}
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(H)+20)) = fM
	hk = 1
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = hk
	lm = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = lm
	*(*int64)(unsafe.Add(a, uint32(H))) = lm
	*(*int64)(unsafe.Add(a, uint32(H)+28)) = fM
	*(*int64)(unsafe.Add(a, uint32(H)+36)) = fM
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = ee
	*(*uint8)(unsafe.Add(a, uint32(H)+50)) = uint8(ee)
	*(*uint16)(unsafe.Add(a, uint32(H)+48)) = uint16(hk)
	*(*int32)(unsafe.Add(a, uint32(bv))) = ee
	hl = H
ds:
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = hl
	m.G0 = cj + 16
	goto c4
cU:
	hh = 0
	goto cV
dr:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8838(m, cj+4, ed, X)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	x = Fn12722(m, 52)
	a = m.M
	if x == 0 {
		goto dt
	}
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = fL
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = fL
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = fL
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = 0
	np = 257
	*(*uint16)(unsafe.Add(a, uint32(x)+49)) = uint16(np)
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	nq = no ^ bw
	*(*uint8)(unsafe.Add(a, uint32(x)+48)) = uint8(nq)
	hl = x
	goto ds
do:
	if X == 0 {
		goto dq
	}
	nn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ed = nn
	goto ai
dp:
	hj = Fn12728(m, hi, X)
	a = m.M
	if hj != 0 {
		ed = hj
		goto ai
	}
	Fn8633(m, 1, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	nG = m.G0
	ck = nG - 16
	m.G0 = ck
	*(*int64)(unsafe.Add(a, uint32(ck))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ck+15)
	Fn8594(m, 16780778, ck, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	nK = *(*int32)(unsafe.Add(a, uint32(aQ+cl)))
	Fn12725(m, nK)
	a = m.M
	goto q
dn:
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if nJ == 0 {
		goto q
	}
	cl = 8
	goto r
dm:
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if nI == 0 {
		goto q
	}
	cl = 8
	goto r
dl:
	nH = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if nH == 0 {
		goto q
	}
	cl = 8
	goto r
dk:
	Fn11599(m, aQ)
	a = m.M
	Fn12085(m, aQ)
	a = m.M
	cl = 24
	goto r
di:
	hp = 0
	goto dj
s:
	nP = *(*int32)(unsafe.Add(a, uint32(aR+cn)))
	Fn12725(m, nP)
	a = m.M
	goto p
de:
	nO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if nO == 0 {
		goto p
	}
	cn = 8
	goto s
dd:
	nN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if nN == 0 {
		goto p
	}
	cn = 8
	goto s
dc:
	nM = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if nM == 0 {
		goto p
	}
	cn = 8
	goto s
db:
	Fn11599(m, aR)
	a = m.M
	Fn12085(m, aR)
	a = m.M
	cn = 24
	goto s
c9:
	hu = 0
	goto da
ah:
	un = *(*int64)(unsafe.Add(a, uint32(b)+208))
	uo = *(*int64)(unsafe.Add(a, uint32(b)+216))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cp = ei + ec
	up = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(cp))) = up
	*(*int32)(unsafe.Add(a, uint32(cp)+24)) = nY
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = uo
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = un
	hx = bu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hx
	nZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if nZ == 0 {
		bu = hx
		cg = ei
		ec = ec + 28
		goto bt
	}
	goto cT
du:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ei = nX
	goto ah
df:
	eh = hw
	goto dg
dh:
	nW = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = eh
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = nW
	m.G0 = aS + 16
	goto du
by:
	oi = m.G0
	cu = oi - 16
	m.G0 = cu
	*(*int64)(unsafe.Add(a, uint32(cu))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cu+15)
	Fn8594(m, 16780778, cu, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	of = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ct = of + el*28
	og = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ct)+24)) = og
	uv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ct)+16)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ct))) = ux
	hN = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = el + hN
	oh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = oh + hN
	goto a
bz:
	em = hM
	goto bA
bB:
	oe = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(cs))) = em
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = oe
	m.G0 = aT + 16
	goto X
dv:
	uB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = uD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	hR = bx + -7
	if uint32(bx) < uint32(hR) {
		goto dw
	}
	hS = hR
dx:
	switch hS {
	case 0:
		goto dy
	case 1:
		goto dz
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	om = m.G0
	au = om - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 16779315
	on = 1
	*(*uint16)(unsafe.Add(a, uint32(au)+28)) = uint16(on)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = 19779252
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = au + 12
	Fn11145(m, au+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	hP = -1
	hQ = hO + hP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = hQ
	ol = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cw = ol + hQ*28
	bx = *(*int32)(unsafe.Add(a, uint32(cw)))
	uy = *(*int64)(unsafe.Add(a, uint32(cw)+20))
	uz = *(*int64)(unsafe.Add(a, uint32(cw)+12))
	uA = *(*int64)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uy
	if bx != hP {
		goto dv
	}
	goto bs
bq:
	ok = m.G0
	cv = ok - 16
	m.G0 = cv
	*(*int64)(unsafe.Add(a, uint32(cv))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cv+15)
	Fn8594(m, 16780778, cv, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if uint32(bx) < 9 {
		goto i
	}
	aU = b + 40
	hX = *(*int32)(unsafe.Add(a, uint32(aU)))
	hY = hX + -7
	if uint32(hX) < uint32(hY) {
		goto dA
	}
	hZ = hY
dB:
	switch hZ {
	case 0:
		goto dC
	case 1:
		goto dD
	case 2:
		goto dE
	case 3:
		goto dF
	default:
	}
i:
	oz = *(*int32)(unsafe.Add(a, uint32(e)))
	if oz != 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h0 != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
dI:
	Fn8672(m, 19631636, 43, 20089308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	by = b + 104
	cx = b + 44
	op = m.G0
	cy = op - 16
	m.G0 = cy
	oq = *(*int32)(unsafe.Add(a, uint32(cx)))
	Y = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(oq) <= uint32(Y) {
		goto dJ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if Y != 0 {
		goto dK
	}
	Fn12725(m, hT)
	a = m.M
dL:
	I = Fn12722(m, 52)
	a = m.M
	if I == 0 {
		goto dM
	}
	fO = 0
	*(*int64)(unsafe.Add(a, uint32(I)+20)) = fO
	hV = 1
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = hV
	ln = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ln
	*(*int64)(unsafe.Add(a, uint32(I))) = ln
	*(*int64)(unsafe.Add(a, uint32(I)+28)) = fO
	*(*int64)(unsafe.Add(a, uint32(I)+36)) = fO
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = eo
	*(*uint8)(unsafe.Add(a, uint32(I)+50)) = uint8(eo)
	*(*uint16)(unsafe.Add(a, uint32(I)+48)) = uint16(hV)
	*(*int32)(unsafe.Add(a, uint32(by))) = eo
	hW = I
dN:
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = hW
	m.G0 = cy + 16
	goto aj
dy:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oo
	uE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uG
	goto aj
dw:
	hS = 0
	goto dx
dM:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8838(m, cy+4, en, Y)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	y = Fn12722(m, 52)
	a = m.M
	if y == 0 {
		goto dO
	}
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = fN
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = fN
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = fN
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = 0
	ot = 257
	*(*uint16)(unsafe.Add(a, uint32(y)+49)) = uint16(ot)
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	ou = os ^ bz
	*(*uint8)(unsafe.Add(a, uint32(y)+48)) = uint8(ou)
	hW = y
	goto dN
dJ:
	if Y == 0 {
		goto dL
	}
	or = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	en = or
	goto ak
dK:
	hU = Fn12728(m, hT, Y)
	a = m.M
	if hU != 0 {
		en = hU
		goto ak
	}
	Fn8633(m, 1, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oy = *(*int32)(unsafe.Add(a, uint32(aU+cz)))
	Fn12725(m, oy)
	a = m.M
	goto i
dF:
	ox = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if ox == 0 {
		goto i
	}
	cz = 8
	goto t
dE:
	ow = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if ow == 0 {
		goto i
	}
	cz = 8
	goto t
dD:
	ov = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if ov == 0 {
		goto i
	}
	cz = 8
	goto t
dC:
	Fn11599(m, aU)
	a = m.M
	Fn12085(m, aU)
	a = m.M
	cz = 24
	goto t
dA:
	hZ = 0
	goto dB
dP:
	uK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	if ep != 12 {
		goto dQ
	}
	h3 = b + 44
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(h3)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oD
	aV = b + 40
	h4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	h5 = h4 + -7
	if uint32(h4) < uint32(h5) {
		goto dR
	}
	h6 = h5
dS:
	switch h6 {
	case 0:
		goto dT
	case 1:
		goto dU
	case 2:
		goto dV
	case 3:
		goto dW
	default:
	}
u:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(oI)
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = oJ
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h8 < h7 {
		goto dX
	}
	h9 = 1
dY:
	switch h9 {
	default:
	case 1:
		goto dZ
	case 2:
		goto d0
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cE = h7
	cF = fT
	cG = oS
F:
	bh = Fn12723(m, 28)
	a = m.M
	if bh == 0 {
		goto d1
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = t
	uN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(bh))) = uP
	ia = 1
	oT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if oT == ia {
		goto d2
	}
	id = 0
	ie = fT
d3:
	ig = *(*int32)(unsafe.Add(a, uint32(t)+44))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+48)))
	oW = *(*int32)(unsafe.Add(a, uint32(t)+40))
	oX = *(*int32)(unsafe.Add(a, uint32(t)+36))
	oY = *(*int32)(unsafe.Add(a, uint32(t)+32))
	oZ = *(*int32)(unsafe.Add(a, uint32(t)+28))
	o0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	o1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(t)))
	q = Fn12723(m, 52)
	a = m.M
	if q == 0 {
		goto d4
	}
	o5 = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+49)) = uint16(o5)
	*(*uint8)(unsafe.Add(a, uint32(q)+48)) = uint8(oV)
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = oW
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = oX
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = oY
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = oZ
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ie
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = id
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o3
	*(*int32)(unsafe.Add(a, uint32(q))) = o4
	ih = ig + 1
	if ih != 0 {
		goto d5
	}
	ii = -1
d6:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = ii
	ij = q
	ik = bh
	il = cE
	im = cF
	in = cG
	io = ig
	ip = 5
d7:
	o6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if o6 != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if er != o7 {
		goto al
	}
	cH = 4
	cI = e + cH
	o8 = m.G0
	aW = o8 - 16
	m.G0 = aW
	iq = *(*int32)(unsafe.Add(a, uint32(cI)))
	o9 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	ir = iq << 1
	if uint32(cH) < uint32(ir) {
		goto d9
	}
	es = cH
ea:
	Fn12063(m, aW+cH, iq, o9, es, 4, 28)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if pa != 1 {
		goto eb
	}
	pb = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn8633(m, pb, pc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	h1 = -1
	h2 = h0 + h1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h2
	oB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cB = oB + h2*28
	ep = *(*int32)(unsafe.Add(a, uint32(cB)))
	uH = *(*int64)(unsafe.Add(a, uint32(cB)+20))
	uI = *(*int64)(unsafe.Add(a, uint32(cB)+12))
	uJ = *(*int64)(unsafe.Add(a, uint32(cB)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = uH
	if ep != h1 {
		goto dP
	}
	goto dI
dG:
	oA = m.G0
	cA = oA - 16
	m.G0 = cA
	*(*int64)(unsafe.Add(a, uint32(cA))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cA+15)
	Fn8594(m, 16780778, cA, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	pi = m.G0
	cJ = pi - 16
	m.G0 = cJ
	*(*int64)(unsafe.Add(a, uint32(cJ))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cJ+15)
	Fn8594(m, 16780778, cJ, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn8571(m, 1, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	pg = m.G0
	aw = pg - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 16779359
	ph = 1
	*(*uint16)(unsafe.Add(a, uint32(aw)+28)) = uint16(ph)
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = 19779268
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = aw + 12
	Fn11145(m, aw+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	oH = *(*int32)(unsafe.Add(a, uint32(aV+cC)))
	Fn12725(m, oH)
	a = m.M
	goto u
dW:
	oG = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if oG == 0 {
		goto u
	}
	cC = 8
	goto v
dV:
	oF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if oF == 0 {
		goto u
	}
	cC = 8
	goto v
dU:
	oE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if oE == 0 {
		goto u
	}
	cC = 8
	goto v
dT:
	Fn11599(m, aV)
	a = m.M
	Fn12085(m, aV)
	a = m.M
	cC = 24
	goto v
dR:
	h6 = 0
	goto dS
d0:
	oL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	oP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ij = oL
	ik = oQ
	il = oO
	im = oN
	in = oP
	io = oM
	ip = oR
	goto d7
dZ:
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	av = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if av != 0 {
		goto ed
	}
	cE = 1
	cF = av
	cG = eq
	goto F
dX:
	h9 = h8 ^ -2147483648
	goto dY
ed:
	oK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	cD = Fn12723(m, av)
	a = m.M
	if cD == 0 {
		goto ec
	}
	if av == 0 {
		cE = cD
		cF = av
		cG = eq
		goto F
	}
	base.MemoryCopy(m, cD, oK, av)
	cE = cD
	cF = av
	cG = eq
	goto F
d2:
	oU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ib = oU + 1
	if ib != 0 {
		goto ee
	}
	ic = -1
ef:
	id = ia
	ie = ic
	goto d3
ee:
	ic = ib
	goto ef
d5:
	ii = ih
	goto d6
al:
	pe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = pe + er*28
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = ij
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = io
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = il
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = in
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ik
	*(*int32)(unsafe.Add(a, uint32(aX))) = ip
	is = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = er + is
	pf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = pf + is
	goto a
d9:
	es = ir
	goto ea
eb:
	pd = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(cI))) = es
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = pd
	m.G0 = aW + 16
	goto al
eg:
	uT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = uV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	iw = bA + -7
	if uint32(bA) < uint32(iw) {
		goto eh
	}
	ix = iw
ei:
	switch ix {
	case 0:
		goto ej
	case 1:
		goto ek
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	pm = m.G0
	ax = pm - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 16779315
	pn = 1
	*(*uint16)(unsafe.Add(a, uint32(ax)+28)) = uint16(pn)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = 19779252
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ax + 12
	Fn11145(m, ax+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	iu = -1
	iv = it + iu
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = iv
	pl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cL = pl + iv*28
	bA = *(*int32)(unsafe.Add(a, uint32(cL)))
	uQ = *(*int64)(unsafe.Add(a, uint32(cL)+20))
	uR = *(*int64)(unsafe.Add(a, uint32(cL)+12))
	uS = *(*int64)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uQ
	if bA != iu {
		goto eg
	}
	goto bp
bn:
	pk = m.G0
	cK = pk - 16
	m.G0 = cK
	*(*int64)(unsafe.Add(a, uint32(cK))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cK+15)
	Fn8594(m, 16780778, cK, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if uint32(bA) < 9 {
		goto j
	}
	aY = b + 40
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	iD = iC + -7
	if uint32(iC) < uint32(iD) {
		goto el
	}
	iE = iD
em:
	switch iE {
	case 0:
		goto en
	case 1:
		goto eo
	case 2:
		goto ep
	case 3:
		goto eq
	default:
	}
j:
	pz = *(*int32)(unsafe.Add(a, uint32(h)))
	if pz != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	iF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iF != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
et:
	Fn8672(m, 19631636, 43, 20089276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	bB = b + 104
	cM = b + 44
	pp = m.G0
	cN = pp - 16
	m.G0 = cN
	pq = *(*int32)(unsafe.Add(a, uint32(cM)))
	Z = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if uint32(pq) <= uint32(Z) {
		goto eu
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if Z != 0 {
		goto ev
	}
	Fn12725(m, iy)
	a = m.M
ew:
	J = Fn12722(m, 52)
	a = m.M
	if J == 0 {
		goto ex
	}
	fQ = 0
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = fQ
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = iA
	lo = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = lo
	*(*int64)(unsafe.Add(a, uint32(J))) = lo
	*(*int64)(unsafe.Add(a, uint32(J)+28)) = fQ
	*(*int64)(unsafe.Add(a, uint32(J)+36)) = fQ
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = eu
	*(*uint8)(unsafe.Add(a, uint32(J)+50)) = uint8(eu)
	*(*uint16)(unsafe.Add(a, uint32(J)+48)) = uint16(iA)
	*(*int32)(unsafe.Add(a, uint32(bB))) = eu
	iB = J
ey:
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = iB
	m.G0 = cN + 16
	goto am
ej:
	po = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = po
	uW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uY
	goto am
eh:
	ix = 0
	goto ei
ex:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8838(m, cN+4, et, Z)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	z = Fn12722(m, 52)
	a = m.M
	if z == 0 {
		goto ez
	}
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = fP
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = fP
	*(*int64)(unsafe.Add(a, uint32(z)+36)) = fP
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = 0
	pt = 257
	*(*uint16)(unsafe.Add(a, uint32(z)+49)) = uint16(pt)
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	pu = ps ^ bC
	*(*uint8)(unsafe.Add(a, uint32(z)+48)) = uint8(pu)
	iB = z
	goto ey
eu:
	if Z == 0 {
		goto ew
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	et = pr
	goto an
ev:
	iz = Fn12728(m, iy, Z)
	a = m.M
	if iz != 0 {
		et = iz
		goto an
	}
	Fn8633(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	py = *(*int32)(unsafe.Add(a, uint32(aY+cO)))
	Fn12725(m, py)
	a = m.M
	goto j
eq:
	px = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if px == 0 {
		goto j
	}
	cO = 8
	goto w
ep:
	pw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if pw == 0 {
		goto j
	}
	cO = 8
	goto w
eo:
	pv = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if pv == 0 {
		goto j
	}
	cO = 8
	goto w
en:
	Fn11599(m, aY)
	a = m.M
	Fn12085(m, aY)
	a = m.M
	cO = 24
	goto w
el:
	iE = 0
	goto em
eA:
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = u4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	if ev != 11 {
		goto eB
	}
	aZ = b + 40
	iI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	iJ = iI + -7
	if uint32(iI) < uint32(iJ) {
		goto eC
	}
	iK = iJ
eD:
	switch iK {
	case 0:
		goto eE
	case 1:
		goto eF
	case 2:
		goto eG
	case 3:
		goto eH
	default:
	}
x:
	bi = 1
	iL = 3
	ew = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(ew) < uint32(iL) {
		goto eI
	}
	ex = ew + -3
eJ:
	switch ex {
	default:
		az = ex
		aA = bi
		aB = bi
	case 1:
		goto eK
	case 2:
		goto eL
	case 3:
		goto eM
	}
y:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+64)))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	i = Fn12723(m, 28)
	a = m.M
	if i == 0 {
		goto eN
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ey
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(i))) = u7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	iP = 1
	pL = pJ ^ pK&iP
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(pL)
	pM = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if pM == iP {
		goto eO
	}
	eA = az
	cS = aA
	cT = aB
ao:
	switch eA {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
	}
z:
	bk = b + 40
	bl = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	A = *(*int32)(unsafe.Add(a, uint32(p1)+24))
	p2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if p2 != 1 {
		i4 = bl
		i5 = bl
		goto eR
	}
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(A)+4)))
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(bk)+12)))
	lq = u8 * u9
	if base.I32_wrap_i64(int64(uint64(lq)>>32)) != 0 {
		goto eS
	}
	i3 = base.I32_wrap_i64(lq)
eT:
	i4 = 1
	i5 = i3
eR:
	i6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if i6 != 0 {
		goto eU
	}
	eC = bl
	eD = bl
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+16))
	p4 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if p4 == 0 {
		goto eV
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	p6 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cZ = cW
	c0 = cX
	c1 = p5
	c2 = p6
G:
	p8 = *(*int32)(unsafe.Add(a, uint32(A)+44))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+48)))
	qa = *(*int32)(unsafe.Add(a, uint32(A)+40))
	qb = *(*int32)(unsafe.Add(a, uint32(A)+36))
	qc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	r = Fn12722(m, 52)
	a = m.M
	if r != 0 {
		goto eW
	}
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	iG = -1
	iH = iF + iG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = iH
	pB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = pB + iH*28
	ev = *(*int32)(unsafe.Add(a, uint32(cQ)))
	uZ = *(*int64)(unsafe.Add(a, uint32(cQ)+20))
	u0 = *(*int64)(unsafe.Add(a, uint32(cQ)+12))
	u1 = *(*int64)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = uZ
	if ev != iG {
		goto eA
	}
	goto et
er:
	pA = m.G0
	cP = pA - 16
	m.G0 = cP
	*(*int64)(unsafe.Add(a, uint32(cP))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cP+15)
	Fn8594(m, 16780778, cP, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	pH = m.G0
	ay = pH - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 16779404
	pI = 1
	*(*uint16)(unsafe.Add(a, uint32(ay)+28)) = uint16(pI)
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = 19779284
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = ay + 12
	Fn11145(m, ay+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pF = *(*int32)(unsafe.Add(a, uint32(aZ+cR)))
	Fn12725(m, pF)
	a = m.M
	goto x
eH:
	pE = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if pE == 0 {
		goto x
	}
	cR = 8
	goto A
eG:
	pD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if pD == 0 {
		goto x
	}
	cR = 8
	goto A
eF:
	pC = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if pC == 0 {
		goto x
	}
	cR = 8
	goto A
eE:
	Fn11599(m, aZ)
	a = m.M
	Fn12085(m, aZ)
	a = m.M
	cR = 24
	goto A
eC:
	iK = 0
	goto eD
eX:
	pG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	az = bD
	aA = pG
	aB = bi
	goto y
aq:
	az = iN
	aA = iO
	aB = 0
	goto y
eL:
	iN = 1
	iO = bi
	goto aq
eK:
	iM = 0
	az = iM
	aA = bi
	aB = iM
	goto y
eM:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	switch ew {
	default:
		az = bD
		aA = bD
		aB = bi
		goto y
	case 1:
		iN = bD
		iO = bD
		goto aq
	case 2:
		goto eX
	}
eI:
	ex = iL
	goto eJ
ar:
	qi = *(*int32)(unsafe.Add(a, uint32(h)))
	if qi != 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	eE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eE != qj {
		goto as
	}
	c3 = 4
	c4 = h + c3
	qk = m.G0
	a0 = qk - 16
	m.G0 = a0
	jd = *(*int32)(unsafe.Add(a, uint32(c4)))
	ql = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	je = jd << 1
	if uint32(c3) < uint32(je) {
		goto eZ
	}
	eF = c3
e0:
	Fn12063(m, a0+c3, jd, ql, eF, 4, 28)
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if qm != 1 {
		goto e1
	}
	qn = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn8633(m, qn, qo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn12726(m, i)
	a = m.M
	jb = i9
	jc = ja
	goto ar
e2:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	pN = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if pN != 0 {
		eA = az
		cS = aA
		cT = aB
		goto ao
	}
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ez
	iQ = 0
	iR = base.B2i32(az != iQ)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iR
	iS = base.B2i32(aA != iQ) | (aB ^ ez)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iS
	eA = iR
	cS = iS
	cT = ez
	goto ao
e3:
	ve = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vf
	qf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i9 = qg
	ja = qh
	goto at
eQ:
	if cT == 0 {
		goto z
	}
	if cS == 1 {
		goto e3
	}
	goto z
eP:
	if cT == 0 {
		goto z
	}
	if cS != 0 {
		goto z
	}
	K = Fn12723(m, 52)
	a = m.M
	if K == 0 {
		goto e2
	}
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = fR
	iT = 1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = iT
	lp = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = lp
	*(*int64)(unsafe.Add(a, uint32(K))) = lp
	*(*int64)(unsafe.Add(a, uint32(K)+28)) = fR
	*(*int64)(unsafe.Add(a, uint32(K)+36)) = fR
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = eB
	*(*uint8)(unsafe.Add(a, uint32(K)+50)) = uint8(eB)
	*(*uint16)(unsafe.Add(a, uint32(K)+48)) = uint16(iT)
	Fn11599(m, i)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(i)))
	switch pO {
	default:
	case 1:
		goto e4
	case 2:
		goto e5
	case 4:
		goto e6
	case 5:
		goto e7
	case 6:
		goto e8
	case 7:
		goto e9
	}
k:
	p0 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Fn12726(m, p0)
	a = m.M
	i9 = K
	ja = eB
	goto at
f:
	Fn12725(m, bj)
	a = m.M
	goto k
e8:
	iZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i0 == 0 {
		goto fa
	}
	i1 = i0
	bF = iZ
fb:
	Fn11599(m, bF)
	a = m.M
	Fn12085(m, bF)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	Fn12725(m, pY)
	a = m.M
	i2 = i1 + -1
	if i2 != 0 {
		i1 = i2
		bF = bF + 28
		goto fb
	}
fa:
	pZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if pZ == 0 {
		goto k
	}
	bj = iZ
	goto f
e7:
	iY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iY == 0 {
		goto au
	}
	pW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if pW == 0 {
		goto au
	}
	Fn12725(m, iY)
	a = m.M
au:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn11599(m, cV)
	a = m.M
	Fn12085(m, cV)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(cV)+24))
	Fn12725(m, pX)
	a = m.M
	bj = cV
	goto f
e6:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn11599(m, cU)
	a = m.M
	Fn12085(m, cU)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(cU)+24))
	Fn12725(m, pV)
	a = m.M
	bj = cU
	goto f
e5:
	pT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if pT == 0 {
		goto k
	}
	pU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = pU
	goto f
e4:
	pR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if pR == 0 {
		goto k
	}
	pS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = pS
	goto f
e9:
	iU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iV == 0 {
		goto fc
	}
	iW = iV
	bE = iU
fd:
	Fn11599(m, bE)
	a = m.M
	Fn12085(m, bE)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	Fn12725(m, pP)
	a = m.M
	iX = iW + -1
	if iX != 0 {
		iW = iX
		bE = bE + 28
		goto fd
	}
fc:
	pQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if pQ == 0 {
		goto k
	}
	bj = iU
	goto f
fe:
	qe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qe
	vc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vd
	jb = r
	jc = 4
	goto ar
eS:
	i3 = -1
	goto eT
eU:
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if p3 != 1 {
		eC = bl
		eD = bl
		goto ap
	}
	va = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	vb = int64(*(*uint32)(unsafe.Add(a, uint32(bk)+4)))
	lr = va * vb
	eC = base.B2i32(base.I32_wrap_i64(int64(uint64(lr)>>32)) == 0)
	eD = base.I32_wrap_i64(lr)
	goto ap
eV:
	i7 = 0
	if cX == 0 {
		cZ = cW
		c0 = cX
		c1 = i7
		c2 = 0
		goto G
	}
	i8 = 0
	if cW == i8 {
		cZ = cW
		c0 = cX
		c1 = i7
		c2 = i8
		goto G
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	cY = 0
	cZ = cY
	c0 = i6 & base.B2i32(p7 == cY)
	c1 = cY
	c2 = cY
	goto G
eW:
	qd = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+49)) = uint16(qd)
	*(*uint8)(unsafe.Add(a, uint32(r)+48)) = uint8(p9)
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = p8
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = qa
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = qb
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = c1
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = c2
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = qc
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i5
	*(*int32)(unsafe.Add(a, uint32(r))) = i4
	goto fe
eY:
	qt = m.G0
	c5 = qt - 16
	m.G0 = c5
	*(*int64)(unsafe.Add(a, uint32(c5))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(c5+15)
	Fn8594(m, 16780778, c5, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	qq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = qq + eE*28
	vg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(bG)+4)) = vg
	*(*int32)(unsafe.Add(a, uint32(bG))) = jc
	vh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(bG)+12)) = vh
	qr = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = qr
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = jb
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eE + jf
	qs = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = qs + jf
	goto a
eZ:
	eF = je
	goto e0
e1:
	qp = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(c4))) = eF
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = qp
	m.G0 = a0 + 16
	goto as
ff:
	vy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = vA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eG
	if eG != 10 {
		goto fg
	}
	jv = b + 44
	vB = *(*int64)(unsafe.Add(a, uint32(jv)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(jv)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vC
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+112)))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if qX&1 == 0 {
		goto av
	}
	B = b + 136
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if qY != 0 {
		goto av
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eL == 0 {
		goto fh
	}
	df = 0
	eM = 1
	a2 = eL
fi:
	if uint32(a2) <= uint32(df) {
		goto fj
	}
	eN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jw = eN + eM
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(jw+-1))))
	jx = 97
	if uint32(jx) < uint32(dg) {
		goto fk
	}
	eO = jx
fl:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	jy = 122
	if uint32(dh) < uint32(jy) {
		goto fm
	}
	eP = jy
fn:
	if uint32(eO) <= uint32(eP) {
		goto fo
	}
	jD = eN
	bH = a2
fp:
	jE = 65
	if uint32(jE) < uint32(dg) {
		goto fq
	}
	eR = jE
fr:
	jF = 90
	if uint32(dh) < uint32(jF) {
		goto fs
	}
	eS = jF
ft:
	if uint32(eR) <= uint32(eS) {
		goto fu
	}
	jL = bH
fv:
	jM = df + 1
	if eL != jM {
		df = jM
		eM = eM + 2
		a2 = jL
		goto fi
	}
fh:
	Fn11584(m, B)
	a = m.M
	q7 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(q7)
av:
	if qW&1 != 0 {
		goto fw
	}
fx:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if ra == 0 {
		goto B
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jN == 0 {
		goto B
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jP = -1
	rb = int32(*(*int8)(unsafe.Add(a, uint32(jO+jN<<1+jP))))
	if jP < rb {
		goto B
	}
	bm = l3 + 88
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 0 {
		goto fy
	}
	vD = *(*int64)(unsafe.Add(a, uint32(bm)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vF
	jU = 1
fz:
	vO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = vQ
	rt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(rt)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jU
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	ru = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ru == 0 {
		goto c
	}
	Fn12726(m, jO)
	a = m.M
	goto c
fA:
	vo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = vq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eH
	if eH != 9 {
		goto fB
	}
	jn = b + 44
	vr = *(*int64)(unsafe.Add(a, uint32(jn)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(jn)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vs
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+112)))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if qB&1 == 0 {
		goto aw
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if qC != 0 {
		goto aw
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jo == 0 {
		goto fC
	}
	eI = 4
	da = 0
fD:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(jp) <= uint32(da) {
		goto fE
	}
	qD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jq = qD + eI
	qE = *(*int32)(unsafe.Add(a, uint32(jq+-4)))
	qF = *(*int32)(unsafe.Add(a, uint32(jq)))
	Fn11587(m, qE, qF, b+136)
	a = m.M
	jr = da + 1
	if jo != jr {
		eI = eI + 8
		da = jr
		goto fD
	}
fC:
	Fn11583(m, b+136)
	a = m.M
	qG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(qG)
aw:
	if qA&1 == 0 {
		goto fF
	}
	Fn12082(m, b+136)
	a = m.M
fF:
	vt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = vu
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn12084(m, b+40, b+104)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(c)))
	if qH != 0 {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eJ != qI {
		goto ax
	}
	db = 4
	dc = c + db
	qJ = m.G0
	a1 = qJ - 16
	m.G0 = a1
	js = *(*int32)(unsafe.Add(a, uint32(dc)))
	qK = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	jt = js << 1
	if uint32(db) < uint32(jt) {
		goto fH
	}
	eK = db
fI:
	Fn12063(m, a1+db, js, qK, eK, 4, 28)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if qL != 1 {
		goto fJ
	}
	qM = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn8633(m, qM, qN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8672(m, 19631636, 43, 20089244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	jl = -1
	jm = ji + jl
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jm
	qz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = qz + jm*28
	eH = *(*int32)(unsafe.Add(a, uint32(c9)))
	vl = *(*int64)(unsafe.Add(a, uint32(c9)+20))
	vm = *(*int64)(unsafe.Add(a, uint32(c9)+12))
	vn = *(*int64)(unsafe.Add(a, uint32(c9)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = vn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = vl
	if eH != jl {
		goto fA
	}
	goto ay
bl:
	jj = -1
	jk = jh + jj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jk
	qy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = qy + jk*28
	eG = *(*int32)(unsafe.Add(a, uint32(c8)))
	vi = *(*int64)(unsafe.Add(a, uint32(c8)+20))
	vj = *(*int64)(unsafe.Add(a, uint32(c8)+12))
	vk = *(*int64)(unsafe.Add(a, uint32(c8)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = vk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = vi
	if eG != jj {
		goto ff
	}
	goto bm
U:
	qw = *(*int32)(unsafe.Add(a, uint32(c)))
	if qw != 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ji = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ji != 0 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto ay
bk:
	qv = m.G0
	c6 = qv - 16
	m.G0 = c6
	*(*int64)(unsafe.Add(a, uint32(c6))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(c6+15)
	Fn8594(m, 16780778, c6, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	qx = m.G0
	c7 = qx - 16
	m.G0 = c7
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(c7+15)
	Fn8594(m, 16780778, c7, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	qV = m.G0
	de = qV - 16
	m.G0 = de
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(de+15)
	Fn8594(m, 16780778, de, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	qU = m.G0
	aD = qU - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = jp
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = da
	ls = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = ls | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = ls | base.I64_extend_i32_u(aD+12)
	Fn8594(m, 16778292, aD+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	qS = m.G0
	aC = qS - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 16779262
	qT = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(qT)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn11145(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	qP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = qP + eJ*28
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dd)+24)) = qQ
	vv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(dd))) = vx
	ju = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eJ + ju
	qR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = qR + ju
	goto a
fH:
	eK = jt
	goto fI
fJ:
	qO = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(dc))) = eK
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = qO
	m.G0 = a1 + 16
	goto ax
fw:
	Fn12081(m, b+136)
	a = m.M
	goto fx
fg:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+40)
	q8 = m.G0
	aE = q8 - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 16779212
	q9 = 1
	*(*uint16)(unsafe.Add(a, uint32(aE)+28)) = uint16(q9)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = aE + 12
	Fn11145(m, aE+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	Fn8611(m, df, a2, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	jz = -32
	qZ = eP + jz
	q0 = eO + jz
	q1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2 != q1 {
		eQ = eN
		goto fM
	}
	Fn11922(m, B)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eQ = q2
fM:
	jA = 1
	jB = a2 + jA
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = jB
	jC = eQ + a2<<(uint(jA)%32)
	*(*uint8)(unsafe.Add(a, uint32(jC)+1)) = uint8(qZ)
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(q0)
	jD = eQ
	bH = jB
	goto fp
fk:
	eO = dg
	goto fl
fm:
	eP = dh
	goto fn
fu:
	jG = 32
	q3 = eS + jG
	q4 = eR + jG
	q5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if bH != q5 {
		jH = jD
		goto fN
	}
	Fn11922(m, B)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jH = q6
fN:
	jI = 1
	jJ = bH + jI
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = jJ
	jK = jH + bH<<(uint(jI)%32)
	*(*uint8)(unsafe.Add(a, uint32(jK)+1)) = uint8(q3)
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(q4)
	jL = jJ
	goto fv
fq:
	eR = dg
	goto fr
fs:
	eS = dh
	goto ft
fO:
	rs = m.G0
	dm = rs - 16
	m.G0 = dm
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dm+15)
	Fn8594(m, 16780778, dm, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	Fn8571(m, 1, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = vK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	Fn12084(m, b+40, b+104)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(c)))
	if rh != 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ri = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eT != ri {
		goto az
	}
	dj = 4
	dk = c + dj
	rj = m.G0
	a3 = rj - 16
	m.G0 = a3
	jR = *(*int32)(unsafe.Add(a, uint32(dk)))
	rk = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	jS = jR << 1
	if uint32(dj) < uint32(jS) {
		goto fQ
	}
	eU = dj
fR:
	Fn12063(m, a3+dj, jR, rk, eU, 4, 28)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if rl != 1 {
		goto fS
	}
	rm = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	rn = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn8633(m, rm, rn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	rc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rd = m.G0
	bI = rd - 16
	m.G0 = bI
	if 1 <= uint32(T) {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = 0
	re = Fn12730(m, bI+12, 4, T)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if re != 0 {
		goto fU
	}
	jQ = rf
fV:
	di = jQ
fW:
	m.G0 = bI + 16
	if di == 0 {
		goto fP
	}
	if T == 0 {
		goto fX
	}
	base.MemoryCopy(m, di, rc, T)
fX:
	vG = *(*int64)(unsafe.Add(a, uint32(bm)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vI
	if T != -1 {
		jU = di
		goto fz
	}
	goto B
fT:
	rg = Fn12722(m, T)
	a = m.M
	di = rg
	goto fW
fU:
	jQ = 0
	goto fV
az:
	rp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dl = rp + eT*28
	rq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dl)+24)) = rq
	vL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dl)+16)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(dl))) = vN
	jT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eT + jT
	rr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = rr + jT
	goto a
fQ:
	eU = jS
	goto fR
fS:
	ro = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(dk))) = eU
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = ro
	m.G0 = a3 + 16
	goto az
T:
	Fn12074(m, b+40, l1, l3)
	a = m.M
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v3
	jY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jY == -1 {
		goto fY
	}
	rB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = rB
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = v7
	*(*int32)(unsafe.Add(a, uint32(l0))) = jY
	goto c
bj:
	vX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = vY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bJ = b + 40
	Fn12084(m, bJ, b+104)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, uint32(l)))
	if rw != 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	eV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	rx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eV != rx {
		goto f0
	}
	Fn11582(m, l+4)
	a = m.M
f0:
	ry = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dn = ry + eV*28
	rz = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	*(*int32)(unsafe.Add(a, uint32(dn)+24)) = rz
	vZ = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(dn)+16)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(dn))) = v1
	jX = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eV + jX
	rA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = rA + jX
	goto a
fZ:
	Fn9144(m, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = v9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bK = b + 40
	Fn12084(m, bK, b+104)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(l)))
	if rC != 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	rD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eW != rD {
		goto f2
	}
	Fn11582(m, l+4)
	a = m.M
f2:
	rE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	do = rE + eW*28
	rF = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	*(*int32)(unsafe.Add(a, uint32(do)+24)) = rF
	wa = *(*int64)(unsafe.Add(a, uint32(bK)+16))
	*(*int64)(unsafe.Add(a, uint32(do)+16)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(do))) = wc
	jZ = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eW + jZ
	rG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = rG + jZ
	goto a
f1:
	Fn9144(m, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(j9)
	rH = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(rH)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j9
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	fS = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fS
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(d))) = fS
	rI = *(*int32)(unsafe.Add(a, uint32(C)))
	if rI != 0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	rJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if e0 != rJ {
		goto aA
	}
	dy = 4
	dz = C + dy
	rK = m.G0
	a4 = rK - 16
	m.G0 = a4
	ka = *(*int32)(unsafe.Add(a, uint32(dz)))
	rL = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	kb = ka << 1
	if uint32(dy) < uint32(kb) {
		goto f4
	}
	e1 = dy
f5:
	Fn12063(m, a4+dy, ka, rL, e1, 4, 28)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if rM != 1 {
		goto f6
	}
	rN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn8633(m, rN, rO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	j7 = Fn12723(m, 52)
	a = m.M
	if j7 != 0 {
		k = dw
		d = j7
		goto b
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dw = 8
	goto C
f7:
	if dq == 0 {
		goto f8
	}
	k = 64
	d = dq
	goto b
f9:
	if dr == 0 {
		goto ga
	}
	k = 128
	d = dr
	goto b
gb:
	if ds == 0 {
		goto gc
	}
	k = 1024
	d = ds
	goto b
gd:
	if dt == 0 {
		goto ge
	}
	k = 2048
	d = dt
	goto b
gf:
	if du == 0 {
		goto gg
	}
	k = 16384
	d = du
	goto b
S:
	dv = Fn12723(m, 52)
	a = m.M
	if bn&255 == 0 {
		goto gh
	}
	if dv == 0 {
		goto gi
	}
	k = 131072
	d = dv
	goto b
R:
	du = Fn12723(m, 52)
	a = m.M
	if bn&255 == 0 {
		goto gf
	}
	if du == 0 {
		goto gj
	}
	k = 65536
	d = du
	goto b
Q:
	dt = Fn12723(m, 52)
	a = m.M
	if bn&255 == 0 {
		goto gd
	}
	if dt == 0 {
		goto gk
	}
	k = 8192
	d = dt
	goto b
P:
	ds = Fn12723(m, 52)
	a = m.M
	if bn&255 == 0 {
		goto gb
	}
	if ds == 0 {
		goto gl
	}
	k = 4096
	d = ds
	goto b
O:
	dr = Fn12723(m, 52)
	a = m.M
	if bn&255 == 0 {
		goto f9
	}
	if dr == 0 {
		goto gm
	}
	k = 512
	d = dr
	goto b
N:
	dq = Fn12723(m, 52)
	a = m.M
	if bn&255 == 0 {
		goto f7
	}
	if dq == 0 {
		goto gn
	}
	k = 256
	d = dq
	goto b
gp:
	if dp&1 != 0 {
		goto aB
	}
	dw = 2
	goto C
gq:
	j6 = 1
	if dp&j6 != 0 {
		goto bi
	}
	dx = j6
	goto E
bf:
	j5 = dp & 1
	if j5 != 0 {
		goto gr
	}
	eZ = 2
gs:
	if j5 == 0 {
		dw = eZ
		goto C
	}
	if eX&1 != 0 {
		dw = eZ
		goto C
	}
	goto aB
M:
	j2 = Fn12723(m, 52)
	a = m.M
	if j2 == 0 {
		goto gt
	}
	k = 2
	d = j2
	goto b
L:
	j1 = Fn12723(m, 52)
	a = m.M
	if j1 == 0 {
		goto gu
	}
	k = 1
	d = j1
	goto b
be:
	switch j0 {
	default:
		goto gq
	case 1:
		goto gp
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6, 8:
		goto P
	case 7, 9:
		goto Q
	case 10:
		goto R
	case 11:
		goto S
	}
gu:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	eY = 16
	goto bh
gr:
	eZ = 32
	goto gs
gn:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	if dv == 0 {
		goto gv
	}
	k = 32768
	d = dv
	goto b
gi:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	rS = m.G0
	dA = rS - 16
	m.G0 = dA
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dA+15)
	Fn8594(m, 16780778, dA, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	rQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e2 = rQ + e0*28
	*(*int32)(unsafe.Add(a, uint32(e2)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e2))) = 3
	kc = 1
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e0 + kc
	rR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = rR + kc
	goto a
f4:
	e1 = kb
	goto f5
f6:
	rP = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(dz))) = e1
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = rP
	m.G0 = a4 + 16
	goto aA
aC:
	sh = *(*int32)(unsafe.Add(a, uint32(u)))
	if sh != 0 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -1
	fb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	si = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fb != si {
		goto aD
	}
	dG = 4
	dH = u + dG
	sj = m.G0
	a5 = sj - 16
	m.G0 = a5
	kt = *(*int32)(unsafe.Add(a, uint32(dH)))
	sk = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ku = kt << 1
	if uint32(dG) < uint32(ku) {
		goto gx
	}
	fc = dG
gy:
	Fn12063(m, a5+dG, kt, sk, fc, 4, 28)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if sl != 1 {
		goto gz
	}
	sm = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	sn = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn8633(m, sm, sn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	sf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = sf
	wu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(D))) = wv
	kp = -1
	if e9 == kp {
		kr = e8
		ks = kp
		goto aC
	}
	kq = e8
	fa = e9
	lw = lv
	goto bd
gA:
	Fn8571(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	sd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	se = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kr = sd
	ks = se
	goto aC
gB:
	dF = Fn12723(m, 2)
	a = m.M
	if dF == 0 {
		goto gA
	}
	*(*uint8)(unsafe.Add(a, uint32(dF)+1)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(bo)
	sc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(sc)
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e7
	ko = b + 336
	Fn11584(m, ko)
	a = m.M
	Fn12081(m, ko)
	a = m.M
	ws = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e7
	Fn12084(m, b+244, b+40)
	a = m.M
	goto g
gC:
	Fn8571(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	Fn8571(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	Fn8571(m, 1, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	if ke == 0 {
		goto gB
	}
	dE = Fn12723(m, 6)
	a = m.M
	if dE == 0 {
		goto gC
	}
	sa = 65294
	*(*uint16)(unsafe.Add(a, uint32(dE)+4)) = uint16(sa)
	*(*int32)(unsafe.Add(a, uint32(dE))) = 202049792
	sb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(sb)
	kn = 3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kn
	Fn11584(m, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	wq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wr
	Fn12084(m, b+244, b+40)
	a = m.M
	goto g
gJ:
	bN = Fn12723(m, 24)
	a = m.M
	if bN == 0 {
		goto gD
	}
	*(*int64)(unsafe.Add(a, uint32(bN)+16)) = 4785070309113870
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 51539607563
	*(*int64)(unsafe.Add(a, uint32(bN))) = 38654705664
	kl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(kl)
	km = 3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = km
	Fn11583(m, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kl
	wo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wp
	Fn12084(m, b+244, b+40)
	a = m.M
	goto g
gK:
	e6 = Fn12723(m, 8)
	a = m.M
	if e6 == 0 {
		goto gE
	}
	lu = base.I64_extend_i32_u(bo) & 255
	*(*int64)(unsafe.Add(a, uint32(e6))) = lu<<32 | lu
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(ki)
	kj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kj
	kk = b + 304
	Fn11583(m, kk)
	a = m.M
	Fn12082(m, kk)
	a = m.M
	wm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ki
	Fn12084(m, b+244, b+40)
	a = m.M
	goto g
gL:
	if dB&255 == 0 {
		goto gM
	}
	e3 = Fn12723(m, 8)
	a = m.M
	if e3 == 0 {
		goto gG
	}
	*(*int64)(unsafe.Add(a, uint32(e3))) = 4785070309113856
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+284)) = uint8(kg)
	kh = 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = kh
	Fn11583(m, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kg
	wi = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wj
	Fn12084(m, b+244, b+40)
	a = m.M
	goto g
gN:
	r3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r4 = m.G0
	bM = r4 - 16
	m.G0 = bM
	if 1 <= uint32(aG) {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 0
	r5 = Fn12730(m, bM+12, 4, aG)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if r5 != 0 {
		goto gP
	}
	kf = r6
gQ:
	dD = kf
gR:
	m.G0 = bM + 16
	if dD == 0 {
		goto gH
	}
	if aG == 0 {
		goto gS
	}
	base.MemoryCopy(m, dD, r3, aG)
gS:
	e8 = dD
	e9 = aG
	lv = 8589934592
	goto aE
D:
	if rV&1 != 0 {
		goto gL
	}
	ke = rU & 1
	if dB&255 == 0 {
		goto gI
	}
	if ke != 0 {
		goto gJ
	}
	if -1 < bo {
		goto gK
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG != 0 {
		goto gN
	}
	lt = 8589934592
	goto bc
ba:
	if -1 < bo {
		goto D
	}
	goto K
bb:
	rX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rY = m.G0
	bL = rY - 16
	m.G0 = bL
	if 1 <= uint32(aF) {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = 0
	rZ = Fn12730(m, bL+12, 4, aF)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if rZ != 0 {
		goto gU
	}
	kd = r0
gV:
	dC = kd
gW:
	m.G0 = bL + 16
	if dC == 0 {
		goto gX
	}
	if aF == 0 {
		goto gY
	}
	base.MemoryCopy(m, dC, rX, aF)
gY:
	e8 = dC
	e9 = aF
	lv = 4294967296
	goto aE
gX:
	Fn8571(m, 1, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	r1 = Fn12722(m, aF)
	a = m.M
	dC = r1
	goto gW
gU:
	kd = 0
	goto gV
gO:
	r7 = Fn12722(m, aG)
	a = m.M
	dD = r7
	goto gR
gP:
	kf = 0
	goto gQ
gM:
	e4 = Fn12723(m, 2)
	a = m.M
	if e4 == 0 {
		goto gF
	}
	r8 = 65280
	*(*uint16)(unsafe.Add(a, uint32(e4))) = uint16(r8)
	r9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(r9)
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e5
	Fn11584(m, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e5
	wk = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wl
	Fn12084(m, b+244, b+40)
	a = m.M
	goto g
gw:
	ss = m.G0
	dI = ss - 16
	m.G0 = dI
	*(*int64)(unsafe.Add(a, uint32(dI))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dI+15)
	Fn8594(m, 16780778, dI, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	sp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bO = sp + fb*28
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(bO))) = kr
	wy = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(bO)+16)) = wz
	sq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = sq
	kv = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fb + kv
	sr = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = sr + kv
	goto a
gx:
	fc = ku
	goto gy
gz:
	so = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(dH))) = fc
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = so
	m.G0 = a5 + 16
	goto aD
a3:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if sw != 4 {
		goto H
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+29)))
	if sx&255 != 0 {
		goto H
	}
	if 255 < uint32(bP) {
		goto H
	}
	if -1 < base.I32_extend8_s(bP) {
		goto gZ
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if sy == 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(bP)
		sz = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(sz)
		goto m
	}
	a6 = b + 40
	sC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fd = l3 + 4
	if a7 == 0 {
		fe = 1
		goto aF
	}
	dJ = Fn12722(m, a7)
	a = m.M
	if dJ == 0 {
		goto g0
	}
	if a7 == 0 {
		fe = dJ
		goto aF
	}
	base.MemoryCopy(m, dJ, sC, a7)
	fe = dJ
aF:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	sD = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+36)) = uint8(sD)
	wA = *(*int64)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(a6)+12)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(fd)+8))
	*(*int64)(unsafe.Add(a, uint32(a6)+20)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(fd)+16))
	*(*int64)(unsafe.Add(a, uint32(a6)+28)) = wC
	kw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kw == -1 {
		goto m
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = wF
	sE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sE
	wG = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = wG
	*(*int32)(unsafe.Add(a, uint32(l0))) = kw
	goto c
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	sB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(sB)
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	sA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(sA)
	goto m
g0:
	Fn8633(m, 1, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	n = base.I32_wrap_i64(int64(uint64(bS) >> 32))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if sZ&1 != 0 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
l:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lf == -1 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lf
	fF = b + 8
	wL = *(*int64)(unsafe.Add(a, uint32(fF)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(fF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(fF)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wN
	dT = b + 40
	tu = *(*int32)(unsafe.Add(a, uint32(f)))
	if tu != 0 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	tv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fG != tv {
		goto g4
	}
	Fn11582(m, f+4)
	a = m.M
g4:
	tw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dU = tw + fG*28
	tx = *(*int32)(unsafe.Add(a, uint32(dT)+24))
	*(*int32)(unsafe.Add(a, uint32(dU)+24)) = tx
	wO = *(*int64)(unsafe.Add(a, uint32(dT)+16))
	*(*int64)(unsafe.Add(a, uint32(dU)+16)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	*(*int64)(unsafe.Add(a, uint32(dU)+8)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(dU))) = wQ
	lg = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fG + lg
	ty = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ty + lg
	goto a
aG:
	sY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = sY + 1
	goto a
a6:
	kC = dK + -16
	fj = *(*int32)(unsafe.Add(a, uint32(kC)))
	bQ = dK + -24
	sQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if fj != sQ {
		goto aH
	}
	sR = m.G0
	a9 = sR - 16
	m.G0 = a9
	kD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	sS = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	kE = kD << 1
	kF = 8
	if uint32(kF) < uint32(kE) {
		goto g5
	}
	fk = kF
g6:
	Fn11123(m, a9+4, kD, sS, fk)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if sT != 1 {
		goto g7
	}
	sU = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn8633(m, sU, sV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	sP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fi = sP + fg*28
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = kB
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(fi))) = 4294967304
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fg + kB
	goto aG
a7:
	fh = kA
	goto a8
a9:
	sO = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(dM))) = fh
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = sO
	m.G0 = a8 + 16
	goto J
aH:
	sX = *(*int32)(unsafe.Add(a, uint32(dK+-20)))
	*(*uint8)(unsafe.Add(a, uint32(sX+fj))) = uint8(kx)
	*(*int32)(unsafe.Add(a, uint32(kC))) = fj + 1
	goto aG
g5:
	fk = kE
	goto g6
g7:
	sW = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fk
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = sW
	m.G0 = a9 + 16
	goto aH
g1:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if s0 == 0 {
		goto g8
	}
	if uint64(bS) < 34170759806976 {
		goto g9
	}
	fl = 1469
ha:
	kG = fl + 734
	s1 = *(*int32)(unsafe.Add(a, uint32(kG*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s1) {
		goto hb
	}
	fm = kG
hc:
	kH = fm + 367
	s2 = *(*int32)(unsafe.Add(a, uint32(kH*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s2) {
		goto hd
	}
	fn = kH
he:
	kI = fn + 184
	s3 = *(*int32)(unsafe.Add(a, uint32(kI*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s3) {
		goto hf
	}
	fo = kI
hg:
	kJ = fo + 92
	s4 = *(*int32)(unsafe.Add(a, uint32(kJ*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s4) {
		goto hh
	}
	fp = kJ
hi:
	kK = fp + 46
	s5 = *(*int32)(unsafe.Add(a, uint32(kK*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s5) {
		goto hj
	}
	fq = kK
hk:
	kL = fq + 23
	s6 = *(*int32)(unsafe.Add(a, uint32(kL*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s6) {
		goto hl
	}
	fr = kL
hm:
	kM = fr + 11
	s7 = *(*int32)(unsafe.Add(a, uint32(kM*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s7) {
		goto hn
	}
	fs = kM
ho:
	kN = fs + 6
	s8 = *(*int32)(unsafe.Add(a, uint32(kN*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s8) {
		goto hp
	}
	ft = kN
hq:
	kO = ft + 3
	s9 = *(*int32)(unsafe.Add(a, uint32(kO*12)+uint32(_consts[25])))
	if uint32(n) < uint32(s9) {
		goto hr
	}
	fu = kO
hs:
	kP = fu + 1
	ta = *(*int32)(unsafe.Add(a, uint32(kP*12)+uint32(_consts[25])))
	if uint32(n) < uint32(ta) {
		goto ht
	}
	fv = kP
hu:
	kQ = fv + 1
	tb = *(*int32)(unsafe.Add(a, uint32(kQ*12)+uint32(_consts[25])))
	if uint32(n) < uint32(tb) {
		goto hv
	}
	kR = kQ
hw:
	tc = *(*int32)(unsafe.Add(a, uint32(kR*12)+uint32(_consts[25])))
	if tc != n {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
		goto l
	}
	dR = Fn12723(m, 8)
	a = m.M
	if dR == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(dR))) = n
	to = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(to)
	la = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = la
	Fn11583(m, b+104)
	a = m.M
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if tp != 0 {
		goto hx
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lb == 0 {
		goto hy
	}
	dS = 0
	fE = 4
hz:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(lc) <= uint32(dS) {
		goto aY
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ld = tq + fE
	tr = *(*int32)(unsafe.Add(a, uint32(ld+-4)))
	ts = *(*int32)(unsafe.Add(a, uint32(ld)))
	Fn11587(m, tr, ts, b+104)
	a = m.M
	le = dS + 1
	if lb != le {
		dS = le
		fE = fE + 8
		goto hz
	}
hy:
	Fn11583(m, b+104)
	a = m.M
	tt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(tt)
hx:
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn12084(m, b+4, b+40)
	a = m.M
	goto l
g8:
	if uint64(bS) < 549755813888 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	goto l
g9:
	fl = 0
	goto ha
hb:
	fm = fl
	goto hc
hd:
	fn = fm
	goto he
hf:
	fo = fn
	goto hg
hh:
	fp = fo
	goto hi
hj:
	fq = fp
	goto hk
hl:
	fr = fq
	goto hm
hn:
	fs = fr
	goto ho
hp:
	ft = fs
	goto hq
hr:
	fu = ft
	goto hs
ht:
	fv = fu
	goto hu
hv:
	kR = fv
	goto hw
hA:
	if 25 < uint32(n&95+-65) {
		goto hB
	}
	dN = Fn12723(m, 2)
	a = m.M
	if dN == 0 {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(dN)+1)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(n)
	td = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(td)
	kS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kS
	v = b + 104
	Fn11584(m, v)
	a = m.M
	te = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if te != 0 {
		goto hC
	}
	fw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if fw == 0 {
		goto hD
	}
	dO = 0
	fx = 1
	ba = fw
hE:
	if uint32(ba) <= uint32(dO) {
		goto hF
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kT = fy + fx
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(kT+-1))))
	kU = 97
	if uint32(kU) < uint32(dP) {
		goto hG
	}
	fz = kU
hH:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	kV = 122
	if uint32(dQ) < uint32(kV) {
		goto hI
	}
	fA = kV
hJ:
	if uint32(fz) <= uint32(fA) {
		goto hK
	}
	k0 = fy
	bR = ba
hL:
	k1 = 65
	if uint32(k1) < uint32(dP) {
		goto hM
	}
	fC = k1
hN:
	k2 = 90
	if uint32(dQ) < uint32(k2) {
		goto hO
	}
	fD = k2
hP:
	if uint32(fC) <= uint32(fD) {
		goto hQ
	}
	k8 = bR
hR:
	k9 = dO + 1
	if fw != k9 {
		dO = k9
		fx = fx + 2
		ba = k8
		goto hE
	}
hD:
	Fn11584(m, v)
	a = m.M
	tn = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(tn)
hC:
	wH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = wI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn12084(m, b+4, b+40)
	a = m.M
	goto l
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	goto l
hF:
	Fn8611(m, dO, ba, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	kW = -32
	tf = fA + kW
	tg = fz + kW
	th = *(*int32)(unsafe.Add(a, uint32(v)))
	if ba != th {
		fB = fy
		goto hS
	}
	Fn11922(m, v)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fB = ti
hS:
	kX = 1
	kY = ba + kX
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = kY
	kZ = fB + ba<<(uint(kX)%32)
	*(*uint8)(unsafe.Add(a, uint32(kZ)+1)) = uint8(tf)
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(tg)
	k0 = fB
	bR = kY
	goto hL
hG:
	fz = dP
	goto hH
hI:
	fA = dQ
	goto hJ
hQ:
	k3 = 32
	tj = fD + k3
	tk = fC + k3
	tl = *(*int32)(unsafe.Add(a, uint32(v)))
	if bR != tl {
		k4 = k0
		goto hT
	}
	Fn11922(m, v)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k4 = tm
hT:
	k5 = 1
	k6 = bR + k5
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k6
	k7 = k4 + bR<<(uint(k5)%32)
	*(*uint8)(unsafe.Add(a, uint32(k7)+1)) = uint8(tj)
	*(*uint8)(unsafe.Add(a, uint32(k7))) = uint8(tk)
	k8 = k6
	goto hR
hM:
	fC = dP
	goto hN
hO:
	fD = dQ
	goto hP
g2:
	Fn12087(m, f, n)
	a = m.M
	goto a
g3:
	Fn9144(m, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
