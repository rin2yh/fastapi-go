//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p13"
	"unsafe"
)

func Fn297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1369(m *base.Module, l0 int32) int32 {
	a := m.M
	var kc, LF, b, o5, o6, LG, kd, LH, fr, o7, o8, LI, LJ, LK, o9, bx int32
	var LL, LM, ke, kf, pa, pb, pc, pd, pe, fs, pf, em, pg, c, ph, pi int32
	var pj, pk, pl, kg, pm, LN, kh, LO, ft, pn, po, LP, LQ, LR, pp, by int32
	var LS, LT, ki, kj, pq, pr, ps, pt, fu, en, pu, pv, am, pw, px, py int32
	var pz, pA, pB, pC, LU, LV, pD, pE, hT, pF, LW, pG, kk, pH, pI, fv int32
	var LX, LY, LZ, L0, kl, pJ, pK, pL, L2, Ma, Mb, hU, pM, km, pN, kn int32
	var pO, pP, fw, fx, pQ, pR, a4, pS, pT, Mc, ko, dz, fy, pU, Md, Me int32
	var b5, pV, pW, pX, pY, pZ, q, r, p0, p1, Mf, Mg, p2, hV, p3, Mh int32
	var p4, Mi, Mj, Mk, kp, hW, p5, p6, Ml, Mm, Mn, Mo, p7, p8, p9, hX int32
	var W, Mp, qa, qb, kq, Mq, Mr, Ms, Mt, fz, kr, qc, qd, Mu, qe, Mv int32
	var Mw, Mx, My, Mz, qf, MA, qg, MB, fA, qh, MC, qi, b6, fB, qj, qk int32
	var hY, X, MD, ql, ME, qm, MF, MG, Y, qn, MH, ks, MI, fC, qo, qp int32
	var MJ, MK, ML, qq, bz, MM, qr, MN, qs, MO, MP, bo, kt, dA, qt, qu int32
	var MQ, eo, qv, MR, MS, qw, b7, qx, qy, dB, qz, MT, MU, qA, MV, MW int32
	var MX, MY, ep, MZ, M0, ku, kv, qB, qC, qD, qE, eq, qF, qG, fD, bp int32
	var qH, qI, qJ, qK, qL, qM, M1, M2, qN, hZ, qO, M3, qP, M4, M5, M6 int32
	var qQ, h0, qR, er, qS, qT, qU, qV, qW, qX, h1, qY, qZ, a5, q0, M7 int32
	var q1, M8, M9, Na, Nb, fE, kw, q2, q3, Nc, q4, Nd, Ne, Nf, Ng, Nh int32
	var q5, Ni, q6, Nj, fF, q7, q8, Nk, q9, b8, h2, ra, rb, rc, b9, Nl int32
	var kx, dC, Nm, rd, ky, re, kz, rf, Nn, rg, rh, No, kA, Np, fG, ri int32
	var rj, Nq, Nr, Ns, rk, bA, Nt, Nu, kB, kC, rl, rm, rn, ro, rp, fH int32
	var es, rq, P, rr, rs, rt, ru, dD, kD, rv, Nv, Nw, rw, rx, h3, ry int32
	var Nx, rz, kE, rA, rB, fI, Ny, Nz, NA, NB, kF, rC, rD, NC, ND, NE int32
	var h4, rE, kG, rF, rG, kH, rH, fJ, fK, rI, rJ, a6, rK, rL, NF, kI int32
	var dE, fL, rM, NG, NH, rN, rO, rP, rQ, rR, et, dF, rS, rT, rU, rV int32
	var NI, rW, NJ, rX, NK, NL, NM, NN, rY, rZ, NO, NP, kJ, NQ, NR, r0 int32
	var kK, r1, r2, r3, NS, r4, r5, NT, NU, NV, r6, r7, eu, ev, ew, r8 int32
	var kL, kM, kN, kO, kP, kQ, r9, sa, sb, kR, sc, sd, ex, fM, fN, se int32
	var fO, sf, ey, dG, NW, NX, ca, NY, sg, NZ, sh, N0, N1, ez, si, sj int32
	var N2, sk, sl, h5, kS, kT, kU, kV, kW, N3, N4, N5, eA, h6, sm, sn int32
	var so, N6, N7, N8, A, an, N9, Oa, Ob, Oc, sp, sq, sr, Od, Oe, cb int32
	var Of, ss, Og, st, Oh, Oi, bB, su, sv, Oj, Ok, kX, kY, sw, sx, sy int32
	var sz, sA, fP, kZ, sB, Ol, Om, fQ, sC, sD, k0, sE, h7, sF, sG, h8 int32
	var Z, On, sH, Oo, Op, Oq, Or, fR, k1, sI, sJ, Os, sK, Ot, Ou, Ov int32
	var Ow, Ox, sL, Oy, sM, Oz, fS, sN, sO, OA, sP, eB, h9, sQ, sR, OB int32
	var OC, eC, sS, OD, OE, eD, eE, sT, sU, OF, bq, sV, sW, sX, sY, sZ int32
	var OG, OH, OI, OJ, OK, OL, OM, k2, s0, s1, s2, ON, s3, OO, s4, OP int32
	var OQ, OR, OS, s5, s6, O, H, k3, aa, OT, s7, OU, OV, OW, OX, fT int32
	var k4, s8, s9, OY, ta, OZ, O0, O1, O2, O3, tb, O4, tc, O5, fU, td int32
	var te, O6, tf, tg, ia, th, ti, O7, O8, cc, tj, O9, tk, Pa, tl, Pb int32
	var Pc, bC, tm, tn, Pd, Pe, k5, k6, to, tp, tq, tr, k7, ts, fV, tt int32
	var Pf, Pg, fW, tu, tv, k8, tw, ib, tx, ty, Ph, Pi, eF, tz, tA, Pj int32
	var Pk, eG, bD, tB, tC, Pl, bE, tD, tE, tF, tG, tH, Pm, Pn, Po, Pp int32
	var Pq, tI, tJ, Pr, Ps, ab, tK, tL, tM, Pt, Pu, Pv, Pw, tN, tO, tP int32
	var ic, dH, Px, Py, eH, tQ, tR, tS, tT, tU, tV, tW, Pz, PA, cd, PB int32
	var PC, k9, la, tX, tY, tZ, t0, fX, lb, t1, t2, R, t3, t4, lc, t5 int32
	var PD, PE, t6, t7, id, t8, PF, t9, ld, ua, ub, fY, PG, PH, PI, PJ int32
	var le, uc, ud, ue, PK, PL, PM, ie, uf, lf, ug, uh, ui, lg, fZ, f0 int32
	var uj, uk, a7, ul, um, un, PN, lh, dI, f1, uo, PO, PP, dJ, up, uq int32
	var ur, us, ut, dK, eI, uu, uv, uw, ux, PQ, uy, uz, uA, PR, uB, uC int32
	var PS, PT, PU, eJ, ig, ih, ii, ij, ce, uD, li, lj, l, L, PV, uE int32
	var PW, uF, PX, uG, PY, uH, PZ, P0, bk, lk, P1, P2, P3, P4, P5, uI int32
	var uJ, P6, uK, uL, uM, P7, ll, P8, P9, Qa, Qb, uN, uO, Qc, uP, Qd int32
	var ik, Qe, ac, Qf, uQ, Qg, Qh, Qi, Qj, f2, lm, uR, uS, Qk, uT, Ql int32
	var Qm, Qn, Qo, Qp, uU, Qq, uV, Qr, f3, uW, uX, Qs, uY, Qt, il, uZ int32
	var u0, Qu, Qv, Qw, u1, Qx, cf, Qy, Qz, ln, lo, u2, u3, u4, u5, u6 int32
	var lp, f4, u7, ao, u8, u9, va, QA, vb, QB, QC, vc, vd, im, ve, QD int32
	var vf, lq, vg, vh, f5, QE, QF, QG, QH, QI, lr, QJ, vi, vj, vk, QK int32
	var QL, QM, QN, in, vl, ls, vm, vn, lt, vo, f6, f7, vp, vq, QO, a8 int32
	var vr, vs, vt, QP, lu, cg, f8, vu, QQ, QR, QS, f9, vv, vw, vx, vy int32
	var vz, z, o, QT, vA, QU, vB, QV, QW, vC, QX, vD, QY, QZ, p, Q0 int32
	var vE, Q1, vF, Q2, Q3, dL, vG, Q4, Q5, vH, vI, vJ, Q6, Q7, Q8, Q9 int32
	var vK, vL, ga, gb, Ra, Rb, ch, Rc, Rd, lv, lw, vM, vN, vO, vP, gc int32
	var vQ, lx, vR, ap, vS, vT, ly, vU, vV, Re, Rf, vW, vX, io, vY, Rg int32
	var vZ, lz, v0, v1, gd, Rh, Ri, Rj, Rk, lA, v2, v3, Rl, Rm, Rn, ip int32
	var v4, lB, v5, v6, lC, v7, ge, gf, v8, v9, a9, wa, wb, Ro, lD, ci int32
	var gg, wc, Rp, Rq, wd, we, wf, wg, wh, ba, dM, wi, wj, Rr, Rs, Rt int32
	var Ru, wk, wl, wm, Rv, lE, Rw, Rx, Ry, Rz, RA, wn, wo, wp, lF, RB int32
	var wq, wr, RC, RD, RE, iq, ws, lG, lH, lI, ir, is, it, iu, lJ, iv int32
	var wt, wu, RF, RG, RH, wv, iw, ad, RI, ww, wx, RJ, RK, RL, RM, gh int32
	var lK, wy, wz, RN, wA, RO, RP, RQ, RR, RS, wB, RT, wC, RU, gi, wD int32
	var wE, RV, wF, ix, wG, wH, wI, RW, RX, cj, RY, RZ, lL, lM, wJ, wK int32
	var wL, wM, wN, lN, gj, wO, S, wP, wQ, wR, R0, R1, wS, wT, iy, wU int32
	var R2, wV, lO, wW, wX, gk, R3, R4, R5, R6, lP, wY, wZ, w0, R7, R8 int32
	var R9, iz, w1, lQ, w2, w3, lR, w4, gl, gm, w5, w6, bb, w7, w8, Sa int32
	var lS, dN, gn, w9, Sb, Sc, lT, xa, xb, xc, xd, xe, aO, bF, xf, xg int32
	var Sd, Se, Sf, Sg, xh, xi, xj, iA, ae, Sh, xk, xl, Si, Sj, Sk, Sl int32
	var gp, lU, xm, xn, Sm, xo, Sn, So, Sp, Sq, Sr, xp, Ss, xq, St, gq int32
	var xr, xs, Su, xt, iB, xu, xv, br, bs, Sv, xw, Sw, xx, xy, Sx, xz int32
	var Sy, xA, Sz, bc, bd, SA, xB, SB, xC, SC, SD, ck, SE, SF, cl, xD int32
	var SG, xE, SH, xF, SI, SJ, bG, xG, xH, SK, SL, lV, lW, xI, xJ, xK int32
	var xL, xM, gr, lX, xN, SM, SN, eK, xO, xP, xQ, xR, SO, lY, lZ, l1 int32
	var l2, xS, xT, xU, xV, xW, SP, xX, SQ, SR, xY, xZ, x0, iC, SS, x1 int32
	var ST, bH, SU, SV, SW, x2, l3, SX, cm, SY, x3, SZ, x4, S0, S1, bI int32
	var S2, x5, x6, x7, S3, S4, l4, l5, x8, x9, ya, yb, yc, l6, gs, yd int32
	var S5, S6, eL, ye, yf, S7, S8, S9, iD, yg, yh, yi, Ta, yj, yk, l7 int32
	var yl, ym, yn, yo, yp, yq, yr, ys, l8, aQ, iE, dO, eM, Tb, Tc, yt int32
	var Td, l9, yu, ma, yv, yw, mb, mc, yx, yy, Te, Tf, Tg, md, yz, yA int32
	var yB, af, Th, yC, Ti, yD, Tj, Tk, dP, yE, Tl, Tm, yF, yG, yH, yI int32
	var dQ, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, Tn, To, Tp, Tq int32
	var Tr, yU, Ts, Tt, Tu, yV, yW, yX, yY, yZ, y0, y1, y2, y3, dR, dS int32
	var y4, y5, y6, y7, y8, y9, za, zb, zc, zd, me, mf, mg, ze, zf, zg int32
	var zh, zi, zj, zk, zl, eN, eO, eP, eQ, eR, zm, zn, zo, Tv, zp, zq int32
	var Tw, Tx, Ty, zr, iF, iG, iH, gt, mh, mi, zs, zt, zu, Tz, mj, zv int32
	var TA, iI, zw, zx, TB, TC, TD, TE, iJ, mk, ml, mm, dT, zy, zz, zA int32
	var zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ int32
	var zR, zS, zT, zU, mn, mo, mp, I, d, y, h, g, i, j, aq, TF int32
	var TG, TH, TI, zV, zW, zX, iK, ag, TJ, zY, zZ, TK, TL, TM, TN, gu int32
	var mq, z0, z1, TO, z2, TP, TQ, TR, TS, TT, z3, TU, z4, TV, gv, z5 int32
	var z6, TW, z7, iL, z8, z9, TX, Aa, TY, Ab, TZ, Ac, Ad, T1, T2, cn int32
	var T3, T4, mr, ms, Ae, Af, Ag, Ah, Ai, mt, gw, Aj, ar, Ak, Al, Am int32
	var T5, T6, An, Ao, iM, Ap, T7, Aq, mu, Ar, As, gx, T8, T9, Ua, Ub int32
	var mv, At, Au, Av, Uc, Ud, Ue, iN, Aw, mw, Ax, Ay, Az, mx, gy, gz int32
	var AA, AB, be, AC, AD, Uf, my, dU, gA, AE, Ug, Uh, AF, AG, AH, AI int32
	var AJ, dV, dW, AK, AL, AM, AN, AO, AP, AQ, AR, AS, f, e, Ui, AT int32
	var Uj, AU, Uk, Ul, bl, AV, Um, Un, Uo, Up, AW, AX, AY, AZ, A0, Uq int32
	var A1, Ur, A2, Us, Ut, dX, A3, Uu, Uv, A4, A5, A6, Uw, Ux, Uy, A7 int32
	var Uz, A8, A9, Ba, iO, ah, UA, Bb, Bc, UB, UC, UD, UE, gB, mz, Bd int32
	var Be, UF, Bf, UG, UH, UI, UJ, UK, Bg, UL, Bh, UM, gC, Bi, Bj, UN int32
	var Bk, iP, Bl, Bm, UO, UP, UQ, UR, US, Bn, Bo, UT, Bp, UU, Bq, UV int32
	var UW, bt, iQ, mA, UX, UY, co, UZ, Br, U0, Bs, U1, U2, bJ, Bt, Bu int32
	var U3, U4, mB, mC, Bv, Bw, Bx, By, Bz, gD, BA, mD, U5, U6, eS, BB int32
	var BC, BD, U7, BE, BF, BG, BH, U8, U9, Va, Vb, BI, BJ, BK, Vc, BL int32
	var Vd, BM, Ve, Vf, bK, Vg, Vh, cp, Vi, BN, Vj, BO, Vk, Vl, bL, BP int32
	var BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, Vm, Vn int32
	var mE, mF, B4, B5, B6, B7, B8, gE, mG, B9, Vo, Vp, eT, Ca, Cb, Vq int32
	var Cc, Cd, Ce, Cf, Cg, Vr, Vs, Vt, iR, Ch, Ci, Cj, Vu, Ck, Vv, Vw int32
	var Cl, Cm, Cn, iS, Vx, Co, mH, as, iT, dY, gF, Vy, Vz, Cp, VA, mI int32
	var Cq, mJ, Cr, Cs, mK, mL, Ct, Cu, VB, VC, VD, Cv, Cw, Cx, VE, VF int32
	var VG, Cy, cq, VH, Cz, VI, CA, VJ, VK, dZ, CB, CC, VL, VM, CD, CE int32
	var CF, CG, CH, at, VN, CI, VO, CJ, VP, VQ, d0, VR, VS, iU, CK, CL int32
	var CM, CN, CO, VT, VU, CP, VV, CQ, VW, VX, cr, VY, CR, VZ, CS, V0 int32
	var V1, CT, CU, CV, CW, k, mM, ai, V2, CX, V3, V4, V5, V6, gG, mN int32
	var CY, CZ, V7, C0, V8, V9, Wa, Wb, Wc, C1, Wd, C2, We, gH, C3, C4 int32
	var Wf, C5, C6, iV, C7, C8, Wg, Wh, cs, Wi, C9, Wj, Da, Wk, Wl, bm int32
	var Db, Dc, Dd, Wm, iW, De, Df, Wn, Wo, ct, Dg, Wp, Wq, Dh, Wr, Ws int32
	var Wt, Wu, Wv, Ww, mO, mP, Di, Dj, Dk, Dl, mQ, Dm, Dn, gI, gJ, Do int32
	var Dp, Dq, Dr, mR, iX, Ds, Dt, Wx, Wy, eU, Du, Wz, WA, eV, Dv, Dw int32
	var WB, Dx, Dy, Dz, DA, DB, WC, WD, WE, WF, WG, DC, WH, WI, N, DD int32
	var DE, WJ, WK, WL, WM, DF, DG, mS, aj, WN, DH, WO, WP, WQ, WR, gK int32
	var mT, DI, DJ, WS, DK, WT, WU, WV, WW, WX, DL, WY, DM, WZ, gL, DN int32
	var DO, W0, DP, iY, DQ, DR, DS, W1, W2, cu, W3, W4, mU, mV, DT, DU int32
	var DV, DW, gM, mW, DX, DY, T, DZ, D0, D1, W5, W6, D2, D3, iZ, D4 int32
	var W7, D5, mX, D6, D7, gN, W8, W9, Xa, Xb, mY, D8, D9, Ea, Xc, Xd int32
	var Xe, i0, Eb, mZ, Ec, Ed, m0, Ee, gO, gP, Ef, Eg, bf, Eh, Ei, Xf int32
	var m1, d1, gQ, Ej, Xg, Xh, Ek, El, Em, En, Eo, U, aP, Ep, Eq, Er int32
	var Es, Xi, Xj, Et, Xk, Eu, Xl, Xm, cv, Xn, Ev, Xo, Ew, Xp, Xq, Ex int32
	var Ey, Ez, EA, Xr, Xs, Xt, Xu, EB, EC, m2, ak, Xv, ED, Xw, Xx, Xy int32
	var Xz, gR, m3, EE, EF, XA, EG, XB, XC, XD, XE, XF, EH, XG, EI, XH int32
	var gS, EJ, EK, XI, EL, i1, EM, EN, bg, au, XJ, XK, eW, XL, XM, cw int32
	var XN, EO, XO, EP, XP, XQ, bu, EQ, ER, ES, XR, i2, ET, EU, XS, XT int32
	var cx, EV, EW, XU, XV, EX, XW, XX, XY, XZ, X0, X1, m4, m5, EY, EZ int32
	var E0, E1, E2, E3, m6, gT, gU, E4, E5, E6, E7, i3, gV, E8, E9, Fa int32
	var X2, X3, eX, Fb, Fc, X4, m7, Fd, Fe, Ff, Fg, Fh, X5, X6, X7, X8 int32
	var X9, Fi, Ya, Yb, bn, Fj, Fk, Yc, i4, i5, Q, Fl, Yd, Ye, cy, Yf int32
	var Yg, m8, m9, Fm, Fn, Fo, Fp, Fq, gW, na, Fr, J, Fs, Ft, Fu, n int32
	var K, Yh, Yi, Yj, Yk, Fv, Fw, Fx, d2, Fy, Yl, Ym, eY, nb, Fz, FA int32
	var FB, FC, FD, FE, FF, Yn, Yo, cz, Yp, Yq, nc, nd, FG, FH, FI, FJ int32
	var gX, FK, ne, FL, V, FM, FN, FO, Yr, Ys, FP, FQ, i6, FR, Yt, FS int32
	var nf, FT, FU, gY, Yu, Yv, Yw, Yx, ng, FV, FW, FX, Yy, Yz, YA, i7 int32
	var FY, nh, FZ, F0, ni, F1, gZ, g0, F2, F3, bh, F4, F5, YB, nj, cA int32
	var g1, F6, YC, YD, F7, F8, F9, Ga, Gb, d3, d4, Gc, Gd, Ge, Gf, Gg int32
	var al, YE, Gh, YF, YG, YH, YI, g2, nk, Gi, Gj, YJ, Gk, YK, YL, YM int32
	var YN, YO, Gl, YP, Gm, YQ, g3, Gn, Go, YR, Gp, Gq, Gr, Gs, nl, i8 int32
	var Gt, Gu, YS, YT, eZ, Gv, YU, YV, e0, Gw, Gx, Gy, Gz, GA, GB, GC int32
	var YW, YX, YY, YZ, Y0, Y1, Y2, i9, GD, GE, GF, Y3, Y4, cB, Y5, Y6 int32
	var nm, nn, GG, GH, GI, GJ, GK, g4, no, GL, av, GM, GN, GO, Y7, Y8 int32
	var GP, GQ, ja, GR, Y9, GS, np, GT, GU, g5, Za, Zb, Zc, Zd, nq, GV int32
	var GW, GX, Ze, Zf, Zg, jb, GY, nr, GZ, G2, ns, G3, g6, g7, G4, G6 int32
	var bi, G7, G9, Zh, nt, cC, g8, Zi, Zj, Ha, Hb, Hc, Hd, He, d5, d6 int32
	var Hf, Hg, Hh, Hi, nu, nv, cD, bM, Zk, Zl, Zm, Hj, Zn, cE, Zo, Zp int32
	var nw, nx, Hk, Hl, Hm, Hn, Ho, g9, ny, Hp, aw, Hq, Hr, Zq, Hs, Zr int32
	var Zs, Ht, Hu, jc, Hv, Zt, Hw, nz, Hx, Hy, ha, Zu, Zv, Zw, Zx, Zy int32
	var nA, Zz, Hz, HA, HB, ZA, ZB, ZC, ZD, jd, HC, nB, HD, HE, nC, HF int32
	var hb, hc, HG, HH, ZE, bj, HI, HJ, HK, ZF, nD, d7, hd, HL, ZG, ZH int32
	var ZI, HM, HN, HO, HP, HQ, d8, d9, HR, HS, HT, HU, HV, HW, HX, HY int32
	var HZ, H0, H1, H2, H3, H4, H5, H6, H7, bN, bv, bO, ax, je, ZJ, ZK int32
	var ZL, ZM, ZN, ZO, ZP, H8, H9, jf, he, ZQ, ZR, Ia, Ib, jg, Ic, Id int32
	var Ie, bP, hf, If, Ig, Ih, Ii, Ij, ZS, Ik, ZT, Il, Im, ZU, ZV, ZW int32
	var ZX, In, nE, nF, nG, nH, Io, Ip, Iq, Ir, ZY, Is, It, ZZ, Z0, Z1 int32
	var nI, nJ, Iu, jh, ji, jj, jk, jl, jm, Iv, Iw, Ix, Iy, Z2, Iz, IA int32
	var Z3, Z4, Z5, jn, jo, jp, jq, jr, hg, hh, IB, IC, nK, ID, IE, IF int32
	var IG, IH, II, IJ, IK, IL, IM, Z6, IN, IO, Z7, Z8, Z9, e1, e2, e3 int32
	var e4, e5, IP, IQ, IR, IS, IT, e6, e7, e8, e9, IU, IV, IW, IX, IY int32
	var IZ, I0, I1, I2, nL, nM, nN, nO, s, t, u, v, w, x, I3, I4 int32
	var I5, I6, I7, I8, I9, js, hi, hj, hk, hl, jt, ju, jv, jw, jx, Ja int32
	var Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, jy, hm, jz int32
	var aaa, aab, Jo, Jp, nP, nQ, Jq, Jr, Js, ea, jA, Jt, Ju, nR, jB, nS int32
	var nT, nU, nV, nW, nX, nY, nZ, hn, jC, jD, jE, jF, jG, ho, jH, jI int32
	var Jv, Jw, Jx, n0, hp, hq, Jy, Jz, JA, aac, JB, JC, aad, aae, aaf, JD int32
	var n1, n2, n3, JE, JF, JG, JH, JI, JJ, JK, cF, cG, cH, cI, cJ, JL int32
	var JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW, JX, JY, jJ, jK, jL int32
	var JZ, J0, J1, J2, J3, hr, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, Ke, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, of, Kf, Kg, Kh, Ki, Kj, Kk int32
	var Kl, og, oh, oi, oj, Km, ok, ol, om, on, Kn, Ko, Kp, aag, Kq, Kr int32
	var aah, aai, aaj, fa, oo, op, oq, or, os, ot, ou, ov, ow, ox, Ks, Kt int32
	var Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, KD, oy, oz, KE, KF, KG, KH int32
	var KI, fb, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV, KW int32
	var KX, KY, KZ, K0, K1, K2, K3, K4, K5, K6, cK, bw, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, K7, K8, oA, oB, oC, oD, oE, oF int32
	var oG, oH, oI, oJ, oK, oL, oM, oN, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, K9, La, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, Lb, Lc, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, Ld, Le, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, Lf, Lg, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var Lh, kb, B, C, D, E, F, G, oO, oP, oQ, oR, oS, oT, oU, Li int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, Lj, eb, ec, ed, ee, ef, eg int32
	var eh, ei, fq, ej, ek, el, Lk, o4, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, Ll, Lm, dq, hR, dr, ds, dt, du, dv, dw, hS, dx int32
	var dy, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB int32
	var LC, LD, LE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L0, Mb, MY, NB, NE, NV, OK, Pq, PJ, PM, PU, QH, QM, Rk, Rn, RE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R6, R9, Tr, Ty, TD, Ub, Ue, VG, Wu, WG, Xb, Xe, XZ, X9, Yx, YA
	_, _, _, _, _, _, _, _, _, _, _ = Y0, Zd, Zg, Zx, ZC, ZW, Z1, Z5, Z9, aaf, aaj
	kc = 0
	LF = m.G0
	b = LF - 704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kc
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o5 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o5 + 1
gn:
	o6 = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[0])))
	kd = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
	LH = *(*int32)(unsafe.Add(a, uint32(kd)+12))
	fr = m.Env.X_PyDict_GetItem_KnownHash(m, LG, kd, LH)
	a = m.M
	if fr == 0 {
		goto gp
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < o7 {
		bx = fr
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = o7 + 1
	bx = fr
bi:
	LL = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	LM = m.G32
	if LL == LM {
		goto gq
	}
	pe = b + 700
	fs = bx
	pf = -2147483648
	em = 0
gr:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = pg
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = em
	c = Fn1001(m, fs, pe, pf)
	a = m.M
	if em == pg {
		goto ap
	}
	ph = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ph {
		goto ap
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = pi
	if pi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ap:
	pj = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < pj {
		goto bj
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = pk
	if pk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bj:
	pl = 0
	if c != 0 {
		goto gs
	}
	kg = 0
	B = kg
	C = l0
	D = pl
	E = kg
	F = kg
	G = 2505
b:
	oO = B
	oP = C
	oQ = D
	oR = E
	oS = F
	oT = G
	oU = 0
bk:
	Li = 0
	oV = oO
	oW = oP
	oX = oQ
	oY = oR
	oZ = oS
	o0 = oT
	o1 = Li
	o2 = Li
	o3 = oU
bl:
	Lj = 0
	eb = Lj
	ec = b
	ed = oV
	ee = oW
	ef = oX
	eg = Lj
	eh = oY
	ei = oZ
	fq = o0
	ej = o1
	ek = o2
	el = o3
n:
	Lk = m.G1
	Fn1009(m, Lk+37503, fq, Lk+2354)
	a = m.M
	o4 = 0
	if ed == o4 {
		dq = eb
		hR = ec
		dr = ee
		ds = ef
		dt = eg
		du = eh
		dv = ei
		dw = ej
		hS = o4
		dx = ek
		dy = el
		goto u
	}
	hF = eb
	hG = ec
	hH = ed
	hI = ee
	hJ = ef
	hK = eg
	hL = eh
	hM = ei
	hN = ej
	hO = o4
	hP = ek
	hQ = el
bm:
	Ll = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Ll {
		dq = hF
		hR = hG
		dr = hI
		ds = hJ
		dt = hK
		du = hL
		dv = hM
		dw = hN
		hS = hO
		dx = hP
		dy = hQ
		goto u
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Lm
	if Lm != 0 {
		dq = hF
		hR = hG
		dr = hI
		ds = hJ
		dt = hK
		du = hL
		dv = hM
		dw = hN
		hS = hO
		dx = hP
		dy = hQ
		goto u
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	dq = hF
	hR = hG
	dr = hI
	ds = hJ
	dt = hK
	du = hL
	dv = hM
	dw = hN
	hS = hO
	dx = hP
	dy = hQ
u:
	if ds == 0 {
		goto aq
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Ln {
		goto aq
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Lo
	if Lo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aq:
	if dv == 0 {
		goto ar
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Lp {
		goto ar
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Lq
	if Lq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ar:
	if du == 0 {
		goto as
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Lr {
		goto as
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Ls
	if Ls != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
as:
	if dy == 0 {
		goto at
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Lt {
		goto at
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Lu
	if Lu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
at:
	if dw == 0 {
		goto au
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Lv {
		goto au
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Lw
	if Lw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
au:
	if dx == 0 {
		goto av
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Lx {
		goto av
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Ly
	if Ly != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
av:
	if dt == 0 {
		goto aw
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Lz {
		goto aw
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = LA
	if LA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aw:
	if dq == 0 {
		goto ax
	}
	LB = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < LB {
		goto ax
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = LC
	if LC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ax:
	if dr == 0 {
		goto ay
	}
	LD = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < LD {
		goto ay
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = LE
	if LE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ay:
	m.G0 = hR + 704
	return hS
bn:
	kb = 0
	B = kb
	C = l0
	D = kb
	E = kb
	F = kb
	G = 2505
	goto b
gp:
	o8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o8 == 0 {
		goto gt
	}
	LI = m.G8
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	LK = m.Env.PyErr_GivenExceptionMatches(m, o8, LJ)
	a = m.M
	if LK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	o9 = Fn1012(m, kd)
	a = m.M
	if o9 == 0 {
		goto bn
	}
	bx = o9
	goto bi
gq:
	ke = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < pa {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = pa + 1
gu:
	pb = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < pb {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(ke))) = pb + 1
gv:
	pc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pc {
		goto bo
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pd
	if pd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bo:
	pe = b + 696
	fs = ke
	pf = 1
	em = kf
	goto gr
gs:
	pm = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[0])))
	kh = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[2])))
	LO = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	ft = m.Env.X_PyDict_GetItem_KnownHash(m, LN, kh, LO)
	a = m.M
	if ft == 0 {
		goto gw
	}
	pn = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < pn {
		by = ft
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = pn + 1
	by = ft
bp:
	LS = *(*int32)(unsafe.Add(a, uint32(by)+4))
	LT = m.G32
	if LS == LT {
		goto gx
	}
	fu = by
	en = 0
	pu = b + 700
	pv = -2147483647
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = en
	am = Fn1001(m, fu, pu, pv)
	a = m.M
	if en == 0 {
		goto az
	}
	pw = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < pw {
		goto az
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = px
	if px != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
az:
	py = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < py {
		goto bq
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = pz
	if pz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bq:
	pA = 0
	if am != 0 {
		goto gz
	}
	pB = 0
	B = c
	C = l0
	D = pB
	E = pB
	F = pA
	G = 2506
	goto b
br:
	Lh = 0
	B = c
	C = l0
	D = pl
	E = Lh
	F = Lh
	G = 2506
	goto b
gw:
	po = m.Env.PyErr_Occurred(m)
	a = m.M
	if po == 0 {
		goto gA
	}
	LP = m.G8
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)))
	LR = m.Env.PyErr_GivenExceptionMatches(m, po, LQ)
	a = m.M
	if LR == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gA:
	pp = Fn1012(m, kh)
	a = m.M
	if pp == 0 {
		goto br
	}
	by = pp
	goto bp
gx:
	ki = *(*int32)(unsafe.Add(a, uint32(by)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(by)+12))
	pq = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < pq {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = pq + 1
gB:
	pr = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < pr {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = pr + 1
gC:
	ps = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ps {
		goto bs
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pt
	if pt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bs:
	fu = ki
	en = kj
	pu = b + 696
	pv = 2
	goto gy
gz:
	pC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	LU = m.G16
	if pC == LU {
		goto gD
	}
	LV = m.G22
	if pC != LV {
		goto gE
	}
	pD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if pD != 2 {
		fv = pD
		goto bt
	}
	pE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < pF {
		pG = pE
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = pF + 1
	LW = *(*int32)(unsafe.Add(a, uint32(am)+12))
	pG = LW
gF:
	kk = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(kk)))
	if pH <= 1073741823 {
		kn = kk
		pO = hT
		pP = pH
		goto bu
	}
	fw = kk
	fx = hT
bv:
	pQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pQ {
		q = fw
		r = fx
		goto v
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pR
	if pR == 0 {
		pX = fw
		pY = fx
		pZ = am
		goto bw
	}
	q = fw
	r = fx
v:
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p0 {
		goto bx
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p1
	if p1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bx:
	Mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mg = m.G22
	if Mf != Mg {
		goto gG
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p2 <= hV {
		goto by
	}
	if hV <= p2>>1 {
		goto by
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < p3 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p3 + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hV + 1
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Mh+hV<<2))) = r
w:
	Ml = m.G33
	if q == Ml {
		goto bz
	}
	Mm = m.G34
	if q == Mm {
		goto bz
	}
	Mn = m.G5
	if q != Mn {
		goto gI
	}
bz:
	Mo = m.G33
	p9 = base.B2i32(q == Mo)
gJ:
	if p9 == 0 {
		goto bA
	}
	hX = 0
	W = Fn1176(m, q, hX, hX)
	a = m.M
	if W == hX {
		qb = hX
		goto bB
	}
	Mp = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[3])))
	if W != qa {
		goto gK
	}
gL:
	fB = 1
x:
	qj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qj {
		goto bC
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qk
	if qk != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bC:
	if fB != 0 {
		goto bA
	}
	hY = 0
	X = Fn1176(m, q, hY, hY)
	a = m.M
	if X != 0 {
		goto gM
	}
	B = c
	C = q
	D = r
	E = 0
	F = hY
	G = 2512
	goto b
y:
	eb = j4
	ec = jZ
	ed = j0
	ee = j1
	ef = j3
	eg = j5
	eh = j9
	ei = ka
	fq = j2
	ej = j7
	ek = j6
	el = j8
	goto n
aA:
	Lf = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Lf {
		jZ = hs
		j0 = ht
		j1 = hu
		j2 = hv
		j3 = hw
		j4 = hy
		j5 = hz
		j6 = hA
		j7 = hB
		j8 = hC
		j9 = hD
		ka = hE
		goto y
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Lg
	if Lg != 0 {
		jZ = hs
		j0 = ht
		j1 = hu
		j2 = hv
		j3 = hw
		j4 = hy
		j5 = hz
		j6 = hA
		j7 = hB
		j8 = hC
		j9 = hD
		ka = hE
		goto y
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	jZ = hs
	j0 = ht
	j1 = hu
	j2 = hv
	j3 = hw
	j4 = hy
	j5 = hz
	j6 = hA
	j7 = hB
	j8 = hC
	j9 = hD
	ka = hE
	goto y
d:
	if aW == 0 {
		jZ = aR
		j0 = aS
		j1 = aT
		j2 = aU
		j3 = aV
		j4 = aX
		j5 = aY
		j6 = aZ
		j7 = a0
		j8 = a1
		j9 = a2
		ka = a3
		goto y
	}
	hs = aR
	ht = aS
	hu = aT
	hv = aU
	hw = aV
	hx = aW
	hy = aX
	hz = aY
	hA = aZ
	hB = a0
	hC = a1
	hD = a2
	hE = a3
	goto aA
z:
	Ld = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Ld {
		aR = fc
		aS = fd
		aT = fe
		aU = fg
		aV = fh
		aW = fi
		aX = fj
		aY = fk
		aZ = fl
		a0 = fm
		a1 = fn
		a2 = fo
		a3 = fp
		goto d
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Le
	if Le != 0 {
		aR = fc
		aS = fd
		aT = fe
		aU = fg
		aV = fh
		aW = fi
		aX = fj
		aY = fk
		aZ = fl
		a0 = fm
		a1 = fn
		a2 = fo
		a3 = fp
		goto d
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	aR = fc
	aS = fd
	aT = fe
	aU = fg
	aV = fh
	aW = fi
	aX = fj
	aY = fk
	aZ = fl
	a0 = fm
	a1 = fn
	a2 = fo
	a3 = fp
	goto d
h:
	if df == 0 {
		aR = dc
		aS = dd
		aT = de
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		a1 = dn
		a2 = do
		a3 = dp
		goto d
	}
	fc = dc
	fd = dd
	fe = de
	ff = df
	fg = dg
	fh = dh
	fi = di
	fj = dj
	fk = dk
	fl = dl
	fm = dm
	fn = dn
	fo = do
	fp = dp
	goto z
j:
	Lb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Lb {
		dc = cX
		dd = cY
		de = cZ
		df = c0
		dg = c1
		dh = c2
		di = c3
		dj = c5
		dk = c6
		dl = c7
		dm = c8
		dn = c9
		do = da
		dp = db
		goto h
	}
	Lc = Lb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Lc
	if Lc != 0 {
		dc = cX
		dd = cY
		de = cZ
		df = c0
		dg = c1
		dh = c2
		di = c3
		dj = c5
		dk = c6
		dl = c7
		dm = c8
		dn = c9
		do = da
		dp = db
		goto h
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	dc = cX
	dd = cY
	de = cZ
	df = c0
	dg = c1
	dh = c2
	di = c3
	dj = c5
	dk = c6
	dl = c7
	dm = c8
	dn = c9
	do = da
	dp = db
	goto h
e:
	if bX == 0 {
		dc = bQ
		dd = bR
		de = bS
		df = bT
		dg = bU
		dh = bV
		di = bW
		dj = bY
		dk = bZ
		dl = b0
		dm = b1
		dn = b2
		do = b3
		dp = b4
		goto h
	}
	cX = bQ
	cY = bR
	cZ = bS
	c0 = bT
	c1 = bU
	c2 = bV
	c3 = bW
	c4 = bX
	c5 = bY
	c6 = bZ
	c7 = b0
	c8 = b1
	c9 = b2
	da = b3
	db = b4
	goto j
c:
	K9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < K9 {
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aE
		bW = aF
		bX = aG
		bY = aH
		bZ = aI
		b0 = aJ
		b1 = aK
		b2 = aL
		b3 = aM
		b4 = aN
		goto e
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = La
	if La != 0 {
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aE
		bW = aF
		bX = aG
		bY = aH
		bZ = aI
		b0 = aJ
		b1 = aK
		b2 = aL
		b3 = aM
		b4 = aN
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aE
	bW = aF
	bX = aG
	bY = aH
	bZ = aI
	b0 = aJ
	b1 = aK
	b2 = aL
	b3 = aM
	b4 = aN
	goto e
bD:
	oN = 0
	if oD == oN {
		bQ = b
		bR = c
		bS = oA
		bT = oB
		bU = oC
		bV = oE
		bW = oF
		bX = oG
		bY = oN
		bZ = oH
		b0 = oI
		b1 = oJ
		b2 = oK
		b3 = oL
		b4 = oM
		goto e
	}
	ay = b
	az = c
	aA = oA
	aB = oB
	aC = oC
	aD = oD
	aE = oE
	aF = oF
	aG = oG
	aH = oN
	aI = oH
	aJ = oI
	aK = oJ
	aL = oK
	aM = oL
	aN = oM
	goto c
f:
	K7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < K7 {
		goto bE
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = K8
	if K8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bE:
	oA = cK
	oB = cL
	oC = cM
	oD = cQ
	oE = cN
	oF = cO
	oG = cP
	oH = cR
	oI = cS
	oJ = cT
	oK = cU
	oL = cV
	oM = cW
	goto bD
bF:
	K6 = 0
	cK = KU
	bw = KV
	cL = KW
	cM = KX
	cN = KY
	cO = K6
	cP = K6
	cQ = KZ
	cR = K0
	cS = K1
	cT = K2
	cU = K3
	cV = K4
	cW = K5
	goto f
bG:
	KU = KJ
	KV = KK
	KW = 0
	KX = KL
	KY = KM
	KZ = KN
	K0 = KO
	K1 = KP
	K2 = KQ
	K3 = KR
	K4 = KS
	K5 = KT
	goto bF
bH:
	fb = 0
	KJ = KE
	KK = KF
	KL = KG
	KM = KH
	KN = fb
	KO = fb
	KP = fb
	KQ = fb
	KR = fb
	KS = fb
	KT = KI
	goto bG
aB:
	KE = l0
	KF = am
	KG = oy
	KH = oz
	KI = 0
	goto bH
bI:
	KD = 0
	oA = Ks
	oB = Kt
	oC = Ku
	oD = Kv
	oE = Kw
	oF = KD
	oG = KD
	oH = Kx
	oI = Ky
	oJ = Kz
	oK = KA
	oL = KB
	oM = KC
	goto bD
aC:
	Ks = oo
	Kt = 0
	Ku = op
	Kv = oq
	Kw = or
	Kx = os
	Ky = ot
	Kz = ou
	KA = ov
	KB = ow
	KC = ox
	goto bI
bJ:
	Ko = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ko {
		goto bK
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Kp
	if Kp != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bK:
	aag = Fn1263(m)
	a = m.M
	if aag != 0 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = Kn
	Kq = m.G1
	if dz != 0 {
		goto gO
	}
	Kr = 26280
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = Kq + Kr
	aah = m.G39
	aai = *(*int32)(unsafe.Add(a, uint32(aah)))
	aaj = m.Env.PyErr_Format(m, aai, Kq+49410, b+672)
	a = m.M
gN:
	fa = 0
	oo = l0
	op = 2506
	oq = dz
	or = 0
	os = fa
	ot = fa
	ou = fa
	ov = fa
	ow = fa
	ox = fa
	goto aC
bw:
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
	q = pX
	r = pY
	goto v
gQ:
	pS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pS {
		goto bL
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pT
	if pT != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bL:
	Mc = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(Mc)+112))
	dz = m.T0[ko].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	if dz != 0 {
		goto gR
	}
	Kn = 0
	goto bJ
bM:
	oy = 2506
	oz = 0
	goto aB
gE:
	a4 = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if a4 != 0 {
		goto gQ
	}
	goto bM
bu:
	*(*int32)(unsafe.Add(a, uint32(kn))) = pP + 1
	fw = kn
	fx = pO
	goto bv
gS:
	hU = *(*int32)(unsafe.Add(a, uint32(am)+16))
	pM = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pM {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = pM + 1
gT:
	km = *(*int32)(unsafe.Add(a, uint32(am)+20))
	pN = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= pN {
		fw = km
		fx = hU
		goto bv
	}
	kn = km
	pO = hU
	pP = pN
	goto bu
bt:
	if fv < 3 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 2
	LX = m.G1
	LY = m.G39
	LZ = *(*int32)(unsafe.Add(a, uint32(LY)))
	L0 = m.Env.PyErr_Format(m, LZ, LX+98481, b+640)
	a = m.M
	goto bM
gD:
	pI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if pI == 2 {
		goto gS
	}
	fv = pI
	goto bt
gU:
	kl = 0
	pJ = 2506
	if fv < kl {
		oy = pJ
		oz = kl
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	pK = m.G1
	if fv == 1 {
		goto gV
	}
	pL = 26280
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pK + pL
	L2 = m.G39
	Ma = *(*int32)(unsafe.Add(a, uint32(L2)))
	Mb = m.Env.PyErr_Format(m, Ma, pK+49410, b+656)
	a = m.M
	oy = pJ
	oz = kl
	goto aB
gV:
	pL = 99017
	goto gW
gR:
	fy = m.T0[ko].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	if fy == 0 {
		Kn = 1
		goto bJ
	}
	pU = 0
	Md = m.T0[ko].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	Me = Fn1266(m, Md, 2)
	a = m.M
	if !(pU <= Me) {
		b5 = 0
		ay = b
		az = c
		aA = l0
		aB = a4
		aC = 2506
		aD = dz
		aE = b5
		aF = pU
		aG = fy
		aH = b5
		aI = b5
		aJ = b5
		aK = b5
		aL = b5
		aM = b5
		aN = b5
		goto c
	}
	pV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pV {
		q = fy
		r = dz
		goto v
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pW
	if pW != 0 {
		q = fy
		r = dz
		goto v
	}
	pX = fy
	pY = dz
	pZ = a4
	goto bw
aD:
	B = c
	C = ok
	D = ol
	E = om
	F = 0
	G = on
	goto b
bN:
	ok = q
	ol = r
	om = Km
	on = 2507
	goto aD
gG:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = c
	kp = 0
	hW = m.Env.PyObject_VectorcallMethod(m, Mk, b+696, int32(-2147483646), kp)
	a = m.M
	if hW == kp {
		Km = kp
		goto bN
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < p5 {
		goto w
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = p6
	if p6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	goto w
by:
	p4 = 0
	Mi = m.Env.PyList_Append(m, c, r)
	a = m.M
	if p4 <= Mi {
		goto w
	}
	Km = p4
	goto bN
aE:
	KE = og
	KF = oi
	KG = oj
	KH = oh
	KI = 0
	goto bH
bO:
	og = q
	oh = r
	oi = Y
	oj = 2509
	goto aE
bP:
	cK = q
	bw = Y
	cL = Kf
	cM = 2510
	cN = r
	cO = bo
	cP = 0
	cQ = Kg
	cR = Kh
	cS = Ki
	cT = Kj
	cU = Kk
	cV = Kl
	cW = qw
	goto f
aF:
	of = 0
	if jN == of {
		bQ = b
		bR = c
		bS = jM
		bT = jO
		bU = jP
		bV = jQ
		bW = jR
		bX = jS
		bY = of
		bZ = jT
		b0 = jU
		b1 = jV
		b2 = jW
		b3 = jX
		b4 = jY
		goto e
	}
	cK = jM
	bw = jN
	cL = jO
	cM = jP
	cN = jQ
	cO = jR
	cP = jS
	cQ = of
	cR = jT
	cS = jU
	cT = jV
	cU = jW
	cV = jX
	cW = jY
	goto f
aG:
	Ke = 0
	cX = b
	cY = c
	cZ = n4
	c0 = Ke
	c1 = n5
	c2 = n6
	c3 = Ke
	c4 = n7
	c5 = n8
	c6 = n9
	c7 = oa
	c8 = ob
	c9 = oc
	da = od
	db = oe
	goto j
bQ:
	n4 = J4
	n5 = J5
	n6 = J6
	n7 = J7
	n8 = 0
	n9 = J8
	oa = J9
	ob = Ka
	oc = Kb
	od = Kc
	oe = Kd
	goto aG
bR:
	hr = 0
	J4 = JZ
	J5 = J0
	J6 = J1
	J7 = J2
	J8 = hr
	J9 = hr
	Ka = hr
	Kb = hr
	Kc = hr
	Kd = J3
	goto bQ
bS:
	B = c
	C = A
	D = an
	E = 0
	F = h7
	G = k0
	goto b
bT:
	B = c
	C = O
	D = H
	E = 0
	F = ib
	G = k8
	goto b
A:
	oO = c
	oP = l
	oQ = L
	oR = c
	oS = jJ
	oT = jK
	oU = jL
	goto bk
bU:
	ay = b
	az = c
	aA = JL
	aB = JM
	aC = JO
	aD = JP
	aE = JY
	aF = JQ
	aG = JR
	aH = JS
	aI = JT
	aJ = JU
	aK = JV
	aL = JW
	aM = JX
	aN = JN
	goto c
g:
	eb = cF
	ec = b
	ed = c
	ee = cG
	ef = cH
	eg = y
	eh = g
	ei = cI
	fq = cJ
	ej = h
	ek = j
	el = i
	goto n
bV:
	cF = JJ
	cG = I
	cH = aq
	cI = d
	cJ = JK
	goto g
bW:
	Ks = JE
	Kt = JF
	Ku = JG
	Kv = JH
	Kw = JI
	Kx = y
	Ky = j
	Kz = h
	KA = i
	KB = g
	KC = d
	goto bI
bX:
	JJ = 0
	JK = 2574
	goto bV
aH:
	n3 = 0
	JL = I
	JM = n3
	JN = d
	JO = n1
	JP = ar
	JQ = n3
	JR = n2
	JS = n3
	JT = y
	JU = j
	JV = h
	JW = i
	JX = g
	JY = aq
	goto bU
bY:
	Jz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Jz {
		goto bZ
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = JA
	if JA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bZ:
	aac = Fn1263(m)
	a = m.M
	if aac != 0 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Jy
	JB = m.G1
	if dU != 0 {
		goto gY
	}
	JC = 26280
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = JB + JC
	aad = m.G39
	aae = *(*int32)(unsafe.Add(a, uint32(aad)))
	aaf = m.Env.PyErr_Format(m, aae, JB+49410, b+352)
	a = m.M
gX:
	JD = 0
	jM = I
	jN = dU
	jO = JD
	jP = 2574
	jQ = aq
	jR = JD
	jS = 0
	jT = y
	jU = j
	jV = h
	jW = i
	jX = g
	jY = d
	goto aF
o:
	eb = 0
	ec = b
	ed = c
	ee = hp
	ef = f
	eg = y
	eh = g
	ei = d
	fq = hq
	ej = h
	ek = j
	el = i
	goto n
aI:
	hp = e
	hq = n0
	goto o
b0:
	JE = e
	JF = Jv
	JG = Jw
	JH = Jx
	JI = f
	goto bW
B:
	*(*int32)(unsafe.Add(a, uint32(ho)+20)) = hn
	hF = 0
	hG = b
	hH = c
	hI = hn
	hJ = jC
	hK = jD
	hL = jE
	hM = jF
	hN = jG
	hO = ho
	hP = jH
	hQ = jI
	goto bm
aJ:
	*(*int32)(unsafe.Add(a, uint32(jB))) = nR + 1
	hn = jB
	jC = nS
	jD = nV
	jE = nX
	jF = nT
	jG = nW
	ho = nU
	jH = nZ
	jI = nY
	goto B
C:
	jA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if jA != 0 {
		goto g0
	}
	hp = ea
	hq = 2581
	goto o
b1:
	Jq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Jq {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Jq + 1
g1:
	Jr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Jr {
		ea = d
		goto C
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Js
	if Js != 0 {
		ea = d
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ea = d
	goto C
aK:
	cF = nP
	cG = e
	cH = f
	cI = d
	cJ = nQ
	goto g
b2:
	if Jn == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = e
	jy = 2579
	hm = m.Env.PyTuple_FromArray(m, b+696, int32(1))
	a = m.M
	if hm == 0 {
		n0 = jy
		goto aI
	}
	jz = 0
	aaa = m.G42
	aab = *(*int32)(unsafe.Add(a, uint32(aaa)))
	Fn1044(m, aab, hm, jz)
	a = m.M
	Jo = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < Jo {
		nP = jz
		nQ = jy
		goto aK
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = Jp
	if Jp != 0 {
		nP = jz
		nQ = jy
		goto aK
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	cF = jz
	cG = e
	cH = f
	cI = d
	cJ = jy
	goto g
b3:
	ay = b
	az = c
	aA = e
	aB = Jg
	aC = Jh
	aD = Ji
	aE = f
	aF = Jj
	aG = Jk
	aH = Jl
	aI = Jm
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
b4:
	Jg = Ja
	Jh = Jb
	Ji = Jc
	Jj = Jd
	Jk = Je
	Jl = 0
	Jm = Jf
	goto b3
D:
	Ja = 0
	Jb = jt
	Jc = ju
	Jd = jv
	Je = jw
	Jf = jx
	goto b4
p:
	jt = hi
	ju = hj
	jv = 0
	jw = hk
	jx = hl
	goto D
b5:
	n4 = e
	n5 = 2587
	n6 = f
	n7 = bK
	n8 = 0
	n9 = y
	oa = j
	ob = h
	oc = i
	od = g
	oe = d
	goto aG
b6:
	js = 0
	Jg = js
	Jh = I8
	Ji = I9
	Jj = js
	Jk = js
	Jl = js
	Jm = I7
	goto b3
b7:
	n4 = e
	n5 = I4
	n6 = f
	n7 = I5
	n8 = I6
	n9 = I3
	oa = j
	ob = h
	oc = i
	od = g
	oe = d
	goto aG
a:
	eb = s
	ec = b
	ed = c
	ee = t
	ef = u
	eg = v
	eh = g
	ei = w
	fq = x
	ej = h
	ek = j
	el = i
	goto n
b8:
	s = iX
	t = e
	u = f
	v = k
	w = d
	x = mR
	goto a
aL:
	s = 0
	t = nL
	u = nM
	v = nN
	w = d
	x = nO
	goto a
b9:
	eb = 0
	ec = b
	ed = c
	ee = IU
	ef = IV
	eg = IW
	eh = IX
	ei = IY
	fq = IZ
	ej = I0
	ek = I2
	el = I1
	goto n
k:
	IU = e6
	IV = e7
	IW = e8
	IX = g
	IY = d
	IZ = e9
	I0 = h
	I1 = i
	I2 = j
	goto b9
ca:
	hs = b
	ht = c
	hu = IP
	hv = IQ
	hw = IR
	hx = IS
	hy = IT
	hz = k
	hA = j
	hB = h
	hC = i
	hD = g
	hE = d
	goto aA
l:
	IP = e1
	IQ = e3
	IR = e2
	IS = e4
	IT = e5
	goto ca
cb:
	IL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < IL {
		goto cc
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = IM
	if IM != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cc:
	Z6 = Fn1263(m)
	a = m.M
	if Z6 != 0 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = IK
	IN = m.G1
	if d1 != 0 {
		goto g3
	}
	IO = 26280
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = IN + IO
	Z7 = m.G39
	Z8 = *(*int32)(unsafe.Add(a, uint32(Z7)))
	Z9 = m.Env.PyErr_Format(m, Z8, IN+49410, b+272)
	a = m.M
g2:
	dc = b
	dd = c
	de = N
	df = d1
	dg = 2606
	dh = f
	di = 0
	dj = 0
	dk = k
	dl = j
	dm = h
	dn = i
	do = g
	dp = d
	goto h
cd:
	ay = b
	az = c
	aA = ID
	aB = IF
	aC = IG
	aD = IH
	aE = IE
	aF = II
	aG = IJ
	aH = 0
	aI = k
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
aM:
	e6 = U
	e7 = aP
	e8 = k
	e9 = nK
	goto k
ce:
	ay = b
	az = c
	aA = U
	aB = IB
	aC = 2611
	aD = bu
	aE = aP
	aF = IC
	aG = EU
	aH = 0
	aI = k
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
q:
	s = hg
	t = U
	u = aP
	v = k
	w = d
	x = hh
	goto a
E:
	fc = b
	fd = c
	fe = n
	ff = jp
	fg = jq
	fh = K
	fi = jr
	fj = J
	fk = Q
	fl = j
	fm = h
	fn = i
	fo = g
	fp = d
	goto z
F:
	aR = b
	aS = c
	aT = n
	aU = jn
	aV = K
	aW = jo
	aX = J
	aY = Q
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = d
	goto d
cf:
	Iw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Iw {
		goto cg
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Ix
	if Ix != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cg:
	Iy = 2619
	Z2 = Fn1263(m)
	a = m.M
	if Z2 != 0 {
		jn = Iy
		jo = cA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Iv
	Iz = m.G1
	if cA != 0 {
		goto g5
	}
	IA = 26280
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Iz + IA
	Z3 = m.G39
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)))
	Z5 = m.Env.PyErr_Format(m, Z4, Iz+49410, b+64)
	a = m.M
	jn = Iy
	jo = cA
	goto F
G:
	ay = b
	az = c
	aA = n
	aB = ji
	aC = jj
	aD = jk
	aE = K
	aF = jl
	aG = jm
	aH = J
	aI = Q
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = d
	goto c
H:
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = jh
	goto a
aN:
	Iu = 0
	ji = Iu
	jj = nI
	jk = av
	jl = Iu
	jm = nJ
	goto G
ch:
	Ip = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Ip {
		goto ci
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Iq
	if Iq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ci:
	Ir = 2624
	ZY = Fn1263(m)
	a = m.M
	if ZY != 0 {
		jn = Ir
		jo = cC
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Io
	Is = m.G1
	if cC != 0 {
		goto g7
	}
	It = 26280
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Is + It
	ZZ = m.G39
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)))
	Z1 = m.Env.PyErr_Format(m, Z0, Is+49410, b+112)
	a = m.M
	jn = Ir
	jo = cC
	goto F
aO:
	nH = 0
	ay = b
	az = c
	aA = bn
	aB = nH
	aC = nE
	aD = aw
	aE = au
	aF = nH
	aG = nF
	aH = nH
	aI = k
	aJ = j
	aK = h
	aL = i
	aM = g
	aN = nG
	goto c
cj:
	Ii = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Ii {
		goto ck
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Ij
	if Ij != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	ZS = m.G5
	Ik = 0
	ZT = Fn1263(m)
	a = m.M
	if ZT == Ik {
		goto g9
	}
	In = ZS
ha:
	aR = b
	aS = c
	aT = bn
	aU = 2628
	aV = au
	aW = d7
	aX = Ik
	aY = k
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = In
	goto d
I:
	ZJ = Fn1254(m, g, bv)
	a = m.M
	if ZJ != -1 {
		goto hb
	}
	s = bN
	t = ax
	u = bv
	v = bO
	w = d
	x = 2629
	goto a
cl:
	bN = H3
	bv = H5
	bO = H6
	ax = H4
	je = H7
	goto I
cm:
	m.Env.X_Py_Dealloc(m, H2)
	a = m.M
	H3 = HX
	H4 = HY
	H5 = H1
	H6 = HZ
	H7 = H0
	goto cl
hc:
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[5])))
	Hj = 2628
	Zn = m.G5
	cE = Fn998(m, Zm)
	a = m.M
	if cE != 0 {
		goto hd
	}
	s = Fi
	t = bn
	u = au
	v = k
	w = Zn
	x = Hj
	goto a
cn:
	Fl = 2616
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[6])))
	cy = Fn998(m, Ye)
	a = m.M
	if cy == 0 {
		e6 = i4
		e7 = i5
		e8 = Q
		e9 = Fl
		goto k
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	Yg = m.G32
	if Yf == Yg {
		goto he
	}
	Fq = b + 700
	gW = cy
	na = 0
	Fr = -2147483648
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = na
	J = Fn1001(m, gW, Fq, Fr)
	a = m.M
	Fn975(m, na)
	a = m.M
	Fs = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Fs {
		goto co
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Ft
	if Ft != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
co:
	if J == 0 {
		nL = i4
		nM = i5
		nN = Q
		nO = Fl
		goto aL
	}
	Fu = b + 700
	n = i4
	K = i5
hg:
	Yh = m.G33
	if n == Yh {
		goto cp
	}
	Yi = m.G34
	if n == Yi {
		goto cp
	}
	Yj = m.G5
	if n != Yj {
		goto hh
	}
cp:
	Yk = m.G33
	Fw = base.B2i32(n == Yk)
hi:
	if Fw == 0 {
		goto hj
	}
	Fx = 0
	d2 = Fn1176(m, n, Fx, Fx)
	a = m.M
	if d2 != 0 {
		goto hk
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2618
	goto a
hl:
	Vu = m.G5
	if f != Vu {
		goto hm
	}
	k = y
aP:
	mM = 0
	ai = Fn1176(m, e, mM, mM)
	a = m.M
	if ai != 0 {
		goto hn
	}
	s = mM
	t = e
	u = f
	v = k
	w = d
	x = 2600
	goto a
ho:
	B2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < B2 {
		goto cq
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = B3
	if B3 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cq:
	Vm = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Vn = m.G32
	if Vm == Vn {
		goto hp
	}
	B8 = -2147483647
	gE = bL
	mG = 0
	B9 = b + 700
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mG
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Vp
	eT = Fn1001(m, gE, B9, B8)
	a = m.M
	Fn975(m, mG)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < Ca {
		goto cr
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = Cb
	if Cb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
cr:
	if eT == 0 {
		goto b5
	}
	Vq = Fn1254(m, bK, eT)
	a = m.M
	if Vq != -1 {
		goto hr
	}
	hi = 2587
	hj = eT
	hk = bK
	hl = y
	goto p
cs:
	B1 = 0
	cK = BP
	bw = BQ
	cL = B1
	cM = BR
	cN = BS
	cO = B1
	cP = BT
	cQ = BU
	cR = BV
	cS = BW
	cT = BX
	cU = BY
	cV = BZ
	cW = B0
	goto f
gM:
	M7 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[8])))
	if X != q1 {
		goto hs
	}
	h2 = 1
aQ:
	ra = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ra {
		goto ct
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rb
	if rb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ct:
	if h2 == 0 {
		O = q
		H = r
		goto aR
	}
	rc = b + 700
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Nl = *(*int32)(unsafe.Add(a, uint32(b9)+92))
	kx = Nl
ht:
	dC = *(*int32)(unsafe.Add(a, uint32(kx)))
	if dC == 0 {
		goto hu
	}
	Nm = m.G5
	if dC != Nm {
		goto hv
	}
hu:
	rd = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	if rd != 0 {
		kx = rd
		goto ht
	}
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ky
	rg = ky
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = rg
	rh = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[0])))
	kA = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[9])))
	Np = *(*int32)(unsafe.Add(a, uint32(kA)+12))
	fG = m.Env.X_PyDict_GetItem_KnownHash(m, No, kA, Np)
	a = m.M
	if fG == 0 {
		goto hx
	}
	ri = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ri {
		bA = fG
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ri + 1
	bA = fG
cu:
	Nt = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Nu = m.G32
	if Nt == Nu {
		goto hy
	}
	rp = -2147483647
	fH = bA
	es = 0
	rq = rc
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = es
	P = Fn1001(m, fH, rq, rp)
	a = m.M
	if es == 0 {
		goto aS
	}
	rr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < rr {
		goto aS
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = rs
	if rs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aS:
	rt = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < rt {
		goto cv
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ru
	if ru != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cv:
	dD = 2514
	kD = 0
	if P != 0 {
		goto hA
	}
	eu = 0
	ev = kD
	ew = dD
r:
	r8 = 0
	kL = eu
	kM = ev
	kN = ew
	kO = r8
	kP = r8
cw:
	kQ = q
	r9 = kL
	sa = kM
	sb = kN
	kR = r
	sc = kO
	sd = kP
hB:
	Fn975(m, sa)
	a = m.M
	Fn975(m, sc)
	a = m.M
	Fn975(m, r9)
	a = m.M
	Fn975(m, sd)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b9)+88))
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+88)) = fM
	if ex == fM {
		ey = fM
		dG = fM
		goto aT
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	se = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < se {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = se + 1
hC:
	fO = *(*int32)(unsafe.Add(a, uint32(ex)+20))
	if fO != 0 {
		goto hD
	}
	ey = 0
	dG = fN
aT:
	NW = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[10])))
	ca = Fn998(m, NX)
	a = m.M
	if ca != 0 {
		goto hE
	}
	kS = ex
	kT = fM
	kU = 2517
	kV = ey
	kW = dG
cx:
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn1268(m, b9, N3, N4, N5)
	a = m.M
	eA = 0
	jM = kQ
	jN = kS
	jO = kT
	jP = kU
	jQ = kR
	jR = kV
	jS = kW
	jT = eA
	jU = eA
	jV = eA
	jW = eA
	jX = eA
	jY = eA
	goto aF
bA:
	MD = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[11])))
	ME = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(ME)+72))
	if qm == 0 {
		goto hF
	}
	MF = m.T0[qm].(func(*base.Module, int32, int32) int32)(m, c, ql)
	a = m.M
	Y = MF
hG:
	if Y != 0 {
		goto hH
	}
	B = c
	C = q
	D = r
	E = 0
	F = pA
	G = 2509
	goto b
gK:
	kq = 0
	Mq = m.G5
	if W == Mq {
		fB = kq
		goto x
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Ms = m.G15
	if Mr != Ms {
		goto hI
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if Mt != 1 {
		fB = kq
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(W)+16))
	kr = fz & 32
	qc = int32(uint32(fz)>>2) & 7
	if qc == 1 {
		goto hJ
	}
	if qc != 2 {
		goto hK
	}
	if kr == 0 {
		goto hL
	}
	if fz&64 != 0 {
		goto hM
	}
	qd = 28
hN:
	Mu = int32(*(*uint16)(unsafe.Add(a, uint32(W+qd))))
	fA = Mu
J:
	if fA == 59 {
		goto gL
	}
	fB = kq
	goto x
bB:
	ok = q
	ol = r
	om = qb
	on = 2508
	goto aD
gI:
	p7 = 0
	p8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if p8 < p7 {
		qb = p7
		goto bB
	}
	p9 = p8
	goto gJ
hI:
	qh = 0
	MC = m.Env.PyObject_RichCompare(m, W, qa, int32(2))
	a = m.M
	qi = Fn1191(m, MC)
	a = m.M
	if qh <= qi {
		fB = qi
		goto x
	}
	b6 = 0
	jM = q
	jN = W
	jO = b6
	jP = 2508
	jQ = r
	jR = b6
	jS = qh
	jT = b6
	jU = b6
	jV = b6
	jW = b6
	jX = b6
	jY = b6
	goto aF
hK:
	if kr == 0 {
		goto hO
	}
	if fz&64 != 0 {
		goto hP
	}
	qf = 28
hQ:
	qg = W + qf
hR:
	MB = *(*int32)(unsafe.Add(a, uint32(qg)))
	fA = MB
	goto J
hL:
	My = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Mz = int32(*(*uint16)(unsafe.Add(a, uint32(My))))
	fA = Mz
	goto J
hJ:
	if kr == 0 {
		goto hS
	}
	if fz&64 != 0 {
		goto hT
	}
	qe = 28
hU:
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(W+qe))))
	fA = Mv
	goto J
hM:
	qd = 20
	goto hN
hS:
	Mw = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(Mw))))
	fA = Mx
	goto J
hT:
	qe = 20
	goto hU
hO:
	MA = *(*int32)(unsafe.Add(a, uint32(W)+28))
	qg = MA
	goto hR
hP:
	qf = 20
	goto hQ
hF:
	MG = m.Env.PyObject_GetAttr(m, c, ql)
	a = m.M
	Y = MG
	goto hG
hH:
	qn = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[0])))
	ks = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[10])))
	MI = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	fC = m.Env.X_PyDict_GetItem_KnownHash(m, MH, ks, MI)
	a = m.M
	if fC == 0 {
		goto hV
	}
	qo = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < qo {
		bz = fC
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = qo + 1
	bz = fC
cy:
	MM = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[12])))
	MN = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(MN)+72))
	if qs == 0 {
		goto hW
	}
	MO = m.T0[qs].(func(*base.Module, int32, int32) int32)(m, bz, qr)
	a = m.M
	bo = MO
hX:
	kt = 2509
	if bo != 0 {
		goto hY
	}
	dA = 0
	KU = q
	KV = Y
	KW = bz
	KX = kt
	KY = r
	KZ = dA
	K0 = dA
	K1 = dA
	K2 = dA
	K3 = dA
	K4 = dA
	K5 = dA
	goto bF
hV:
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		goto hZ
	}
	MJ = m.G8
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)))
	ML = m.Env.PyErr_GivenExceptionMatches(m, qp, MK)
	a = m.M
	if ML == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hZ:
	qq = Fn1012(m, ks)
	a = m.M
	if qq == 0 {
		goto bO
	}
	bz = qq
	goto cy
hW:
	MP = m.Env.PyObject_GetAttr(m, bz, qr)
	a = m.M
	bo = MP
	goto hX
hY:
	qt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qt {
		goto cz
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qu
	if qu != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cz:
	MQ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[13])))
	qv = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qv {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = qv + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = r
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eo
	qw = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, MS, b+696, int32(-2147483646), qw)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qx {
		goto cA
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = qy
	if qy != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cA:
	if b7 == 0 {
		dB = 0
		Kf = dB
		Kg = dB
		Kh = dB
		Ki = dB
		Kj = dB
		Kk = dB
		Kl = dB
		goto bP
	}
	qz = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	MT = m.G15
	if qz == MT {
		goto h1
	}
	MU = m.G5
	if b7 != MU {
		qA = m.G1
		MV = *(*int32)(unsafe.Add(a, uint32(qz)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = qA + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = MV
		MW = m.G26
		MX = *(*int32)(unsafe.Add(a, uint32(MW)))
		MY = m.Env.PyErr_Format(m, MX, qA+26051, b)
		a = m.M
		ep = 0
		Kf = b7
		Kg = ep
		Kh = ep
		Ki = ep
		Kj = ep
		Kk = ep
		Kl = ep
		goto bP
	}
h1:
	MZ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	M0 = m.G32
	if MZ == M0 {
		goto h2
	}
	eq = 0
	qF = b + 700
	qG = -2147483647
	fD = bo
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eq
	bp = Fn1001(m, fD, qF, qG)
	a = m.M
	if eq == 0 {
		goto aU
	}
	qH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qH {
		goto aU
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qI
	if qI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aU:
	qJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qJ {
		goto cB
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = qK
	if qK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cB:
	qL = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < qL {
		goto cC
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = qM
	if qM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
cC:
	if bp == 0 {
		og = q
		oh = r
		oi = Y
		oj = kt
		goto aE
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	M2 = m.G22
	if M1 != M2 {
		goto h4
	}
	qN = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if qN <= hZ {
		goto cD
	}
	if hZ <= qN>>1 {
		goto cD
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qO {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = qO + 1
h5:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hZ + 1
	M3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(M3+hZ<<2))) = bp
K:
	qU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qU {
		goto cE
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qV
	if qV != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cE:
	qW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qW {
		goto cF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qX
	if qX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cF:
	h1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h1 != 0 {
		goto h6
	}
	qY = 0
	B = c
	C = q
	D = r
	E = qY
	F = qY
	G = 2511
	goto b
h2:
	ku = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < qB {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = qB + 1
h7:
	qC = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < qC {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = qC + 1
h8:
	qD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qD {
		goto cG
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qE
	if qE != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cG:
	eq = kv
	qF = b + 696
	qG = 2
	fD = ku
	goto h3
h9:
	qS = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < qS {
		goto K
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qT
	if qT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
	goto K
cH:
	er = 0
	BP = q
	BQ = Y
	BR = kt
	BS = r
	BT = bp
	BU = er
	BV = er
	BW = er
	BX = er
	BY = er
	BZ = er
	B0 = qR
	goto cs
h4:
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = Y
	qQ = 0
	h0 = m.Env.PyObject_VectorcallMethod(m, M6, b+696, int32(-2147483646), qQ)
	a = m.M
	if h0 != 0 {
		goto h9
	}
	qR = qQ
	goto cH
cD:
	qP = 0
	M4 = m.Env.PyList_Append(m, Y, bp)
	a = m.M
	if M4 < qP {
		qR = qP
		goto cH
	}
	goto K
h6:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qZ {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qZ + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(h1)+16)) = c
	a5 = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= q0 {
		hn = q
		jC = r
		jD = a5
		jE = a5
		jF = a5
		jG = a5
		ho = h1
		jH = a5
		jI = a5
		goto B
	}
	nR = q0
	jB = q
	nS = r
	nT = a5
	nU = h1
	nV = a5
	nW = a5
	nX = a5
	nY = a5
	nZ = a5
	goto aJ
hs:
	M8 = m.G5
	if X == M8 {
		h2 = 0
		goto aQ
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Na = m.G15
	if M9 != Na {
		goto ib
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Nb != 1 {
		goto ic
	}
	fE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	kw = fE & 32
	q2 = int32(uint32(fE)>>2) & 7
	if q2 == 1 {
		goto id
	}
	if q2 != 2 {
		goto ie
	}
	if kw == 0 {
		goto ig
	}
	if fE&64 != 0 {
		goto ih
	}
	q3 = 28
ii:
	Nc = int32(*(*uint16)(unsafe.Add(a, uint32(X+q3))))
	fF = Nc
L:
	if fF == 42 {
		q7 = 2
		goto ij
	}
ic:
	q7 = 3
ij:
	h2 = base.B2i32(2 == q7)
	goto aQ
ib:
	q8 = 0
	Nk = m.Env.PyObject_RichCompare(m, X, q1, int32(2))
	a = m.M
	q9 = Fn1191(m, Nk)
	a = m.M
	if q8 <= q9 {
		h2 = q9
		goto aQ
	}
	b8 = 0
	bQ = b
	bR = c
	bS = q
	bT = b8
	bU = 2512
	bV = r
	bW = q8
	bX = X
	bY = b8
	bZ = b8
	b0 = b8
	b1 = b8
	b2 = b8
	b3 = b8
	b4 = b8
	goto e
ie:
	if kw == 0 {
		goto ik
	}
	if fE&64 != 0 {
		goto il
	}
	q5 = 28
im:
	q6 = X + q5
in:
	Nj = *(*int32)(unsafe.Add(a, uint32(q6)))
	fF = Nj
	goto L
ig:
	Ng = *(*int32)(unsafe.Add(a, uint32(X)+28))
	Nh = int32(*(*uint16)(unsafe.Add(a, uint32(Ng))))
	fF = Nh
	goto L
id:
	if kw == 0 {
		goto io
	}
	if fE&64 != 0 {
		goto ip
	}
	q4 = 28
iq:
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(X+q4))))
	fF = Nd
	goto L
ih:
	q3 = 20
	goto ii
io:
	Ne = *(*int32)(unsafe.Add(a, uint32(X)+28))
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(Ne))))
	fF = Nf
	goto L
ip:
	q4 = 20
	goto iq
ik:
	Ni = *(*int32)(unsafe.Add(a, uint32(X)+28))
	q6 = Ni
	goto in
il:
	q5 = 20
	goto im
m:
	TF = m.G33
	if I == TF {
		goto cI
	}
	TG = m.G34
	if I == TG {
		goto cI
	}
	TH = m.G5
	if I != TH {
		goto ir
	}
cI:
	TI = m.G33
	zX = base.B2i32(I == TI)
is:
	if zX == 0 {
		goto cJ
	}
	iK = 0
	ag = Fn1176(m, I, iK, iK)
	a = m.M
	if ag == iK {
		zZ = iK
		goto cK
	}
	TJ = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[15])))
	if ag != zY {
		goto it
	}
	iL = 1
aV:
	z8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < z8 {
		goto cL
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = z9
	if z9 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cL:
	if iL == 0 {
		goto cJ
	}
	TX = m.G5
	Aa = *(*int32)(unsafe.Add(a, uint32(TX)))
	if 1073741823 < Aa {
		goto iu
	}
	TY = m.G5
	*(*int32)(unsafe.Add(a, uint32(TY))) = Aa + 1
iu:
	Ab = *(*int32)(unsafe.Add(a, uint32(aq)))
	TZ = m.G5
	if 1073741823 < Ab {
		AR = I
		AS = TZ
		goto cM
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Ac
	Ad = m.G5
	if Ac == 0 {
		AO = I
		AP = Ad
		AQ = aq
		goto cN
	}
	f = Ad
	e = I
aW:
	Ui = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[16])))
	Uj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AU = *(*int32)(unsafe.Add(a, uint32(Uj)+72))
	if AU == 0 {
		goto iv
	}
	Uk = m.T0[AU].(func(*base.Module, int32, int32) int32)(m, c, AT)
	a = m.M
	bl = Uk
iw:
	AV = 2575
	if bl == 0 {
		n0 = AV
		goto aI
	}
	Um = m.G33
	if bl == Um {
		goto cO
	}
	Un = m.G34
	if bl == Un {
		goto cO
	}
	Uo = m.G5
	if bl != Uo {
		goto ix
	}
cO:
	Up = m.G33
	AY = base.B2i32(bl == Up)
iy:
	AZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < AZ {
		goto cP
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = A0
	if A0 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cP:
	if AY == 0 {
		goto cQ
	}
	Uq = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[17])))
	Ur = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = *(*int32)(unsafe.Add(a, uint32(Ur)+72))
	if A2 == 0 {
		goto iz
	}
	Us = m.T0[A2].(func(*base.Module, int32, int32) int32)(m, c, A1)
	a = m.M
	dX = Us
iA:
	if dX == 0 {
		n0 = AV
		goto aI
	}
	A3 = 0
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[18])))
	A4 = Fn1370(m, dX, Uv)
	a = m.M
	if A3 <= A4 {
		goto iB
	}
	hi = 2575
	hj = dX
	hk = A3
	hl = y
	goto p
aX:
	mp = 0
	I = l
	d = mn
	y = mo
	h = mp
	g = c
	i = mp
	j = mp
	aq = L
	goto m
cR:
	oo = zM
	op = zN
	oq = zO
	or = zP
	os = 0
	ot = zQ
	ou = zR
	ov = zS
	ow = zT
	ox = zU
	goto aC
cS:
	zL = 0
	zM = zE
	zN = zF
	zO = zG
	zP = zH
	zQ = zL
	zR = zL
	zS = zI
	zT = zJ
	zU = zK
	goto cR
M:
	th = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < th {
		goto cT
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ti
	if ti != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cT:
	if ia == 0 {
		goto iC
	}
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[10])))
	cc = Fn998(m, O8)
	a = m.M
	if cc != 0 {
		goto iD
	}
	tj = 0
	B = c
	C = O
	D = H
	E = tj
	F = tj
	G = 2526
	goto b
iE:
	B = c
	C = k2
	D = an
	E = 0
	F = s6
	G = 2524
	goto b
aR:
	k3 = 0
	aa = Fn1176(m, O, k3, k3)
	a = m.M
	if aa != 0 {
		goto iF
	}
	B = c
	C = O
	D = H
	E = 0
	F = k3
	G = 2525
	goto b
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dC
	re = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < re {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = re + 1
iG:
	kz = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kz
	rf = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < rf {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = rf + 1
iH:
	Nn = m.Env.PyException_GetTraceback(m, dC)
	a = m.M
	rg = Nn
	goto hw
cU:
	N9 = m.G33
	if A == N9 {
		goto cV
	}
	Oa = m.G34
	if A == Oa {
		goto cV
	}
	Ob = m.G5
	if A != Ob {
		goto iI
	}
cV:
	Oc = m.G33
	sr = base.B2i32(A == Oc)
iJ:
	if sr != 0 {
		goto iK
	}
	Od = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[10])))
	cb = Fn998(m, Oe)
	a = m.M
	if cb != 0 {
		goto iL
	}
	B = c
	C = A
	D = an
	E = 0
	F = hY
	G = 2520
	goto b
cW:
	r7 = 0
	eu = r7
	ev = r7
	ew = 2514
	goto r
hx:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto iM
	}
	Nq = m.G8
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)))
	Ns = m.Env.PyErr_GivenExceptionMatches(m, rj, Nr)
	a = m.M
	if Ns == 0 {
		goto cW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iM:
	rk = Fn1012(m, kA)
	a = m.M
	if rk == 0 {
		goto cW
	}
	bA = rk
	goto cu
hy:
	kB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < rl {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = rl + 1
iN:
	rm = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < rm {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(kB))) = rm + 1
iO:
	rn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rn {
		goto cX
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ro
	if ro != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cX:
	rp = 2
	fH = kB
	es = kC
	rq = b + 696
	goto hz
hA:
	rv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Nv = m.G16
	if rv == Nv {
		goto iP
	}
	Nw = m.G22
	if rv != Nw {
		goto iQ
	}
	rw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if rw != 2 {
		fI = rw
		goto cY
	}
	rx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(rx)))
	ry = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ry {
		rz = rx
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = ry + 1
	Nx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	rz = Nx
iR:
	kE = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(kE)))
	if rA <= 1073741823 {
		rG = rA
		kH = kE
		rH = h3
		goto cZ
	}
	fJ = kE
	fK = h3
c0:
	rI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rI {
		et = fJ
		dF = fK
		goto N
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rJ
	if rJ == 0 {
		rP = P
		rQ = fJ
		rR = fK
		goto c1
	}
	et = fJ
	dF = fK
N:
	rS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rS {
		goto c2
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rT
	if rT != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c2:
	rU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rU {
		goto c3
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rV
	if rV != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c3:
	NI = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[19])))
	NJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(NJ)+76))
	if rX == 0 {
		goto iS
	}
	NK = m.G33
	NL = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, c, rW, NK)
	a = m.M
	rY = NL
iT:
	rZ = 0
	if rZ <= rY {
		goto iU
	}
	r0 = 2515
iV:
	kK = 0
	kQ = et
	r9 = kK
	sa = rZ
	sb = r0
	kR = dF
	sc = kK
	sd = kK
	goto hB
c4:
	r2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < r2 {
		goto c5
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = r3
	if r3 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
c5:
	NS = Fn1263(m)
	a = m.M
	if NS != 0 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = r1
	r4 = m.G1
	if dE != 0 {
		goto iX
	}
	r5 = 26280
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = r4 + r5
	NT = m.G39
	NU = *(*int32)(unsafe.Add(a, uint32(NT)))
	NV = m.Env.PyErr_Format(m, NU, r4+49410, b+624)
	a = m.M
iW:
	r6 = 0
	kL = r6
	kM = 0
	kN = dD
	kO = dE
	kP = r6
	goto cw
c1:
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
	et = rQ
	dF = rR
	goto N
iQ:
	a6 = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if a6 == 0 {
		eu = P
		ev = kD
		ew = dD
		goto r
	}
	rK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rK {
		goto c6
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rL
	if rL != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
c6:
	NF = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(NF)+112))
	dE = m.T0[kI].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	if dE != 0 {
		goto iZ
	}
	r1 = 0
	goto c4
cZ:
	*(*int32)(unsafe.Add(a, uint32(kH))) = rG + 1
	fJ = kH
	fK = rH
	goto c0
i0:
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	rE = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rE {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = rE + 1
i1:
	kG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	rF = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741824 <= rF {
		fJ = kG
		fK = h4
		goto c0
	}
	rG = rF
	kH = kG
	rH = h4
	goto cZ
cY:
	if fI < 3 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 2
	Ny = m.G1
	Nz = m.G39
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	NB = m.Env.PyErr_Format(m, NA, Ny+98481, b+592)
	a = m.M
	eu = P
	ev = kD
	ew = dD
	goto r
iP:
	rB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if rB == 2 {
		goto i0
	}
	fI = rB
	goto cY
i2:
	kF = 0
	if fI < kF {
		eu = P
		ev = kF
		ew = dD
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fI
	rC = m.G1
	if fI == 1 {
		goto i3
	}
	rD = 26280
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rC + rD
	NC = m.G39
	ND = *(*int32)(unsafe.Add(a, uint32(NC)))
	NE = m.Env.PyErr_Format(m, ND, rC+49410, b+608)
	a = m.M
	eu = P
	ev = kF
	ew = dD
	goto r
i3:
	rD = 99017
	goto i4
iZ:
	fL = m.T0[kI].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	if fL == 0 {
		r1 = 1
		goto c4
	}
	rM = 0
	NG = m.T0[kI].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	NH = Fn1266(m, NG, 2)
	a = m.M
	if !(rM <= NH) {
		kL = rM
		kM = fL
		kN = dD
		kO = dE
		kP = a6
		goto cw
	}
	rN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < rN {
		et = fL
		dF = dE
		goto N
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rO
	if rO != 0 {
		et = fL
		dF = dE
		goto N
	}
	rP = a6
	rQ = fL
	rR = dE
	goto c1
iS:
	NM = m.G33
	NN = m.Env.PyObject_SetAttr(m, c, rW, NM)
	a = m.M
	rY = NN
	goto iT
iU:
	NO = Fn1254(m, c, dF)
	a = m.M
	if NO == -1 {
		r0 = 2516
		goto iV
	}
	NP = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn975(m, NP)
	a = m.M
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kJ
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Fn975(m, NQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kJ
	NR = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn975(m, NR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kJ
	A = et
	an = dF
	goto cU
iX:
	r5 = 99017
	goto iY
hD:
	sf = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sf {
		ey = fO
		dG = fN
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = sf + 1
	ey = fO
	dG = fN
	goto aT
i5:
	h6 = *(*int32)(unsafe.Add(a, uint32(b9)+88))
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+88)) = sm
	if h6 == sm {
		goto aY
	}
	sn = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < sn {
		goto aY
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = so
	if so != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
aY:
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn1268(m, b9, N6, N7, N8)
	a = m.M
	A = kQ
	an = kR
	goto cU
hE:
	NY = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[20])))
	NZ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(NZ)+72))
	if sh == 0 {
		goto i6
	}
	N0 = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, ca, sg)
	a = m.M
	ez = N0
i7:
	if ez != 0 {
		goto i8
	}
	kS = ex
	kT = ca
	kU = 2517
	kV = ey
	kW = dG
	goto cx
i6:
	N1 = m.Env.PyObject_GetAttr(m, ca, sg)
	a = m.M
	ez = N1
	goto i7
i8:
	si = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < si {
		goto c7
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = sj
	if sj != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
c7:
	N2 = Fn1033(m, dG, ez)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < sk {
		goto c8
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = sl
	if sl != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
c8:
	Fn1034(m, b9, dG, ex, ey)
	a = m.M
	if N2 != 0 {
		goto i5
	}
	h5 = 0
	kS = h5
	kT = h5
	kU = sb
	kV = h5
	kW = h5
	goto cx
iI:
	sp = 0
	sq = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if sp <= sq {
		sr = sq
		goto iJ
	}
	ok = A
	ol = an
	om = sp
	on = 2519
	goto aD
iK:
	h8 = 0
	Z = Fn1176(m, A, h8, h8)
	a = m.M
	if Z != 0 {
		goto i9
	}
	B = c
	C = A
	D = an
	E = 0
	F = h8
	G = 2521
	goto b
iL:
	Of = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[20])))
	Og = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	st = *(*int32)(unsafe.Add(a, uint32(Og)+72))
	if st == 0 {
		goto ja
	}
	Oh = m.T0[st].(func(*base.Module, int32, int32) int32)(m, cb, ss)
	a = m.M
	bB = Oh
jb:
	if bB != 0 {
		goto jc
	}
	JZ = A
	J0 = 2520
	J1 = an
	J2 = cb
	J3 = 0
	goto bR
ja:
	Oi = m.Env.PyObject_GetAttr(m, cb, ss)
	a = m.M
	bB = Oi
	goto jb
jc:
	su = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < su {
		goto c9
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = sv
	if sv != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
c9:
	Oj = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Ok = m.G32
	if Oj == Ok {
		goto jd
	}
	sA = -2147483647
	fP = bB
	kZ = 0
	sB = rc
je:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kZ
	Ol = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Om
	fQ = Fn1001(m, fP, sB, sA)
	a = m.M
	Fn975(m, kZ)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < sC {
		goto da
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sD
	if sD != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
da:
	k0 = 2520
	if fQ != 0 {
		goto jf
	}
	sE = 0
	B = c
	C = A
	D = an
	E = sE
	F = sE
	G = k0
	goto b
jd:
	kX = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < sw {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(kY))) = sw + 1
jg:
	sx = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < sx {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = sx + 1
jh:
	sy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sy {
		goto db
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sz
	if sz != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
db:
	sA = 2
	fP = kX
	kZ = kY
	sB = b + 696
	goto je
jf:
	h7 = 0
	Fn1044(m, fQ, h7, h7)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < sF {
		goto bS
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = sG
	if sG != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	B = c
	C = A
	D = an
	E = 0
	F = h7
	G = k0
	goto b
i9:
	On = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[8])))
	if Z != sH {
		goto ji
	}
	h9 = 1
aZ:
	sQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sQ {
		goto dc
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sR
	if sR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dc:
	if h9 != 0 {
		goto jj
	}
	O = A
	H = an
	goto aR
ji:
	Oo = m.G5
	if Z == Oo {
		h9 = 0
		goto aZ
	}
	Op = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Oq = m.G15
	if Op != Oq {
		goto jk
	}
	Or = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if Or != 1 {
		goto jl
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	k1 = fR & 32
	sI = int32(uint32(fR)>>2) & 7
	if sI == 1 {
		goto jm
	}
	if sI != 2 {
		goto jn
	}
	if k1 == 0 {
		goto jo
	}
	if fR&64 != 0 {
		goto jp
	}
	sJ = 28
jq:
	Os = int32(*(*uint16)(unsafe.Add(a, uint32(Z+sJ))))
	fS = Os
O:
	if fS == 42 {
		sN = 2
		goto jr
	}
jl:
	sN = 3
jr:
	h9 = base.B2i32(2 == sN)
	goto aZ
jk:
	sO = 0
	OA = m.Env.PyObject_RichCompare(m, Z, sH, int32(2))
	a = m.M
	sP = Fn1191(m, OA)
	a = m.M
	if sO <= sP {
		h9 = sP
		goto aZ
	}
	eB = 0
	aR = b
	aS = c
	aT = A
	aU = 2521
	aV = an
	aW = Z
	aX = sO
	aY = eB
	aZ = eB
	a0 = eB
	a1 = eB
	a2 = eB
	a3 = eB
	goto d
jn:
	if k1 == 0 {
		goto js
	}
	if fR&64 != 0 {
		goto jt
	}
	sL = 28
ju:
	sM = Z + sL
jv:
	Oz = *(*int32)(unsafe.Add(a, uint32(sM)))
	fS = Oz
	goto O
jo:
	Ow = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	Ox = int32(*(*uint16)(unsafe.Add(a, uint32(Ow))))
	fS = Ox
	goto O
jm:
	if k1 == 0 {
		goto jw
	}
	if fR&64 != 0 {
		goto jx
	}
	sK = 28
jy:
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(Z+sK))))
	fS = Ot
	goto O
jp:
	sJ = 20
	goto jq
jw:
	Ou = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(Ou))))
	fS = Ov
	goto O
jx:
	sK = 20
	goto jy
js:
	Oy = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	sM = Oy
	goto jv
jt:
	sL = 20
	goto ju
jj:
	OB = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[22])))
	eC = Fn998(m, OC)
	a = m.M
	if eC == 0 {
		B = c
		C = A
		D = an
		E = 0
		F = h8
		G = 2522
		goto b
	}
	sS = 0
	OD = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(OD)+uint32(_consts[23])))
	eD = Fn1008(m, eC, OE, sS)
	a = m.M
	if eD == 0 {
		eE = 0
		hs = b
		ht = c
		hu = A
		hv = 2522
		hw = an
		hx = eC
		hy = eE
		hz = eE
		hA = eE
		hB = eE
		hC = eE
		hD = eE
		hE = sS
		goto aA
	}
	sT = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sT {
		goto dd
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = sU
	if sU != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dd:
	OF = Fn1254(m, c, eD)
	a = m.M
	if OF == -1 {
		bq = 0
		ay = b
		az = c
		aA = A
		aB = bq
		aC = 2522
		aD = eD
		aE = an
		aF = bq
		aG = bq
		aH = bq
		aI = bq
		aJ = bq
		aK = bq
		aL = bq
		aM = bq
		aN = bq
		goto c
	}
	sV = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < sV {
		goto de
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = sW
	if sW != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
de:
	sX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+56))
	if sY == 0 {
		goto jz
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	if sZ != 0 {
		goto jA
	}
jz:
	OG = *(*int32)(unsafe.Add(a, uint32(sX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = OG
	OH = m.G1
	OI = m.G26
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)))
	OK = m.Env.PyErr_Format(m, OJ, OH+62991, b+576)
	a = m.M
jB:
	s0 = 0
	B = c
	C = A
	D = an
	E = s0
	F = s0
	G = 2523
	goto b
jC:
	s1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < s1 {
		goto df
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = s2
	if s2 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
df:
	ON = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[16])))
	OO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(OO)+76))
	if s4 == 0 {
		goto jD
	}
	OP = m.G33
	OQ = m.T0[s4].(func(*base.Module, int32, int32, int32) int32)(m, c, s3, OP)
	a = m.M
	s5 = OQ
jE:
	s6 = 0
	if s5 < s6 {
		goto iE
	}
	O = k2
	H = an
	goto aR
jA:
	OL = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[24])))
	k2 = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, A, OM)
	a = m.M
	if k2 != 0 {
		goto jC
	}
	goto jB
jD:
	OR = m.G33
	OS = m.Env.PyObject_SetAttr(m, c, s3, OR)
	a = m.M
	s5 = OS
	goto jE
iF:
	OT = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[25])))
	if aa == s7 {
		ia = 0
		goto M
	}
	OU = m.G5
	if aa == OU {
		ia = 1
		goto M
	}
	OV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	OW = m.G15
	if OV != OW {
		goto jF
	}
	OX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if OX != 1 {
		goto jG
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	k4 = fT & 32
	s8 = int32(uint32(fT)>>2) & 7
	if s8 == 1 {
		goto jH
	}
	if s8 != 2 {
		goto jI
	}
	if k4 == 0 {
		goto jJ
	}
	if fT&64 != 0 {
		goto jK
	}
	s9 = 28
jL:
	OY = int32(*(*uint16)(unsafe.Add(a, uint32(aa+s9))))
	fU = OY
P:
	if fU == 61 {
		td = 2
		goto jM
	}
jG:
	td = 3
jM:
	ia = base.B2i32(3 == td)
	goto M
jF:
	te = 0
	O6 = m.Env.PyObject_RichCompare(m, aa, s7, int32(3))
	a = m.M
	tf = Fn1191(m, O6)
	a = m.M
	if te <= tf {
		ia = tf
		goto M
	}
	tg = 0
	zE = O
	zF = 2525
	zG = aa
	zH = H
	zI = tg
	zJ = tg
	zK = te
	goto cS
jI:
	if k4 == 0 {
		goto jN
	}
	if fT&64 != 0 {
		goto jO
	}
	tb = 28
jP:
	tc = aa + tb
jQ:
	O5 = *(*int32)(unsafe.Add(a, uint32(tc)))
	fU = O5
	goto P
jJ:
	O2 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	O3 = int32(*(*uint16)(unsafe.Add(a, uint32(O2))))
	fU = O3
	goto P
jH:
	if k4 == 0 {
		goto jR
	}
	if fT&64 != 0 {
		goto jS
	}
	ta = 28
jT:
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ta))))
	fU = OZ
	goto P
jK:
	s9 = 20
	goto jL
jR:
	O0 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(O0))))
	fU = O1
	goto P
jS:
	ta = 20
	goto jT
jN:
	O4 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	tc = O4
	goto jQ
jO:
	tb = 20
	goto jP
iC:
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[22])))
	eF = Fn998(m, Pi)
	a = m.M
	if eF != 0 {
		goto jU
	}
	tz = 0
	B = c
	C = O
	D = H
	E = tz
	F = tz
	G = 2527
	goto b
iD:
	O9 = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[20])))
	Pa = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(Pa)+72))
	if tl == 0 {
		goto jV
	}
	Pb = m.T0[tl].(func(*base.Module, int32, int32) int32)(m, cc, tk)
	a = m.M
	bC = Pb
jW:
	if bC != 0 {
		goto jX
	}
	og = O
	oh = H
	oi = cc
	oj = 2526
	goto aE
jV:
	Pc = m.Env.PyObject_GetAttr(m, cc, tk)
	a = m.M
	bC = Pc
	goto jW
jX:
	tm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < tm {
		goto dg
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tn
	if tn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dg:
	Pd = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	Pe = m.G32
	if Pd == Pe {
		goto jY
	}
	k7 = 0
	ts = b + 700
	fV = bC
	tt = -2147483647
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = k7
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Pg
	fW = Fn1001(m, fV, ts, tt)
	a = m.M
	Fn975(m, k7)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < tu {
		goto dh
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = tv
	if tv != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
dh:
	k8 = 2526
	if fW != 0 {
		goto j0
	}
	tw = 0
	B = c
	C = O
	D = H
	E = tw
	F = tw
	G = k8
	goto b
jY:
	k5 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	to = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < to {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = to + 1
j1:
	tp = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < tp {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = tp + 1
j2:
	tq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < tq {
		goto di
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = tr
	if tr != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
di:
	k7 = k6
	ts = b + 696
	fV = k5
	tt = 2
	goto jZ
j0:
	ib = 0
	Fn1044(m, fW, ib, ib)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < tx {
		goto bT
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ty
	if ty != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	B = c
	C = O
	D = H
	E = 0
	F = ib
	G = k8
	goto b
jU:
	tA = 0
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[27])))
	eG = Fn1008(m, eF, Pk, tA)
	a = m.M
	if eG == 0 {
		bD = 0
		ay = b
		az = c
		aA = O
		aB = bD
		aC = 2527
		aD = eF
		aE = H
		aF = bD
		aG = tA
		aH = bD
		aI = bD
		aJ = bD
		aK = bD
		aL = bD
		aM = bD
		aN = bD
		goto c
	}
	tB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < tB {
		goto dj
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = tC
	if tC != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dj:
	Pl = Fn1254(m, c, eG)
	a = m.M
	if Pl == -1 {
		bE = 0
		cX = b
		cY = c
		cZ = O
		c0 = bE
		c1 = 2527
		c2 = H
		c3 = bE
		c4 = eG
		c5 = bE
		c6 = bE
		c7 = bE
		c8 = bE
		c9 = bE
		da = bE
		db = bE
		goto j
	}
	tD = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < tD {
		goto dk
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = tE
	if tE != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dk:
	tF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+56))
	if tG == 0 {
		goto j3
	}
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+4))
	if tH != 0 {
		goto j4
	}
j3:
	Pm = *(*int32)(unsafe.Add(a, uint32(tF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Pm
	Pn = m.G1
	Po = m.G26
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	Pq = m.Env.PyErr_Format(m, Pp, Pn+62991, b+16)
	a = m.M
	tI = 0
	B = c
	C = O
	D = H
	E = tI
	F = tI
	G = 2528
	goto b
j4:
	tJ = 0
	Pr = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[24])))
	ab = m.T0[tH].(func(*base.Module, int32, int32) int32)(m, O, Ps)
	a = m.M
	if ab == 0 {
		tK = 0
		oO = c
		oP = O
		oQ = H
		oR = tK
		oS = tK
		oT = 2528
		oU = tJ
		goto bk
	}
	tL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tL {
		goto dl
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tM
	if tM != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dl:
	Pt = m.G33
	if ab == Pt {
		goto dm
	}
	Pu = m.G34
	if ab == Pu {
		goto dm
	}
	Pv = m.G5
	if ab != Pv {
		goto j5
	}
dm:
	Pw = m.G33
	tP = base.B2i32(ab == Pw)
j6:
	if tP == 0 {
		goto dn
	}
	ic = 0
	dH = Fn1176(m, ab, ic, ic)
	a = m.M
	if dH == ic {
		uD = ic
		goto do
	}
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[28])))
	eH = Fn998(m, Py)
	a = m.M
	if eH != 0 {
		goto j7
	}
	JZ = ab
	J0 = 2529
	J1 = H
	J2 = dH
	J3 = 0
	goto bR
dp:
	PV = m.G5
	uE = *(*int32)(unsafe.Add(a, uint32(PV)))
	if 1073741823 < uE {
		goto j8
	}
	PW = m.G5
	*(*int32)(unsafe.Add(a, uint32(PW))) = uE + 1
j8:
	uF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < uF {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = uF + 1
j9:
	PX = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[16])))
	PY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(PY)+72))
	if uH == 0 {
		goto ka
	}
	PZ = m.T0[uH].(func(*base.Module, int32, int32) int32)(m, c, uG)
	a = m.M
	bk = PZ
kb:
	lk = 2534
	P1 = m.G5
	if bk == 0 {
		jJ = P1
		jK = lk
		jL = tJ
		goto A
	}
	P2 = m.G33
	if bk == P2 {
		goto dq
	}
	P3 = m.G34
	if bk == P3 {
		goto dq
	}
	P4 = m.G5
	if bk != P4 {
		goto kc
	}
dq:
	P5 = m.G33
	uK = base.B2i32(bk == P5)
kd:
	uL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < uL {
		goto dr
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = uM
	if uM != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dr:
	P7 = m.G5
	ll = 0
	if uK == ll {
		mn = P7
		mo = ll
		goto aX
	}
	P8 = m.G33
	if l == P8 {
		goto ds
	}
	P9 = m.G34
	if l == P9 {
		goto ds
	}
	Qa = m.G5
	if l != Qa {
		goto ke
	}
ds:
	Qb = m.G33
	uP = base.B2i32(l == Qb)
kf:
	Qd = m.G5
	if uP == 0 {
		mn = Qd
		mo = ll
		goto aX
	}
	ik = 0
	Qe = m.G5
	ac = Fn1176(m, l, ik, ik)
	a = m.M
	if ac == ik {
		jJ = Qe
		jK = lk
		jL = ik
		goto A
	}
	Qf = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[29])))
	if ac != uQ {
		goto kg
	}
	il = 1
a0:
	uZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < uZ {
		goto dt
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = u0
	if u0 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dt:
	Qu = m.G5
	if il != 0 {
		goto kh
	}
	mn = Qu
	mo = 0
	goto aX
dn:
	l = ab
	L = H
	goto dp
a1:
	B = c
	C = ab
	D = H
	E = 0
	F = li
	G = lj
	goto b
do:
	li = uD
	lj = 2529
	goto a1
j5:
	tN = 0
	tO = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if tO < tN {
		uD = tN
		goto do
	}
	tP = tO
	goto j6
j7:
	tQ = 0
	tR = m.Env.PySequence_Contains(m, eH, dH)
	a = m.M
	if tQ <= tR {
		goto ki
	}
	ig = 2529
	ih = eH
	ii = tQ
	ij = dH
a2:
	ce = 0
	ay = b
	az = c
	aA = ab
	aB = ce
	aC = ig
	aD = ih
	aE = H
	aF = ii
	aG = ij
	aH = ce
	aI = ce
	aJ = ce
	aK = ce
	aL = ce
	aM = ce
	aN = ce
	goto c
ki:
	tS = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tS {
		goto du
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = tT
	if tT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
du:
	tU = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < tU {
		goto dv
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = tV
	if tV != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dv:
	if tR != 1 {
		goto dn
	}
	tW = 2530
	Pz = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[30])))
	cd = Fn998(m, PA)
	a = m.M
	if cd == 0 {
		li = 0
		lj = tW
		goto a1
	}
	PB = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	PC = m.G32
	if PB == PC {
		goto kj
	}
	fX = cd
	lb = 0
	t1 = b + 700
	t2 = -2147483647
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lb
	R = Fn1001(m, fX, t1, t2)
	a = m.M
	Fn975(m, lb)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < t3 {
		goto dw
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = t4
	if t4 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
dw:
	lc = 0
	if R == lc {
		li = lc
		lj = tW
		goto a1
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	PD = m.G16
	if t5 == PD {
		goto kl
	}
	PE = m.G22
	if t5 != PE {
		goto km
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if t6 != 2 {
		fY = t6
		goto dx
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	id = *(*int32)(unsafe.Add(a, uint32(t7)))
	t8 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < t8 {
		t9 = t7
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = t8 + 1
	PF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t9 = PF
kn:
	ld = *(*int32)(unsafe.Add(a, uint32(t9)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(ld)))
	if ua <= 1073741823 {
		uh = ua
		ui = id
		lg = ld
		goto dy
	}
	fZ = id
	f0 = ld
dz:
	uj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < uj {
		dK = fZ
		eI = f0
		goto Q
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = uk
	if uk == 0 {
		ur = R
		us = fZ
		ut = f0
		goto dA
	}
	dK = fZ
	eI = f0
Q:
	uu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < uu {
		goto dB
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = uv
	if uv != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dB:
	uw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < uw {
		goto dC
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ux
	if ux != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dC:
	PQ = Fn1254(m, c, dK)
	a = m.M
	if PQ == -1 {
		goto ko
	}
	l = eI
	L = dK
	goto dp
kj:
	k9 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	la = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	tX = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < tX {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = tX + 1
kp:
	tY = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < tY {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = tY + 1
kq:
	tZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tZ {
		goto dD
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = t0
	if t0 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dD:
	fX = k9
	lb = la
	t1 = b + 696
	t2 = 2
	goto kk
dE:
	uz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < uz {
		goto dF
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uA
	if uA != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dF:
	PR = Fn1263(m)
	a = m.M
	if PR != 0 {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = uy
	uB = m.G1
	if dI != 0 {
		goto ks
	}
	uC = 26280
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = uB + uC
	PS = m.G39
	PT = *(*int32)(unsafe.Add(a, uint32(PS)))
	PU = m.Env.PyErr_Format(m, PT, uB+49410, b+560)
	a = m.M
kr:
	eJ = 0
	aR = b
	aS = c
	aT = ab
	aU = 2530
	aV = H
	aW = dI
	aX = 0
	aY = eJ
	aZ = eJ
	a0 = eJ
	a1 = eJ
	a2 = eJ
	a3 = eJ
	goto d
dA:
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
	dK = us
	eI = ut
	goto Q
ku:
	um = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < um {
		goto dG
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = un
	if un != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dG:
	PN = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(PN)+112))
	dI = m.T0[lh].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	if dI != 0 {
		goto kv
	}
	uy = 0
	goto dE
dH:
	ul = 0
	ig = 2530
	ih = R
	ii = ul
	ij = ul
	goto a2
km:
	a7 = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if a7 != 0 {
		goto ku
	}
	goto dH
dy:
	*(*int32)(unsafe.Add(a, uint32(lg))) = uh + 1
	fZ = ui
	f0 = lg
	goto dz
kw:
	ie = *(*int32)(unsafe.Add(a, uint32(R)+16))
	uf = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < uf {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = uf + 1
kx:
	lf = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ug = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741824 <= ug {
		fZ = ie
		f0 = lf
		goto dz
	}
	uh = ug
	ui = ie
	lg = lf
	goto dy
dx:
	if fY < 3 {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	PG = m.G1
	PH = m.G39
	PI = *(*int32)(unsafe.Add(a, uint32(PH)))
	PJ = m.Env.PyErr_Format(m, PI, PG+98481, b+528)
	a = m.M
	goto dH
kl:
	ub = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ub == 2 {
		goto kw
	}
	fY = ub
	goto dx
ky:
	le = 0
	uc = 2530
	if !(le <= fY) {
		ig = uc
		ih = R
		ii = 0
		ij = le
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fY
	ud = m.G1
	if fY == 1 {
		goto kz
	}
	ue = 26280
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ud + ue
	PK = m.G39
	PL = *(*int32)(unsafe.Add(a, uint32(PK)))
	PM = m.Env.PyErr_Format(m, PL, ud+49410, b+544)
	a = m.M
	ig = uc
	ih = R
	ii = 0
	ij = le
	goto a2
kz:
	ue = 99017
	goto kA
kv:
	f1 = m.T0[lh].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	if f1 == 0 {
		uy = 1
		goto dE
	}
	uo = 0
	PO = m.T0[lh].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	PP = Fn1266(m, PO, 2)
	a = m.M
	if !(uo <= PP) {
		dJ = 0
		cK = ab
		bw = a7
		cL = dJ
		cM = 2530
		cN = H
		cO = dI
		cP = f1
		cQ = dJ
		cR = dJ
		cS = dJ
		cT = dJ
		cU = dJ
		cV = dJ
		cW = uo
		goto f
	}
	up = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < up {
		dK = dI
		eI = f1
		goto Q
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uq
	if uq != 0 {
		dK = dI
		eI = f1
		goto Q
	}
	ur = a7
	us = dI
	ut = f1
	goto dA
ko:
	B = c
	C = eI
	D = dK
	E = 0
	F = lc
	G = 2531
	goto b
ks:
	uC = 99017
	goto kt
ka:
	P0 = m.Env.PyObject_GetAttr(m, c, uG)
	a = m.M
	bk = P0
	goto kb
dI:
	zE = l
	zF = 2534
	zG = zB
	zH = L
	zI = zC
	zJ = c
	zK = zD
	goto cS
kc:
	uI = 0
	uJ = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	P6 = m.G5
	if uJ < uI {
		zB = bk
		zC = uI
		zD = P6
		goto dI
	}
	uK = uJ
	goto kd
ke:
	uN = 0
	uO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Qc = m.G5
	if uO < uN {
		jJ = Qc
		jK = lk
		jL = uN
		goto A
	}
	uP = uO
	goto kf
kg:
	Qg = m.G5
	if ac == Qg {
		il = 0
		goto a0
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Qi = m.G15
	if Qh != Qi {
		goto kB
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if Qj != 1 {
		goto kC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	lm = f2 & 32
	uR = int32(uint32(f2)>>2) & 7
	if uR == 1 {
		goto kD
	}
	if uR != 2 {
		goto kE
	}
	if lm == 0 {
		goto kF
	}
	if f2&64 != 0 {
		goto kG
	}
	uS = 28
kH:
	Qk = int32(*(*uint16)(unsafe.Add(a, uint32(ac+uS))))
	f3 = Qk
R:
	if f3 == 34 {
		uW = 2
		goto kI
	}
kC:
	uW = 3
kI:
	il = base.B2i32(2 == uW)
	goto a0
kB:
	uX = 0
	Qs = m.Env.PyObject_RichCompare(m, ac, uQ, int32(2))
	a = m.M
	uY = Fn1191(m, Qs)
	a = m.M
	Qt = m.G5
	if uY < uX {
		zB = ac
		zC = uX
		zD = Qt
		goto dI
	}
	il = uY
	goto a0
kE:
	if lm == 0 {
		goto kJ
	}
	if f2&64 != 0 {
		goto kK
	}
	uU = 28
kL:
	uV = ac + uU
kM:
	Qr = *(*int32)(unsafe.Add(a, uint32(uV)))
	f3 = Qr
	goto R
kF:
	Qo = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	Qp = int32(*(*uint16)(unsafe.Add(a, uint32(Qo))))
	f3 = Qp
	goto R
kD:
	if lm == 0 {
		goto kN
	}
	if f2&64 != 0 {
		goto kO
	}
	uT = 28
kP:
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(ac+uT))))
	f3 = Ql
	goto R
kG:
	uS = 20
	goto kH
kN:
	Qm = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(Qm))))
	f3 = Qn
	goto R
kO:
	uT = 20
	goto kP
kJ:
	Qq = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	uV = Qq
	goto kM
kK:
	uU = 20
	goto kL
kh:
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[31])))
	u1 = 2538
	Qx = m.G5
	cf = Fn998(m, Qw)
	a = m.M
	if cf == 0 {
		jJ = Qx
		jK = u1
		jL = 0
		goto A
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	Qz = m.G32
	if Qy == Qz {
		goto kQ
	}
	u6 = -2147483647
	lp = 0
	f4 = cf
	u7 = b + 700
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lp
	ao = Fn1001(m, f4, u7, u6)
	a = m.M
	Fn975(m, lp)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < u8 {
		goto dJ
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = u9
	if u9 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dJ:
	va = 0
	QA = m.G5
	if ao != 0 {
		goto kS
	}
	zy = QA
	zz = u1
	zA = 0
kT:
	oV = c
	oW = l
	oX = L
	oY = c
	oZ = zy
	o0 = zz
	o1 = 0
	o2 = va
	o3 = zA
	goto bl
kQ:
	ln = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	u2 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < u2 {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = u2 + 1
kU:
	u3 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < u3 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = u3 + 1
kV:
	u4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < u4 {
		goto dK
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = u5
	if u5 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
dK:
	u6 = 2
	lp = lo
	f4 = ln
	u7 = b + 696
	goto kR
kS:
	vb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	QB = m.G16
	if vb == QB {
		goto kW
	}
	QC = m.G22
	if vb != QC {
		goto kX
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if vc != 2 {
		f5 = vc
		goto dL
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	im = *(*int32)(unsafe.Add(a, uint32(vd)))
	ve = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ve {
		vf = vd
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = ve + 1
	QD = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	vf = QD
kY:
	lq = *(*int32)(unsafe.Add(a, uint32(vf)+4))
	vg = *(*int32)(unsafe.Add(a, uint32(lq)))
	if vg <= 1073741823 {
		vn = vg
		lt = lq
		vo = im
		goto dM
	}
	f6 = lq
	f7 = im
dN:
	vp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vp {
		z = f6
		o = f7
		goto S
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vq
	if vq == 0 {
		vx = f6
		vy = ao
		vz = f7
		goto dO
	}
	z = f6
	o = f7
S:
	QT = m.G5
	vA = *(*int32)(unsafe.Add(a, uint32(QT)))
	if 1073741823 < vA {
		goto dP
	}
	QU = m.G5
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(QU))) = vB
	if vB != 0 {
		goto dP
	}
	QV = m.G5
	m.Env.X_Py_Dealloc(m, QV)
	a = m.M
dP:
	QW = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[32])))
	QX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	vD = *(*int32)(unsafe.Add(a, uint32(QX)+72))
	if vD == 0 {
		goto kZ
	}
	QY = m.T0[vD].(func(*base.Module, int32, int32) int32)(m, o, vC)
	a = m.M
	p = QY
k0:
	if p != 0 {
		goto k1
	}
	zy = z
	zz = 2539
	zA = o
	goto kT
a3:
	dT = 0
	ay = b
	az = c
	aA = l
	aB = dT
	aC = mk
	aD = ao
	aE = L
	aF = dT
	aG = ml
	aH = dT
	aI = dT
	aJ = dT
	aK = dT
	aL = dT
	aM = c
	aN = mm
	goto c
dQ:
	zt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < zt {
		goto dR
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = zu
	if zu != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dR:
	Tz = m.G5
	mj = 0
	zv = 2538
	TA = Fn1263(m)
	a = m.M
	if TA == mj {
		goto k2
	}
	iI = 0
	aR = b
	aS = c
	aT = l
	aU = zv
	aV = L
	aW = cg
	aX = mj
	aY = iI
	aZ = iI
	a0 = iI
	a1 = iI
	a2 = c
	a3 = Tz
	goto d
dO:
	m.Env.X_Py_Dealloc(m, vy)
	a = m.M
	z = vx
	o = vz
	goto S
k3:
	vs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vs {
		goto dS
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vt
	if vt != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dS:
	QP = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(QP)+112))
	cg = m.T0[lu].(func(*base.Module, int32) int32)(m, a8)
	a = m.M
	if cg != 0 {
		goto k4
	}
	zs = 0
	goto dQ
dT:
	mk = 2538
	ml = 0
	mm = vr
	goto a3
kX:
	QO = m.G5
	a8 = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if a8 != 0 {
		goto k3
	}
	vr = QO
	goto dT
dM:
	*(*int32)(unsafe.Add(a, uint32(lt))) = vn + 1
	f6 = lt
	f7 = vo
	goto dN
k5:
	in = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	vl = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < vl {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = vl + 1
k6:
	ls = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	vm = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741824 <= vm {
		f6 = ls
		f7 = in
		goto dN
	}
	vn = vm
	lt = ls
	vo = in
	goto dM
dL:
	if f5 < 3 {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 2
	QE = m.G1
	QF = m.G39
	QG = *(*int32)(unsafe.Add(a, uint32(QF)))
	QH = m.Env.PyErr_Format(m, QG, QE+98481, b+480)
	a = m.M
	QI = m.G5
	vr = QI
	goto dT
kW:
	vh = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if vh == 2 {
		goto k5
	}
	f5 = vh
	goto dL
k7:
	lr = 0
	QJ = m.G5
	vi = 2538
	if f5 < lr {
		mk = vi
		ml = lr
		mm = QJ
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f5
	vj = m.G1
	if f5 == 1 {
		goto k8
	}
	vk = 26280
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = vj + vk
	QK = m.G39
	QL = *(*int32)(unsafe.Add(a, uint32(QK)))
	QM = m.Env.PyErr_Format(m, QL, vj+49410, b+496)
	a = m.M
	QN = m.G5
	mk = vi
	ml = lr
	mm = QN
	goto a3
k8:
	vk = 99017
	goto k9
k4:
	f8 = m.T0[lu].(func(*base.Module, int32) int32)(m, a8)
	a = m.M
	if f8 == 0 {
		zs = 1
		goto dQ
	}
	vu = 0
	QQ = m.T0[lu].(func(*base.Module, int32) int32)(m, a8)
	a = m.M
	QR = Fn1266(m, QQ, 2)
	a = m.M
	QS = m.G5
	if !(vu <= QR) {
		f9 = 0
		cK = l
		bw = a8
		cL = f9
		cM = 2538
		cN = L
		cO = cg
		cP = f8
		cQ = f9
		cR = f9
		cS = f9
		cT = f9
		cU = vu
		cV = c
		cW = QS
		goto f
	}
	vv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < vv {
		z = f8
		o = cg
		goto S
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = vw
	if vw != 0 {
		z = f8
		o = cg
		goto S
	}
	vx = f8
	vy = a8
	vz = cg
	goto dO
kZ:
	QZ = m.Env.PyObject_GetAttr(m, o, vC)
	a = m.M
	p = QZ
	goto k0
k1:
	Q0 = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[17])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(Q1)+72))
	if vF == 0 {
		goto la
	}
	Q2 = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, c, vE)
	a = m.M
	dL = Q2
lb:
	if dL != 0 {
		goto lc
	}
	mh = 2541
	mi = va
dU:
	oV = c
	oW = l
	oX = L
	oY = c
	oZ = z
	o0 = mh
	o1 = p
	o2 = mi
	o3 = o
	goto bl
la:
	Q3 = m.Env.PyObject_GetAttr(m, c, vE)
	a = m.M
	dL = Q3
	goto lb
lc:
	vG = 0
	Q4 = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[18])))
	vH = Fn1270(m, dL, Q5)
	a = m.M
	if vG <= vH {
		goto ld
	}
	iF = 2541
	iG = dL
	iH = vG
a4:
	gt = 0
	ay = b
	az = c
	aA = l
	aB = gt
	aC = iF
	aD = iG
	aE = L
	aF = gt
	aG = iH
	aH = gt
	aI = gt
	aJ = gt
	aK = p
	aL = o
	aM = c
	aN = z
	goto c
dV:
	mh = 2545
	mi = 0
	goto dU
ld:
	vI = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vI {
		goto dW
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vJ
	if vJ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dW:
	if vH == 0 {
		goto le
	}
	Q6 = m.G33
	if p == Q6 {
		goto dX
	}
	Q7 = m.G34
	if p == Q7 {
		goto dX
	}
	Q8 = m.G5
	if p != Q8 {
		goto lf
	}
dX:
	Q9 = m.G33
	wv = base.B2i32(p == Q9)
lg:
	if wv == 0 {
		goto dY
	}
	iw = 0
	ad = Fn1176(m, p, iw, iw)
	a = m.M
	if ad == iw {
		wx = iw
		goto dZ
	}
	RI = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[15])))
	if ad != ww {
		goto lh
	}
	ix = 1
a5:
	wG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < wG {
		goto d0
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = wH
	if wH != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
d0:
	wI = 0
	if ix == wI {
		goto dY
	}
	bc = wI
	bd = L
d1:
	SA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[11])))
	SB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xC = *(*int32)(unsafe.Add(a, uint32(SB)+72))
	if xC == 0 {
		goto li
	}
	SC = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, c, xB)
	a = m.M
	ck = SC
lj:
	if ck != 0 {
		goto lk
	}
	eN = 0
	eO = z
	eP = 2557
	eQ = bc
	eR = bd
s:
	IU = l
	IV = eR
	IW = eN
	IX = c
	IY = eO
	IZ = eP
	I0 = p
	I1 = o
	I2 = eQ
	goto b9
d2:
	zn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < zn {
		goto d3
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = zo
	if zo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
d3:
	Tv = Fn1263(m)
	a = m.M
	if Tv != 0 {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = zm
	zp = m.G1
	if dN != 0 {
		goto lm
	}
	zq = 26280
ln:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zp + zq
	Tw = m.G39
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)))
	Ty = m.Env.PyErr_Format(m, Tx, zp+49410, b+464)
	a = m.M
ll:
	zr = 0
	aR = b
	aS = c
	aT = l
	aU = 2545
	aV = L
	aW = dN
	aX = 0
	aY = zr
	aZ = zr
	a0 = p
	a1 = o
	a2 = c
	a3 = z
	goto d
d4:
	JL = l
	JM = zf
	JN = z
	JO = zg
	JP = zh
	JQ = zi
	JR = zj
	JS = zk
	JT = zl
	JU = bc
	JV = p
	JW = o
	JX = c
	JY = bd
	goto bU
a6:
	ze = 0
	zf = ze
	zg = me
	zh = mf
	zi = mg
	zj = aQ
	zk = ze
	zl = af
	goto d4
d5:
	m.Env.X_Py_Dealloc(m, y9)
	a = m.M
	I = y7
	d = y8
	y = za
	h = p
	g = zb
	i = o
	j = zc
	aq = zd
	goto m
a7:
	dO = l8
	eM = 0
lo:
	if iE != 0 {
		goto lp
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Tc = m.G22
	yt = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if Tb != Tc {
		goto lq
	}
	if yt <= dO {
		goto T
	}
	Td = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(Td+dO<<2)))
	yu = *(*int32)(unsafe.Add(a, uint32(l9)))
	if yu < 1073741824 {
		yw = yu
		mb = l9
		goto d6
	}
	mc = l9
d7:
	yB = dO + 1
	af = mc
lr:
	Fn975(m, eM)
	a = m.M
	Th = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[33])))
	Ti = *(*int32)(unsafe.Add(a, uint32(af)+4))
	yD = *(*int32)(unsafe.Add(a, uint32(Ti)+72))
	if yD == 0 {
		goto ls
	}
	Tj = m.T0[yD].(func(*base.Module, int32, int32) int32)(m, af, yC)
	a = m.M
	dP = Tj
lt:
	if dP != 0 {
		goto lu
	}
	yJ = 2561
	yK = 0
lv:
	yL = 0
	yM = yL
	yN = yJ
	yO = yK
	yP = yL
	yQ = af
lw:
	bQ = b
	bR = c
	bS = l
	bT = yM
	bU = yN
	bV = bd
	bW = yO
	bX = aQ
	bY = yP
	bZ = yQ
	b0 = bc
	b1 = p
	b2 = o
	b3 = c
	b4 = z
	goto e
d8:
	J4 = l
	J5 = yn
	J6 = yo
	J7 = yp
	J8 = yq
	J9 = ys
	Ka = p
	Kb = o
	Kc = c
	Kd = yr
	goto bQ
d9:
	SU = m.G5
	if bH != 0 {
		goto lx
	}
	eN = 0
	eO = SU
	eP = 2568
	eQ = br
	eR = bs
	goto s
ly:
	ST = m.Env.PyObject_GetAttr(m, c, xz)
	a = m.M
	bH = ST
	goto d9
U:
	Sv = m.G5
	xw = *(*int32)(unsafe.Add(a, uint32(Sv)))
	if 1073741823 < xw {
		goto lz
	}
	Sw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Sw))) = xw + 1
lz:
	xx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xx {
		goto ea
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xy
	if xy != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ea:
	Sx = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[11])))
	Sy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(Sy)+72))
	if xA == 0 {
		goto ly
	}
	Sz = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, c, xz)
	a = m.M
	bH = Sz
	goto d9
dY:
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[34])))
	cj = Fn998(m, RX)
	a = m.M
	if cj == 0 {
		goto dV
	}
	RY = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	RZ = m.G32
	if RY == RZ {
		goto lA
	}
	wN = -2147483647
	lN = 0
	gj = cj
	wO = b + 700
lB:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lN
	S = Fn1001(m, gj, wO, wN)
	a = m.M
	Fn975(m, lN)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < wP {
		goto eb
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = wQ
	if wQ != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
eb:
	if S == 0 {
		goto dV
	}
	wR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	R0 = m.G16
	if wR == R0 {
		goto lC
	}
	R1 = m.G22
	if wR != R1 {
		goto lD
	}
	wS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if wS != 2 {
		gk = wS
		goto ec
	}
	wT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(wT)))
	wU = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < wU {
		wV = wT
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = wU + 1
	R2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	wV = R2
lE:
	lO = *(*int32)(unsafe.Add(a, uint32(wV)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(lO)))
	if wW <= 1073741823 {
		w3 = wW
		lR = lO
		w4 = iy
		goto ed
	}
	gl = lO
	gm = iy
ee:
	w5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < w5 {
		aO = gl
		bF = gm
		goto V
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = w6
	if w6 == 0 {
		xc = S
		xd = gl
		xe = gm
		goto ef
	}
	aO = gl
	bF = gm
V:
	xf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < xf {
		goto eg
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = xg
	if xg != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
eg:
	Sd = m.G33
	if aO == Sd {
		goto eh
	}
	Se = m.G34
	if aO == Se {
		goto eh
	}
	Sf = m.G5
	if aO != Sf {
		goto lF
	}
eh:
	Sg = m.G33
	xj = base.B2i32(aO == Sg)
lG:
	if xj == 0 {
		br = aO
		bs = bF
		goto U
	}
	iA = 0
	ae = Fn1176(m, aO, iA, iA)
	a = m.M
	if ae == iA {
		xl = iA
		goto ei
	}
	Sh = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[15])))
	if ae != xk {
		goto lH
	}
	iB = 1
a8:
	xu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xu {
		goto ej
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xv
	if xv != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ej:
	if iB != 0 {
		bc = aO
		bd = bF
		goto d1
	}
	br = aO
	bs = bF
	goto U
lh:
	RJ = m.G5
	if ad != RJ {
		goto lI
	}
	ix = 0
	goto a5
dZ:
	mh = 2542
	mi = wx
	goto dU
le:
	ga = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1272(m, ga, b+684, b+688, b+692)
	a = m.M
	gb = 0
	Ra = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[35])))
	ch = Fn998(m, Rb)
	a = m.M
	if ch == gb {
		ir = gb
		is = gb
		it = gb
		iu = gb
		goto a9
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	Rd = m.G32
	if Rc == Rd {
		goto lJ
	}
	gc = ch
	vQ = b + 700
	lx = 0
	vR = -2147483647
lK:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lx
	ap = Fn1001(m, gc, vQ, vR)
	a = m.M
	Fn975(m, lx)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < vS {
		goto ek
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = vT
	if vT != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
ek:
	ly = 0
	if ap != 0 {
		goto lL
	}
	vU = 0
	lG = ly
	lH = vU
	lI = vU
el:
	ir = 0
	is = lG
	it = lH
	iu = lI
a9:
	Fn975(m, is)
	a = m.M
	Fn975(m, iu)
	a = m.M
	Fn975(m, ir)
	a = m.M
	Fn975(m, it)
	a = m.M
	lJ = 0
	Fn975(m, lJ)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(ga)+88))
	*(*int32)(unsafe.Add(a, uint32(ga)+88)) = lJ
	if iv == lJ {
		goto ba
	}
	wt = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < wt {
		goto ba
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = wu
	if wu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
ba:
	RF = *(*int32)(unsafe.Add(a, uint32(b)+684))
	RG = *(*int32)(unsafe.Add(a, uint32(b)+688))
	RH = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn1268(m, ga, RF, RG, RH)
	a = m.M
	br = 0
	bs = L
	goto U
lf:
	vK = 0
	vL = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if vK <= vL {
		wv = vL
		goto lg
	}
	wx = vK
	goto dZ
lJ:
	lv = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	vM = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < vM {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = vM + 1
lM:
	vN = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < vN {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(lv))) = vN + 1
lN:
	vO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < vO {
		goto em
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = vP
	if vP != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
em:
	gc = lv
	vQ = b + 696
	lx = lw
	vR = 2
	goto lK
lL:
	vV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Re = m.G16
	if vV == Re {
		goto lO
	}
	Rf = m.G22
	if vV != Rf {
		goto lP
	}
	vW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if vW != 2 {
		gd = vW
		goto en
	}
	vX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	io = *(*int32)(unsafe.Add(a, uint32(vX)))
	vY = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < vY {
		vZ = vX
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = vY + 1
	Rg = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	vZ = Rg
lQ:
	lz = *(*int32)(unsafe.Add(a, uint32(vZ)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if v0 <= 1073741823 {
		v6 = v0
		lC = lz
		v7 = io
		goto eo
	}
	ge = lz
	gf = io
ep:
	v8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < v8 {
		ba = ge
		dM = gf
		goto W
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = v9
	if v9 == 0 {
		wf = ap
		wg = ge
		wh = gf
		goto eq
	}
	ba = ge
	dM = gf
W:
	wi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < wi {
		goto er
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = wj
	if wj != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
er:
	Rr = m.G33
	if ba == Rr {
		goto es
	}
	Rs = m.G34
	if ba == Rs {
		goto es
	}
	Rt = m.G5
	if ba != Rt {
		goto lR
	}
es:
	Ru = m.G33
	wm = base.B2i32(ba == Ru)
lS:
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn975(m, Rv)
	a = m.M
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = lE
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Fn975(m, Rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lE
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn975(m, Rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lE
	if wm != 0 {
		br = ba
		bs = dM
		goto U
	}
	bc = ba
	bd = dM
	goto d1
X:
	ws = 0
	ir = ap
	is = iq
	it = ws
	iu = ws
	goto a9
et:
	wo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < wo {
		goto eu
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = wp
	if wp != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eu:
	lF = 0
	RB = Fn1263(m)
	a = m.M
	if RB == lF {
		goto lT
	}
	lG = lF
	lH = 0
	lI = ci
	goto el
eq:
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
	ba = wg
	dM = wh
	goto W
lP:
	a9 = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	if a9 == 0 {
		iq = ly
		goto X
	}
	wa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < wa {
		goto ev
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = wb
	if wb != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ev:
	Ro = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(Ro)+112))
	ci = m.T0[lD].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	if ci != 0 {
		goto lU
	}
	wn = 0
	goto et
eo:
	*(*int32)(unsafe.Add(a, uint32(lC))) = v6 + 1
	ge = lC
	gf = v7
	goto ep
lV:
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	v4 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < v4 {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = v4 + 1
lW:
	lB = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	v5 = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741824 <= v5 {
		ge = lB
		gf = ip
		goto ep
	}
	v6 = v5
	lC = lB
	v7 = ip
	goto eo
en:
	if gd < 3 {
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 2
	Rh = m.G1
	Ri = m.G39
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)))
	Rk = m.Env.PyErr_Format(m, Rj, Rh+98481, b+384)
	a = m.M
	iq = ly
	goto X
lO:
	v1 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if v1 == 2 {
		goto lV
	}
	gd = v1
	goto en
lX:
	lA = 0
	if gd < lA {
		iq = lA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gd
	v2 = m.G1
	if gd == 1 {
		goto lY
	}
	v3 = 26280
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = v2 + v3
	Rl = m.G39
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	Rn = m.Env.PyErr_Format(m, Rm, v2+49410, b+400)
	a = m.M
	iq = lA
	goto X
lY:
	v3 = 99017
	goto lZ
lU:
	gg = m.T0[lD].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	if gg == 0 {
		wn = 1
		goto et
	}
	wc = 0
	Rp = m.T0[lD].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	Rq = Fn1266(m, Rp, 2)
	a = m.M
	if !(wc <= Rq) {
		ir = wc
		is = a9
		it = gg
		iu = ci
		goto a9
	}
	wd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < wd {
		ba = gg
		dM = ci
		goto W
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = we
	if we != 0 {
		ba = gg
		dM = ci
		goto W
	}
	wf = a9
	wg = gg
	wh = ci
	goto eq
l0:
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+688))
	RA = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn1268(m, ga, Ry, Rz, RA)
	a = m.M
	eN = wk
	eO = z
	eP = 2554
	eQ = ba
	eR = dM
	goto s
lR:
	wk = 0
	wl = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if wl < wk {
		goto l0
	}
	wm = wl
	goto lS
lT:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = wn
	wq = m.G1
	if ci != 0 {
		goto l1
	}
	wr = 26280
l2:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = wq + wr
	RC = m.G39
	RD = *(*int32)(unsafe.Add(a, uint32(RC)))
	RE = m.Env.PyErr_Format(m, RD, wq+49410, b+416)
	a = m.M
	lG = lF
	lH = 0
	lI = ci
	goto el
l1:
	wr = 99017
	goto l2
lI:
	RK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	RL = m.G15
	if RK != RL {
		goto l3
	}
	RM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if RM != 1 {
		goto l4
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	lK = gh & 32
	wy = int32(uint32(gh)>>2) & 7
	if wy == 1 {
		goto l5
	}
	if wy != 2 {
		goto l6
	}
	if lK == 0 {
		goto l7
	}
	if gh&64 != 0 {
		goto l8
	}
	wz = 28
l9:
	RN = int32(*(*uint16)(unsafe.Add(a, uint32(ad+wz))))
	gi = RN
Y:
	if gi == 39 {
		wD = 2
		goto ma
	}
l4:
	wD = 3
ma:
	ix = base.B2i32(2 == wD)
	goto a5
l3:
	wE = 0
	RV = m.Env.PyObject_RichCompare(m, ad, ww, int32(2))
	a = m.M
	wF = Fn1191(m, RV)
	a = m.M
	if wE <= wF {
		ix = wF
		goto a5
	}
	zM = l
	zN = 2542
	zO = ad
	zP = L
	zQ = wE
	zR = p
	zS = o
	zT = c
	zU = z
	goto cR
l6:
	if lK == 0 {
		goto mb
	}
	if gh&64 != 0 {
		goto mc
	}
	wB = 28
md:
	wC = ad + wB
me:
	RU = *(*int32)(unsafe.Add(a, uint32(wC)))
	gi = RU
	goto Y
l7:
	RR = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	RS = int32(*(*uint16)(unsafe.Add(a, uint32(RR))))
	gi = RS
	goto Y
l5:
	if lK == 0 {
		goto mf
	}
	if gh&64 != 0 {
		goto mg
	}
	wA = 28
mh:
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(ad+wA))))
	gi = RO
	goto Y
l8:
	wz = 20
	goto l9
mf:
	RP = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(RP))))
	gi = RQ
	goto Y
mg:
	wA = 20
	goto mh
mb:
	RT = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	wC = RT
	goto me
mc:
	wB = 20
	goto md
lA:
	lL = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	wJ = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < wJ {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(lM))) = wJ + 1
mi:
	wK = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < wK {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = wK + 1
mj:
	wL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < wL {
		goto ew
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = wM
	if wM != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ew:
	wN = 2
	lN = lM
	gj = lL
	wO = b + 696
	goto lB
ef:
	m.Env.X_Py_Dealloc(m, xc)
	a = m.M
	aO = xd
	bF = xe
	goto V
mk:
	w7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < w7 {
		goto ex
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = w8
	if w8 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ex:
	Sa = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(Sa)+112))
	dN = m.T0[lS].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	if dN != 0 {
		goto ml
	}
	zm = 0
	goto d2
ey:
	iF = 2545
	iG = S
	iH = 0
	goto a4
lD:
	bb = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if bb != 0 {
		goto mk
	}
	goto ey
ed:
	*(*int32)(unsafe.Add(a, uint32(lR))) = w3 + 1
	gl = lR
	gm = w4
	goto ee
mm:
	iz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	w1 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < w1 {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = w1 + 1
mn:
	lQ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	w2 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741824 <= w2 {
		gl = lQ
		gm = iz
		goto ee
	}
	w3 = w2
	lR = lQ
	w4 = iz
	goto ed
ec:
	if gk < 3 {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 2
	R3 = m.G1
	R4 = m.G39
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)))
	R6 = m.Env.PyErr_Format(m, R5, R3+98481, b+432)
	a = m.M
	goto ey
lC:
	wX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if wX == 2 {
		goto mm
	}
	gk = wX
	goto ec
mo:
	lP = 0
	wY = 2545
	if gk < lP {
		iF = wY
		iG = S
		iH = lP
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gk
	wZ = m.G1
	if gk == 1 {
		goto mp
	}
	w0 = 26280
mq:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = wZ + w0
	R7 = m.G39
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)))
	R9 = m.Env.PyErr_Format(m, R8, wZ+49410, b+448)
	a = m.M
	iF = wY
	iG = S
	iH = lP
	goto a4
mp:
	w0 = 99017
	goto mq
ml:
	gn = m.T0[lS].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	if gn == 0 {
		zm = 1
		goto d2
	}
	w9 = 0
	Sb = m.T0[lS].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	Sc = Fn1266(m, Sb, 2)
	a = m.M
	if !(w9 <= Sc) {
		lT = 0
		cK = l
		bw = bb
		cL = lT
		cM = 2545
		cN = L
		cO = dN
		cP = gn
		cQ = lT
		cR = lT
		cS = w9
		cT = p
		cU = o
		cV = c
		cW = z
		goto f
	}
	xa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < xa {
		aO = gn
		bF = dN
		goto V
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = xb
	if xb != 0 {
		aO = gn
		bF = dN
		goto V
	}
	xc = bb
	xd = gn
	xe = dN
	goto ef
lH:
	Si = m.G5
	if ae != Si {
		goto mr
	}
	iB = 0
	goto a8
ei:
	eN = xl
	eO = z
	eP = 2546
	eQ = aO
	eR = bF
	goto s
lF:
	xh = 0
	xi = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if xi < xh {
		xl = xh
		goto ei
	}
	xj = xi
	goto lG
mr:
	Sj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Sk = m.G15
	if Sj != Sk {
		goto ms
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if Sl != 1 {
		goto mt
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	lU = gp & 32
	xm = int32(uint32(gp)>>2) & 7
	if xm == 1 {
		goto mu
	}
	if xm != 2 {
		goto mv
	}
	if lU == 0 {
		goto mw
	}
	if gp&64 != 0 {
		goto mx
	}
	xn = 28
my:
	Sm = int32(*(*uint16)(unsafe.Add(a, uint32(ae+xn))))
	gq = Sm
Z:
	if gq == 39 {
		xr = 2
		goto mz
	}
mt:
	xr = 3
mz:
	iB = base.B2i32(2 == xr)
	goto a8
ms:
	xs = 0
	Su = m.Env.PyObject_RichCompare(m, ae, xk, int32(2))
	a = m.M
	xt = Fn1191(m, Su)
	a = m.M
	if xs <= xt {
		iB = xt
		goto a8
	}
	oo = l
	op = 2546
	oq = ae
	or = bF
	os = xs
	ot = aO
	ou = p
	ov = o
	ow = c
	ox = z
	goto aC
mv:
	if lU == 0 {
		goto mA
	}
	if gp&64 != 0 {
		goto mB
	}
	xp = 28
mC:
	xq = ae + xp
mD:
	St = *(*int32)(unsafe.Add(a, uint32(xq)))
	gq = St
	goto Z
mw:
	Sq = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	Sr = int32(*(*uint16)(unsafe.Add(a, uint32(Sq))))
	gq = Sr
	goto Z
mu:
	if lU == 0 {
		goto mE
	}
	if gp&64 != 0 {
		goto mF
	}
	xo = 28
mG:
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(ae+xo))))
	gq = Sn
	goto Z
mx:
	xn = 20
	goto my
mE:
	So = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(So))))
	gq = Sp
	goto Z
mF:
	xo = 20
	goto mG
mA:
	Ss = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	xq = Ss
	goto mD
mB:
	xp = 20
	goto mC
li:
	SD = m.Env.PyObject_GetAttr(m, c, xB)
	a = m.M
	ck = SD
	goto lj
lk:
	SE = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[10])))
	cl = Fn998(m, SF)
	a = m.M
	if cl != 0 {
		goto mH
	}
	xD = 0
	lY = 2557
	lZ = xD
	l1 = xD
ez:
	l2 = 0
	zf = l2
	zg = lY
	zh = ck
	zi = lZ
	zj = l1
	zk = l2
	zl = l2
	goto d4
mI:
	xS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < xS {
		goto eA
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = xT
	if xT != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eA:
	xU = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < xU {
		goto eB
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xV
	if xV != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
eB:
	xW = 0
	SP = Fn1254(m, c, o)
	a = m.M
	if SP != -1 {
		goto mJ
	}
	eN = xW
	eO = z
	eP = 2559
	eQ = bc
	eR = bd
	goto s
mH:
	SG = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[12])))
	SH = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	xF = *(*int32)(unsafe.Add(a, uint32(SH)+72))
	if xF == 0 {
		goto mK
	}
	SI = m.T0[xF].(func(*base.Module, int32, int32) int32)(m, cl, xE)
	a = m.M
	bG = SI
mL:
	if bG != 0 {
		goto mM
	}
	KJ = l
	KK = cl
	KL = 2557
	KM = bd
	KN = ck
	KO = 0
	KP = bc
	KQ = p
	KR = o
	KS = c
	KT = z
	goto bG
mK:
	SJ = m.Env.PyObject_GetAttr(m, cl, xE)
	a = m.M
	bG = SJ
	goto mL
mM:
	xG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < xG {
		goto eC
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = xH
	if xH != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eC:
	SK = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	SL = m.G32
	if SK == SL {
		goto mN
	}
	xM = -2147483647
	gr = bG
	lX = 0
	xN = b + 700
mO:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lX
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = SN
	eK = Fn1001(m, gr, xN, xM)
	a = m.M
	Fn975(m, lX)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < xO {
		goto eD
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = xP
	if xP != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
eD:
	xQ = 2557
	xR = 0
	if eK != 0 {
		goto mP
	}
	lY = xQ
	lZ = xR
	l1 = 0
	goto ez
mN:
	lV = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	xI = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < xI {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(lW))) = xI + 1
mQ:
	xJ = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < xJ {
		goto mR
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = xJ + 1
mR:
	xK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < xK {
		goto eE
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = xL
	if xL != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eE:
	xM = 2
	gr = lV
	lX = lW
	xN = b + 696
	goto mO
mP:
	SO = Fn1254(m, ck, eK)
	a = m.M
	if SO != -1 {
		goto mI
	}
	lY = xQ
	lZ = xR
	l1 = eK
	goto ez
mJ:
	xX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	SQ = m.G22
	if xX == SQ {
		goto mS
	}
	SR = m.G16
	if xX != SR {
		goto mT
	}
mS:
	xY = 0
	xZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < xZ {
		l8 = xY
		aQ = o
		iE = xY
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = xZ + 1
	x0 = 0
	l8 = x0
	aQ = o
	iE = x0
	goto a7
mT:
	iC = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if iC == 0 {
		eN = xW
		eO = z
		eP = 2560
		eQ = bc
		eR = bd
		goto s
	}
	SS = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(SS)+112))
	if x1 != 0 {
		l8 = -1
		aQ = iC
		iE = x1
		goto a7
	}
	yn = 2560
	yo = bd
	yp = iC
	yq = 0
	yr = z
	ys = bc
	goto d8
lx:
	SV = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[10])))
	x2 = 2568
	l3 = 0
	SX = m.G5
	cm = Fn998(m, SW)
	a = m.M
	if cm == l3 {
		yl = l3
		ym = SX
		goto eF
	}
	SY = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[12])))
	SZ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	x4 = *(*int32)(unsafe.Add(a, uint32(SZ)+72))
	if x4 == 0 {
		goto mU
	}
	S0 = m.T0[x4].(func(*base.Module, int32, int32) int32)(m, cm, x3)
	a = m.M
	bI = S0
mV:
	S2 = m.G5
	if bI != 0 {
		goto mW
	}
	x5 = 0
	cX = b
	cY = c
	cZ = l
	c0 = x5
	c1 = x2
	c2 = bs
	c3 = cm
	c4 = bH
	c5 = x5
	c6 = l3
	c7 = br
	c8 = p
	c9 = o
	da = c
	db = S2
	goto j
eF:
	yn = x2
	yo = bs
	yp = bH
	yq = yl
	yr = ym
	ys = br
	goto d8
mU:
	S1 = m.Env.PyObject_GetAttr(m, cm, x3)
	a = m.M
	bI = S1
	goto mV
mW:
	x6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < x6 {
		goto eG
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = x7
	if x7 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
eG:
	S3 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	S4 = m.G32
	if S3 == S4 {
		goto mX
	}
	yc = -2147483647
	l6 = 0
	gs = bI
	yd = b + 700
mY:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = l6
	S5 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = S6
	eL = Fn1001(m, gs, yd, yc)
	a = m.M
	Fn975(m, l6)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < ye {
		goto eH
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = yf
	if yf != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
eH:
	S7 = m.G5
	if eL != 0 {
		goto mZ
	}
	yl = 0
	ym = S7
	goto eF
mX:
	l4 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	x8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < x8 {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = x8 + 1
m0:
	x9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < x9 {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = x9 + 1
m1:
	ya = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ya {
		goto eI
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yb
	if yb != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eI:
	yc = 2
	l6 = l5
	gs = l4
	yd = b + 696
	goto mY
mZ:
	S8 = Fn1254(m, bH, eL)
	a = m.M
	S9 = m.G5
	if S8 == -1 {
		iD = 0
		ay = b
		az = c
		aA = l
		aB = iD
		aC = 2568
		aD = eL
		aE = bs
		aF = iD
		aG = bH
		aH = iD
		aI = iD
		aJ = br
		aK = p
		aL = o
		aM = c
		aN = S9
		goto c
	}
	yg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yg {
		goto eJ
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yh
	if yh != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eJ:
	yi = *(*int32)(unsafe.Add(a, uint32(eL)))
	Ta = m.G5
	if !(yi <= 1073741823) {
		I = l
		d = Ta
		y = 0
		h = p
		g = c
		i = o
		j = br
		aq = bs
		goto m
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = yj
	yk = m.G5
	l7 = 0
	if yj == l7 {
		y7 = l
		y8 = yk
		y9 = eL
		za = l7
		zb = c
		zc = br
		zd = bs
		goto d5
	}
	I = l
	d = yk
	y = l7
	h = p
	g = c
	i = o
	j = br
	aq = bs
	goto m
t:
	y4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y4 {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y4 + 1
m2:
	y5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if y5 <= 1073741823 {
		goto m3
	}
	I = p
	d = z
	y = dR
	h = p
	g = dS
	i = o
	j = bc
	aq = bd
	goto m
eK:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	dR = y2
	dS = y3
	goto t
m4:
	yR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+56))
	if yS == 0 {
		goto m5
	}
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+8))
	if yT != 0 {
		goto m6
	}
m5:
	Tn = *(*int32)(unsafe.Add(a, uint32(yR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = Tn
	To = m.G1
	Tp = m.G26
	Tq = *(*int32)(unsafe.Add(a, uint32(Tp)))
	Tr = m.Env.PyErr_Format(m, Tq, To+9702, b+368)
	a = m.M
	me = 2562
	mf = dQ
	mg = 0
	goto a6
m7:
	yI = 0
	dQ = m.Env.PyList_New(m, yI)
	a = m.M
	if dQ != 0 {
		goto m4
	}
	yJ = 2562
	yK = yI
	goto lv
T:
	yz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if yz <= 1073741823 {
		goto m8
	}
	dR = eM
	dS = c
	goto t
lp:
	yx = m.T0[iE].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	if yx != 0 {
		yB = dO
		af = yx
		goto lr
	}
	yy = m.Env.PyErr_Occurred(m)
	a = m.M
	if yy == 0 {
		goto T
	}
	Te = m.G37
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)))
	Tg = Fn1033(m, yy, Tf)
	a = m.M
	if Tg != 0 {
		goto m9
	}
	md = 0
	yM = md
	yN = 2560
	yO = md
	yP = md
	yQ = eM
	goto lw
d6:
	*(*int32)(unsafe.Add(a, uint32(mb))) = yw + 1
	mc = mb
	goto d7
lq:
	if yt <= dO {
		goto T
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aQ+16+dO<<2)))
	yv = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < yv {
		mc = ma
		goto d7
	}
	yw = yv
	mb = ma
	goto d6
m9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
m8:
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = yA
	if yA != 0 {
		dR = eM
		dS = c
		goto t
	}
	y2 = eM
	y3 = c
	goto eK
ls:
	Tk = m.Env.PyObject_GetAttr(m, af, yC)
	a = m.M
	dP = Tk
	goto lt
lu:
	yE = 0
	Tl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[38])))
	yF = Fn1190(m, dP, Tm)
	a = m.M
	if !(yE <= yF) {
		me = 2561
		mf = dP
		mg = yE
		goto a6
	}
	yG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < yG {
		goto eL
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = yH
	if yH != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eL:
	if yF == 0 {
		dO = yB
		eM = af
		goto lo
	}
	goto m7
m6:
	yU = 0
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[39])))
	Tu = m.T0[yT].(func(*base.Module, int32, int32, int32) int32)(m, af, Tt, dQ)
	a = m.M
	if !(yU <= Tu) {
		me = 2562
		mf = dQ
		mg = yU
		goto a6
	}
	yV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < yV {
		goto eM
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = yW
	if yW != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eM:
	yX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < yX {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = yX + 1
na:
	yY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < yY {
		goto eN
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = yZ
	if yZ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eN:
	y0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if !(y0 <= 1073741823) {
		dR = af
		dS = af
		goto t
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y1
	if y1 != 0 {
		dR = af
		dS = af
		goto t
	}
	y2 = af
	y3 = af
	goto eK
m3:
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y6
	if y6 == 0 {
		y7 = p
		y8 = z
		y9 = l
		za = dR
		zb = dS
		zc = bc
		zd = bd
		goto d5
	}
	I = p
	d = z
	y = dR
	h = p
	g = dS
	i = o
	j = bc
	aq = bd
	goto m
lm:
	zq = 99017
	goto ln
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = zs
	zw = m.G1
	if cg != 0 {
		goto nb
	}
	zx = 26280
nc:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = zw + zx
	TB = m.G39
	TC = *(*int32)(unsafe.Add(a, uint32(TB)))
	TD = m.Env.PyErr_Format(m, TC, zw+49410, b+512)
	a = m.M
	TE = m.G5
	iJ = 0
	aR = b
	aS = c
	aT = l
	aU = zv
	aV = L
	aW = cg
	aX = mj
	aY = iJ
	aZ = iJ
	a0 = iJ
	a1 = iJ
	a2 = c
	a3 = TE
	goto d
nb:
	zx = 99017
	goto nc
cM:
	f = AS
	e = AR
	goto aW
cN:
	m.Env.X_Py_Dealloc(m, AQ)
	a = m.M
	AR = AO
	AS = AP
	goto cM
cJ:
	T1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[5])))
	cn = Fn998(m, T2)
	a = m.M
	if cn == 0 {
		goto bX
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	T4 = m.G32
	if T3 == T4 {
		goto nd
	}
	Ai = -2147483647
	mt = 0
	gw = cn
	Aj = b + 700
ne:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mt
	ar = Fn1001(m, gw, Aj, Ai)
	a = m.M
	Fn975(m, mt)
	a = m.M
	Ak = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < Ak {
		goto eO
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = Al
	if Al != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
eO:
	if ar == 0 {
		goto bX
	}
	Am = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	T5 = m.G16
	if Am == T5 {
		goto nf
	}
	T6 = m.G22
	if Am != T6 {
		goto ng
	}
	An = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if An != 2 {
		gx = An
		goto eP
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Ap = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < Ap {
		Aq = Ao
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = Ap + 1
	T7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Aq = T7
nh:
	mu = *(*int32)(unsafe.Add(a, uint32(Aq)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(mu)))
	if Ar <= 1073741823 {
		Ay = iM
		Az = Ar
		mx = mu
		goto eQ
	}
	gy = iM
	gz = mu
eR:
	AA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < AA {
		dV = gy
		dW = gz
		goto aa
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = AB
	if AB == 0 {
		AH = gy
		AI = ar
		AJ = gz
		goto eS
	}
	dV = gy
	dW = gz
aa:
	AK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < AK {
		goto eT
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = AL
	if AL != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
eT:
	AM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < AM {
		f = dV
		e = dW
		goto aW
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = AN
	if AN != 0 {
		f = dV
		e = dW
		goto aW
	}
	AO = dW
	AP = dV
	AQ = I
	goto cN
it:
	TK = m.G5
	if ag != TK {
		goto ni
	}
	iL = 0
	goto aV
cK:
	JJ = zZ
	JK = 2571
	goto bV
ir:
	zV = 0
	zW = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if zW < zV {
		zZ = zV
		goto cK
	}
	zX = zW
	goto is
ni:
	TL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	TM = m.G15
	if TL != TM {
		goto nj
	}
	TN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if TN != 1 {
		goto nk
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	mq = gu & 32
	z0 = int32(uint32(gu)>>2) & 7
	if z0 == 1 {
		goto nl
	}
	if z0 != 2 {
		goto nm
	}
	if mq == 0 {
		goto nn
	}
	if gu&64 != 0 {
		goto no
	}
	z1 = 28
np:
	TO = int32(*(*uint16)(unsafe.Add(a, uint32(ag+z1))))
	gv = TO
ab:
	if gv == 39 {
		z5 = 2
		goto nq
	}
nk:
	z5 = 3
nq:
	iL = base.B2i32(2 == z5)
	goto aV
nj:
	z6 = 0
	TW = m.Env.PyObject_RichCompare(m, ag, zY, int32(2))
	a = m.M
	z7 = Fn1191(m, TW)
	a = m.M
	if z6 <= z7 {
		iL = z7
		goto aV
	}
	JE = I
	JF = z6
	JG = 2571
	JH = ag
	JI = aq
	goto bW
nm:
	if mq == 0 {
		goto nr
	}
	if gu&64 != 0 {
		goto ns
	}
	z3 = 28
nt:
	z4 = ag + z3
nu:
	TV = *(*int32)(unsafe.Add(a, uint32(z4)))
	gv = TV
	goto ab
nn:
	TS = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	TT = int32(*(*uint16)(unsafe.Add(a, uint32(TS))))
	gv = TT
	goto ab
nl:
	if mq == 0 {
		goto nv
	}
	if gu&64 != 0 {
		goto nw
	}
	z2 = 28
nx:
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(ag+z2))))
	gv = TP
	goto ab
no:
	z1 = 20
	goto np
nv:
	TQ = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	TR = int32(*(*uint8)(unsafe.Add(a, uint32(TQ))))
	gv = TR
	goto ab
nw:
	z2 = 20
	goto nx
nr:
	TU = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	z4 = TU
	goto nu
ns:
	z3 = 20
	goto nt
nd:
	mr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	Ae = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Ae {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = Ae + 1
ny:
	Af = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < Af {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(mr))) = Af + 1
nz:
	Ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Ag {
		goto eU
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Ah
	if Ah != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eU:
	Ai = 2
	mt = ms
	gw = mr
	Aj = b + 696
	goto ne
eS:
	m.Env.X_Py_Dealloc(m, AI)
	a = m.M
	dV = AH
	dW = AJ
	goto aa
nA:
	AC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < AC {
		goto eV
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = AD
	if AD != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
eV:
	Uf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	my = *(*int32)(unsafe.Add(a, uint32(Uf)+112))
	dU = m.T0[my].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	if dU != 0 {
		goto nB
	}
	Jy = 0
	goto bY
eW:
	n1 = 2574
	n2 = 0
	goto aH
ng:
	be = m.Env.PyObject_GetIter(m, ar)
	a = m.M
	if be != 0 {
		goto nA
	}
	goto eW
eQ:
	*(*int32)(unsafe.Add(a, uint32(mx))) = Az + 1
	gy = Ay
	gz = mx
	goto eR
nC:
	iN = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	Aw = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < Aw {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = Aw + 1
nD:
	mw = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	Ax = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741824 <= Ax {
		gy = iN
		gz = mw
		goto eR
	}
	Ay = iN
	Az = Ax
	mx = mw
	goto eQ
eP:
	if gx < 3 {
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 2
	T8 = m.G1
	T9 = m.G39
	Ua = *(*int32)(unsafe.Add(a, uint32(T9)))
	Ub = m.Env.PyErr_Format(m, Ua, T8+98481, b+320)
	a = m.M
	goto eW
nf:
	As = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if As == 2 {
		goto nC
	}
	gx = As
	goto eP
nE:
	mv = 0
	At = 2574
	if gx < mv {
		n1 = At
		n2 = mv
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gx
	Au = m.G1
	if gx == 1 {
		goto nF
	}
	Av = 26280
nG:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Au + Av
	Uc = m.G39
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)))
	Ue = m.Env.PyErr_Format(m, Ud, Au+49410, b+336)
	a = m.M
	n1 = At
	n2 = mv
	goto aH
nF:
	Av = 99017
	goto nG
nB:
	gA = m.T0[my].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	if gA == 0 {
		Jy = 1
		goto bY
	}
	AE = 0
	Ug = m.T0[my].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	Uh = Fn1266(m, Ug, 2)
	a = m.M
	if !(AE <= Uh) {
		cK = I
		bw = dU
		cL = be
		cM = 2574
		cN = aq
		cO = 0
		cP = gA
		cQ = AE
		cR = y
		cS = j
		cT = h
		cU = i
		cV = g
		cW = d
		goto f
	}
	AF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < AF {
		dV = dU
		dW = gA
		goto aa
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = AG
	if AG != 0 {
		dV = dU
		dW = gA
		goto aa
	}
	AH = dU
	AI = be
	AJ = gA
	goto eS
iv:
	Ul = m.Env.PyObject_GetAttr(m, c, AT)
	a = m.M
	bl = Ul
	goto iw
ix:
	AW = 0
	AX = m.Env.PyObject_IsTrue(m, bl)
	a = m.M
	if AW <= AX {
		AY = AX
		goto iy
	}
	Jv = AW
	Jw = 2575
	Jx = bl
	goto b0
ac:
	U8 = m.G33
	if e == U8 {
		goto eX
	}
	U9 = m.G34
	if e == U9 {
		goto eX
	}
	Va = m.G5
	if e != Va {
		goto nH
	}
eX:
	Vb = m.G33
	BK = base.B2i32(e == Vb)
nI:
	if BK != 0 {
		goto hl
	}
	Vc = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[11])))
	Vd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BM = *(*int32)(unsafe.Add(a, uint32(Vd)+72))
	if BM == 0 {
		goto nJ
	}
	Ve = m.T0[BM].(func(*base.Module, int32, int32) int32)(m, c, BL)
	a = m.M
	bK = Ve
nK:
	if bK != 0 {
		goto nL
	}
	hp = e
	hq = 2587
	goto o
cQ:
	Uw = m.G5
	Ux = m.G34
	Uy = m.G33
	A7 = base.B2i32(e == Uy) | (base.B2i32(e == Ux) | base.B2i32(e == Uw))
	if A7 != 1 {
		goto nM
	}
	Uz = m.G33
	Ba = base.B2i32(e == Uz)
nN:
	if Ba == 0 {
		goto nO
	}
	iO = 0
	ah = Fn1176(m, e, iO, iO)
	a = m.M
	if ah == iO {
		Bc = iO
		goto eY
	}
	UA = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[15])))
	if ah != Bb {
		goto nP
	}
	iP = 0
bb:
	Bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Bl {
		goto eZ
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Bm
	if Bm != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eZ:
	if iP == 0 {
		goto nQ
	}
nO:
	UO = Fn1254(m, g, f)
	a = m.M
	if UO != -1 {
		goto nR
	}
	hp = e
	hq = 2577
	goto o
iz:
	Ut = m.Env.PyObject_GetAttr(m, c, A1)
	a = m.M
	dX = Ut
	goto iA
iB:
	A5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < A5 {
		goto e0
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = A6
	if A6 != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
e0:
	if A4 == 0 {
		goto ac
	}
	goto cQ
nQ:
	UT = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[11])))
	UU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(UU)+72))
	if Bq == 0 {
		goto nS
	}
	UV = m.T0[Bq].(func(*base.Module, int32, int32) int32)(m, c, Bp)
	a = m.M
	bt = UV
nT:
	if bt != 0 {
		goto nU
	}
	cF = 0
	cG = e
	cH = f
	cI = d
	cJ = 2582
	goto g
nP:
	UB = m.G5
	if ah != UB {
		goto nV
	}
	iP = 1
	goto bb
eY:
	cF = Bc
	cG = e
	cH = f
	cI = d
	cJ = 2576
	goto g
nM:
	A8 = 0
	A9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if A9 < A8 {
		Bc = A8
		goto eY
	}
	Ba = A9
	goto nN
nV:
	UC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	UD = m.G15
	if UC != UD {
		goto nW
	}
	UE = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if UE != 1 {
		goto nX
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	mz = gB & 32
	Bd = int32(uint32(gB)>>2) & 7
	if Bd == 1 {
		goto nY
	}
	if Bd != 2 {
		goto nZ
	}
	if mz == 0 {
		goto n0
	}
	if gB&64 != 0 {
		goto n1
	}
	Be = 28
n2:
	UF = int32(*(*uint16)(unsafe.Add(a, uint32(ah+Be))))
	gC = UF
ad:
	if gC == 39 {
		Bi = 2
		goto n3
	}
nX:
	Bi = 3
n3:
	iP = base.B2i32(3 == Bi)
	goto bb
nW:
	Bj = 0
	UN = m.Env.PyObject_RichCompare(m, ah, Bb, int32(3))
	a = m.M
	Bk = Fn1191(m, UN)
	a = m.M
	if Bj <= Bk {
		iP = Bk
		goto bb
	}
	Jv = Bj
	Jw = 2576
	Jx = ah
	goto b0
nZ:
	if mz == 0 {
		goto n4
	}
	if gB&64 != 0 {
		goto n5
	}
	Bg = 28
n6:
	Bh = ah + Bg
n7:
	UM = *(*int32)(unsafe.Add(a, uint32(Bh)))
	gC = UM
	goto ad
n0:
	UJ = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	UK = int32(*(*uint16)(unsafe.Add(a, uint32(UJ))))
	gC = UK
	goto ad
nY:
	if mz == 0 {
		goto n8
	}
	if gB&64 != 0 {
		goto n9
	}
	Bf = 28
oa:
	UG = int32(*(*uint8)(unsafe.Add(a, uint32(ah+Bf))))
	gC = UG
	goto ad
n1:
	Be = 20
	goto n2
n8:
	UH = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(UH))))
	gC = UI
	goto ad
n9:
	Bf = 20
	goto oa
n4:
	UL = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	Bh = UL
	goto n7
n5:
	Bg = 20
	goto n6
nR:
	UP = m.G5
	if d == UP {
		ea = e
		goto C
	}
	UQ = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[40])))
	if UR == 0 {
		goto b1
	}
	if A7 != 0 {
		US = m.G33
		Jn = base.B2i32(e == US)
		goto b2
	}
	Bn = 0
	Bo = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if Bn <= Bo {
		Jn = Bo
		goto b2
	}
	nP = Bn
	nQ = 2579
	goto aK
nS:
	UW = m.Env.PyObject_GetAttr(m, c, Bp)
	a = m.M
	bt = UW
	goto nT
nU:
	iQ = 2582
	mA = 0
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[10])))
	co = Fn998(m, UY)
	a = m.M
	if co == mA {
		hi = iQ
		hj = bt
		hk = mA
		hl = y
		goto p
	}
	UZ = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[12])))
	U0 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	Bs = *(*int32)(unsafe.Add(a, uint32(U0)+72))
	if Bs == 0 {
		goto ob
	}
	U1 = m.T0[Bs].(func(*base.Module, int32, int32) int32)(m, co, Br)
	a = m.M
	bJ = U1
oc:
	if bJ != 0 {
		goto od
	}
	Ja = co
	Jb = iQ
	Jc = bt
	Jd = 0
	Je = mA
	Jf = y
	goto b4
ob:
	U2 = m.Env.PyObject_GetAttr(m, co, Br)
	a = m.M
	bJ = U2
	goto oc
od:
	Bt = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Bt {
		goto e1
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Bu
	if Bu != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
e1:
	U3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	U4 = m.G32
	if U3 == U4 {
		goto oe
	}
	Bz = -2147483647
	gD = bJ
	BA = b + 700
	mD = 0
of:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mD
	U5 = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = U6
	eS = Fn1001(m, gD, BA, Bz)
	a = m.M
	Fn975(m, mD)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < BB {
		goto e2
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = BC
	if BC != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
e2:
	BD = 0
	if eS != 0 {
		goto og
	}
	jt = iQ
	ju = bt
	jv = BD
	jw = 0
	jx = y
	goto D
oe:
	mB = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Bv = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < Bv {
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(mC))) = Bv + 1
oh:
	Bw = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < Bw {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = Bw + 1
oi:
	Bx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Bx {
		goto e3
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = By
	if By != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
e3:
	Bz = 2
	gD = mB
	BA = b + 696
	mD = mC
	goto of
og:
	U7 = Fn1254(m, bt, eS)
	a = m.M
	if U7 == -1 {
		jt = iQ
		ju = bt
		jv = BD
		jw = eS
		jx = y
		goto D
	}
	BE = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < BE {
		goto e4
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = BF
	if BF != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
e4:
	BG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < BG {
		goto ac
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = BH
	if BH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	goto ac
nH:
	BI = 0
	BJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if BI <= BJ {
		BK = BJ
		goto nI
	}
	cF = BI
	cG = e
	cH = f
	cI = d
	cJ = 2585
	goto g
nJ:
	Vf = m.Env.PyObject_GetAttr(m, c, BL)
	a = m.M
	bK = Vf
	goto nK
nL:
	Vg = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[10])))
	cp = Fn998(m, Vh)
	a = m.M
	if cp == 0 {
		goto b5
	}
	Vi = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[12])))
	Vj = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	BO = *(*int32)(unsafe.Add(a, uint32(Vj)+72))
	if BO == 0 {
		goto oj
	}
	Vk = m.T0[BO].(func(*base.Module, int32, int32) int32)(m, cp, BN)
	a = m.M
	bL = Vk
ok:
	if bL != 0 {
		goto ho
	}
	BP = e
	BQ = cp
	BR = 2587
	BS = f
	BT = bK
	BU = 0
	BV = y
	BW = j
	BX = h
	BY = i
	BZ = g
	B0 = d
	goto cs
oj:
	Vl = m.Env.PyObject_GetAttr(m, cp, BN)
	a = m.M
	bL = Vl
	goto ok
hp:
	mE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	B4 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < B4 {
		goto ol
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = B4 + 1
ol:
	B5 = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < B5 {
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = B5 + 1
om:
	B6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < B6 {
		goto e5
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = B7
	if B7 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e5:
	B8 = 2
	gE = mE
	mG = mF
	B9 = b + 696
	goto hq
hr:
	Cc = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Cc {
		goto e6
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = Cd
	if Cd != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
e6:
	Ce = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < Ce {
		goto e7
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = Cf
	if Cf != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
e7:
	Cg = 0
	Vr = Fn1254(m, g, f)
	a = m.M
	if Vr == -1 {
		cF = Cg
		cG = e
		cH = f
		cI = d
		cJ = 2589
		goto g
	}
	Vs = m.G5
	if d != Vs {
		i4 = e
		i5 = f
		Q = y
		goto cn
	}
	Vt = m.G5
	iR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if iR == 0 {
		cF = Cg
		cG = e
		cH = f
		cI = Vt
		cJ = 2591
		goto g
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ch {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Ch + 1
on:
	*(*int32)(unsafe.Add(a, uint32(iR)+16)) = c
	Ci = *(*int32)(unsafe.Add(a, uint32(e)))
	Cj = m.G5
	if 1073741824 <= Ci {
		hn = e
		jC = f
		jD = y
		jE = g
		jF = Cj
		jG = h
		ho = iR
		jH = j
		jI = i
		goto B
	}
	nR = Ci
	jB = e
	nS = f
	nT = Cj
	nU = iR
	nV = y
	nW = h
	nX = g
	nY = i
	nZ = j
	goto aJ
hm:
	Ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Vv = m.G22
	if Ck == Vv {
		goto oo
	}
	Vw = m.G16
	if Ck != Vw {
		goto op
	}
oo:
	Cl = 0
	Cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Cm {
		mH = Cl
		as = f
		iT = Cl
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Cm + 1
	Cn = 0
	mH = Cn
	as = f
	iT = Cn
e8:
	dY = mH
	gF = y
oq:
	if iT != 0 {
		goto or
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Vz = m.G22
	Cp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if Vy != Vz {
		goto os
	}
	if Cp <= dY {
		goto ae
	}
	VA = *(*int32)(unsafe.Add(a, uint32(as)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(VA+dY<<2)))
	Cq = *(*int32)(unsafe.Add(a, uint32(mI)))
	if Cq < 1073741824 {
		Cs = Cq
		mK = mI
		goto e9
	}
	mL = mI
fa:
	Cy = dY + 1
	cq = mL
ot:
	Fn975(m, gF)
	a = m.M
	VH = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[33])))
	VI = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	CA = *(*int32)(unsafe.Add(a, uint32(VI)+72))
	if CA == 0 {
		goto ou
	}
	VJ = m.T0[CA].(func(*base.Module, int32, int32) int32)(m, cq, Cz)
	a = m.M
	dZ = VJ
ov:
	CB = 2595
	if dZ != 0 {
		goto ow
	}
	hi = CB
	hj = as
	hk = 0
	hl = cq
	goto p
op:
	iS = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if iS == 0 {
		hp = e
		hq = 2594
		goto o
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	Co = *(*int32)(unsafe.Add(a, uint32(Vx)+112))
	if Co != 0 {
		mH = -1
		as = iS
		iT = Co
		goto e8
	}
	hi = 2594
	hj = iS
	hk = 0
	hl = y
	goto p
fb:
	VN = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[33])))
	VO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	CJ = *(*int32)(unsafe.Add(a, uint32(VO)+72))
	if CJ == 0 {
		goto ox
	}
	VP = m.T0[CJ].(func(*base.Module, int32, int32) int32)(m, at, CI)
	a = m.M
	d0 = VP
oy:
	if d0 != 0 {
		goto oz
	}
	e6 = e
	e7 = f
	e8 = at
	e9 = 2597
	goto k
oA:
	CG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < CG {
		goto fc
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = CH
	if CH != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fc:
	at = cq
	goto fb
ae:
	Cv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Cv {
		goto fd
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Cw
	if Cw != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fd:
	if gF != 0 {
		at = gF
		goto fb
	}
	Cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = Cx + 13392
	VE = m.G50
	VF = *(*int32)(unsafe.Add(a, uint32(VE)))
	VG = m.Env.PyErr_Format(m, VF, Cx+9653, b+304)
	a = m.M
	e6 = e
	e7 = f
	e8 = 0
	e9 = 2597
	goto k
or:
	Ct = m.T0[iT].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	if Ct != 0 {
		Cy = dY
		cq = Ct
		goto ot
	}
	Cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cu == 0 {
		goto ae
	}
	VB = m.G37
	VC = *(*int32)(unsafe.Add(a, uint32(VB)))
	VD = Fn1033(m, Cu, VC)
	a = m.M
	if VD != 0 {
		goto oB
	}
	I7 = gF
	I8 = 2594
	I9 = as
	goto b6
e9:
	*(*int32)(unsafe.Add(a, uint32(mK))) = Cs + 1
	mL = mK
	goto fa
os:
	if Cp <= dY {
		goto ae
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(as+16+dY<<2)))
	Cr = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < Cr {
		mL = mJ
		goto fa
	}
	Cs = Cr
	mK = mJ
	goto e9
oB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
ou:
	VK = m.Env.PyObject_GetAttr(m, cq, Cz)
	a = m.M
	dZ = VK
	goto ov
ow:
	CC = 0
	VL = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[42])))
	CD = Fn1190(m, dZ, VM)
	a = m.M
	if !(CC <= CD) {
		jt = CB
		ju = as
		jv = CC
		jw = dZ
		jx = cq
		goto D
	}
	CE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CE {
		goto fe
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CF
	if CF != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fe:
	if CD == 0 {
		dY = Cy
		gF = cq
		goto oq
	}
	goto oA
ox:
	VQ = m.Env.PyObject_GetAttr(m, at, CI)
	a = m.M
	d0 = VQ
	goto oy
oz:
	VR = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[43])))
	iU = Fn1371(m, d0, VS)
	a = m.M
	if iU == 0 {
		I7 = at
		I8 = 2597
		I9 = d0
		goto b6
	}
	CK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < CK {
		goto ff
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = CL
	if CL != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ff:
	CM = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < CM {
		goto fg
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = CN
	if CN != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
fg:
	CO = 0
	VT = Fn1254(m, g, at)
	a = m.M
	if VT == -1 {
		s = CO
		t = e
		u = f
		v = at
		w = d
		x = 2598
		goto a
	}
	VU = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[44])))
	VV = *(*int32)(unsafe.Add(a, uint32(at)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(VV)+72))
	if CQ == 0 {
		goto oC
	}
	VW = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, at, CP)
	a = m.M
	cr = VW
oD:
	if cr != 0 {
		goto oE
	}
	s = CO
	t = e
	u = f
	v = at
	w = d
	x = 2599
	goto a
oC:
	VX = m.Env.PyObject_GetAttr(m, at, CP)
	a = m.M
	cr = VX
	goto oD
oE:
	VY = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[45])))
	VZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(VZ)+76))
	if CS == 0 {
		goto oF
	}
	V0 = m.T0[CS].(func(*base.Module, int32, int32, int32) int32)(m, c, CR, cr)
	a = m.M
	CT = V0
oG:
	CU = 0
	if CU <= CT {
		goto oH
	}
	I3 = at
	I4 = 2599
	I5 = cr
	I6 = CU
	goto b7
oF:
	V1 = m.Env.PyObject_SetAttr(m, c, CR, cr)
	a = m.M
	CT = V1
	goto oG
oH:
	CV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < CV {
		k = at
		goto aP
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = CW
	if CW != 0 {
		k = at
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	k = at
	goto aP
hn:
	V2 = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[15])))
	if ai != CX {
		goto oI
	}
	iV = 0
bc:
	C7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < C7 {
		goto fh
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = C8
	if C8 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
fh:
	if iV == 0 {
		goto oJ
	}
	Wg = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[10])))
	cs = Fn998(m, Wh)
	a = m.M
	if cs != 0 {
		goto oK
	}
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = 2601
	goto a
oI:
	V3 = m.G5
	if ai == V3 {
		iV = 1
		goto bc
	}
	V4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	V5 = m.G15
	if V4 != V5 {
		goto oL
	}
	V6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if V6 != 1 {
		goto oM
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	mN = gG & 32
	CY = int32(uint32(gG)>>2) & 7
	if CY == 1 {
		goto oN
	}
	if CY != 2 {
		goto oO
	}
	if mN == 0 {
		goto oP
	}
	if gG&64 != 0 {
		goto oQ
	}
	CZ = 28
oR:
	V7 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+CZ))))
	gH = V7
af:
	if gH == 39 {
		C3 = 2
		goto oS
	}
oM:
	C3 = 3
oS:
	iV = base.B2i32(3 == C3)
	goto bc
oL:
	C4 = 0
	Wf = m.Env.PyObject_RichCompare(m, ai, CX, int32(3))
	a = m.M
	C5 = Fn1191(m, Wf)
	a = m.M
	if C4 <= C5 {
		iV = C5
		goto bc
	}
	C6 = 0
	bQ = b
	bR = c
	bS = e
	bT = C6
	bU = 2600
	bV = f
	bW = C4
	bX = ai
	bY = C6
	bZ = k
	b0 = j
	b1 = h
	b2 = i
	b3 = g
	b4 = d
	goto e
oO:
	if mN == 0 {
		goto oT
	}
	if gG&64 != 0 {
		goto oU
	}
	C1 = 28
oV:
	C2 = ai + C1
oW:
	We = *(*int32)(unsafe.Add(a, uint32(C2)))
	gH = We
	goto af
oP:
	Wb = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	Wc = int32(*(*uint16)(unsafe.Add(a, uint32(Wb))))
	gH = Wc
	goto af
oN:
	if mN == 0 {
		goto oX
	}
	if gG&64 != 0 {
		goto oY
	}
	C0 = 28
oZ:
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+C0))))
	gH = V8
	goto af
oQ:
	CZ = 20
	goto oR
oX:
	V9 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(V9))))
	gH = Wa
	goto af
oY:
	C0 = 20
	goto oZ
oT:
	Wd = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	C2 = Wd
	goto oW
oU:
	C1 = 20
	goto oV
oJ:
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[22])))
	eU = Fn998(m, Wy)
	a = m.M
	if eU != 0 {
		goto o0
	}
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = 2603
	goto a
oK:
	Wi = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[20])))
	Wj = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Da = *(*int32)(unsafe.Add(a, uint32(Wj)+72))
	if Da == 0 {
		goto o1
	}
	Wk = m.T0[Da].(func(*base.Module, int32, int32) int32)(m, cs, C9)
	a = m.M
	bm = Wk
o2:
	if bm != 0 {
		goto o3
	}
	Db = 0
	fc = b
	fd = c
	fe = e
	ff = cs
	fg = 2601
	fh = f
	fi = Db
	fj = Db
	fk = k
	fl = j
	fm = h
	fn = i
	fo = g
	fp = d
	goto z
o1:
	Wl = m.Env.PyObject_GetAttr(m, cs, C9)
	a = m.M
	bm = Wl
	goto o2
o3:
	Dc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < Dc {
		goto fi
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = Dd
	if Dd != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
fi:
	Wm = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[46])))
	De = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < De {
		goto o4
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = De + 1
o4:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iW
	Df = 0
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[14])))
	ct = m.Env.PyObject_VectorcallMethod(m, Wo, b+696, int32(-2147483646), Df)
	a = m.M
	Fn975(m, iW)
	a = m.M
	if ct == 0 {
		e1 = e
		e2 = f
		e3 = 2602
		e4 = bm
		e5 = Df
		goto l
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Wp = m.G15
	if Dg == Wp {
		goto o5
	}
	Wq = m.G5
	if ct != Wq {
		Dh = m.G1
		Wr = *(*int32)(unsafe.Add(a, uint32(Dg)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = Dh + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = Wr
		Ws = m.G26
		Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
		Wu = m.Env.PyErr_Format(m, Wt, Dh+26051, b+288)
		a = m.M
		dc = b
		dd = c
		de = e
		df = ct
		dg = 2602
		dh = f
		di = bm
		dj = 0
		dk = k
		dl = j
		dm = h
		dn = i
		do = g
		dp = d
		goto h
	}
o5:
	Wv = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Ww = m.G32
	if Wv == Ww {
		goto o6
	}
	mQ = 0
	Dm = b + 700
	Dn = -2147483647
	gI = bm
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ct
	gJ = Fn1001(m, gI, Dm, Dn)
	a = m.M
	Fn975(m, mQ)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Do {
		goto fj
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = Dp
	if Dp != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
fj:
	Dq = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Dq {
		goto fk
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Dr
	if Dr != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
fk:
	mR = 2601
	if gJ != 0 {
		goto o8
	}
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = mR
	goto a
o6:
	mO = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Di = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Di {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = Di + 1
o9:
	Dj = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < Dj {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(mO))) = Dj + 1
pa:
	Dk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Dk {
		goto fl
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Dl
	if Dl != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fl:
	mQ = mP
	Dm = b + 696
	Dn = 2
	gI = mO
	goto o7
o8:
	iX = 0
	Fn1044(m, gJ, iX, iX)
	a = m.M
	Ds = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Ds {
		goto b8
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Dt
	if Dt != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	s = iX
	t = e
	u = f
	v = k
	w = d
	x = mR
	goto a
o0:
	Du = 0
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[47])))
	eV = Fn1008(m, eU, WA, Du)
	a = m.M
	if eV == 0 {
		I3 = k
		I4 = 2603
		I5 = eU
		I6 = Du
		goto b7
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Dv {
		goto fm
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = Dw
	if Dw != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
fm:
	WB = Fn1254(m, g, eV)
	a = m.M
	if WB == -1 {
		e1 = e
		e2 = f
		e3 = 2603
		e4 = eV
		e5 = 0
		goto l
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Dx {
		goto fn
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Dy
	if Dy != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
fn:
	Dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+56))
	if DA == 0 {
		goto pb
	}
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+4))
	if DB != 0 {
		goto pc
	}
pb:
	WC = *(*int32)(unsafe.Add(a, uint32(Dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = WC
	WD = m.G1
	WE = m.G26
	WF = *(*int32)(unsafe.Add(a, uint32(WE)))
	WG = m.Env.PyErr_Format(m, WF, WD+62991, b+144)
	a = m.M
	s = 0
	t = e
	u = f
	v = k
	w = d
	x = 2604
	goto a
pc:
	DC = 0
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[24])))
	N = m.T0[DB].(func(*base.Module, int32, int32) int32)(m, e, WI)
	a = m.M
	if N == 0 {
		s = DC
		t = e
		u = f
		v = k
		w = d
		x = 2604
		goto a
	}
	DD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < DD {
		goto fo
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = DE
	if DE != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
fo:
	WJ = m.G33
	if N == WJ {
		goto fp
	}
	WK = m.G34
	if N == WK {
		goto fp
	}
	WL = m.G5
	if N != WL {
		goto pd
	}
fp:
	WM = m.G33
	DG = base.B2i32(N == WM)
pe:
	if DG == 0 {
		bg = N
		au = f
		goto bd
	}
	mS = 0
	aj = Fn1176(m, N, mS, mS)
	a = m.M
	if aj == mS {
		goto fq
	}
	WN = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[15])))
	if aj != DH {
		goto pf
	}
	iY = 0
be:
	DQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < DQ {
		goto fr
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = DR
	if DR != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
fr:
	if iY == 0 {
		bg = N
		au = f
		goto bd
	}
	DS = 2606
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[34])))
	cu = Fn998(m, W2)
	a = m.M
	if cu == 0 {
		nL = N
		nM = f
		nN = k
		nO = DS
		goto aL
	}
	W3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	W4 = m.G32
	if W3 == W4 {
		goto pg
	}
	gM = cu
	mW = 0
	DX = -2147483647
	DY = b + 700
ph:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mW
	T = Fn1001(m, gM, DY, DX)
	a = m.M
	Fn975(m, mW)
	a = m.M
	DZ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < DZ {
		goto fs
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = D0
	if D0 != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
fs:
	if T == 0 {
		e6 = N
		e7 = f
		e8 = k
		e9 = DS
		goto k
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	W5 = m.G16
	if D1 == W5 {
		goto pi
	}
	W6 = m.G22
	if D1 != W6 {
		goto pj
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if D2 != 2 {
		gN = D2
		goto ft
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(D3)))
	D4 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < D4 {
		D5 = D3
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = D4 + 1
	W7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	D5 = W7
pk:
	mX = *(*int32)(unsafe.Add(a, uint32(D5)+4))
	D6 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if D6 <= 1073741823 {
		Ed = D6
		m0 = mX
		Ee = iZ
		goto fu
	}
	gO = mX
	gP = iZ
fv:
	Ef = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Ef {
		U = gO
		aP = gP
		goto ag
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Eg
	if Eg == 0 {
		Em = T
		En = gO
		Eo = gP
		goto fw
	}
	U = gO
	aP = gP
ag:
	Ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Ep {
		goto fx
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Eq
	if Eq != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
fx:
	Er = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Er {
		goto fy
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Es
	if Es != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
fy:
	Xi = Fn1254(m, g, aP)
	a = m.M
	if Xi != -1 {
		goto pl
	}
	nK = 2607
	goto aM
pm:
	Fa = 0
	X2 = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[47])))
	eX = Fn1008(m, eW, X3, Fa)
	a = m.M
	if eX != 0 {
		goto pn
	}
	e1 = bg
	e2 = au
	e3 = 2612
	e4 = eW
	e5 = Fa
	goto l
fz:
	XL = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[10])))
	cw = Fn998(m, XM)
	a = m.M
	if cw != 0 {
		goto po
	}
	hg = 0
	hh = 2610
	goto q
bd:
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[22])))
	eW = Fn998(m, XK)
	a = m.M
	if eW != 0 {
		goto pm
	}
	s = DC
	t = bg
	u = au
	v = k
	w = d
	x = 2612
	goto a
pf:
	WO = m.G5
	if aj != WO {
		goto pp
	}
	iY = 1
	goto be
fq:
	e6 = N
	e7 = f
	e8 = k
	e9 = 2605
	goto k
pd:
	DF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if DF < 0 {
		goto fq
	}
	DG = DF
	goto pe
pp:
	WP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	WQ = m.G15
	if WP != WQ {
		goto pq
	}
	WR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if WR != 1 {
		goto pr
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	mT = gK & 32
	DI = int32(uint32(gK)>>2) & 7
	if DI == 1 {
		goto ps
	}
	if DI != 2 {
		goto pt
	}
	if mT == 0 {
		goto pu
	}
	if gK&64 != 0 {
		goto pv
	}
	DJ = 28
pw:
	WS = int32(*(*uint16)(unsafe.Add(a, uint32(aj+DJ))))
	gL = WS
ah:
	if gL == 39 {
		DN = 2
		goto px
	}
pr:
	DN = 3
px:
	iY = base.B2i32(3 == DN)
	goto be
pq:
	DO = 0
	W0 = m.Env.PyObject_RichCompare(m, aj, DH, int32(3))
	a = m.M
	DP = Fn1191(m, W0)
	a = m.M
	if DO <= DP {
		iY = DP
		goto be
	}
	aR = b
	aS = c
	aT = N
	aU = 2605
	aV = f
	aW = aj
	aX = DO
	aY = k
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = d
	goto d
pt:
	if mT == 0 {
		goto py
	}
	if gK&64 != 0 {
		goto pz
	}
	DL = 28
pA:
	DM = aj + DL
pB:
	WZ = *(*int32)(unsafe.Add(a, uint32(DM)))
	gL = WZ
	goto ah
pu:
	WW = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	WX = int32(*(*uint16)(unsafe.Add(a, uint32(WW))))
	gL = WX
	goto ah
ps:
	if mT == 0 {
		goto pC
	}
	if gK&64 != 0 {
		goto pD
	}
	DK = 28
pE:
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(aj+DK))))
	gL = WT
	goto ah
pv:
	DJ = 20
	goto pw
pC:
	WU = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(WU))))
	gL = WV
	goto ah
pD:
	DK = 20
	goto pE
py:
	WY = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	DM = WY
	goto pB
pz:
	DL = 20
	goto pA
pg:
	mU = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	DT = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < DT {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = DT + 1
pF:
	DU = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < DU {
		goto pG
	}
	*(*int32)(unsafe.Add(a, uint32(mU))) = DU + 1
pG:
	DV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < DV {
		goto fA
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = DW
	if DW != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
fA:
	gM = mU
	mW = mV
	DX = 2
	DY = b + 696
	goto ph
fw:
	m.Env.X_Py_Dealloc(m, Em)
	a = m.M
	U = En
	aP = Eo
	goto ag
pH:
	Eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Eh {
		goto fB
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Ei
	if Ei != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
fB:
	Xf = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(Xf)+112))
	d1 = m.T0[m1].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	if d1 != 0 {
		goto pI
	}
	IK = 0
	goto cb
fC:
	e1 = N
	e2 = f
	e3 = 2606
	e4 = T
	e5 = 0
	goto l
pj:
	bf = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if bf != 0 {
		goto pH
	}
	goto fC
fu:
	*(*int32)(unsafe.Add(a, uint32(m0))) = Ed + 1
	gO = m0
	gP = Ee
	goto fv
pJ:
	i0 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Eb = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Eb {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = Eb + 1
pK:
	mZ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	Ec = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741824 <= Ec {
		gO = mZ
		gP = i0
		goto fv
	}
	Ed = Ec
	m0 = mZ
	Ee = i0
	goto fu
ft:
	if gN < 3 {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 2
	W8 = m.G1
	W9 = m.G39
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)))
	Xb = m.Env.PyErr_Format(m, Xa, W8+98481, b+240)
	a = m.M
	goto fC
pi:
	D7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if D7 == 2 {
		goto pJ
	}
	gN = D7
	goto ft
pL:
	mY = 0
	D8 = 2606
	if gN < mY {
		e1 = N
		e2 = f
		e3 = D8
		e4 = T
		e5 = mY
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gN
	D9 = m.G1
	if gN == 1 {
		goto pM
	}
	Ea = 26280
pN:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = D9 + Ea
	Xc = m.G39
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)))
	Xe = m.Env.PyErr_Format(m, Xd, D9+49410, b+256)
	a = m.M
	e1 = N
	e2 = f
	e3 = D8
	e4 = T
	e5 = mY
	goto l
pM:
	Ea = 99017
	goto pN
pI:
	gQ = m.T0[m1].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	if gQ == 0 {
		IK = 1
		goto cb
	}
	Ej = 0
	Xg = m.T0[m1].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	Xh = Fn1266(m, Xg, 2)
	a = m.M
	if !(Ej <= Xh) {
		ID = N
		IE = f
		IF = d1
		IG = 2606
		IH = bf
		II = Ej
		IJ = gQ
		goto cd
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ek {
		U = gQ
		aP = d1
		goto ag
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = El
	if El != 0 {
		U = gQ
		aP = d1
		goto ag
	}
	Em = bf
	En = gQ
	Eo = d1
	goto fw
pl:
	Xj = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[44])))
	Xk = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Eu = *(*int32)(unsafe.Add(a, uint32(Xk)+72))
	if Eu == 0 {
		goto pO
	}
	Xl = m.T0[Eu].(func(*base.Module, int32, int32) int32)(m, aP, Et)
	a = m.M
	cv = Xl
pP:
	if cv != 0 {
		goto pQ
	}
	nK = 2608
	goto aM
pO:
	Xm = m.Env.PyObject_GetAttr(m, aP, Et)
	a = m.M
	cv = Xm
	goto pP
pQ:
	Xn = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[48])))
	Xo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(Xo)+76))
	if Ew == 0 {
		goto pR
	}
	Xp = m.T0[Ew].(func(*base.Module, int32, int32, int32) int32)(m, c, Ev, cv)
	a = m.M
	Ex = Xp
pS:
	Ey = 0
	if Ey <= Ex {
		goto pT
	}
	IP = U
	IQ = 2608
	IR = aP
	IS = cv
	IT = Ey
	goto ca
pR:
	Xq = m.Env.PyObject_SetAttr(m, c, Ev, cv)
	a = m.M
	Ex = Xq
	goto pS
pT:
	Ez = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Ez {
		goto fD
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = EA
	if EA != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
fD:
	Xr = m.G33
	if U == Xr {
		goto fE
	}
	Xs = m.G34
	if U == Xs {
		goto fE
	}
	Xt = m.G5
	if U != Xt {
		goto pU
	}
fE:
	Xu = m.G33
	EC = base.B2i32(U == Xu)
pV:
	if EC == 0 {
		goto fz
	}
	m2 = 0
	ak = Fn1176(m, U, m2, m2)
	a = m.M
	if ak == m2 {
		goto fF
	}
	Xv = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[15])))
	if ak != ED {
		goto pW
	}
	i1 = 0
bf:
	EM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < EM {
		goto fG
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = EN
	if EN != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fG:
	if i1 != 0 {
		goto fz
	}
	bg = U
	au = aP
	goto bd
pW:
	Xw = m.G5
	if ak != Xw {
		goto pX
	}
	i1 = 1
	goto bf
fF:
	nK = 2609
	goto aM
pU:
	EB = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if EB < 0 {
		goto fF
	}
	EC = EB
	goto pV
pX:
	Xx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Xy = m.G15
	if Xx != Xy {
		goto pY
	}
	Xz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if Xz != 1 {
		goto pZ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	m3 = gR & 32
	EE = int32(uint32(gR)>>2) & 7
	if EE == 1 {
		goto p0
	}
	if EE != 2 {
		goto p1
	}
	if m3 == 0 {
		goto p2
	}
	if gR&64 != 0 {
		goto p3
	}
	EF = 28
p4:
	XA = int32(*(*uint16)(unsafe.Add(a, uint32(ak+EF))))
	gS = XA
ai:
	if gS == 39 {
		EJ = 2
		goto p5
	}
pZ:
	EJ = 3
p5:
	i1 = base.B2i32(3 == EJ)
	goto bf
pY:
	EK = 0
	XI = m.Env.PyObject_RichCompare(m, ak, ED, int32(3))
	a = m.M
	EL = Fn1191(m, XI)
	a = m.M
	if EK <= EL {
		i1 = EL
		goto bf
	}
	aR = b
	aS = c
	aT = U
	aU = 2609
	aV = aP
	aW = ak
	aX = EK
	aY = k
	aZ = j
	a0 = h
	a1 = i
	a2 = g
	a3 = d
	goto d
p1:
	if m3 == 0 {
		goto p6
	}
	if gR&64 != 0 {
		goto p7
	}
	EH = 28
p8:
	EI = ak + EH
p9:
	XH = *(*int32)(unsafe.Add(a, uint32(EI)))
	gS = XH
	goto ai
p2:
	XE = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	XF = int32(*(*uint16)(unsafe.Add(a, uint32(XE))))
	gS = XF
	goto ai
p0:
	if m3 == 0 {
		goto qa
	}
	if gR&64 != 0 {
		goto qb
	}
	EG = 28
qc:
	XB = int32(*(*uint8)(unsafe.Add(a, uint32(ak+EG))))
	gS = XB
	goto ai
p3:
	EF = 20
	goto p4
qa:
	XC = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	XD = int32(*(*uint8)(unsafe.Add(a, uint32(XC))))
	gS = XD
	goto ai
qb:
	EG = 20
	goto qc
p6:
	XG = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	EI = XG
	goto p9
p7:
	EH = 20
	goto p8
po:
	XN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[20])))
	XO = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	EP = *(*int32)(unsafe.Add(a, uint32(XO)+72))
	if EP == 0 {
		goto qd
	}
	XP = m.T0[EP].(func(*base.Module, int32, int32) int32)(m, cw, EO)
	a = m.M
	bu = XP
qe:
	if bu != 0 {
		goto qf
	}
	EQ = 0
	fc = b
	fd = c
	fe = U
	ff = cw
	fg = 2610
	fh = aP
	fi = EQ
	fj = EQ
	fk = k
	fl = j
	fm = h
	fn = i
	fo = g
	fp = d
	goto z
qd:
	XQ = m.Env.PyObject_GetAttr(m, cw, EO)
	a = m.M
	bu = XQ
	goto qe
qf:
	ER = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ER {
		goto fH
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ES
	if ES != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
fH:
	XR = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[49])))
	ET = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ET {
		goto qg
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = ET + 1
qg:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i2
	EU = 0
	XS = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[14])))
	cx = m.Env.PyObject_VectorcallMethod(m, XT, b+696, int32(-2147483646), EU)
	a = m.M
	Fn975(m, i2)
	a = m.M
	if cx == 0 {
		EV = 0
		IB = EV
		IC = EV
		goto ce
	}
	EW = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	XU = m.G15
	if EW == XU {
		goto qh
	}
	XV = m.G5
	if cx != XV {
		EX = m.G1
		XW = *(*int32)(unsafe.Add(a, uint32(EW)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = EX + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = XW
		XX = m.G26
		XY = *(*int32)(unsafe.Add(a, uint32(XX)))
		XZ = m.Env.PyErr_Format(m, XY, EX+26051, b+224)
		a = m.M
		IB = cx
		IC = 0
		goto ce
	}
qh:
	X0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	X1 = m.G32
	if X0 == X1 {
		goto qi
	}
	E2 = -2147483647
	E3 = b + 700
	m6 = 0
	gT = bu
qj:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cx
	gU = Fn1001(m, gT, E3, E2)
	a = m.M
	Fn975(m, m6)
	a = m.M
	E4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < E4 {
		goto fI
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = E5
	if E5 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
fI:
	E6 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < E6 {
		goto fJ
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = E7
	if E7 != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
fJ:
	i3 = 2610
	if gU != 0 {
		goto qk
	}
	hg = 0
	hh = i3
	goto q
qi:
	m4 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	EY = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < EY {
		goto ql
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = EY + 1
ql:
	EZ = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < EZ {
		goto qm
	}
	*(*int32)(unsafe.Add(a, uint32(m4))) = EZ + 1
qm:
	E0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < E0 {
		goto fK
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = E1
	if E1 != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
fK:
	E2 = 2
	E3 = b + 696
	m6 = m5
	gT = m4
	goto qj
qk:
	gV = 0
	Fn1044(m, gU, gV, gV)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < E8 {
		hg = gV
		hh = i3
		goto q
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = E9
	if E9 != 0 {
		hg = gV
		hh = i3
		goto q
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	hg = gV
	hh = i3
	goto q
pn:
	Fb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Fb {
		goto fL
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Fc
	if Fc != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
fL:
	X4 = Fn1254(m, g, eX)
	a = m.M
	if X4 == -1 {
		m7 = 0
		ID = bg
		IE = au
		IF = m7
		IG = 2612
		IH = eX
		II = m7
		IJ = m7
		goto cd
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Fd {
		goto fM
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Fe
	if Fe != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
fM:
	Ff = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+56))
	if Fg == 0 {
		goto qn
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+4))
	if Fh != 0 {
		goto qo
	}
qn:
	X5 = *(*int32)(unsafe.Add(a, uint32(Ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X5
	X6 = m.G1
	X7 = m.G26
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)))
	X9 = m.Env.PyErr_Format(m, X8, X6+62991, b+160)
	a = m.M
	nL = bg
	nM = au
	nN = k
	nO = 2613
	goto aL
qo:
	Fi = 0
	Ya = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[24])))
	bn = m.T0[Fh].(func(*base.Module, int32, int32) int32)(m, bg, Yb)
	a = m.M
	if bn == 0 {
		s = Fi
		t = bg
		u = au
		v = k
		w = d
		x = 2613
		goto a
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Fj {
		goto fN
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Fk
	if Fk != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
fN:
	Yc = m.G5
	if d == Yc {
		goto hc
	}
	i4 = bn
	i5 = au
	Q = k
	goto cn
he:
	m8 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	Fm = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < Fm {
		goto qp
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = Fm + 1
qp:
	Fn = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Fn {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(m8))) = Fn + 1
qq:
	Fo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Fo {
		goto fO
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Fp
	if Fp != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
fO:
	Fq = b + 696
	gW = m8
	na = m9
	Fr = 1
	goto hf
qr:
	s = J
	t = cD
	u = bM
	v = Q
	w = d
	x = 2625
	goto a
hh:
	Fv = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= Fv {
		Fw = Fv
		goto hi
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2617
	goto a
i:
	Zk = Fn1254(m, J, bM)
	a = m.M
	if Zk != -1 {
		n = cD
		K = bM
		goto hg
	}
	goto qr
bg:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cD = nu
	bM = nv
	goto i
aj:
	Gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Gt {
		goto fP
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Gu
	if Gu != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
fP:
	if i8 == 0 {
		goto qs
	}
	YS = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[22])))
	eZ = Fn998(m, YT)
	a = m.M
	if eZ != 0 {
		goto qt
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2621
	goto a
hj:
	Gq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Gq {
		goto qu
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Gq + 1
qu:
	Gr = *(*int32)(unsafe.Add(a, uint32(K)))
	if Gr <= 1073741823 {
		goto qv
	}
	H3 = J
	H4 = n
	H5 = J
	H6 = Q
	H7 = 0
	goto cl
hk:
	Fy = 2618
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[50])))
	eY = Fn998(m, Ym)
	a = m.M
	if eY == 0 {
		nb = 0
		ji = nb
		jj = Fy
		jk = d2
		jl = nb
		jm = nb
		goto G
	}
	Fz = 0
	FA = m.Env.PySequence_Contains(m, eY, d2)
	a = m.M
	if !(Fz <= FA) {
		ji = eY
		jj = Fy
		jk = d2
		jl = Fz
		jm = 0
		goto G
	}
	FB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < FB {
		goto fQ
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = FC
	if FC != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
fQ:
	FD = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < FD {
		goto fR
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = FE
	if FE != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
fR:
	if FA != 1 {
		goto qw
	}
	FF = 2619
	Yn = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[51])))
	cz = Fn998(m, Yo)
	a = m.M
	if cz == 0 {
		jh = FF
		goto H
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	Yq = m.G32
	if Yp == Yq {
		goto qx
	}
	gX = cz
	FK = -2147483647
	ne = 0
	FL = Fu
qy:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ne
	V = Fn1001(m, gX, FL, FK)
	a = m.M
	Fn975(m, ne)
	a = m.M
	FM = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < FM {
		goto fS
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = FN
	if FN != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
fS:
	if V == 0 {
		jh = FF
		goto H
	}
	FO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Yr = m.G16
	if FO == Yr {
		goto qz
	}
	Ys = m.G22
	if FO != Ys {
		goto qA
	}
	FP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if FP != 2 {
		gY = FP
		goto fT
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FR = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < FR {
		FS = FQ
		goto qB
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = FR + 1
	Yt = *(*int32)(unsafe.Add(a, uint32(V)+12))
	FS = Yt
qB:
	nf = *(*int32)(unsafe.Add(a, uint32(FS)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(nf)))
	if FT <= 1073741823 {
		F0 = FT
		ni = nf
		F1 = i6
		goto fU
	}
	gZ = nf
	g0 = i6
fV:
	F2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < F2 {
		d3 = gZ
		d4 = g0
		goto ak
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = F3
	if F3 == 0 {
		F9 = V
		Ga = gZ
		Gb = g0
		goto fW
	}
	d3 = gZ
	d4 = g0
ak:
	Gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Gc {
		goto fX
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Gd
	if Gd != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
fX:
	Ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if Ge <= 1073741823 {
		goto qC
	}
	cD = d3
	bM = d4
	goto i
qw:
	Gg = 0
	al = Fn1176(m, n, Gg, Gg)
	a = m.M
	if al != 0 {
		goto qD
	}
	s = J
	t = n
	u = K
	v = Q
	w = d
	x = 2620
	goto a
qx:
	nc = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	FG = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < FG {
		goto qE
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = FG + 1
qE:
	FH = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < FH {
		goto qF
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = FH + 1
qF:
	FI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < FI {
		goto fY
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = FJ
	if FJ != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
fY:
	gX = nc
	FK = 2
	ne = nd
	FL = b + 696
	goto qy
fW:
	m.Env.X_Py_Dealloc(m, F9)
	a = m.M
	d3 = Ga
	d4 = Gb
	goto ak
qG:
	F4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < F4 {
		goto fZ
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = F5
	if F5 != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
fZ:
	YB = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(YB)+112))
	cA = m.T0[nj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	if cA != 0 {
		goto qH
	}
	Iv = 0
	goto cf
f0:
	jp = V
	jq = 2619
	jr = 0
	goto E
qA:
	bh = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if bh != 0 {
		goto qG
	}
	goto f0
fU:
	*(*int32)(unsafe.Add(a, uint32(ni))) = F0 + 1
	gZ = ni
	g0 = F1
	goto fV
qI:
	i7 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	FY = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < FY {
		goto qJ
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = FY + 1
qJ:
	nh = *(*int32)(unsafe.Add(a, uint32(V)+20))
	FZ = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741824 <= FZ {
		gZ = nh
		g0 = i7
		goto fV
	}
	F0 = FZ
	ni = nh
	F1 = i7
	goto fU
fT:
	if gY < 3 {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Yu = m.G1
	Yv = m.G39
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)))
	Yx = m.Env.PyErr_Format(m, Yw, Yu+98481, b+32)
	a = m.M
	goto f0
qz:
	FU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if FU == 2 {
		goto qI
	}
	gY = FU
	goto fT
qK:
	ng = 0
	FV = 2619
	if gY < ng {
		jp = V
		jq = FV
		jr = ng
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gY
	FW = m.G1
	if gY == 1 {
		goto qL
	}
	FX = 26280
qM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FW + FX
	Yy = m.G39
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)))
	YA = m.Env.PyErr_Format(m, Yz, FW+49410, b+48)
	a = m.M
	jp = V
	jq = FV
	jr = ng
	goto E
qL:
	FX = 99017
	goto qM
qH:
	g1 = m.T0[nj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	if g1 == 0 {
		Iv = 1
		goto cf
	}
	F6 = 0
	YC = m.T0[nj].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	YD = Fn1266(m, YC, 2)
	a = m.M
	if !(F6 <= YD) {
		ji = F6
		jj = 2619
		jk = g1
		jl = cA
		jm = bh
		goto G
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < F7 {
		d3 = g1
		d4 = cA
		goto ak
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = F8
	if F8 != 0 {
		d3 = g1
		d4 = cA
		goto ak
	}
	F9 = bh
	Ga = g1
	Gb = cA
	goto fW
qC:
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Gf
	if Gf == 0 {
		nu = d3
		nv = d4
		goto bg
	}
	cD = d3
	bM = d4
	goto i
qD:
	YE = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[29])))
	if al == Gh {
		i8 = 1
		goto aj
	}
	YF = m.G5
	if al == YF {
		i8 = 0
		goto aj
	}
	YG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	YH = m.G15
	if YG != YH {
		goto qN
	}
	YI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if YI != 1 {
		goto qO
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	nk = g2 & 32
	Gi = int32(uint32(g2)>>2) & 7
	if Gi == 1 {
		goto qP
	}
	if Gi != 2 {
		goto qQ
	}
	if nk == 0 {
		goto qR
	}
	if g2&64 != 0 {
		goto qS
	}
	Gj = 28
qT:
	YJ = int32(*(*uint16)(unsafe.Add(a, uint32(al+Gj))))
	g3 = YJ
al:
	if g3 == 34 {
		Gn = 2
		goto qU
	}
qO:
	Gn = 3
qU:
	i8 = base.B2i32(2 == Gn)
	goto aj
qN:
	Go = 0
	YR = m.Env.PyObject_RichCompare(m, al, Gh, int32(2))
	a = m.M
	Gp = Fn1191(m, YR)
	a = m.M
	if Go <= Gp {
		i8 = Gp
		goto aj
	}
	dc = b
	dd = c
	de = n
	df = al
	dg = 2620
	dh = K
	di = Go
	dj = J
	dk = Q
	dl = j
	dm = h
	dn = i
	do = g
	dp = d
	goto h
qQ:
	if nk == 0 {
		goto qV
	}
	if g2&64 != 0 {
		goto qW
	}
	Gl = 28
qX:
	Gm = al + Gl
qY:
	YQ = *(*int32)(unsafe.Add(a, uint32(Gm)))
	g3 = YQ
	goto al
qR:
	YN = *(*int32)(unsafe.Add(a, uint32(al)+28))
	YO = int32(*(*uint16)(unsafe.Add(a, uint32(YN))))
	g3 = YO
	goto al
qP:
	if nk == 0 {
		goto qZ
	}
	if g2&64 != 0 {
		goto q0
	}
	Gk = 28
q1:
	YK = int32(*(*uint8)(unsafe.Add(a, uint32(al+Gk))))
	g3 = YK
	goto al
qS:
	Gj = 20
	goto qT
qZ:
	YL = *(*int32)(unsafe.Add(a, uint32(al)+28))
	YM = int32(*(*uint8)(unsafe.Add(a, uint32(YL))))
	g3 = YM
	goto al
q0:
	Gk = 20
	goto q1
qV:
	YP = *(*int32)(unsafe.Add(a, uint32(al)+28))
	Gm = YP
	goto qY
qW:
	Gl = 20
	goto qX
qv:
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Gs
	nl = 0
	if Gs == nl {
		HX = J
		HY = n
		HZ = Q
		H0 = nl
		H1 = J
		H2 = K
		goto cm
	}
	bN = J
	bv = J
	bO = Q
	ax = n
	je = nl
	goto I
qs:
	GF = 2624
	Y3 = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[52])))
	cB = Fn998(m, Y4)
	a = m.M
	if cB == 0 {
		jh = GF
		goto H
	}
	Y5 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	Y6 = m.G32
	if Y5 == Y6 {
		goto q2
	}
	GK = -2147483647
	g4 = cB
	no = 0
	GL = Fu
q3:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = no
	av = Fn1001(m, g4, GL, GK)
	a = m.M
	Fn975(m, no)
	a = m.M
	GM = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < GM {
		goto f1
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = GN
	if GN != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
f1:
	if av == 0 {
		jh = GF
		goto H
	}
	GO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Y7 = m.G16
	if GO == Y7 {
		goto q4
	}
	Y8 = m.G22
	if GO != Y8 {
		goto q5
	}
	GP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if GP != 2 {
		g5 = GP
		goto f2
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(GQ)))
	GR = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < GR {
		GS = GQ
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = GR + 1
	Y9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	GS = Y9
q6:
	np = *(*int32)(unsafe.Add(a, uint32(GS)+4))
	GT = *(*int32)(unsafe.Add(a, uint32(np)))
	if GT <= 1073741823 {
		G2 = GT
		ns = np
		G3 = ja
		goto f3
	}
	g6 = np
	g7 = ja
f4:
	G4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G4 {
		d5 = g6
		d6 = g7
		goto am
	}
	G6 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = G6
	if G6 == 0 {
		Hc = av
		Hd = g6
		He = g7
		goto f5
	}
	d5 = g6
	d6 = g7
am:
	Hf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Hf {
		goto f6
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Hg
	if Hg != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f6:
	Hh = *(*int32)(unsafe.Add(a, uint32(n)))
	if Hh <= 1073741823 {
		goto q7
	}
	cD = d5
	bM = d6
	goto i
qt:
	Gv = 0
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[53])))
	e0 = Fn1008(m, eZ, YV, Gv)
	a = m.M
	if e0 == 0 {
		jp = eZ
		jq = 2621
		jr = Gv
		goto E
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Gw {
		goto f7
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Gx
	if Gx != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
f7:
	Gy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Gy {
		goto f8
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Gz
	if Gz != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f8:
	GA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+56))
	if GB == 0 {
		goto q8
	}
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+4))
	if GC != 0 {
		goto q9
	}
q8:
	YW = *(*int32)(unsafe.Add(a, uint32(GA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = YW
	YX = m.G1
	YY = m.G26
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)))
	Y0 = m.Env.PyErr_Format(m, YZ, YX+62991, b+128)
	a = m.M
	s = J
	t = n
	u = e0
	v = Q
	w = d
	x = 2622
	goto a
q9:
	Y1 = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[24])))
	i9 = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, n, Y2)
	a = m.M
	if i9 == 0 {
		s = J
		t = n
		u = e0
		v = Q
		w = d
		x = 2622
		goto a
	}
	GD = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(GD <= 1073741823) {
		cD = i9
		bM = e0
		goto i
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = GE
	if GE == 0 {
		nu = i9
		nv = e0
		goto bg
	}
	cD = i9
	bM = e0
	goto i
q2:
	nm = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	nn = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	GG = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < GG {
		goto ra
	}
	*(*int32)(unsafe.Add(a, uint32(nn))) = GG + 1
ra:
	GH = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < GH {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(nm))) = GH + 1
rb:
	GI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < GI {
		goto f9
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = GJ
	if GJ != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
f9:
	GK = 2
	g4 = nm
	no = nn
	GL = b + 696
	goto q3
f5:
	m.Env.X_Py_Dealloc(m, Hc)
	a = m.M
	d5 = Hd
	d6 = He
	goto am
rc:
	G7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G7 {
		goto ga
	}
	G9 = G7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = G9
	if G9 != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ga:
	Zh = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(Zh)+112))
	cC = m.T0[nt].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	if cC != 0 {
		goto rd
	}
	Io = 0
	goto ch
gb:
	nI = 2624
	nJ = 0
	goto aN
q5:
	bi = m.Env.PyObject_GetIter(m, av)
	a = m.M
	if bi != 0 {
		goto rc
	}
	goto gb
f3:
	*(*int32)(unsafe.Add(a, uint32(ns))) = G2 + 1
	g6 = ns
	g7 = G3
	goto f4
re:
	jb = *(*int32)(unsafe.Add(a, uint32(av)+16))
	GY = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < GY {
		goto rf
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = GY + 1
rf:
	nr = *(*int32)(unsafe.Add(a, uint32(av)+20))
	GZ = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741824 <= GZ {
		g6 = nr
		g7 = jb
		goto f4
	}
	G2 = GZ
	ns = nr
	G3 = jb
	goto f3
f2:
	if g5 < 3 {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Za = m.G1
	Zb = m.G39
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb)))
	Zd = m.Env.PyErr_Format(m, Zc, Za+98481, b+80)
	a = m.M
	goto gb
q4:
	GU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if GU == 2 {
		goto re
	}
	g5 = GU
	goto f2
rg:
	nq = 0
	GV = 2624
	if g5 < nq {
		nI = GV
		nJ = nq
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g5
	GW = m.G1
	if g5 == 1 {
		goto rh
	}
	GX = 26280
ri:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = GW + GX
	Ze = m.G39
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)))
	Zg = m.Env.PyErr_Format(m, Zf, GW+49410, b+96)
	a = m.M
	nI = GV
	nJ = nq
	goto aN
rh:
	GX = 99017
	goto ri
rd:
	g8 = m.T0[nt].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	if g8 == 0 {
		Io = 1
		goto ch
	}
	Zi = m.T0[nt].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	Zj = Fn1266(m, Zi, 2)
	a = m.M
	if !(0 <= Zj) {
		cX = b
		cY = c
		cZ = n
		c0 = g8
		c1 = 2624
		c2 = K
		c3 = cC
		c4 = bi
		c5 = J
		c6 = Q
		c7 = j
		c8 = h
		c9 = i
		da = g
		db = d
		goto j
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Ha {
		d5 = g8
		d6 = cC
		goto am
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Hb
	if Hb != 0 {
		d5 = g8
		d6 = cC
		goto am
	}
	Hc = bi
	Hd = g8
	He = cC
	goto f5
q7:
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Hi
	if Hi != 0 {
		cD = d5
		bM = d6
		goto i
	}
	nu = d5
	nv = d6
	goto bg
hd:
	Zo = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	Zp = m.G32
	if Zo == Zp {
		goto rj
	}
	Ho = b + 700
	g9 = cE
	ny = 0
	Hp = -2147483647
rk:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ny
	aw = Fn1001(m, g9, Ho, Hp)
	a = m.M
	Fn975(m, ny)
	a = m.M
	Hq = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Hq {
		goto gc
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Hr
	if Hr != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
gc:
	Zq = m.G5
	if aw != 0 {
		goto rl
	}
	s = 0
	t = bn
	u = au
	v = k
	w = Zq
	x = Hj
	goto a
rj:
	nw = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Hk = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < Hk {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(nx))) = Hk + 1
rm:
	Hl = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Hl {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(nw))) = Hl + 1
rn:
	Hm = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < Hm {
		goto gd
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = Hn
	if Hn != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
gd:
	Ho = b + 696
	g9 = nw
	ny = nx
	Hp = 2
	goto rk
rl:
	Hs = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Zr = m.G16
	if Hs == Zr {
		goto ro
	}
	Zs = m.G22
	if Hs != Zs {
		goto rp
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if Ht != 2 {
		ha = Ht
		goto ge
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(Hu)))
	Hv = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Hv {
		Hw = Hu
		goto rq
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = Hv + 1
	Zt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Hw = Zt
rq:
	nz = *(*int32)(unsafe.Add(a, uint32(Hw)+4))
	Hx = *(*int32)(unsafe.Add(a, uint32(nz)))
	if Hx <= 1073741823 {
		HE = Hx
		nC = nz
		HF = jc
		goto gf
	}
	hb = nz
	hc = jc
gg:
	HG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < HG {
		d8 = hb
		d9 = hc
		goto an
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = HH
	if HH == 0 {
		HO = hb
		HP = aw
		HQ = hc
		goto gh
	}
	d8 = hb
	d9 = hc
an:
	HR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < HR {
		goto gi
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = HS
	if HS != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
gi:
	HT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if HT <= 1073741823 {
		goto rr
	}
	bN = 0
	bv = d9
	bO = k
	ax = d8
	je = 1
	goto I
gh:
	m.Env.X_Py_Dealloc(m, HP)
	a = m.M
	d8 = HO
	d9 = HQ
	goto an
rs:
	HJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < HJ {
		goto gj
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = HK
	if HK != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
gj:
	ZF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(ZF)+112))
	d7 = m.T0[nD].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	if d7 != 0 {
		goto rt
	}
	Ih = 0
	goto cj
gk:
	nE = 2628
	nF = 0
	nG = HI
	goto aO
rp:
	ZE = m.G5
	bj = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if bj != 0 {
		goto rs
	}
	HI = ZE
	goto gk
gf:
	*(*int32)(unsafe.Add(a, uint32(nC))) = HE + 1
	hb = nC
	hc = HF
	goto gg
ru:
	jd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	HC = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < HC {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = HC + 1
rv:
	nB = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	HD = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741824 <= HD {
		hb = nB
		hc = jd
		goto gg
	}
	HE = HD
	nC = nB
	HF = jd
	goto gf
ge:
	if ha < 3 {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	Zu = m.G1
	Zv = m.G39
	Zw = *(*int32)(unsafe.Add(a, uint32(Zv)))
	Zx = m.Env.PyErr_Format(m, Zw, Zu+98481, b+176)
	a = m.M
	Zy = m.G5
	HI = Zy
	goto gk
ro:
	Hy = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if Hy == 2 {
		goto ru
	}
	ha = Hy
	goto ge
rw:
	nA = 0
	Zz = m.G5
	Hz = 2628
	if ha < nA {
		nE = Hz
		nF = nA
		nG = Zz
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ha
	HA = m.G1
	if ha == 1 {
		goto rx
	}
	HB = 26280
ry:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = HA + HB
	ZA = m.G39
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)))
	ZC = m.Env.PyErr_Format(m, ZB, HA+49410, b+192)
	a = m.M
	ZD = m.G5
	nE = Hz
	nF = nA
	nG = ZD
	goto aO
rx:
	HB = 99017
	goto ry
rt:
	hd = m.T0[nD].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	if hd == 0 {
		Ih = 1
		goto cj
	}
	HL = 0
	ZG = m.T0[nD].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	ZH = Fn1266(m, ZG, 2)
	a = m.M
	ZI = m.G5
	if !(HL <= ZH) {
		cX = b
		cY = c
		cZ = bn
		c0 = hd
		c1 = 2628
		c2 = au
		c3 = d7
		c4 = bj
		c5 = HL
		c6 = k
		c7 = j
		c8 = h
		c9 = i
		da = g
		db = ZI
		goto j
	}
	HM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < HM {
		d8 = hd
		d9 = d7
		goto an
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = HN
	if HN != 0 {
		d8 = hd
		d9 = d7
		goto an
	}
	HO = hd
	HP = bj
	HQ = d7
	goto gh
rr:
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = HU
	HV = 0
	HW = 1
	if HU != 0 {
		bN = HV
		bv = d9
		bO = k
		ax = d8
		je = HW
		goto I
	}
	HX = HV
	HY = d8
	HZ = k
	H0 = HW
	H1 = d9
	H2 = bn
	goto cm
hb:
	if je == 0 {
		goto rz
	}
	bP = ax
bh:
	hf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if hf != 0 {
		goto rA
	}
	s = bN
	t = bP
	u = bv
	v = bO
	w = d
	x = 2633
	goto a
rz:
	ZK = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[40])))
	if ZL == 0 {
		goto gl
	}
	ZM = m.G33
	if ax == ZM {
		goto gm
	}
	ZN = m.G34
	if ax == ZN {
		goto gm
	}
	ZO = m.G5
	if ax != ZO {
		goto rB
	}
gm:
	ZP = m.G33
	H9 = base.B2i32(ax == ZP)
rC:
	if H9 == 0 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ax
	jf = 2631
	he = m.Env.PyTuple_FromArray(m, b+696, int32(1))
	a = m.M
	if he == 0 {
		jg = jf
		goto ao
	}
	ZQ = m.G42
	ZR = *(*int32)(unsafe.Add(a, uint32(ZQ)))
	Fn1044(m, ZR, he, 0)
	a = m.M
	Ia = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Ia {
		jg = jf
		goto ao
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Ib
	if Ib != 0 {
		jg = jf
		goto ao
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	s = bN
	t = ax
	u = bv
	v = bO
	w = d
	x = jf
	goto a
gl:
	Ic = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Ic {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Ic + 1
rD:
	Id = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Id {
		bP = d
		goto bh
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Ie
	if Ie != 0 {
		bP = d
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bP = d
	goto bh
ao:
	s = bN
	t = ax
	u = bv
	v = bO
	w = d
	x = jg
	goto a
rB:
	H8 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if 0 <= H8 {
		H9 = H8
		goto rC
	}
	jg = 2631
	goto ao
rA:
	If = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < If {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = If + 1
rE:
	*(*int32)(unsafe.Add(a, uint32(hf)+16)) = c
	Ig = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Ig {
		goto rF
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = Ig + 1
rF:
	*(*int32)(unsafe.Add(a, uint32(hf)+20)) = bP
	if c == 0 {
		dq = bN
		hR = b
		dr = bP
		ds = bv
		dt = bO
		du = g
		dv = d
		dw = h
		hS = hf
		dx = j
		dy = i
		goto u
	}
	hF = bN
	hG = b
	hH = c
	hI = bP
	hJ = bv
	hK = bO
	hL = g
	hM = d
	hN = h
	hO = hf
	hP = j
	hQ = i
	goto bm
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Ih
	Il = m.G1
	if d7 != 0 {
		goto rG
	}
	Im = 26280
rH:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Il + Im
	ZU = m.G39
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)))
	ZW = m.Env.PyErr_Format(m, ZV, Il+49410, b+208)
	a = m.M
	ZX = m.G5
	In = ZX
	goto ha
rG:
	Im = 99017
	goto rH
g7:
	It = 99017
	goto g8
g5:
	IA = 99017
	goto g6
g3:
	IO = 99017
	goto g4
g0:
	Jt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Jt {
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Jt + 1
rI:
	*(*int32)(unsafe.Add(a, uint32(jA)+16)) = c
	Ju = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741824 <= Ju {
		hn = ea
		jC = f
		jD = y
		jE = g
		jF = d
		jG = h
		ho = jA
		jH = j
		jI = i
		goto B
	}
	nR = Ju
	jB = ea
	nS = f
	nT = d
	nU = jA
	nV = y
	nW = h
	nX = g
	nY = i
	nZ = j
	goto aJ
gY:
	JC = 99017
	goto gZ
gO:
	Kr = 99017
	goto gP
}
func Fn11983(m *base.Module, l0 int32) int32 {
	a := m.M
	var wK, b, wL, iV, wM, wN, wO, iW, iX, fA, g5, iY, iZ, i0, i1, i2 int32
	var i3, g6, wP, wQ, wR, wS, g7, g8, i4, wT, i5, g9, wU, i6, wV, i7 int32
	var i8, i9, ja, jb, jc, jd, ha, T, d3, je, jf, hb, wW, wX, cd, fB int32
	var a5, wY, wZ, jg, jh, w0, ji, jj, hc, d4, w1, w2, hd, fC, he, hf int32
	var fD, fE, hg, hh, fF, hi, w3, w4, jk, jl, fG, w5, fH, jm, jn, w6 int32
	var jo, jp, hj, fI, jq, w7, jr, js, hk, hl, jt, ju, jv, jw, jx, hm int32
	var jy, w8, w9, xa, jz, fJ, xb, jA, jB, xc, jC, xd, jD, d5, jE, jF int32
	var jG, jH, xe, xf, jI, xg, xh, xi, xj, hn, xk, xl, xm, xn, ho, xo int32
	var xp, jJ, xq, xr, xs, xt, jK, xu, jL, xv, xw, hp, xx, xy, a6, xz int32
	var R, jM, ce, cf, xA, jN, xB, xC, hq, xD, xE, xF, hr, jO, d6, xG int32
	var xH, fK, hs, xI, jP, jQ, ht, fL, hu, hv, cg, jR, jS, xJ, xK, xL int32
	var jT, jU, xM, jV, xN, xO, hw, xP, xQ, xR, hx, jW, d7, xS, xT, fM int32
	var hy, xU, jX, jY, fN, hz, hA, hB, ch, jZ, xV, xW, xX, ci, j0, j1 int32
	var j2, j3, d8, xY, xZ, x0, x1, x2, cj, fO, j4, x3, x4, x5, j5, j6 int32
	var ak, fP, x6, x7, aD, fQ, x8, j7, x9, ya, U, yb, yc, j8, j9, ka int32
	var yd, ye, kb, kc, yf, yg, yh, kd, yi, yj, yk, yl, ke, hC, kf, ym int32
	var yn, a7, hD, hE, yo, kg, kh, yp, yq, yr, ki, kj, kk, kl, km, kn int32
	var ko, kp, ys, yt, ck, kq, kr, J, ks, kt, ku, f, hF, kv, kw, kx int32
	var g, ky, hG, kz, yu, yv, c, kA, yw, yx, kB, kC, yy, yz, kD, kE int32
	var kF, yA, yB, kG, fR, fS, yC, yD, cl, d9, yE, yF, yG, yH, cm, yI int32
	var kH, a8, kI, kJ, kK, kL, yJ, yK, yL, kM, yM, yN, kN, kO, kP, kQ int32
	var kR, ea, yO, yP, yQ, yR, aJ, yS, yT, yU, yV, kS, yW, yX, kT, kU int32
	var kV, kW, hH, kX, yY, yZ, cn, eb, y0, y1, y2, y3, co, y4, kY, ec int32
	var kZ, k0, k1, k2, hI, y5, y6, a9, k3, k4, y7, y8, y9, k5, za, zb int32
	var k6, k7, k8, k9, hJ, la, zc, zd, cp, ed, ze, zf, zg, zh, cq, zi int32
	var lb, ee, lc, ld, le, lf, hK, zj, zk, ba, lg, lh, zl, zm, zn, li int32
	var zo, zp, lj, lk, ll, lm, hL, fT, zq, zr, cr, ef, zs, zt, zu, zv int32
	var cs, zw, ln, bb, lo, lp, lq, lr, zx, zy, zz, ls, zA, zB, lt, lu int32
	var lv, lw, hM, fU, zC, zD, ct, eg, zE, zF, zG, zH, cu, zI, lx, bc int32
	var ly, lz, lA, lB, zJ, zK, zL, lC, zM, zN, lD, lE, lF, lG, hN, fV int32
	var zO, zP, cv, eh, zQ, zR, zS, zT, cw, lH, zU, lI, bd, lJ, lK, lL int32
	var lM, zV, zW, zX, lN, zY, zZ, lO, lP, lQ, lR, hO, fW, z0, z1, cx int32
	var ei, z2, z3, z4, z5, cy, z6, lS, be, lT, lU, lV, lW, z7, z8, z9 int32
	var lX, Aa, Ab, lY, lZ, l1, l2, l3, ej, Ac, Ad, Ae, Af, aK, Ag, Ah int32
	var Ai, Aj, l4, Ak, Al, l5, l6, l7, l8, l9, ek, Am, An, Ao, Ap, aL int32
	var Aq, Ar, As, At, ma, Au, Av, mb, mc, md, me, hP, fX, Aw, Ax, cz int32
	var el, Ay, Az, AA, AB, cA, AC, mf, bf, mg, mh, mi, mj, AD, AE, AF int32
	var mk, AG, AH, ml, mm, mn, mo, hQ, fY, AI, AJ, cB, em, AK, AL, AM int32
	var AN, cC, AO, mp, bg, mq, mr, ms, mt, AP, AQ, AR, mu, AS, AT, mv int32
	var mw, mx, my, hR, fZ, AU, AV, cD, en, AW, AX, AY, AZ, cE, A0, mz int32
	var bh, mA, mB, mC, mD, A1, A2, A3, mE, A4, A5, mF, mG, mH, mI, hS int32
	var f0, A6, A7, cF, eo, A8, A9, Ba, Bb, cG, Bc, mJ, bi, mK, mL, mM int32
	var mN, Bd, Be, Bf, mO, Bg, Bh, mP, mQ, mR, hT, f1, Bi, Bj, cH, ep int32
	var Bk, Bl, Bm, Bn, cI, Bo, mS, bj, mT, mU, mV, mW, Bp, Bq, Br, mX int32
	var Bs, Bt, mY, mZ, m0, hU, f2, Bu, Bv, cJ, eq, Bw, Bx, By, Bz, cK int32
	var BA, m1, bk, m2, m3, m4, m5, BB, BC, BD, m6, BE, BF, m7, m8, m9 int32
	var hV, f3, BG, BH, cL, er, BI, BJ, BK, BL, cM, BM, na, bl, nb, nc int32
	var nd, ne, BN, BO, BP, nf, BQ, BR, ng, nh, ni, hW, f4, BS, BT, cN int32
	var es, BU, BV, BW, BX, cO, BY, nj, bm, nk, nl, nm, nn, BZ, B0, B1 int32
	var no, B2, B3, np, nq, nr, hX, f5, B4, B5, cP, et, B6, B7, B8, B9 int32
	var cQ, Ca, ns, bn, nt, nu, nv, nw, Cb, Cc, Cd, nx, Ce, Cf, ny, nz int32
	var nA, hY, Cg, Ch, bo, Ci, nB, Cj, Ck, Cl, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, Cm, Cn, aM, Co, nK, Cp, nL, Cq, Cr, cR, nM, nN, Cs, nO int32
	var f6, nP, nQ, nR, nS, Ct, Cu, cS, H, nT, nU, nV, nW, h, nX, nY int32
	var nZ, n0, i, n1, n2, hZ, n3, Cv, Cw, d, n4, n5, Cx, Cy, n6, n7 int32
	var n8, Cz, CA, n9, oa, ob, CB, CC, oc, f7, f8, CD, CE, cT, eu, CF int32
	var CG, CH, CI, cU, CJ, od, bp, oe, of, og, oh, CK, CL, CM, oi, CN int32
	var CO, oj, ok, ol, h0, f9, CP, CQ, cV, ev, CR, CS, CT, CU, cW, CV int32
	var om, bq, on, oo, op, oq, CW, CX, CY, or, CZ, C0, os, ot, ou, h1 int32
	var ga, C1, C2, cX, ew, C3, C4, C5, C6, cY, C7, ov, br, ow, ox, oy int32
	var oz, C8, C9, Da, oA, Db, Dc, oB, oC, oD, h2, gb, Dd, De, cZ, ex int32
	var Df, Dg, Dh, Di, c0, Dj, oE, bs, oF, oG, oH, oI, Dk, Dl, Dm, oJ int32
	var Dn, Do, oK, oL, oM, h3, gc, Dp, Dq, c1, ey, Dr, Ds, Dt, Du, bt int32
	var Dv, Dw, h4, oN, oO, bu, oP, oQ, oR, oS, Dx, Dy, Dz, oT, DA, DB int32
	var oU, oV, oW, oX, ez, DC, DD, DE, DF, aN, DG, DH, DI, DJ, oY, DK int32
	var DL, oZ, o0, o1, o2, eA, DM, DN, DO, DP, aO, DQ, DR, DS, DT, o3 int32
	var DU, DV, o4, o5, o6, h5, gd, DW, DX, c2, eB, DY, DZ, D0, D1, c3 int32
	var D2, o7, bv, o8, o9, pa, pb, D3, D4, D5, pc, D6, D7, pd, pe, pf int32
	var h6, ge, D8, D9, c4, eC, Ea, Eb, Ec, Ed, c5, Ee, pg, bw, ph, pi int32
	var pj, pk, Ef, Eg, Eh, pl, Ei, Ej, pm, pn, po, h7, gf, Ek, El, c6 int32
	var eD, Em, En, Eo, Ep, c7, Eq, pp, bx, pq, pr, ps, pt, Er, Es, Et int32
	var pu, Eu, Ev, pv, pw, px, h8, gg, Ew, Ex, c8, eE, Ey, Ez, EA, EB int32
	var c9, EC, py, by, pz, pA, pB, pC, ED, EE, EF, pD, EG, EH, pE, pF int32
	var pG, h9, gh, EI, EJ, da, eF, EK, EL, EM, EN, db, EO, pH, bz, pI int32
	var pJ, pK, pL, EP, EQ, ER, pM, ES, ET, pN, pO, pP, ia, gi, EU, EV int32
	var dc, eG, EW, EX, EY, EZ, dd, E0, pQ, bA, pR, pS, pT, pU, E1, E2 int32
	var E3, pV, E4, E5, pW, pX, pY, pZ, eH, E6, E7, E8, E9, aP, Fa, Fb int32
	var Fc, Fd, p0, Fe, Ff, p1, p2, p3, ib, eI, Fg, Fh, Fi, Fj, de, Fk int32
	var ic, Fl, Fm, bB, p4, p5, Fn, Fo, Fp, p6, Fq, Fr, p7, p8, p9, id int32
	var eJ, Fs, Ft, Fu, Fv, df, Fw, ie, Fx, Fy, bC, qa, qb, Fz, FA, FB int32
	var qc, FC, FD, qd, qe, qf, qg, eK, FE, FF, FG, FH, aQ, FI, FJ, FK int32
	var FL, qh, FM, FN, qi, qj, qk, ig, FO, FP, bD, FQ, ql, FR, FS, FT int32
	var qm, qn, qo, qp, qq, qr, qs, qt, FU, FV, aR, FW, qu, FX, qv, FY int32
	var FZ, dg, qw, qx, F0, qy, gj, qz, qA, qB, qC, F1, F2, dh, qD, qE int32
	var K, ih, qF, qG, qH, z, ii, qI, qJ, qK, A, qL, ij, qM, F3, F4 int32
	var q, ik, qN, F5, F6, qO, qP, F7, F8, qQ, qR, qS, F9, Ga, qT, gk int32
	var qU, Gb, Gc, di, eL, Gd, Ge, Gf, Gg, dj, gl, Gh, qV, eM, qW, qX int32
	var qY, qZ, il, Gi, Gj, bE, q0, q1, Gk, Gl, Gm, q2, Gn, Go, q3, q4 int32
	var q5, im, q6, Gp, Gq, dk, eN, Gr, Gs, Gt, Gu, dl, q7, Gv, q8, eO int32
	var q9, ra, rb, rc, in, Gw, Gx, bF, rd, re, Gy, Gz, GA, rf, GB, GC int32
	var rg, rh, ri, rj, eP, GD, GE, GF, GG, aS, GH, GI, GJ, GK, rk, GL int32
	var GM, rl, rm, rn, io, GN, GO, bG, GP, ro, GQ, GR, GS, rp, rq, rr int32
	var rs, rt, ru, rv, rw, GT, GU, dm, I, rx, ry, rz, rA, gm, j, bH int32
	var rB, rC, rD, k, gn, ip, iq, rE, GV, GW, e, GX, GY, rF, rG, GZ int32
	var G2, rH, rI, rJ, G8, G9, rK, gp, ir, Ha, Hb, dn, eQ, Hc, Hd, He int32
	var Hf, do, Hg, rL, bI, rM, rN, rO, rP, Hh, Hi, Hj, rQ, Hk, Hl, rR int32
	var rS, rT, rU, eR, Hm, Hn, Ho, Hp, aT, Hq, Hr, Hs, Ht, rV, Hu, Hv int32
	var rW, rX, rY, rZ, is, Hw, Hx, dp, eS, Hy, Hz, HA, HB, bJ, gq, HC int32
	var HD, it, r0, r1, bK, r2, r3, r4, r5, HE, HF, HG, r6, HH, HI, r7 int32
	var r8, r9, sa, iu, HJ, HK, dq, eT, HL, HM, HN, HO, dr, HP, sb, bL int32
	var sc, sd, se, sf, HQ, HR, HS, sg, HT, HU, sh, si, sj, sk, iv, HV int32
	var HW, ds, eU, HX, HY, HZ, H0, dt, sl, H1, sm, bM, sn, so, sp, sq int32
	var H2, H3, H4, sr, H5, H6, ss, st, su, sv, iw, H7, H8, du, eV, H9 int32
	var Ia, Ib, Ic, dv, gr, Id, sw, bN, sx, sy, sz, sA, Ie, If, Ig, sB int32
	var Ih, Ii, sC, sD, sE, sF, ix, Ij, Ik, dw, eW, Il, Im, In, Io, dx int32
	var Ip, sG, bO, sH, sI, sJ, sK, Iq, Ir, Is, sL, It, Iu, sM, sN, sO int32
	var sP, iy, Iv, Iw, dy, eX, Ix, Iy, Iz, IA, dz, sQ, IB, sR, bP, sS int32
	var sT, sU, sV, IC, ID, IE, sW, IF, IG, sX, sY, sZ, s0, iz, IH, II int32
	var dA, eY, IJ, IK, IL, IM, dB, gs, IN, s1, bQ, s2, s3, s4, s5, IO int32
	var IP, IQ, s6, IR, IS, s7, s8, s9, ta, iA, IT, IU, dC, eZ, IV, IW int32
	var IX, IY, dD, IZ, tb, bR, tc, td, te, tf, I0, I1, I2, tg, I3, I4 int32
	var th, ti, tj, tk, iB, I5, I6, dE, e0, I7, I8, I9, Ja, dF, tl, Jb int32
	var tm, bS, tn, to, tp, tq, Jc, Jd, Je, tr, Jf, Jg, ts, tt, tu, tv int32
	var iC, Jh, Ji, dG, e1, Jj, Jk, Jl, Jm, dH, gt, Jn, tw, bT, tx, ty int32
	var tz, tA, Jo, Jp, Jq, tB, Jr, Js, tC, tD, tE, tF, iD, Jt, Ju, dI int32
	var e2, Jv, Jw, Jx, Jy, dJ, Jz, tG, bU, tH, tI, tJ, tK, JA, JB, JC int32
	var tL, JD, JE, tM, tN, tO, tP, iE, JF, JG, dK, e3, JH, JI, JJ, JK int32
	var dL, tQ, JL, tR, bV, tS, tT, tU, tV, JM, JN, JO, tW, JP, JQ, tX int32
	var tY, tZ, t0, e4, JR, JS, JT, JU, aU, JV, JW, JX, JY, t1, JZ, J0 int32
	var t2, t3, t4, t5, t6, e5, J1, J2, J3, J4, dM, J5, t7, J6, J7, bW int32
	var t8, t9, J8, J9, Ka, ua, Kb, Kc, ub, uc, ud, ue, uf, e6, Kd, Ke int32
	var Kf, Kg, dN, Kh, ug, Ki, Kj, bX, uh, ui, Kk, Kl, Km, uj, Kn, Ko int32
	var uk, ul, um, un, iF, Kp, Kq, bY, Kr, uo, up, Ks, Kt, Ku, uq, ur int32
	var us, ut, uu, uv, uw, ux, Kv, Kw, aV, Kx, uy, Ky, uz, Kz, KA, dO int32
	var iG, uA, uB, KB, uC, gu, uD, uE, uF, uG, dP, uH, uI, KC, KD, KE int32
	var uJ, uK, B, C, D, E, F, G, y, al, am, an, ao, ap, e7, e8 int32
	var e9, fa, fb, fc, dQ, dR, dS, dT, dU, dV, dW, uL, gv, gw, gx, gy int32
	var uM, uN, uO, uP, uQ, gz, uR, uS, uT, uU, uV, gA, t, u, v, w int32
	var x, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va int32
	var vb, vc, aE, aF, aG, aH, aI, V, W, X, Y, Z, aa, vd, gB, gC int32
	var gD, gE, bZ, b0, b1, gF, ve, vf, vg, b2, b3, b4, b5, b6, L, N int32
	var O, P, Q, vh, l, n, o, p, dX, dY, dZ, d0, d1, d2, vi, iH int32
	var iI, iJ, iK, iL, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, fd, fe, ff, fg, fh, fi, fj, fk, vj, vk, iM, vl, vm, vn, vo int32
	var iN, gG, gH, gI, gJ, gK, gL, gM, vp, vq, vr, vs, vt, vu, vv, vw int32
	var vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM int32
	var vN, vO, vP, vQ, vR, vS, vT, vU, vV, gN, gO, KF, KG, KH, KI, iO int32
	var iP, iQ, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, wd, we, wf, wg, ab, ac, ad, S, ae, af, ag, ah, ai int32
	var aj, wh, wi, aW, aX, aY, aZ, a0, a1, a2, a3, a4, wj, wk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, gP, gQ, gR, gS, gT, gU, gV, gW, wl, wm int32
	var ft, fu, fv, fw, fx, fy, fz, gX, gY, gZ, g0, g1, g2, g3, wn, wo int32
	var b7, b8, b9, ca, cb, cc, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy int32
	var wz, KJ, KK, KL, iR, iS, wA, wB, wC, wD, wE, r, s, KM, wF, KN int32
	var KO, iT, wG, g4, KP, wH, wI, KQ, KR, KS, KT, KU, KV, wJ, iU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wT, yo, yI, yS, y4, zi, zw, zI, zU, z6, Ag, Aq, AC, AO, A0, Bc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bo, BA, BM, BY, Ca, Ci, CJ, CV, C7, Dj, Dv, DG, DQ, D2, Ee, Eq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EC, EO, E0, Fa, Fk, Fw, FI, FQ, Gh, Gv, GH, GP, Hg, Hq, HC, HP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H1, Id, Ip, IB, IN, IZ, Jb, Jn, Jz, JL, JV, J5, Kh, Kr, KI
	wK = m.G0
	b = wK - 272
	m.G0 = b
	wL = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[54])))
	if iV == 0 {
		goto ds
	}
	if iV != l0 {
		goto dt
	}
	iU = 0
I:
	m.G0 = b + 272
	return iU
ds:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iW {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iW + 1
du:
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[54]))) = l0
	fA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[55]))) = fA
	g5 = 0
	if fA != 0 {
		goto dv
	}
	r = g5
	s = 1
b:
	KM = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[54])))
	if wF == 0 {
		goto dw
	}
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[55])))
	if r^1|base.B2i32(KO == 0) != 0 {
		g4 = wF
		goto dx
	}
	iT = m.G1
	Fn11997(m, iT+17774, s, iT+1590)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[54])))
	if wG == 0 {
		goto m
	}
	g4 = wG
dx:
	KP = m.G1
	*(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[54]))) = 0
	wH = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < wH {
		goto m
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = wI
	if wI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
m:
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[54])))
	if KV != 0 {
		goto dy
	}
	wJ = -1
dz:
	iU = wJ
	goto I
dt:
	wM = m.G1
	wN = m.G6
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	m.Env.PyErr_SetString(m, wO, wM+92823)
	a = m.M
	iU = -1
	goto I
dv:
	iY = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < iY {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = iY + 1
dA:
	iZ = m.G1
	i0 = m.Env.PyImport_AddModuleRef(m, iZ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[56]))) = i0
	if i0 == 0 {
		r = g5
		s = 1
		goto b
	}
	i1 = m.G1
	i2 = m.Env.PyImport_AddModuleRef(m, i1+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[57]))) = i2
	if i2 == 0 {
		r = g5
		s = 1
		goto b
	}
	i3 = 0
	g6 = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[54])))
	wQ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
	wR = m.Env.PyObject_SetAttrString(m, wP, g6+79331, wQ)
	a = m.M
	if !(i3 <= wR) {
		r = i3
		s = 1
		goto b
	}
	wS = m.G7
	g7 = *(*int32)(unsafe.Add(a, uint32(wS)))
	if g7&-65536 == 51314688 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(g7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(g7)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g8 + 17779
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8 + 50919
	i4 = b + 64
	wT = m.Env.PyOS_snprintf(m, i4, int32(200), g8+70480, b+32)
	a = m.M
	i5 = 1
	g9 = 0
	wU = m.Env.PyErr_WarnEx(m, g9, i4, i5)
	a = m.M
	if wU < g9 {
		r = g9
		s = i5
		goto b
	}
dB:
	i6 = 0
	wV = m.G1
	i7 = m.Env.PyTuple_New(m, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[58]))) = i7
	if i7 == 0 {
		r = i6
		s = 1
		goto b
	}
	i8 = 0
	i9 = m.G1
	ja = m.Env.PyBytes_FromStringAndSize(m, i9+99017, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[59]))) = ja
	if ja == 0 {
		r = i8
		s = 1
		goto b
	}
	jb = 0
	jc = m.G1
	jd = m.Env.PyUnicode_FromStringAndSize(m, jc+99017, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[60]))) = jd
	if jd == 0 {
		r = jb
		s = 1
		goto b
	}
	ha = 0
	T = m.Env.PyBytes_FromStringAndSize(m, ha, int32(2940))
	a = m.M
	if T == ha {
		r = ha
		s = 1
		goto b
	}
	d3 = T + 16
	je = 0
	jf = je
	hb = je
dC:
	wW = m.G1
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(wW+678320+hb))))
	cd = jf
	fB = wX | 65280
	a5 = hb + 1
dD:
	if fB&1 == 0 {
		goto dE
	}
	wY = m.G1
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(wY+678320+a5))))
	*(*uint8)(unsafe.Add(a, uint32(d3+cd))) = uint8(wZ)
	jg = 1
	fD = cd + jg
	fE = a5 + jg
dF:
	if 2940 <= uint32(fD) {
		goto dG
	}
	if fB&512 == 0 {
		jf = fD
		hb = fE
		goto dC
	}
	cd = fD
	fB = int32(uint32(fB) >> 1)
	a5 = fE
	goto dD
dG:
	if fE != 1687 {
		goto dH
	}
	hg = 0
	hh = hg
	fF = hg
	hi = hg
dI:
	w3 = m.G1
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(w3+677632+fF))))
	jk = w4 & 511
	jl = 0
	fG = m.Env.PyUnicode_DecodeUTF8(m, d3+hh, jk, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fG
	if fG == jl {
		fH = fG
		goto J
	}
	if uint32(hi) < 8 {
		fH = fG
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fH = w5
J:
	if fH != 0 {
		goto dJ
	}
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto K
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	wE = 1
dK:
	r = 0
	s = wE
	goto b
dE:
	jh = a5 + 2
	w0 = m.G1
	ji = w0 + 678320 + a5
	jj = int32(*(*int8)(unsafe.Add(a, uint32(ji))))
	hc = jj & 255
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ji+1))))
	if jj <= -1 {
		goto dL
	}
	hd = jh
	fC = d4
	he = hc
L:
	hf = fC + 3
	if hf == 0 {
		goto dM
	}
	base.MemoryCopy(m, d3+cd, d3+(cd-(he+fC))+-3, hf)
dM:
	fD = hf + cd
	fE = hd
	goto dF
dL:
	if !(base.I32_extend8_s(d4) < 0) {
		hd = jh
		fC = d4 & 31
		he = d4<<2&384 + hc
		goto L
	}
	w1 = m.G1
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(w1+678320+a5+2))))
	hd = a5 + 3
	fC = w2
	he = d4<<7&16256 + hc
	goto L
M:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = wC
	s = wD
	goto b
dH:
	KJ = m.G1
	KK = m.G6
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	m.Env.PyErr_SetString(m, KL, KJ+69012)
	a = m.M
	iR = 1
	iS = 0
	wA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wA {
		r = iS
		s = iR
		goto b
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wB
	if wB != 0 {
		r = iS
		s = iR
		goto b
	}
	wC = iS
	wD = iR
	goto M
dN:
	hj = jo
	fI = -80
dO:
	jq = m.G1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(jq+678240+fI+80))))
	jr = w7 & 31
	js = m.Env.PyBytes_FromStringAndSize(m, d3+hj, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq+1004404+fI+992))) = js
	if js != 0 {
		goto dP
	}
	hk = 1
	hl = 0
	jt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jt {
		r = hl
		s = hk
		goto b
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ju
	if ju == 0 {
		wC = hl
		wD = hk
		goto M
	}
	r = hl
	s = hk
	goto b
dJ:
	w6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(w6+1004404+fF+312))) = fH
	jo = hh + jk
	jp = hi + 1
	if jp != 150 {
		hh = jo
		fF = fF + 4
		hi = jp
		goto dI
	}
	goto dN
dQ:
	jw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jw {
		goto N
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jx
	if jx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	hm = 312
dR:
	jy = 1
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8+1004404+hm)))
	xa = m.Env.PyObject_Hash(m, w9)
	a = m.M
	if xa == -1 {
		wE = jy
		goto dK
	}
	jz = hm + 4
	if jz != 992 {
		hm = jz
		goto dR
	}
	fJ = 0
	xb = m.G1
	jA = m.Env.PyLong_FromLong(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[61]))) = jA
	if jA == fJ {
		r = fJ
		s = jy
		goto b
	}
	jB = 1
	xc = m.G1
	jC = m.Env.PyLong_FromLong(m, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[62]))) = jC
	if jC == 0 {
		r = fJ
		s = jB
		goto b
	}
	xd = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xd
	jD = 1
	d5 = m.Env.PyTuple_Pack(m, jD, b+16)
	a = m.M
	if d5 == 0 {
		goto dS
	}
	jE = m.G1
	jF = Fn11984(m, 0, jE+873312, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[63]))) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jG {
		jI = jF
		goto dT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jH
	if jH != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dU:
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[63])))
	jI = xf
dT:
	if jI != 0 {
		goto O
	}
dS:
	xg = m.Env.PyErr_Occurred(m)
	a = m.M
	if xg == 0 {
		goto O
	}
	r = jD
	s = 1
	goto b
dP:
	jv = fI + 4
	if jv != 0 {
		hj = hj + jr
		fI = jv
		goto dO
	}
	goto dQ
O:
	xh = m.Env.PyErr_Occurred(m)
	a = m.M
	if xh != 0 {
		goto n
	}
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[64])))
	if xj == 0 {
		goto dV
	}
	hn = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[54])))
	xl = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[65])))
	xm = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[66])))
	xn = m.Env.PyObject_SetAttr(m, xk, xl, xm)
	a = m.M
	if xn < 0 {
		goto n
	}
dV:
	ho = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ho == 0 {
		goto n
	}
	xo = m.G1
	xp = m.Env.PyDict_GetItemString(m, ho, xo+17779)
	a = m.M
	if xp != 0 {
		goto dW
	}
	jJ = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[54])))
	xr = m.Env.PyDict_SetItemString(m, ho, jJ+17779, xq)
	a = m.M
	if xr < 0 {
		goto n
	}
dW:
	xs = Fn11985(m)
	a = m.M
	if xs < 0 {
		goto n
	}
	xt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xt
	jK = 1
	xu = m.G1
	jL = m.Env.PyTuple_FromArray(m, b+64, jK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[67]))) = jL
	if jL != 0 {
		goto dX
	}
	r = jK
	s = 1
	goto b
n:
	wz = 1
	r = wz
	s = wz
	goto b
dX:
	xv = Fn11986(m)
	a = m.M
	if xv < 0 {
		goto n
	}
	xw = Fn11987(m)
	a = m.M
	if xw < 0 {
		goto n
	}
	hp = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	xy = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xy
	a6 = 1
	xz = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[70])))
	R = Fn11988(m, xz, b+64)
	a = m.M
	if R == 0 {
		r = a6
		s = 33
		goto b
	}
	jM = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[69])))
	cf = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[68])))
	xA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(xA)+72))
	if jN == 0 {
		goto dY
	}
	xB = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, R, cf)
	a = m.M
	hq = xB
dZ:
	if hq != 0 {
		cg = hq
		goto d0
	}
	xD = m.G4
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_ExceptionMatches(m, xE)
	a = m.M
	if xF == 0 {
		gO = cf
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	hr = 0
	jO = m.Env.PyModule_GetName(m, R)
	a = m.M
	if jO == hr {
		goto P
	}
	d6 = m.Env.PyUnicode_FromString(m, jO)
	a = m.M
	if d6 == 0 {
		goto P
	}
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[71])))
	fK = m.Env.PyUnicode_Concat(m, d6, xH)
	a = m.M
	if fK == 0 {
		jP = d6
		goto Q
	}
	hs = m.Env.PyUnicode_Concat(m, fK, cf)
	a = m.M
	if hs != 0 {
		goto d1
	}
	ht = d6
	fL = hr
	hu = 0
	hv = fK
R:
	Fn11982(m, hu)
	a = m.M
	Fn11982(m, hv)
	a = m.M
	Fn11982(m, ht)
	a = m.M
	if fL == 0 {
		gO = cf
		goto u
	}
	cg = fL
d0:
	jR = 0
	jS = 33
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[55])))
	xL = m.Env.PyDict_SetItem(m, xK, cf, cg)
	a = m.M
	if jR <= xL {
		goto d2
	}
	vL = jS
	vM = cg
	vN = R
	vO = 0
	vP = jR
d3:
	vQ = vL
	vR = vM
	vS = vN
	vT = vO
	vU = vP
	vV = 0
d4:
	gN = 0
	ab = vQ
	ac = vR
	ad = gN
	S = vS
	ae = vT
	af = gN
	ag = gN
	ah = vU
	ai = vV
	aj = gN
h:
	wh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < wh {
		goto S
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = wi
	if wi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if ac == 0 {
		fl = ab
		fm = ad
		fn = ae
		fo = af
		fp = ag
		fq = ah
		fr = ai
		fs = aj
		goto z
	}
	aW = ab
	aX = ac
	aY = ad
	aZ = ae
	a0 = af
	a1 = ag
	a2 = ah
	a3 = ai
	a4 = aj
r:
	wj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < wj {
		fl = aW
		fm = aY
		fn = aZ
		fo = a0
		fp = a1
		fq = a2
		fr = a3
		fs = a4
		goto z
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = wk
	if wk != 0 {
		fl = aW
		fm = aY
		fn = aZ
		fo = a0
		fp = a1
		fq = a2
		fr = a3
		fs = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	fl = aW
	fm = aY
	fn = aZ
	fo = a0
	fp = a1
	fq = a2
	fr = a3
	fs = a4
z:
	if fp == 0 {
		ft = fl
		fu = fm
		fv = fn
		fw = fo
		fx = fq
		fy = fr
		fz = fs
		goto A
	}
	gP = fl
	gQ = fm
	gR = fn
	gS = fo
	gT = fp
	gU = fq
	gV = fr
	gW = fs
d5:
	wl = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < wl {
		ft = gP
		fu = gQ
		fv = gR
		fw = gS
		fx = gU
		fy = gV
		fz = gW
		goto A
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = wm
	if wm != 0 {
		ft = gP
		fu = gQ
		fv = gR
		fw = gS
		fx = gU
		fy = gV
		fz = gW
		goto A
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	ft = gP
	fu = gQ
	fv = gR
	fw = gS
	fx = gU
	fy = gV
	fz = gW
A:
	if fw == 0 {
		b7 = ft
		b8 = fu
		b9 = fv
		ca = fx
		cb = fy
		cc = fz
		goto B
	}
	gX = ft
	gY = fu
	gZ = fv
	g0 = fw
	g1 = fx
	g2 = fy
	g3 = fz
d6:
	wn = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < wn {
		b7 = gX
		b8 = gY
		b9 = gZ
		ca = g1
		cb = g2
		cc = g3
		goto B
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = wo
	if wo != 0 {
		b7 = gX
		b8 = gY
		b9 = gZ
		ca = g1
		cb = g2
		cc = g3
		goto B
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	b7 = gX
	b8 = gY
	b9 = gZ
	ca = g1
	cb = g2
	cc = g3
B:
	if cc == 0 {
		goto C
	}
	wp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wp {
		goto C
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wq
	if wq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
C:
	if b8 == 0 {
		goto D
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wr {
		goto D
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ws
	if ws != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	if cb == 0 {
		goto E
	}
	wt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wt {
		goto E
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = wu
	if wu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < wv {
		goto F
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ww
	if ww != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if b9 == 0 {
		r = a6
		s = b7
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < wx {
		r = a6
		s = b7
		goto b
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = wy
	if wy != 0 {
		r = a6
		s = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	r = a6
	s = b7
	goto b
dY:
	xC = m.Env.PyObject_GetAttr(m, R, cf)
	a = m.M
	hq = xC
	goto dZ
T:
	wg = 0
	ab = v8
	ac = wg
	ad = v9
	S = wa
	ae = wb
	af = wc
	ag = wg
	ah = wd
	ai = we
	aj = wf
	goto h
U:
	v7 = 0
	v8 = v1
	v9 = v2
	wa = v3
	wb = v4
	wc = v7
	wd = v5
	we = v6
	wf = v7
	goto T
V:
	v0 = 0
	v1 = vW
	v2 = v0
	v3 = vX
	v4 = vY
	v5 = vZ
	v6 = v0
	goto U
G:
	vW = iO
	vX = iP
	vY = iQ
	vZ = 0
	goto V
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	KF = m.G1
	KG = m.G3
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	KI = m.Env.PyErr_Format(m, KH, KF+88282, b)
	a = m.M
	iO = 33
	iP = R
	iQ = 0
	goto G
Q:
	jQ = 0
	ht = jP
	fL = hr
	hu = jQ
	hv = jQ
	goto R
P:
	jP = 0
	goto Q
d1:
	xI = m.Env.PyImport_GetModule(m, hs)
	a = m.M
	ht = d6
	fL = xI
	hu = hs
	hv = fK
	goto R
d2:
	jT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jT {
		goto W
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jU
	if jU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
W:
	xM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(xM)+72))
	if jV == 0 {
		goto d7
	}
	xN = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, R, ce)
	a = m.M
	hw = xN
d8:
	if hw != 0 {
		ch = hw
		goto X
	}
	xP = m.G4
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_ExceptionMatches(m, xQ)
	a = m.M
	if xR != 0 {
		goto d9
	}
	gO = ce
	goto u
d7:
	xO = m.Env.PyObject_GetAttr(m, R, ce)
	a = m.M
	hw = xO
	goto d8
X:
	jZ = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[55])))
	xX = m.Env.PyDict_SetItem(m, xW, ce, ch)
	a = m.M
	if jZ <= xX {
		goto ea
	}
	ci = 0
	ab = jS
	ac = ch
	ad = ci
	S = R
	ae = ci
	af = jZ
	ag = ci
	ah = ci
	ai = ci
	aj = ci
	goto h
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	hx = 0
	jW = m.Env.PyModule_GetName(m, R)
	a = m.M
	if jW == hx {
		goto Y
	}
	d7 = m.Env.PyUnicode_FromString(m, jW)
	a = m.M
	if d7 == 0 {
		goto Y
	}
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[71])))
	fM = m.Env.PyUnicode_Concat(m, d7, xT)
	a = m.M
	if fM == 0 {
		jX = d7
		goto Z
	}
	hy = m.Env.PyUnicode_Concat(m, fM, ce)
	a = m.M
	if hy != 0 {
		goto eb
	}
	fN = hx
	hz = 0
	hA = d7
	hB = fM
aa:
	Fn11982(m, hz)
	a = m.M
	Fn11982(m, hB)
	a = m.M
	Fn11982(m, hA)
	a = m.M
	if fN != 0 {
		ch = fN
		goto X
	}
	gO = ce
	goto u
Z:
	jY = 0
	fN = hx
	hz = jY
	hA = jX
	hB = jY
	goto aa
Y:
	jX = 0
	goto Z
eb:
	xU = m.Env.PyImport_GetModule(m, hy)
	a = m.M
	fN = xU
	hz = hy
	hA = d7
	hB = fM
	goto aa
ea:
	j0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j0 {
		goto ab
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j1
	if j1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ab:
	j2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j2 {
		goto ac
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j3
	if j3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	d8 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x1
	x2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x2
	cj = Fn11989(m, b+64, 5)
	a = m.M
	if cj == 0 {
		r = a6
		s = 35
		goto b
	}
	fO = 0
	j4 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[55])))
	x4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[77])))
	x5 = m.Env.PyDict_SetItem(m, x3, x4, cj)
	a = m.M
	if !(fO <= x5) {
		iO = 35
		iP = cj
		iQ = fO
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto ad
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ad:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		r = a6
		s = 37
		goto b
	}
	fP = 37
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[68])))
	aD = Fn11990(m, x7)
	a = m.M
	if aD == 0 {
		iO = fP
		iP = ak
		iQ = fO
		goto G
	}
	fQ = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[58])))
	j7 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[72])))
	x9 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[78])))
	ya = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[79])))
	U = Fn11991(m, aD, x8, j7, j7, ak, x9, ya)
	a = m.M
	if U == 0 {
		vL = fP
		vM = aD
		vN = ak
		vO = fO
		vP = 0
		goto d3
	}
	yb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yc = m.G23
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[58])))
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[80])))
	if yb != yc {
		goto ec
	}
	yd = m.Env.PyDict_SetItem(m, U, ka, j9)
	a = m.M
	kb = yd
ed:
	kc = 0
	if kc <= kb {
		goto ee
	}
	hD = 43
	hE = kc
ae:
	vp = hD
	vq = aD
	vr = ak
	vs = hE
	vt = U
	vu = 0
ef:
	vv = vp
	vw = vq
	vx = vr
	vy = vs
	vz = vt
	vA = vu
	vB = 0
eg:
	vC = vv
	vD = vw
	vE = 0
	vF = vx
	vG = vy
	vH = vz
	vI = vA
	vJ = vB
eh:
	vK = 0
	ab = vC
	ac = vD
	ad = vE
	S = vF
	ae = vG
	af = vK
	ag = vH
	ah = vI
	ai = vJ
	aj = vK
	goto h
ec:
	ye = m.Env.PyObject_SetItem(m, U, ka, j9)
	a = m.M
	kb = ye
	goto ed
ei:
	yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kg = 0
	kh = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[55])))
	yq = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[72])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, a7)
	a = m.M
	if yr < kg {
		gG = fP
		gH = aD
		gI = kg
		gJ = ak
		gK = a7
		gL = U
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ki {
		goto af
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kj
	if kj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
af:
	kk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kk {
		goto ag
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kl
	if kl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < km {
		goto ah
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kn
	if kn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	ko = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ko {
		goto ai
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kp
	if kp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[72])))
	ck = Fn11990(m, yt)
	a = m.M
	if ck != 0 {
		goto ej
	}
	r = 1
	s = 57
	goto b
ee:
	yf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yg = m.G23
	yh = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[81])))
	if yf != yg {
		goto ek
	}
	yi = m.G5
	yj = m.Env.PyDict_SetItem(m, U, kd, yi)
	a = m.M
	ke = yj
el:
	hC = 0
	if hC <= ke {
		goto em
	}
	hD = 46
	hE = hC
	goto ae
ek:
	yk = m.G5
	yl = m.Env.PyObject_SetItem(m, U, kd, yk)
	a = m.M
	ke = yl
	goto el
em:
	kf = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[72])))
	yn = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[58])))
	a7 = Fn11992(m, aD, ym, yn, U, ak, 1)
	a = m.M
	if a7 != 0 {
		goto ei
	}
	hD = fP
	hE = hC
	goto ae
v:
	gM = 0
	ab = gG
	ac = gH
	ad = gI
	S = gJ
	ae = gM
	af = gK
	ag = gL
	ah = gM
	ai = gM
	aj = gM
	goto h
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	kq = 0
	kr = 57
	J = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if J == 0 {
		vW = kr
		vX = ck
		vY = 0
		vZ = kq
		goto V
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ks {
		goto aj
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kt
	if kt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aj:
	ku = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ku {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ku + 1
en:
	f = Fn11993(m, J)
	a = m.M
	if f != 0 {
		goto eo
	}
	hF = 0
	vk = kr
	iM = J
	vl = hF
	vm = hF
	vn = kq
	vo = hF
ep:
	iN = 0
	ab = vk
	ac = iM
	ad = vl
	S = iM
	ae = vm
	af = iN
	ag = iN
	ah = vn
	ai = vo
	aj = iN
	goto h
eo:
	kv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kv {
		goto ak
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kw
	if kw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	kx = 0
	g = Fn11994(m, kx, f)
	a = m.M
	if g != 0 {
		goto eq
	}
	al = 57
	am = J
	an = kx
	ao = f
	ap = 0
k:
	e7 = al
	e8 = am
	e9 = 0
	fa = an
	fb = ao
	fc = ap
w:
	dQ = e7
	dR = e8
	dS = e9
	dT = fa
	dU = fb
	dV = 0
	dW = fc
s:
	uL = 0
	aW = dQ
	aX = dR
	aY = dS
	aZ = uL
	a0 = dT
	a1 = dU
	a2 = uL
	a3 = dV
	a4 = dW
	goto r
t:
	vj = 0
	ab = fd
	ac = vj
	ad = fe
	S = ff
	ae = fg
	af = fh
	ag = fi
	ah = fj
	ai = fk
	aj = vj
	goto h
i:
	fd = aw
	fe = 0
	ff = ax
	fg = ay
	fh = az
	fi = aA
	fj = aB
	fk = aC
	goto t
j:
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
	aC = 0
	goto i
H:
	aq = iH
	ar = iI
	as = iJ
	at = iK
	au = iL
	av = 0
	goto j
q:
	vi = 0
	fd = dX
	fe = dY
	ff = dZ
	fg = d0
	fh = d1
	fi = d2
	fj = vi
	fk = vi
	goto t
a:
	iH = l
	iI = n
	iJ = 0
	iK = o
	iL = p
	goto H
f:
	vh = 0
	aw = L
	ax = N
	ay = vh
	az = O
	aA = P
	aB = vh
	aC = Q
	goto i
o:
	aq = b2
	ar = b3
	as = 0
	at = b4
	au = b5
	av = b6
	goto j
al:
	aw = ve
	ax = g
	ay = 0
	az = c
	aA = f
	aB = vf
	aC = vg
	goto i
p:
	gF = 0
	ab = bZ
	ac = b0
	ad = b1
	S = g
	ae = gF
	af = c
	ag = f
	ah = gF
	ai = gF
	aj = gF
	goto h
x:
	gE = 0
	ab = gB
	ac = gC
	ad = gE
	S = g
	ae = gE
	af = c
	ag = f
	ah = gE
	ai = gE
	aj = gD
	goto h
g:
	vd = 0
	fd = V
	fe = W
	ff = X
	fg = vd
	fh = Y
	fi = Z
	fj = vd
	fk = aa
	goto t
l:
	dX = aE
	dY = aF
	dZ = aG
	d0 = 0
	d1 = aH
	d2 = aI
	goto q
am:
	vc = 0
	ab = u4
	ac = u5
	ad = vc
	S = u6
	ae = u7
	af = u8
	ag = u9
	ah = va
	ai = vb
	aj = vc
	goto h
an:
	u4 = uX
	u5 = uY
	u6 = uZ
	u7 = u0
	u8 = u1
	u9 = u2
	va = u3
	vb = 0
	goto am
c:
	uW = 0
	uX = t
	uY = u
	uZ = v
	u0 = uW
	u1 = w
	u2 = x
	u3 = uW
	goto an
ao:
	r = 1
	s = 169
	goto b
ap:
	gA = 0
	gX = uT
	gY = gA
	gZ = gA
	g0 = uU
	g1 = gA
	g2 = gA
	g3 = uV
	goto d6
aq:
	uT = uR
	uU = uS
	uV = 0
	goto ap
ar:
	gz = 0
	gP = uN
	gQ = gz
	gR = uO
	gS = gz
	gT = uP
	gU = uQ
	gV = gz
	gW = gz
	goto d5
y:
	uM = 0
	aq = gv
	ar = gw
	as = uM
	at = gx
	au = gy
	av = uM
	goto j
as:
	r = 1
	s = 289
	goto b
eq:
	ky = 0
	hG = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[73])))
	yu = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[78])))
	yv = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[82])))
	c = Fn11991(m, g, f, kz, kz, ky, yu, yv)
	a = m.M
	if c == 0 {
		vp = 57
		vq = J
		vr = g
		vs = 0
		vt = f
		vu = ky
		goto ef
	}
	if f == J {
		goto at
	}
	kA = 0
	yw = m.G1
	yx = m.Env.PyDict_SetItemString(m, c, yw+79663, J)
	a = m.M
	if kA <= yx {
		goto at
	}
	B = 57
	C = J
	D = g
	E = c
	F = f
	G = kA
e:
	uX = B
	uY = C
	uZ = D
	u0 = 0
	u1 = E
	u2 = F
	u3 = G
	goto an
d:
	al = y
	am = e
	an = j
	ao = k
	ap = 0
	goto k
at:
	kB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kB {
		goto au
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kC
	if kC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	yy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yz = m.G23
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[58])))
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[80])))
	if yy != yz {
		goto er
	}
	yA = m.Env.PyDict_SetItem(m, c, kF, kE)
	a = m.M
	kG = yA
es:
	fR = 0
	if fR <= kG {
		goto et
	}
	iH = 68
	iI = g
	iJ = fR
	iK = c
	iL = f
	goto H
er:
	yB = m.Env.PyObject_SetItem(m, c, kF, kE)
	a = m.M
	kG = yB
	goto es
et:
	fS = 70
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[69])))
	cl = Fn11990(m, yD)
	a = m.M
	if cl == 0 {
		iH = fS
		iI = g
		iJ = fR
		iK = c
		iL = f
		goto H
	}
	d9 = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[83])))
	yF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[78])))
	yG = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	yH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[84])))
	cm = Fn11995(m, d9+872416, yE, yF, yG, yH)
	a = m.M
	if cm == 0 {
		dX = fS
		dY = cl
		dZ = g
		d0 = fR
		d1 = c
		d2 = f
		goto q
	}
	yI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kH
	a8 = Fn11996(m, cl, b+68, -2147483647, kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kI {
		goto av
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kJ
	if kJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
av:
	kK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kK {
		goto aw
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kL
	if kL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aw:
	if a8 == 0 {
		l = fS
		n = g
		o = c
		p = f
		goto a
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yK = m.G23
	yL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[85])))
	if yJ != yK {
		goto eu
	}
	yM = m.Env.PyDict_SetItem(m, c, kM, a8)
	a = m.M
	kN = yM
ev:
	kO = 0
	if kN < kO {
		gG = fS
		gH = a8
		gI = kO
		gJ = g
		gK = c
		gL = f
		goto v
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kP {
		goto ax
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kQ
	if kQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ax:
	kR = 74
	ea = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[86])))
	yP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[78])))
	yQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[55])))
	yR = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[87])))
	aJ = Fn11995(m, ea+872432, yO, yP, yQ, yR)
	a = m.M
	if aJ == 0 {
		l = kR
		n = g
		o = c
		p = f
		goto a
	}
	yS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yU = m.G23
	yV = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[88])))
	if yT != yU {
		goto ew
	}
	yW = m.Env.PyDict_SetItem(m, c, kS, aJ)
	a = m.M
	kT = yW
ex:
	kU = 0
	if kT < kU {
		gG = kR
		gH = aJ
		gI = kU
		gJ = g
		gK = c
		gL = f
		goto v
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kV {
		goto ay
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kW
	if kW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	hH = 0
	kX = 79
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[69])))
	cn = Fn11990(m, yZ)
	a = m.M
	if cn == hH {
		L = kX
		N = g
		O = c
		P = f
		Q = hH
		goto f
	}
	eb = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[89])))
	y1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[78])))
	y2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[55])))
	y3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[90])))
	co = Fn11995(m, eb+872448, y0, y1, y2, y3)
	a = m.M
	if co != 0 {
		goto ey
	}
	aw = 78
	ax = g
	ay = 0
	az = c
	aA = f
	aB = cn
	aC = hH
	goto i
eu:
	yN = m.Env.PyObject_SetItem(m, c, kM, a8)
	a = m.M
	kN = yN
	goto ev
ew:
	yX = m.Env.PyObject_SetItem(m, c, kS, aJ)
	a = m.M
	kT = yX
	goto ex
ey:
	y4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kY
	ec = Fn11996(m, cn, b+68, -2147483647, kY)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kZ {
		goto az
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k0
	if k0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
az:
	k1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k1 {
		goto aA
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k2
	if k2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aA:
	if ec == 0 {
		l = kX
		n = g
		o = c
		p = f
		goto a
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hI
	y5 = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	a9 = Fn11996(m, y6, b+68, -2147483647, hI)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < k3 {
		goto aB
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = k4
	if k4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aB:
	if a9 == 0 {
		aq = 78
		ar = g
		as = 0
		at = c
		au = f
		av = hI
		goto j
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y8 = m.G23
	y9 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[92])))
	if y7 != y8 {
		goto ez
	}
	za = m.Env.PyDict_SetItem(m, c, k5, a9)
	a = m.M
	k6 = za
eA:
	k7 = 0
	if k7 <= k6 {
		goto eB
	}
	bZ = 78
	b0 = a9
	b1 = k7
	goto p
ez:
	zb = m.Env.PyObject_SetItem(m, c, k5, a9)
	a = m.M
	k6 = zb
	goto eA
eB:
	k8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k8 {
		goto aC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k9
	if k9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aC:
	hJ = 0
	la = 88
	zc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[69])))
	cp = Fn11990(m, zd)
	a = m.M
	if cp == hJ {
		b2 = la
		b3 = g
		b4 = c
		b5 = f
		b6 = hJ
		goto o
	}
	ed = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[93])))
	zf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[78])))
	zg = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[55])))
	zh = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[94])))
	cq = Fn11995(m, ed+872464, ze, zf, zg, zh)
	a = m.M
	if cq == 0 {
		aq = 87
		ar = g
		as = cp
		at = c
		au = f
		av = hJ
		goto j
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lb
	ee = Fn11996(m, cp, b+68, -2147483647, lb)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lc {
		goto aD
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ld
	if ld != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aD:
	le = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < le {
		goto aE
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lf
	if lf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aE:
	if ee == 0 {
		l = la
		n = g
		o = c
		p = f
		goto a
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	ba = Fn11996(m, zk, b+68, -2147483647, hK)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < lg {
		goto aF
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = lh
	if lh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aF:
	if ba == 0 {
		aq = 87
		ar = g
		as = 0
		at = c
		au = f
		av = hK
		goto j
	}
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zm = m.G23
	zn = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[95])))
	if zl != zm {
		goto eC
	}
	zo = m.Env.PyDict_SetItem(m, c, li, ba)
	a = m.M
	lj = zo
eD:
	lk = 0
	if lk <= lj {
		goto eE
	}
	bZ = 87
	b0 = ba
	b1 = lk
	goto p
eC:
	zp = m.Env.PyObject_SetItem(m, c, li, ba)
	a = m.M
	lj = zp
	goto eD
eE:
	ll = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ll {
		goto aG
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lm
	if lm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aG:
	hL = 0
	fT = 96
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[69])))
	cr = Fn11990(m, zr)
	a = m.M
	if cr == hL {
		b2 = fT
		b3 = g
		b4 = c
		b5 = f
		b6 = hL
		goto o
	}
	ef = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[96])))
	zt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[78])))
	zu = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[55])))
	zv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[97])))
	cs = Fn11995(m, ef+872480, zs, zt, zu, zv)
	a = m.M
	if cs == 0 {
		ve = fT
		vf = hL
		vg = cr
		goto al
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ln
	bb = Fn11996(m, cr, b+68, -2147483647, ln)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lo {
		goto aH
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lp
	if lp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aH:
	lq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lq {
		goto aI
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lr
	if lr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aI:
	if bb == 0 {
		l = fT
		n = g
		o = c
		p = f
		goto a
	}
	zx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zy = m.G23
	zz = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[98])))
	if zx != zy {
		goto eF
	}
	zA = m.Env.PyDict_SetItem(m, c, ls, bb)
	a = m.M
	lt = zA
eG:
	lu = 0
	if lt < lu {
		bZ = fT
		b0 = bb
		b1 = lu
		goto p
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lv {
		goto aJ
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lw
	if lw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	hM = 0
	fU = 101
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[69])))
	ct = Fn11990(m, zD)
	a = m.M
	if ct == hM {
		b2 = fU
		b3 = g
		b4 = c
		b5 = f
		b6 = hM
		goto o
	}
	eg = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[99])))
	zF = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[78])))
	zG = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[55])))
	zH = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[100])))
	cu = Fn11995(m, eg+872496, zE, zF, zG, zH)
	a = m.M
	if cu != 0 {
		goto eH
	}
	aq = fU
	ar = g
	as = ct
	at = c
	au = f
	av = hM
	goto j
eF:
	zB = m.Env.PyObject_SetItem(m, c, ls, bb)
	a = m.M
	lt = zB
	goto eG
eH:
	zI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lx
	bc = Fn11996(m, ct, b+68, -2147483647, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ly {
		goto aK
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lz
	if lz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aK:
	lA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lA {
		goto aL
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lB
	if lB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aL:
	if bc == 0 {
		l = fU
		n = g
		o = c
		p = f
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zK = m.G23
	zL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[101])))
	if zJ != zK {
		goto eI
	}
	zM = m.Env.PyDict_SetItem(m, c, lC, bc)
	a = m.M
	lD = zM
eJ:
	lE = 0
	if lD < lE {
		bZ = fU
		b0 = bc
		b1 = lE
		goto p
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lF {
		goto aM
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lG
	if lG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aM:
	hN = 0
	fV = 106
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[69])))
	cv = Fn11990(m, zP)
	a = m.M
	if cv == hN {
		b2 = fV
		b3 = g
		b4 = c
		b5 = f
		b6 = hN
		goto o
	}
	eh = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[102])))
	zR = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[78])))
	zS = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[55])))
	zT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[103])))
	cw = Fn11995(m, eh+872512, zQ, zR, zS, zT)
	a = m.M
	if cw != 0 {
		goto eK
	}
	lH = 0
	fd = fV
	fe = cv
	ff = g
	fg = lH
	fh = c
	fi = f
	fj = hN
	fk = lH
	goto t
eI:
	zN = m.Env.PyObject_SetItem(m, c, lC, bc)
	a = m.M
	lD = zN
	goto eJ
eK:
	zU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lI
	bd = Fn11996(m, cv, b+68, -2147483647, lI)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lJ {
		goto aN
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lK
	if lK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aN:
	lL = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lL {
		goto aO
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lM
	if lM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aO:
	if bd == 0 {
		l = fV
		n = g
		o = c
		p = f
		goto a
	}
	zV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zW = m.G23
	zX = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[104])))
	if zV != zW {
		goto eL
	}
	zY = m.Env.PyDict_SetItem(m, c, lN, bd)
	a = m.M
	lO = zY
eM:
	lP = 0
	if lO < lP {
		bZ = fV
		b0 = bd
		b1 = lP
		goto p
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lQ {
		goto aP
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lR
	if lR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aP:
	hO = 0
	fW = 111
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[69])))
	cx = Fn11990(m, z1)
	a = m.M
	if cx == hO {
		b2 = fW
		b3 = g
		b4 = c
		b5 = f
		b6 = hO
		goto o
	}
	ei = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[105])))
	z3 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[78])))
	z4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[55])))
	z5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[106])))
	cy = Fn11995(m, ei+872528, z2, z3, z4, z5)
	a = m.M
	if cy == 0 {
		ve = fW
		vf = hO
		vg = cx
		goto al
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lS
	be = Fn11996(m, cx, b+68, -2147483647, lS)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lT {
		goto aQ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lU
	if lU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aQ:
	lV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lV {
		goto aR
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lW
	if lW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aR:
	if be == 0 {
		l = fW
		n = g
		o = c
		p = f
		goto a
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z8 = m.G23
	z9 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[107])))
	if z7 != z8 {
		goto eN
	}
	Aa = m.Env.PyDict_SetItem(m, c, lX, be)
	a = m.M
	lY = Aa
eO:
	lZ = 0
	if lY < lZ {
		bZ = fW
		b0 = be
		b1 = lZ
		goto p
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < l1 {
		goto aS
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = l2
	if l2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aS:
	l3 = 116
	ej = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[108])))
	Ad = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[78])))
	Ae = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[55])))
	Af = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[109])))
	aK = Fn11995(m, ej+872544, Ac, Ad, Ae, Af)
	a = m.M
	if aK == 0 {
		l = l3
		n = g
		o = c
		p = f
		goto a
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ai = m.G23
	Aj = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[110])))
	if Ah != Ai {
		goto eP
	}
	Ak = m.Env.PyDict_SetItem(m, c, l4, aK)
	a = m.M
	l5 = Ak
eQ:
	l6 = 0
	if l5 < l6 {
		bZ = l3
		b0 = aK
		b1 = l6
		goto p
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < l7 {
		goto aT
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = l8
	if l8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aT:
	l9 = 120
	ek = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[111])))
	An = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[78])))
	Ao = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[55])))
	Ap = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[112])))
	aL = Fn11995(m, ek+872560, Am, An, Ao, Ap)
	a = m.M
	if aL == 0 {
		l = l9
		n = g
		o = c
		p = f
		goto a
	}
	Aq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	As = m.G23
	At = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[113])))
	if Ar != As {
		goto eR
	}
	Au = m.Env.PyDict_SetItem(m, c, ma, aL)
	a = m.M
	mb = Au
eS:
	mc = 0
	if mb < mc {
		gB = l9
		gC = aL
		gD = mc
		goto x
	}
	md = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < md {
		goto aU
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = me
	if me != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	hP = 0
	fX = 124
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[69])))
	cz = Fn11990(m, Ax)
	a = m.M
	if cz == hP {
		L = fX
		N = g
		O = c
		P = f
		Q = hP
		goto f
	}
	el = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[114])))
	Az = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[78])))
	AA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[55])))
	AB = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[115])))
	cA = Fn11995(m, el+872576, Ay, Az, AA, AB)
	a = m.M
	if cA != 0 {
		goto eT
	}
	aw = fX
	ax = g
	ay = cz
	az = c
	aA = f
	aB = 0
	aC = hP
	goto i
eL:
	zZ = m.Env.PyObject_SetItem(m, c, lN, bd)
	a = m.M
	lO = zZ
	goto eM
eN:
	Ab = m.Env.PyObject_SetItem(m, c, lX, be)
	a = m.M
	lY = Ab
	goto eO
eP:
	Al = m.Env.PyObject_SetItem(m, c, l4, aK)
	a = m.M
	l5 = Al
	goto eQ
eR:
	Av = m.Env.PyObject_SetItem(m, c, ma, aL)
	a = m.M
	mb = Av
	goto eS
eT:
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mf
	bf = Fn11996(m, cz, b+68, -2147483647, mf)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto aV
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mh
	if mh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aV:
	mi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mi {
		goto aW
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mj
	if mj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	if bf == 0 {
		l = fX
		n = g
		o = c
		p = f
		goto a
	}
	AD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AE = m.G23
	AF = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[116])))
	if AD != AE {
		goto eU
	}
	AG = m.Env.PyDict_SetItem(m, c, mk, bf)
	a = m.M
	ml = AG
eV:
	mm = 0
	if ml < mm {
		gB = fX
		gC = bf
		gD = mm
		goto x
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mn {
		goto aX
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mo
	if mo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	hQ = 0
	fY = 129
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[69])))
	cB = Fn11990(m, AJ)
	a = m.M
	if cB == hQ {
		L = fY
		N = g
		O = c
		P = f
		Q = hQ
		goto f
	}
	em = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[117])))
	AL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[78])))
	AM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[55])))
	AN = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[118])))
	cC = Fn11995(m, em+872592, AK, AL, AM, AN)
	a = m.M
	if cC == 0 {
		V = fY
		W = cB
		X = g
		Y = c
		Z = f
		aa = hQ
		goto g
	}
	AO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mp
	bg = Fn11996(m, cB, b+68, -2147483647, mp)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mq {
		goto aY
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mr
	if mr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aY:
	ms = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ms {
		goto aZ
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mt
	if mt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aZ:
	if bg == 0 {
		l = fY
		n = g
		o = c
		p = f
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AQ = m.G23
	AR = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[119])))
	if AP != AQ {
		goto eW
	}
	AS = m.Env.PyDict_SetItem(m, c, mu, bg)
	a = m.M
	mv = AS
eX:
	mw = 0
	if mv < mw {
		gB = fY
		gC = bg
		gD = mw
		goto x
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mx {
		goto a0
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = my
	if my != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	hR = 0
	fZ = 134
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[69])))
	cD = Fn11990(m, AV)
	a = m.M
	if cD == hR {
		aE = fZ
		aF = hR
		aG = g
		aH = c
		aI = f
		goto l
	}
	en = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[120])))
	AX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[78])))
	AY = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[55])))
	AZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[121])))
	cE = Fn11995(m, en+872608, AW, AX, AY, AZ)
	a = m.M
	if cE == 0 {
		V = fZ
		W = hR
		X = g
		Y = c
		Z = f
		aa = cD
		goto g
	}
	A0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mz
	bh = Fn11996(m, cD, b+68, -2147483647, mz)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mA {
		goto a1
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mB
	if mB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a1:
	mC = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mC {
		goto a2
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mD
	if mD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a2:
	if bh == 0 {
		l = fZ
		n = g
		o = c
		p = f
		goto a
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = m.G23
	A3 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[122])))
	if A1 != A2 {
		goto eY
	}
	A4 = m.Env.PyDict_SetItem(m, c, mE, bh)
	a = m.M
	mF = A4
eZ:
	mG = 0
	if mF < mG {
		gB = fZ
		gC = bh
		gD = mG
		goto x
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto a3
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	hS = 0
	f0 = 139
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[69])))
	cF = Fn11990(m, A7)
	a = m.M
	if cF == hS {
		L = f0
		N = g
		O = c
		P = f
		Q = hS
		goto f
	}
	eo = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[123])))
	A9 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[78])))
	Ba = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[55])))
	Bb = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[124])))
	cG = Fn11995(m, eo+872624, A8, A9, Ba, Bb)
	a = m.M
	if cG != 0 {
		goto e0
	}
	aw = f0
	ax = g
	ay = cF
	az = c
	aA = f
	aB = 0
	aC = hS
	goto i
eU:
	AH = m.Env.PyObject_SetItem(m, c, mk, bf)
	a = m.M
	ml = AH
	goto eV
eW:
	AT = m.Env.PyObject_SetItem(m, c, mu, bg)
	a = m.M
	mv = AT
	goto eX
eY:
	A5 = m.Env.PyObject_SetItem(m, c, mE, bh)
	a = m.M
	mF = A5
	goto eZ
e0:
	Bc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mJ
	bi = Fn11996(m, cF, b+68, -2147483647, mJ)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mK {
		goto a4
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mL
	if mL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a4:
	mM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mM {
		goto a5
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mN
	if mN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a5:
	if bi == 0 {
		l = f0
		n = g
		o = c
		p = f
		goto a
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Be = m.G23
	Bf = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[125])))
	if Bd != Be {
		goto e1
	}
	Bg = m.Env.PyDict_SetItem(m, c, mO, bi)
	a = m.M
	mP = Bg
e2:
	if mP < 0 {
		t = f0
		u = bi
		v = g
		w = c
		x = f
		goto c
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mQ {
		goto a6
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mR
	if mR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	hT = 0
	f1 = 144
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[69])))
	cH = Fn11990(m, Bj)
	a = m.M
	if cH == hT {
		L = f1
		N = g
		O = c
		P = f
		Q = hT
		goto f
	}
	ep = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[126])))
	Bl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[78])))
	Bm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[55])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[127])))
	cI = Fn11995(m, ep+872640, Bk, Bl, Bm, Bn)
	a = m.M
	if cI == 0 {
		V = f1
		W = cH
		X = g
		Y = c
		Z = f
		aa = hT
		goto g
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mS
	bj = Fn11996(m, cH, b+68, -2147483647, mS)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mT {
		goto a7
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mU
	if mU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a7:
	mV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mV {
		goto a8
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mW
	if mW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a8:
	if bj == 0 {
		l = f1
		n = g
		o = c
		p = f
		goto a
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = m.G23
	Br = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[128])))
	if Bp != Bq {
		goto e3
	}
	Bs = m.Env.PyDict_SetItem(m, c, mX, bj)
	a = m.M
	mY = Bs
e4:
	if mY < 0 {
		t = f1
		u = bj
		v = g
		w = c
		x = f
		goto c
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mZ {
		goto a9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = m0
	if m0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a9:
	hU = 0
	f2 = 149
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[69])))
	cJ = Fn11990(m, Bv)
	a = m.M
	if cJ == hU {
		aE = f2
		aF = hU
		aG = g
		aH = c
		aI = f
		goto l
	}
	eq = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[129])))
	Bx = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[78])))
	By = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
	Bz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[130])))
	cK = Fn11995(m, eq+872656, Bw, Bx, By, Bz)
	a = m.M
	if cK == 0 {
		V = f2
		W = hU
		X = g
		Y = c
		Z = f
		aa = cJ
		goto g
	}
	BA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m1
	bk = Fn11996(m, cJ, b+68, -2147483647, m1)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < m2 {
		goto ba
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = m3
	if m3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ba:
	m4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < m4 {
		goto bb
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = m5
	if m5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bb:
	if bk == 0 {
		l = f2
		n = g
		o = c
		p = f
		goto a
	}
	BB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BC = m.G23
	BD = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[131])))
	if BB != BC {
		goto e5
	}
	BE = m.Env.PyDict_SetItem(m, c, m6, bk)
	a = m.M
	m7 = BE
e6:
	if m7 < 0 {
		t = f2
		u = bk
		v = g
		w = c
		x = f
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < m8 {
		goto bc
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = m9
	if m9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bc:
	hV = 0
	f3 = 154
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[69])))
	cL = Fn11990(m, BH)
	a = m.M
	if cL == hV {
		L = f3
		N = g
		O = c
		P = f
		Q = hV
		goto f
	}
	er = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[132])))
	BJ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[78])))
	BK = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[55])))
	BL = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[133])))
	cM = Fn11995(m, er+872672, BI, BJ, BK, BL)
	a = m.M
	if cM != 0 {
		goto e7
	}
	aw = f3
	ax = g
	ay = cL
	az = c
	aA = f
	aB = 0
	aC = hV
	goto i
e1:
	Bh = m.Env.PyObject_SetItem(m, c, mO, bi)
	a = m.M
	mP = Bh
	goto e2
e3:
	Bt = m.Env.PyObject_SetItem(m, c, mX, bj)
	a = m.M
	mY = Bt
	goto e4
e5:
	BF = m.Env.PyObject_SetItem(m, c, m6, bk)
	a = m.M
	m7 = BF
	goto e6
e7:
	BM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = na
	bl = Fn11996(m, cL, b+68, -2147483647, na)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nb {
		goto bd
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nc
	if nc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bd:
	nd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nd {
		goto be
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ne
	if ne != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
be:
	if bl == 0 {
		l = f3
		n = g
		o = c
		p = f
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BO = m.G23
	BP = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[134])))
	if BN != BO {
		goto e8
	}
	BQ = m.Env.PyDict_SetItem(m, c, nf, bl)
	a = m.M
	ng = BQ
e9:
	if ng < 0 {
		t = f3
		u = bl
		v = g
		w = c
		x = f
		goto c
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nh {
		goto bf
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ni
	if ni != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bf:
	hW = 0
	f4 = 159
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[69])))
	cN = Fn11990(m, BT)
	a = m.M
	if cN == hW {
		L = f4
		N = g
		O = c
		P = f
		Q = hW
		goto f
	}
	es = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[135])))
	BV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[78])))
	BW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[55])))
	BX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[136])))
	cO = Fn11995(m, es+872688, BU, BV, BW, BX)
	a = m.M
	if cO == 0 {
		V = f4
		W = cN
		X = g
		Y = c
		Z = f
		aa = hW
		goto g
	}
	BY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nj
	bm = Fn11996(m, cN, b+68, -2147483647, nj)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nk {
		goto bg
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nl
	if nl != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bg:
	nm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nm {
		goto bh
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nn
	if nn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bh:
	if bm == 0 {
		l = f4
		n = g
		o = c
		p = f
		goto a
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B0 = m.G23
	B1 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[137])))
	if BZ != B0 {
		goto fa
	}
	B2 = m.Env.PyDict_SetItem(m, c, no, bm)
	a = m.M
	np = B2
fb:
	if np < 0 {
		t = f4
		u = bm
		v = g
		w = c
		x = f
		goto c
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nq {
		goto bi
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nr
	if nr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bi:
	hX = 0
	f5 = 164
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[69])))
	cP = Fn11990(m, B5)
	a = m.M
	if cP == hX {
		aE = f5
		aF = hX
		aG = g
		aH = c
		aI = f
		goto l
	}
	et = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[138])))
	B7 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[78])))
	B8 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[55])))
	B9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[139])))
	cQ = Fn11995(m, et+872704, B6, B7, B8, B9)
	a = m.M
	if cQ == 0 {
		V = f5
		W = hX
		X = g
		Y = c
		Z = f
		aa = cP
		goto g
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ns
	bn = Fn11996(m, cP, b+68, -2147483647, ns)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bj:
	nv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nv {
		goto bk
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nw
	if nw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	if bn == 0 {
		l = f5
		n = g
		o = c
		p = f
		goto a
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cc = m.G23
	Cd = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[140])))
	if Cb != Cc {
		goto fc
	}
	Ce = m.Env.PyDict_SetItem(m, c, nx, bn)
	a = m.M
	ny = Ce
fd:
	if ny < 0 {
		t = f5
		u = bn
		v = g
		w = c
		x = f
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nz {
		goto bl
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nA
	if nA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bl:
	hY = 0
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[73])))
	bo = Fn11992(m, g, Ch, f, c, hY, hY)
	a = m.M
	if bo != 0 {
		goto fe
	}
	L = 57
	N = g
	O = c
	P = f
	Q = hY
	goto f
e8:
	BR = m.Env.PyObject_SetItem(m, c, nf, bl)
	a = m.M
	ng = BR
	goto e9
fa:
	B3 = m.Env.PyObject_SetItem(m, c, no, bm)
	a = m.M
	np = B3
	goto fb
fc:
	Cf = m.Env.PyObject_SetItem(m, c, nx, bn)
	a = m.M
	ny = Cf
	goto fd
fe:
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	nB = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[55])))
	Ck = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[73])))
	Cl = m.Env.PyDict_SetItem(m, Cj, Ck, bo)
	a = m.M
	if !(0 <= Cl) {
		t = 57
		u = bo
		v = g
		w = c
		x = f
		goto c
	}
	nC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nC {
		goto bm
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nD
	if nD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	nE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nE {
		goto bn
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nF
	if nF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	nG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nG {
		goto bo
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nH
	if nH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bo:
	nI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nI {
		goto bp
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = nJ
	if nJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bp:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[73])))
	aM = Fn11990(m, Cn)
	a = m.M
	if aM == 0 {
		goto ao
	}
	Co = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[141])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Cp)+72))
	if nL == 0 {
		goto ff
	}
	Cq = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, aM, nK)
	a = m.M
	cR = Cq
fg:
	if cR != 0 {
		goto fh
	}
	uR = 169
	uS = aM
	goto aq
ff:
	Cr = m.Env.PyObject_GetAttr(m, aM, nK)
	a = m.M
	cR = Cr
	goto fg
fh:
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto bq
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if nN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bq:
	Cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cs
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nO
	f6 = Fn11996(m, cR, b+68, -2147483647, nO)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nP {
		goto br
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nQ
	if nQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
br:
	if f6 == 0 {
		goto ao
	}
	nR = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nR {
		goto bs
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = nS
	if nS != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bs:
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[73])))
	cS = Fn11990(m, Cu)
	a = m.M
	if cS == 0 {
		r = 1
		s = 172
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	H = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if H == 0 {
		nT = 0
		uN = 172
		uO = nT
		uP = cS
		uQ = nT
		goto ar
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nU {
		goto bt
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nV
	if nV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bt:
	nW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nW {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = nW + 1
fi:
	h = Fn11993(m, H)
	a = m.M
	if h == 0 {
		nX = 0
		al = 172
		am = H
		an = nX
		ao = H
		ap = nX
		goto k
	}
	nY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nY {
		goto bu
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nZ
	if nZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bu:
	n0 = 0
	i = Fn11994(m, n0, h)
	a = m.M
	if i == 0 {
		n1 = 0
		vQ = 172
		vR = H
		vS = h
		vT = n1
		vU = n1
		vV = n0
		goto d4
	}
	n2 = 0
	hZ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[74])))
	Cv = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[78])))
	Cw = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[142])))
	d = Fn11991(m, i, h, n3, n3, n2, Cv, Cw)
	a = m.M
	if d == 0 {
		n4 = 0
		vv = 172
		vw = H
		vx = h
		vy = n4
		vz = i
		vA = n4
		vB = n2
		goto eg
	}
	if h == H {
		goto fj
	}
	n5 = 0
	Cx = m.G1
	Cy = m.Env.PyDict_SetItemString(m, d, Cx+79663, H)
	a = m.M
	if !(n5 <= Cy) {
		n6 = 0
		u4 = 172
		u5 = H
		u6 = h
		u7 = n6
		u8 = d
		u9 = i
		va = n6
		vb = n5
		goto am
	}
fj:
	n7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n7 {
		goto bv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = n8
	if n8 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bv:
	Cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CA = m.G23
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[58])))
	ob = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[80])))
	if Cz != CA {
		goto fk
	}
	CB = m.Env.PyDict_SetItem(m, d, ob, oa)
	a = m.M
	oc = CB
fl:
	f7 = 0
	if f7 <= oc {
		goto fm
	}
	aq = 181
	ar = h
	as = 0
	at = d
	au = i
	av = f7
	goto j
fk:
	CC = m.Env.PyObject_SetItem(m, d, ob, oa)
	a = m.M
	oc = CC
	goto fl
fm:
	f8 = 183
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[69])))
	cT = Fn11990(m, CE)
	a = m.M
	if cT == 0 {
		b2 = f8
		b3 = h
		b4 = d
		b5 = i
		b6 = f7
		goto o
	}
	eu = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[143])))
	CG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[78])))
	CH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[55])))
	CI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[144])))
	cU = Fn11995(m, eu+872720, CF, CG, CH, CI)
	a = m.M
	if cU == 0 {
		aq = f8
		ar = h
		as = cT
		at = d
		au = i
		av = f7
		goto j
	}
	CJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = od
	bp = Fn11996(m, cT, b+68, -2147483647, od)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oe {
		goto bw
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = of
	if of != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bw:
	og = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < og {
		goto bx
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oh
	if oh != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bx:
	if bp == 0 {
		l = f8
		n = h
		o = d
		p = i
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CL = m.G23
	CM = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[145])))
	if CK != CL {
		goto fn
	}
	CN = m.Env.PyDict_SetItem(m, d, oi, bp)
	a = m.M
	oj = CN
fo:
	if oj < 0 {
		t = f8
		u = bp
		v = h
		w = d
		x = i
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ok {
		goto by
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ol
	if ol != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
by:
	h0 = 0
	f9 = 190
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[69])))
	cV = Fn11990(m, CQ)
	a = m.M
	if cV == h0 {
		L = f9
		N = h
		O = d
		P = i
		Q = h0
		goto f
	}
	ev = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[146])))
	CS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	CT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[55])))
	CU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[147])))
	cW = Fn11995(m, ev+872736, CR, CS, CT, CU)
	a = m.M
	if cW == 0 {
		V = f9
		W = cV
		X = h
		Y = d
		Z = i
		aa = h0
		goto g
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = om
	bq = Fn11996(m, cV, b+68, -2147483647, om)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < on {
		goto bz
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = oo
	if oo != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bz:
	op = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < op {
		goto bA
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = oq
	if oq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bA:
	if bq == 0 {
		l = f9
		n = h
		o = d
		p = i
		goto a
	}
	CW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = m.G23
	CY = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[148])))
	if CW != CX {
		goto fp
	}
	CZ = m.Env.PyDict_SetItem(m, d, or, bq)
	a = m.M
	os = CZ
fq:
	if os < 0 {
		t = f9
		u = bq
		v = h
		w = d
		x = i
		goto c
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ot {
		goto bB
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ou
	if ou != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bB:
	h1 = 0
	ga = 203
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[69])))
	cX = Fn11990(m, C2)
	a = m.M
	if cX == h1 {
		aE = ga
		aF = h1
		aG = h
		aH = d
		aI = i
		goto l
	}
	ew = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[149])))
	C4 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[78])))
	C5 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[55])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[150])))
	cY = Fn11995(m, ew+872752, C3, C4, C5, C6)
	a = m.M
	if cY == 0 {
		V = ga
		W = h1
		X = h
		Y = d
		Z = i
		aa = cX
		goto g
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ov
	br = Fn11996(m, cX, b+68, -2147483647, ov)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ow {
		goto bC
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ox
	if ox != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bC:
	oy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < oy {
		goto bD
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = oz
	if oz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bD:
	if br == 0 {
		l = ga
		n = h
		o = d
		p = i
		goto a
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C9 = m.G23
	Da = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[151])))
	if C8 != C9 {
		goto fr
	}
	Db = m.Env.PyDict_SetItem(m, d, oA, br)
	a = m.M
	oB = Db
fs:
	if oB < 0 {
		t = ga
		u = br
		v = h
		w = d
		x = i
		goto c
	}
	oC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oC {
		goto bE
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oD
	if oD != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bE:
	h2 = 0
	gb = 208
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[69])))
	cZ = Fn11990(m, De)
	a = m.M
	if cZ == h2 {
		L = gb
		N = h
		O = d
		P = i
		Q = h2
		goto f
	}
	ex = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[152])))
	Dg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[78])))
	Dh = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[55])))
	Di = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[153])))
	c0 = Fn11995(m, ex+872768, Df, Dg, Dh, Di)
	a = m.M
	if c0 != 0 {
		goto ft
	}
	aw = gb
	ax = h
	ay = cZ
	az = d
	aA = i
	aB = 0
	aC = h2
	goto i
fn:
	CO = m.Env.PyObject_SetItem(m, d, oi, bp)
	a = m.M
	oj = CO
	goto fo
fp:
	C0 = m.Env.PyObject_SetItem(m, d, or, bq)
	a = m.M
	os = C0
	goto fq
fr:
	Dc = m.Env.PyObject_SetItem(m, d, oA, br)
	a = m.M
	oB = Dc
	goto fs
ft:
	Dj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oE
	bs = Fn11996(m, cZ, b+68, -2147483647, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oF {
		goto bF
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = oG
	if oG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bF:
	oH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < oH {
		goto bG
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = oI
	if oI != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bG:
	if bs == 0 {
		l = gb
		n = h
		o = d
		p = i
		goto a
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dl = m.G23
	Dm = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[154])))
	if Dk != Dl {
		goto fu
	}
	Dn = m.Env.PyDict_SetItem(m, d, oJ, bs)
	a = m.M
	oK = Dn
fv:
	if oK < 0 {
		t = gb
		u = bs
		v = h
		w = d
		x = i
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oL {
		goto bH
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oM
	if oM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bH:
	h3 = 0
	gc = 213
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[69])))
	c1 = Fn11990(m, Dq)
	a = m.M
	if c1 == h3 {
		L = gc
		N = h
		O = d
		P = i
		Q = h3
		goto f
	}
	ey = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[155])))
	Ds = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[78])))
	Dt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[55])))
	Du = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[156])))
	bt = Fn11995(m, ey+872784, Dr, Ds, Dt, Du)
	a = m.M
	if bt == 0 {
		V = gc
		W = c1
		X = h
		Y = d
		Z = i
		aa = h3
		goto g
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	Dw = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(bt)+64)) = h4
	oN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < oN {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = oN + 1
fw:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	bu = Fn11996(m, c1, b+68, -2147483647, oO)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oP {
		goto bI
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oQ
	if oQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bI:
	oR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < oR {
		goto bJ
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oS
	if oS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bJ:
	if bu == 0 {
		l = gc
		n = h
		o = d
		p = i
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dy = m.G23
	Dz = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[157])))
	if Dx != Dy {
		goto fx
	}
	DA = m.Env.PyDict_SetItem(m, d, oT, bu)
	a = m.M
	oU = DA
fy:
	if oU < 0 {
		t = gc
		u = bu
		v = h
		w = d
		x = i
		goto c
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oV {
		goto bK
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oW
	if oW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bK:
	oX = 222
	ez = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[158])))
	DD = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[78])))
	DE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[55])))
	DF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[159])))
	aN = Fn11995(m, ez+872800, DC, DD, DE, DF)
	a = m.M
	if aN == 0 {
		l = oX
		n = h
		o = d
		p = i
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DI = m.G23
	DJ = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[160])))
	if DH != DI {
		goto fz
	}
	DK = m.Env.PyDict_SetItem(m, d, oY, aN)
	a = m.M
	oZ = DK
fA:
	if oZ < 0 {
		t = oX
		u = aN
		v = h
		w = d
		x = i
		goto c
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bL:
	o2 = 230
	eA = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[161])))
	DN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[78])))
	DO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[55])))
	DP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[162])))
	aO = Fn11995(m, eA+872816, DM, DN, DO, DP)
	a = m.M
	if aO == 0 {
		l = o2
		n = h
		o = d
		p = i
		goto a
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DS = m.G23
	DT = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[163])))
	if DR != DS {
		goto fB
	}
	DU = m.Env.PyDict_SetItem(m, d, o3, aO)
	a = m.M
	o4 = DU
fC:
	if o4 < 0 {
		t = o2
		u = aO
		v = h
		w = d
		x = i
		goto c
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o5 {
		goto bM
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o6
	if o6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	h5 = 0
	gd = 238
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[69])))
	c2 = Fn11990(m, DX)
	a = m.M
	if c2 == h5 {
		aE = gd
		aF = h5
		aG = h
		aH = d
		aI = i
		goto l
	}
	eB = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[164])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[78])))
	D0 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[55])))
	D1 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[165])))
	c3 = Fn11995(m, eB+872832, DY, DZ, D0, D1)
	a = m.M
	if c3 == 0 {
		V = gd
		W = h5
		X = h
		Y = d
		Z = i
		aa = c2
		goto g
	}
	D2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o7
	bv = Fn11996(m, c2, b+68, -2147483647, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < o8 {
		goto bN
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = o9
	if o9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bN:
	pa = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < pa {
		goto bO
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = pb
	if pb != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bO:
	if bv == 0 {
		l = gd
		n = h
		o = d
		p = i
		goto a
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D4 = m.G23
	D5 = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[166])))
	if D3 != D4 {
		goto fD
	}
	D6 = m.Env.PyDict_SetItem(m, d, pc, bv)
	a = m.M
	pd = D6
fE:
	if pd < 0 {
		t = gd
		u = bv
		v = h
		w = d
		x = i
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pe {
		goto bP
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pf
	if pf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bP:
	h6 = 0
	ge = 243
	D8 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[69])))
	c4 = Fn11990(m, D9)
	a = m.M
	if c4 == h6 {
		L = ge
		N = h
		O = d
		P = i
		Q = h6
		goto f
	}
	eC = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[167])))
	Eb = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[78])))
	Ec = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[55])))
	Ed = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[168])))
	c5 = Fn11995(m, eC+872848, Ea, Eb, Ec, Ed)
	a = m.M
	if c5 != 0 {
		goto fF
	}
	aw = ge
	ax = h
	ay = c4
	az = d
	aA = i
	aB = 0
	aC = h6
	goto i
fu:
	Do = m.Env.PyObject_SetItem(m, d, oJ, bs)
	a = m.M
	oK = Do
	goto fv
fx:
	DB = m.Env.PyObject_SetItem(m, d, oT, bu)
	a = m.M
	oU = DB
	goto fy
fz:
	DL = m.Env.PyObject_SetItem(m, d, oY, aN)
	a = m.M
	oZ = DL
	goto fA
fB:
	DV = m.Env.PyObject_SetItem(m, d, o3, aO)
	a = m.M
	o4 = DV
	goto fC
fD:
	D7 = m.Env.PyObject_SetItem(m, d, pc, bv)
	a = m.M
	pd = D7
	goto fE
fF:
	Ee = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	bw = Fn11996(m, c4, b+68, -2147483647, pg)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ph {
		goto bQ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = pi
	if pi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bQ:
	pj = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < pj {
		goto bR
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = pk
	if pk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bR:
	if bw == 0 {
		l = ge
		n = h
		o = d
		p = i
		goto a
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Eg = m.G23
	Eh = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[169])))
	if Ef != Eg {
		goto fG
	}
	Ei = m.Env.PyDict_SetItem(m, d, pl, bw)
	a = m.M
	pm = Ei
fH:
	if pm < 0 {
		t = ge
		u = bw
		v = h
		w = d
		x = i
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pn {
		goto bS
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = po
	if po != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bS:
	h7 = 0
	gf = 248
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[69])))
	c6 = Fn11990(m, El)
	a = m.M
	if c6 == h7 {
		L = gf
		N = h
		O = d
		P = i
		Q = h7
		goto f
	}
	eD = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[170])))
	En = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[78])))
	Eo = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[55])))
	Ep = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[171])))
	c7 = Fn11995(m, eD+872864, Em, En, Eo, Ep)
	a = m.M
	if c7 == 0 {
		V = gf
		W = c6
		X = h
		Y = d
		Z = i
		aa = h7
		goto g
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	bx = Fn11996(m, c6, b+68, -2147483647, pp)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < pq {
		goto bT
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = pr
	if pr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bT:
	ps = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ps {
		goto bU
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = pt
	if pt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bU:
	if bx == 0 {
		l = gf
		n = h
		o = d
		p = i
		goto a
	}
	Er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Es = m.G23
	Et = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[172])))
	if Er != Es {
		goto fI
	}
	Eu = m.Env.PyDict_SetItem(m, d, pu, bx)
	a = m.M
	pv = Eu
fJ:
	if pv < 0 {
		t = gf
		u = bx
		v = h
		w = d
		x = i
		goto c
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pw {
		goto bV
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = px
	if px != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bV:
	h8 = 0
	gg = 253
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[69])))
	c8 = Fn11990(m, Ex)
	a = m.M
	if c8 == h8 {
		aE = gg
		aF = h8
		aG = h
		aH = d
		aI = i
		goto l
	}
	eE = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[173])))
	Ez = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[78])))
	EA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[55])))
	EB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[174])))
	c9 = Fn11995(m, eE+872880, Ey, Ez, EA, EB)
	a = m.M
	if c9 == 0 {
		V = gg
		W = h8
		X = h
		Y = d
		Z = i
		aa = c8
		goto g
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = py
	by = Fn11996(m, c8, b+68, -2147483647, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < pz {
		goto bW
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = pA
	if pA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bW:
	pB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pB {
		goto bX
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = pC
	if pC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bX:
	if by == 0 {
		l = gg
		n = h
		o = d
		p = i
		goto a
	}
	ED = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EE = m.G23
	EF = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[175])))
	if ED != EE {
		goto fK
	}
	EG = m.Env.PyDict_SetItem(m, d, pD, by)
	a = m.M
	pE = EG
fL:
	if pE < 0 {
		t = gg
		u = by
		v = h
		w = d
		x = i
		goto c
	}
	pF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pF {
		goto bY
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pG
	if pG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bY:
	h9 = 0
	gh = 258
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[69])))
	da = Fn11990(m, EJ)
	a = m.M
	if da == h9 {
		L = gh
		N = h
		O = d
		P = i
		Q = h9
		goto f
	}
	eF = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[176])))
	EL = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[78])))
	EM = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[55])))
	EN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[177])))
	db = Fn11995(m, eF+872896, EK, EL, EM, EN)
	a = m.M
	if db != 0 {
		goto fM
	}
	aw = gh
	ax = h
	ay = da
	az = d
	aA = i
	aB = 0
	aC = h9
	goto i
fG:
	Ej = m.Env.PyObject_SetItem(m, d, pl, bw)
	a = m.M
	pm = Ej
	goto fH
fI:
	Ev = m.Env.PyObject_SetItem(m, d, pu, bx)
	a = m.M
	pv = Ev
	goto fJ
fK:
	EH = m.Env.PyObject_SetItem(m, d, pD, by)
	a = m.M
	pE = EH
	goto fL
fM:
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pH
	bz = Fn11996(m, da, b+68, -2147483647, pH)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < pI {
		goto bZ
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pJ
	if pJ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bZ:
	pK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < pK {
		goto b0
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = pL
	if pL != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b0:
	if bz == 0 {
		l = gh
		n = h
		o = d
		p = i
		goto a
	}
	EP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EQ = m.G23
	ER = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[178])))
	if EP != EQ {
		goto fN
	}
	ES = m.Env.PyDict_SetItem(m, d, pM, bz)
	a = m.M
	pN = ES
fO:
	if pN < 0 {
		t = gh
		u = bz
		v = h
		w = d
		x = i
		goto c
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto b1
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b1:
	ia = 0
	gi = 265
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[69])))
	dc = Fn11990(m, EV)
	a = m.M
	if dc == ia {
		L = gi
		N = h
		O = d
		P = i
		Q = ia
		goto f
	}
	eG = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[179])))
	EX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[78])))
	EY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[55])))
	EZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[180])))
	dd = Fn11995(m, eG+872912, EW, EX, EY, EZ)
	a = m.M
	if dd == 0 {
		V = gi
		W = dc
		X = h
		Y = d
		Z = i
		aa = ia
		goto g
	}
	E0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	pQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pQ
	bA = Fn11996(m, dc, b+68, -2147483647, pQ)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < pR {
		goto b2
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = pS
	if pS != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
b2:
	pT = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pT {
		goto b3
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pU
	if pU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
b3:
	if bA == 0 {
		l = gi
		n = h
		o = d
		p = i
		goto a
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E2 = m.G23
	E3 = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[181])))
	if E1 != E2 {
		goto fP
	}
	E4 = m.Env.PyDict_SetItem(m, d, pV, bA)
	a = m.M
	pW = E4
fQ:
	if pW < 0 {
		t = gi
		u = bA
		v = h
		w = d
		x = i
		goto c
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pX {
		goto b4
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pY
	if pY != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b4:
	pZ = 271
	eH = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[182])))
	E7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[78])))
	E8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[55])))
	E9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[183])))
	aP = Fn11995(m, eH+872928, E6, E7, E8, E9)
	a = m.M
	if aP == 0 {
		l = pZ
		n = h
		o = d
		p = i
		goto a
	}
	Fa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fc = m.G23
	Fd = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[85])))
	if Fb != Fc {
		goto fR
	}
	Fe = m.Env.PyDict_SetItem(m, d, p0, aP)
	a = m.M
	p1 = Fe
fS:
	if p1 < 0 {
		t = pZ
		u = aP
		v = h
		w = d
		x = i
		goto c
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < p2 {
		goto b5
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = p3
	if p3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b5:
	ib = 275
	eI = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[184])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[78])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[55])))
	Fj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[185])))
	de = Fn11995(m, eI+872944, Fg, Fh, Fi, Fj)
	a = m.M
	if de == 0 {
		l = ib
		n = h
		o = d
		p = i
		goto a
	}
	Fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ic
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[91])))
	bB = Fn11996(m, Fm, b+68, -2147483647, ic)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < p4 {
		goto b6
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = p5
	if p5 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
b6:
	if bB == 0 {
		L = ib
		N = h
		O = d
		P = i
		Q = ic
		goto f
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fo = m.G23
	Fp = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[92])))
	if Fn != Fo {
		goto fT
	}
	Fq = m.Env.PyDict_SetItem(m, d, p6, bB)
	a = m.M
	p7 = Fq
fU:
	if p7 < 0 {
		t = ib
		u = bB
		v = h
		w = d
		x = i
		goto c
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p8 {
		goto b7
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p9
	if p9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b7:
	id = 280
	eJ = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[186])))
	Ft = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[78])))
	Fu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[55])))
	Fv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[187])))
	df = Fn11995(m, eJ+872960, Fs, Ft, Fu, Fv)
	a = m.M
	if df == 0 {
		l = id
		n = h
		o = d
		p = i
		goto a
	}
	Fw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ie
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[91])))
	bC = Fn11996(m, Fy, b+68, -2147483647, ie)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < qa {
		goto b8
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = qb
	if qb != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b8:
	if bC == 0 {
		aE = id
		aF = ie
		aG = h
		aH = d
		aI = i
		goto l
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FA = m.G23
	FB = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[95])))
	if Fz != FA {
		goto fV
	}
	FC = m.Env.PyDict_SetItem(m, d, qc, bC)
	a = m.M
	qd = FC
fW:
	if qd < 0 {
		t = id
		u = bC
		v = h
		w = d
		x = i
		goto c
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qe {
		goto b9
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qf
	if qf != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b9:
	qg = 285
	eK = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[188])))
	FF = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[78])))
	FG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[55])))
	FH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[189])))
	aQ = Fn11995(m, eK+872976, FE, FF, FG, FH)
	a = m.M
	if aQ == 0 {
		gv = qg
		gw = h
		gx = d
		gy = i
		goto y
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FK = m.G23
	FL = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[137])))
	if FJ != FK {
		goto fX
	}
	FM = m.Env.PyDict_SetItem(m, d, qh, aQ)
	a = m.M
	qi = FM
fY:
	if qi < 0 {
		t = qg
		u = aQ
		v = h
		w = d
		x = i
		goto c
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qj {
		goto ca
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qk
	if qk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ca:
	ig = 0
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[74])))
	bD = Fn11992(m, i, FP, h, d, ig, ig)
	a = m.M
	if bD != 0 {
		goto fZ
	}
	dX = 172
	dY = ig
	dZ = h
	d0 = 0
	d1 = d
	d2 = i
	goto q
fN:
	ET = m.Env.PyObject_SetItem(m, d, pM, bz)
	a = m.M
	pN = ET
	goto fO
fP:
	E5 = m.Env.PyObject_SetItem(m, d, pV, bA)
	a = m.M
	pW = E5
	goto fQ
fR:
	Ff = m.Env.PyObject_SetItem(m, d, p0, aP)
	a = m.M
	p1 = Ff
	goto fS
fT:
	Fr = m.Env.PyObject_SetItem(m, d, p6, bB)
	a = m.M
	p7 = Fr
	goto fU
fV:
	FD = m.Env.PyObject_SetItem(m, d, qc, bC)
	a = m.M
	qd = FD
	goto fW
fX:
	FN = m.Env.PyObject_SetItem(m, d, qh, aQ)
	a = m.M
	qi = FN
	goto fY
fZ:
	FQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	ql = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[55])))
	FS = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[74])))
	FT = m.Env.PyDict_SetItem(m, FR, FS, bD)
	a = m.M
	if !(0 <= FT) {
		t = 172
		u = bD
		v = h
		w = d
		x = i
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qm {
		goto cb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qn
	if qn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cb:
	qo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cc:
	qq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qq {
		goto cd
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = qr
	if qr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cd:
	qs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qs {
		goto ce
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qt
	if qt != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ce:
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[74])))
	aR = Fn11990(m, FV)
	a = m.M
	if aR == 0 {
		goto as
	}
	FW = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[141])))
	FX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(FX)+72))
	if qv == 0 {
		goto f0
	}
	FY = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, aR, qu)
	a = m.M
	dg = FY
f1:
	if dg != 0 {
		goto f2
	}
	uR = 289
	uS = aR
	goto aq
f0:
	FZ = m.Env.PyObject_GetAttr(m, aR, qu)
	a = m.M
	dg = FZ
	goto f1
f2:
	qw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qw {
		goto cf
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qx
	if qx != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cf:
	F0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F0
	qy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qy
	gj = Fn11996(m, dg, b+68, -2147483647, qy)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qz {
		goto cg
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = qA
	if qA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cg:
	if gj == 0 {
		goto as
	}
	qB = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qB {
		goto ch
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qC
	if qC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ch:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[74])))
	dh = Fn11990(m, F2)
	a = m.M
	if dh == 0 {
		r = 1
		s = 292
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh
	qD = 0
	qE = 292
	K = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if K == 0 {
		ih = 0
		v1 = qE
		v2 = qD
		v3 = dh
		v4 = ih
		v5 = ih
		v6 = ih
		goto U
	}
	qF = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qF {
		goto ci
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qG
	if qG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ci:
	qH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qH {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = qH + 1
f3:
	z = Fn11993(m, K)
	a = m.M
	if z == 0 {
		ii = 0
		vk = qE
		iM = K
		vl = qD
		vm = ii
		vn = ii
		vo = ii
		goto ep
	}
	qI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qI {
		goto cj
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qJ
	if qJ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cj:
	qK = 0
	A = Fn11994(m, qK, z)
	a = m.M
	if A == 0 {
		al = 292
		am = K
		an = qK
		ao = z
		ap = 0
		goto k
	}
	qL = 0
	ij = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[75])))
	F3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[78])))
	F4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[190])))
	q = Fn11991(m, A, z, qM, qM, qL, F3, F4)
	a = m.M
	if q == 0 {
		ik = 0
		vC = 292
		vD = K
		vE = qL
		vF = A
		vG = ik
		vH = z
		vI = ik
		vJ = ik
		goto eh
	}
	if z == K {
		goto f4
	}
	qN = 0
	F5 = m.G1
	F6 = m.Env.PyDict_SetItemString(m, q, F5+79663, K)
	a = m.M
	if !(qN <= F6) {
		gG = 292
		gH = K
		gI = qN
		gJ = A
		gK = q
		gL = z
		goto v
	}
f4:
	qO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qO {
		goto ck
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qP
	if qP != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ck:
	F7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F8 = m.G23
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[58])))
	qS = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[80])))
	if F7 != F8 {
		goto f5
	}
	F9 = m.Env.PyDict_SetItem(m, q, qS, qR)
	a = m.M
	qT = F9
f6:
	gk = 0
	if gk <= qT {
		goto f7
	}
	aq = 299
	ar = A
	as = 0
	at = q
	au = z
	av = gk
	goto j
f5:
	Ga = m.Env.PyObject_SetItem(m, q, qS, qR)
	a = m.M
	qT = Ga
	goto f6
f7:
	qU = 302
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[69])))
	di = Fn11990(m, Gc)
	a = m.M
	if di == 0 {
		b2 = qU
		b3 = A
		b4 = q
		b5 = z
		b6 = gk
		goto o
	}
	eL = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[191])))
	Ge = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[78])))
	Gf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[55])))
	Gg = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[192])))
	dj = Fn11995(m, eL+872992, Gd, Ge, Gf, Gg)
	a = m.M
	if dj == 0 {
		gl = 0
		ab = 301
		ac = gl
		ad = gl
		S = A
		ae = gl
		af = q
		ag = z
		ah = gk
		ai = gl
		aj = di
		goto h
	}
	Gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	eM = Fn11996(m, di, b+68, -2147483647, qV)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qW {
		goto cl
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qX
	if qX != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cl:
	qY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < qY {
		goto cm
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = qZ
	if qZ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cm:
	if eM == 0 {
		gv = qU
		gw = A
		gx = q
		gy = z
		goto y
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = il
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	bE = Fn11996(m, Gj, b+68, -2147483647, il)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < q0 {
		goto cn
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = q1
	if q1 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cn:
	if bE == 0 {
		dX = 301
		dY = il
		dZ = A
		d0 = 0
		d1 = q
		d2 = z
		goto q
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Gl = m.G23
	Gm = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[193])))
	if Gk != Gl {
		goto f8
	}
	Gn = m.Env.PyDict_SetItem(m, q, q2, bE)
	a = m.M
	q3 = Gn
f9:
	if 0 <= q3 {
		goto ga
	}
	t = 301
	u = bE
	v = A
	w = q
	x = z
	goto c
f8:
	Go = m.Env.PyObject_SetItem(m, q, q2, bE)
	a = m.M
	q3 = Go
	goto f9
ga:
	q4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < q4 {
		goto co
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = q5
	if q5 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
co:
	im = 0
	q6 = 308
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[69])))
	dk = Fn11990(m, Gq)
	a = m.M
	if dk == im {
		aE = q6
		aF = im
		aG = A
		aH = q
		aI = z
		goto l
	}
	eN = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[194])))
	Gs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
	Gt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[55])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[195])))
	dl = Fn11995(m, eN+873008, Gr, Gs, Gt, Gu)
	a = m.M
	if dl == 0 {
		q7 = 0
		fd = 307
		fe = im
		ff = A
		fg = q7
		fh = q
		fi = z
		fj = dk
		fk = q7
		goto t
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q8
	eO = Fn11996(m, dk, b+68, -2147483647, q8)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < q9 {
		goto cp
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ra
	if ra != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cp:
	rb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rb {
		goto cq
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rc
	if rc != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cq:
	if eO == 0 {
		gv = q6
		gw = A
		gx = q
		gy = z
		goto y
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = in
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	bF = Fn11996(m, Gx, b+68, -2147483647, in)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < rd {
		goto cr
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = re
	if re != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cr:
	if bF == 0 {
		dX = 307
		dY = in
		dZ = A
		d0 = 0
		d1 = q
		d2 = z
		goto q
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Gz = m.G23
	GA = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[196])))
	if Gy != Gz {
		goto gb
	}
	GB = m.Env.PyDict_SetItem(m, q, rf, bF)
	a = m.M
	rg = GB
gc:
	if 0 <= rg {
		goto gd
	}
	t = 307
	u = bF
	v = A
	w = q
	x = z
	goto c
gb:
	GC = m.Env.PyObject_SetItem(m, q, rf, bF)
	a = m.M
	rg = GC
	goto gc
gd:
	rh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rh {
		goto cs
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ri
	if ri != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cs:
	rj = 317
	eP = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[197])))
	GE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[78])))
	GF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[55])))
	GG = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[198])))
	aS = Fn11995(m, eP+873024, GD, GE, GF, GG)
	a = m.M
	if aS == 0 {
		gv = rj
		gw = A
		gx = q
		gy = z
		goto y
	}
	GH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GJ = m.G23
	GK = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[145])))
	if GI != GJ {
		goto ge
	}
	GL = m.Env.PyDict_SetItem(m, q, rk, aS)
	a = m.M
	rl = GL
gf:
	if rl < 0 {
		t = rj
		u = aS
		v = A
		w = q
		x = z
		goto c
	}
	rm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < rm {
		goto ct
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = rn
	if rn != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ct:
	io = 0
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[75])))
	bG = Fn11992(m, A, GO, z, q, io, io)
	a = m.M
	if bG != 0 {
		goto gg
	}
	dX = 292
	dY = io
	dZ = A
	d0 = 0
	d1 = q
	d2 = z
	goto q
ge:
	GM = m.Env.PyObject_SetItem(m, q, rk, aS)
	a = m.M
	rl = GM
	goto gf
gg:
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	ro = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[55])))
	GR = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[75])))
	GS = m.Env.PyDict_SetItem(m, GQ, GR, bG)
	a = m.M
	if !(0 <= GS) {
		t = 292
		u = bG
		v = A
		w = q
		x = z
		goto c
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rp {
		goto cu
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rq
	if rq != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cu:
	rr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rr {
		goto cv
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rs
	if rs != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rt {
		goto cw
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ru
	if ru != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cw:
	rv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < rv {
		goto cx
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rw
	if rw != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cx:
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[75])))
	dm = Fn11990(m, GU)
	a = m.M
	if dm == 0 {
		r = 1
		s = 328
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	I = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if I == 0 {
		rx = 0
		uN = 328
		uO = rx
		uP = dm
		uQ = rx
		goto ar
	}
	ry = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ry {
		goto cy
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rz
	if rz != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cy:
	rA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rA {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = rA + 1
gh:
	gm = 328
	j = Fn11993(m, I)
	a = m.M
	if j == 0 {
		bH = 0
		ab = gm
		ac = bH
		ad = bH
		S = I
		ae = bH
		af = bH
		ag = I
		ah = bH
		ai = bH
		aj = bH
		goto h
	}
	rB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rB {
		goto cz
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rC
	if rC != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cz:
	rD = 0
	k = Fn11994(m, rD, j)
	a = m.M
	if k == 0 {
		gn = 0
		v8 = gm
		v9 = rD
		wa = I
		wb = gn
		wc = j
		wd = gn
		we = gn
		wf = gn
		goto T
	}
	ip = 0
	iq = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[76])))
	GV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[78])))
	GW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[199])))
	e = Fn11991(m, k, j, rE, rE, ip, GV, GW)
	a = m.M
	if e == ip {
		aE = gm
		aF = ip
		aG = I
		aH = j
		aI = k
		goto l
	}
	if j == I {
		goto gi
	}
	GX = m.G1
	GY = m.Env.PyDict_SetItemString(m, e, GX+79663, I)
	a = m.M
	if GY < 0 {
		t = gm
		u = e
		v = I
		w = j
		x = k
		goto c
	}
gi:
	rF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rF {
		goto cA
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rG
	if rG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cA:
	GZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G2 = m.G23
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[58])))
	rJ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[80])))
	if GZ != G2 {
		goto gj
	}
	G8 = m.Env.PyDict_SetItem(m, e, rJ, rI)
	a = m.M
	rK = G8
gk:
	gp = 0
	if gp <= rK {
		goto gl
	}
	al = 335
	am = e
	an = j
	ao = k
	ap = gp
	goto k
gj:
	G9 = m.Env.PyObject_SetItem(m, e, rJ, rI)
	a = m.M
	rK = G9
	goto gk
gl:
	ir = 337
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[69])))
	dn = Fn11990(m, Hb)
	a = m.M
	if dn == 0 {
		al = ir
		am = e
		an = j
		ao = k
		ap = gp
		goto k
	}
	eQ = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[200])))
	Hd = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[78])))
	He = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[55])))
	Hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[201])))
	do = Fn11995(m, eQ+873040, Hc, Hd, He, Hf)
	a = m.M
	if do == 0 {
		dQ = ir
		dR = e
		dS = 0
		dT = j
		dU = k
		dV = dn
		dW = gp
		goto s
	}
	Hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rL
	bI = Fn11996(m, dn, b+68, -2147483647, rL)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rM {
		goto cB
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rN
	if rN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cB:
	rO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rO {
		goto cC
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = rP
	if rP != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cC:
	if bI == 0 {
		y = ir
		goto d
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Hi = m.G23
	Hj = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[202])))
	if Hh != Hi {
		goto gm
	}
	Hk = m.Env.PyDict_SetItem(m, e, rQ, bI)
	a = m.M
	rR = Hk
gn:
	rS = 0
	if rS <= rR {
		goto gp
	}
	B = 337
	C = e
	D = bI
	E = j
	F = k
	G = rS
	goto e
gm:
	Hl = m.Env.PyObject_SetItem(m, e, rQ, bI)
	a = m.M
	rR = Hl
	goto gn
gp:
	rT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rT {
		goto cD
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rU
	if rU != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cD:
	eR = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[203])))
	Hn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[78])))
	Ho = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[55])))
	Hp = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[204])))
	aT = Fn11995(m, eR+873056, Hm, Hn, Ho, Hp)
	a = m.M
	if aT == 0 {
		al = 342
		am = e
		an = j
		ao = k
		ap = 0
		goto k
	}
	Hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Hs = m.G23
	Ht = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[205])))
	if Hr != Hs {
		goto gq
	}
	Hu = m.Env.PyDict_SetItem(m, e, rV, aT)
	a = m.M
	rW = Hu
gr:
	rX = 0
	if rX <= rW {
		goto gs
	}
	B = 342
	C = e
	D = aT
	E = j
	F = k
	G = rX
	goto e
gq:
	Hv = m.Env.PyObject_SetItem(m, e, rV, aT)
	a = m.M
	rW = Hv
	goto gr
gs:
	rY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rY {
		goto cE
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rZ
	if rZ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cE:
	is = 346
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[69])))
	dp = Fn11990(m, Hx)
	a = m.M
	if dp == 0 {
		y = is
		goto d
	}
	eS = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[206])))
	Hz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[78])))
	HA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[55])))
	HB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[207])))
	bJ = Fn11995(m, eS+873072, Hy, Hz, HA, HB)
	a = m.M
	if bJ == 0 {
		gq = 0
		aW = is
		aX = e
		aY = gq
		aZ = gq
		a0 = j
		a1 = k
		a2 = dp
		a3 = gq
		a4 = gq
		goto r
	}
	HC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	HD = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = it
	r0 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < r0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = r0 + 1
gt:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = Fn11996(m, dp, b+68, -2147483647, r1)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < r2 {
		goto cF
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = r3
	if r3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cF:
	r4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < r4 {
		goto cG
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = r5
	if r5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cG:
	if bK == 0 {
		y = is
		goto d
	}
	HE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	HF = m.G23
	HG = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[128])))
	if HE != HF {
		goto gu
	}
	HH = m.Env.PyDict_SetItem(m, e, r6, bK)
	a = m.M
	r7 = HH
gv:
	r8 = 0
	if r8 <= r7 {
		goto gw
	}
	B = 346
	C = e
	D = bK
	E = j
	F = k
	G = r8
	goto e
gu:
	HI = m.Env.PyObject_SetItem(m, e, r6, bK)
	a = m.M
	r7 = HI
	goto gv
gw:
	r9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < r9 {
		goto cH
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sa
	if sa != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cH:
	iu = 357
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[69])))
	dq = Fn11990(m, HK)
	a = m.M
	if dq == 0 {
		y = iu
		goto d
	}
	eT = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[208])))
	HM = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[78])))
	HN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[55])))
	HO = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[209])))
	dr = Fn11995(m, eT+873088, HL, HM, HN, HO)
	a = m.M
	if dr == 0 {
		e7 = iu
		e8 = e
		e9 = dq
		fa = j
		fb = k
		fc = 0
		goto w
	}
	HP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sb
	bL = Fn11996(m, dq, b+68, -2147483647, sb)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sc {
		goto cI
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sd
	if sd != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cI:
	se = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < se {
		goto cJ
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sf
	if sf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cJ:
	if bL == 0 {
		y = iu
		goto d
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	HR = m.G23
	HS = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[210])))
	if HQ != HR {
		goto gx
	}
	HT = m.Env.PyDict_SetItem(m, e, sg, bL)
	a = m.M
	sh = HT
gy:
	si = 0
	if si <= sh {
		goto gz
	}
	B = 357
	C = e
	D = bL
	E = j
	F = k
	G = si
	goto e
gx:
	HU = m.Env.PyObject_SetItem(m, e, sg, bL)
	a = m.M
	sh = HU
	goto gy
gz:
	sj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sj {
		goto cK
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sk
	if sk != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cK:
	iv = 362
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[69])))
	ds = Fn11990(m, HW)
	a = m.M
	if ds == 0 {
		y = iv
		goto d
	}
	eU = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[211])))
	HY = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[78])))
	HZ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[55])))
	H0 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[212])))
	dt = Fn11995(m, eU+873104, HX, HY, HZ, H0)
	a = m.M
	if dt == 0 {
		sl = 0
		dQ = iv
		dR = e
		dS = sl
		dT = j
		dU = k
		dV = ds
		dW = sl
		goto s
	}
	H1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sm
	bM = Fn11996(m, ds, b+68, -2147483647, sm)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < sn {
		goto cL
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = so
	if so != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cL:
	sp = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sp {
		goto cM
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sq
	if sq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cM:
	if bM == 0 {
		y = iv
		goto d
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H3 = m.G23
	H4 = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[213])))
	if H2 != H3 {
		goto gA
	}
	H5 = m.Env.PyDict_SetItem(m, e, sr, bM)
	a = m.M
	ss = H5
gB:
	st = 0
	if st <= ss {
		goto gC
	}
	B = 362
	C = e
	D = bM
	E = j
	F = k
	G = st
	goto e
gA:
	H6 = m.Env.PyObject_SetItem(m, e, sr, bM)
	a = m.M
	ss = H6
	goto gB
gC:
	su = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cN:
	iw = 367
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[69])))
	du = Fn11990(m, H8)
	a = m.M
	if du == 0 {
		y = iw
		goto d
	}
	eV = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[214])))
	Ia = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[78])))
	Ib = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[55])))
	Ic = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[215])))
	dv = Fn11995(m, eV+873120, H9, Ia, Ib, Ic)
	a = m.M
	if dv == 0 {
		gr = 0
		aW = iw
		aX = e
		aY = gr
		aZ = gr
		a0 = j
		a1 = k
		a2 = du
		a3 = gr
		a4 = gr
		goto r
	}
	Id = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sw
	bN = Fn11996(m, du, b+68, -2147483647, sw)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < sx {
		goto cO
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = sy
	if sy != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cO:
	sz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < sz {
		goto cP
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = sA
	if sA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cP:
	if bN == 0 {
		y = iw
		goto d
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(e)+4))
	If = m.G23
	Ig = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[216])))
	if Ie != If {
		goto gD
	}
	Ih = m.Env.PyDict_SetItem(m, e, sB, bN)
	a = m.M
	sC = Ih
gE:
	sD = 0
	if sD <= sC {
		goto gF
	}
	B = 367
	C = e
	D = bN
	E = j
	F = k
	G = sD
	goto e
gD:
	Ii = m.Env.PyObject_SetItem(m, e, sB, bN)
	a = m.M
	sC = Ii
	goto gE
gF:
	sE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sE {
		goto cQ
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = sF
	if sF != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cQ:
	ix = 372
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[69])))
	dw = Fn11990(m, Ik)
	a = m.M
	if dw == 0 {
		y = ix
		goto d
	}
	eW = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[217])))
	Im = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[78])))
	In = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[55])))
	Io = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[218])))
	dx = Fn11995(m, eW+873136, Il, Im, In, Io)
	a = m.M
	if dx == 0 {
		e7 = ix
		e8 = e
		e9 = dw
		fa = j
		fb = k
		fc = 0
		goto w
	}
	Ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sG
	bO = Fn11996(m, dw, b+68, -2147483647, sG)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < sH {
		goto cR
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = sI
	if sI != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cR:
	sJ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < sJ {
		goto cS
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = sK
	if sK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cS:
	if bO == 0 {
		y = ix
		goto d
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ir = m.G23
	Is = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[219])))
	if Iq != Ir {
		goto gG
	}
	It = m.Env.PyDict_SetItem(m, e, sL, bO)
	a = m.M
	sM = It
gH:
	sN = 0
	if sN <= sM {
		goto gI
	}
	B = 372
	C = e
	D = bO
	E = j
	F = k
	G = sN
	goto e
gG:
	Iu = m.Env.PyObject_SetItem(m, e, sL, bO)
	a = m.M
	sM = Iu
	goto gH
gI:
	sO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < sO {
		goto cT
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sP
	if sP != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cT:
	iy = 377
	Iv = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[69])))
	dy = Fn11990(m, Iw)
	a = m.M
	if dy == 0 {
		y = iy
		goto d
	}
	eX = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[220])))
	Iy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[78])))
	Iz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[55])))
	IA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[221])))
	dz = Fn11995(m, eX+873152, Ix, Iy, Iz, IA)
	a = m.M
	if dz == 0 {
		sQ = 0
		dQ = iy
		dR = e
		dS = sQ
		dT = j
		dU = k
		dV = dy
		dW = sQ
		goto s
	}
	IB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sR
	bP = Fn11996(m, dy, b+68, -2147483647, sR)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < sS {
		goto cU
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = sT
	if sT != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cU:
	sU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < sU {
		goto cV
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = sV
	if sV != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cV:
	if bP == 0 {
		y = iy
		goto d
	}
	IC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ID = m.G23
	IE = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[222])))
	if IC != ID {
		goto gJ
	}
	IF = m.Env.PyDict_SetItem(m, e, sW, bP)
	a = m.M
	sX = IF
gK:
	sY = 0
	if sY <= sX {
		goto gL
	}
	B = 377
	C = e
	D = bP
	E = j
	F = k
	G = sY
	goto e
gJ:
	IG = m.Env.PyObject_SetItem(m, e, sW, bP)
	a = m.M
	sX = IG
	goto gK
gL:
	sZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sZ {
		goto cW
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = s0
	if s0 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cW:
	iz = 382
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[69])))
	dA = Fn11990(m, II)
	a = m.M
	if dA == 0 {
		y = iz
		goto d
	}
	eY = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[223])))
	IK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[78])))
	IL = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[55])))
	IM = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[224])))
	dB = Fn11995(m, eY+873168, IJ, IK, IL, IM)
	a = m.M
	if dB == 0 {
		gs = 0
		aW = iz
		aX = e
		aY = gs
		aZ = gs
		a0 = j
		a1 = k
		a2 = dA
		a3 = gs
		a4 = gs
		goto r
	}
	IN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s1
	bQ = Fn11996(m, dA, b+68, -2147483647, s1)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s2 {
		goto cX
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s3
	if s3 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cX:
	s4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < s4 {
		goto cY
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = s5
	if s5 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cY:
	if bQ == 0 {
		y = iz
		goto d
	}
	IO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	IP = m.G23
	IQ = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[225])))
	if IO != IP {
		goto gM
	}
	IR = m.Env.PyDict_SetItem(m, e, s6, bQ)
	a = m.M
	s7 = IR
gN:
	s8 = 0
	if s8 <= s7 {
		goto gO
	}
	B = 382
	C = e
	D = bQ
	E = j
	F = k
	G = s8
	goto e
gM:
	IS = m.Env.PyObject_SetItem(m, e, s6, bQ)
	a = m.M
	s7 = IS
	goto gN
gO:
	s9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < s9 {
		goto cZ
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ta
	if ta != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cZ:
	iA = 387
	IT = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[69])))
	dC = Fn11990(m, IU)
	a = m.M
	if dC == 0 {
		y = iA
		goto d
	}
	eZ = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[226])))
	IW = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[78])))
	IX = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[55])))
	IY = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[227])))
	dD = Fn11995(m, eZ+873184, IV, IW, IX, IY)
	a = m.M
	if dD == 0 {
		e7 = iA
		e8 = e
		e9 = dC
		fa = j
		fb = k
		fc = 0
		goto w
	}
	IZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tb
	bR = Fn11996(m, dC, b+68, -2147483647, tb)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < tc {
		goto c0
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = td
	if td != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c0:
	te = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < te {
		goto c1
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tf
	if tf != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
c1:
	if bR == 0 {
		y = iA
		goto d
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I1 = m.G23
	I2 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[228])))
	if I0 != I1 {
		goto gP
	}
	I3 = m.Env.PyDict_SetItem(m, e, tg, bR)
	a = m.M
	th = I3
gQ:
	ti = 0
	if ti <= th {
		goto gR
	}
	B = 387
	C = e
	D = bR
	E = j
	F = k
	G = ti
	goto e
gP:
	I4 = m.Env.PyObject_SetItem(m, e, tg, bR)
	a = m.M
	th = I4
	goto gQ
gR:
	tj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tj {
		goto c2
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tk
	if tk != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
c2:
	iB = 392
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[69])))
	dE = Fn11990(m, I6)
	a = m.M
	if dE == 0 {
		y = iB
		goto d
	}
	e0 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[229])))
	I8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[78])))
	I9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[55])))
	Ja = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[230])))
	dF = Fn11995(m, e0+873200, I7, I8, I9, Ja)
	a = m.M
	if dF == 0 {
		tl = 0
		dQ = iB
		dR = e
		dS = tl
		dT = j
		dU = k
		dV = dE
		dW = tl
		goto s
	}
	Jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tm
	bS = Fn11996(m, dE, b+68, -2147483647, tm)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tn {
		goto c3
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = to
	if to != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
c3:
	tp = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < tp {
		goto c4
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = tq
	if tq != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
c4:
	if bS == 0 {
		y = iB
		goto d
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Jd = m.G23
	Je = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[231])))
	if Jc != Jd {
		goto gS
	}
	Jf = m.Env.PyDict_SetItem(m, e, tr, bS)
	a = m.M
	ts = Jf
gT:
	tt = 0
	if tt <= ts {
		goto gU
	}
	B = 392
	C = e
	D = bS
	E = j
	F = k
	G = tt
	goto e
gS:
	Jg = m.Env.PyObject_SetItem(m, e, tr, bS)
	a = m.M
	ts = Jg
	goto gT
gU:
	tu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tu {
		goto c5
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tv
	if tv != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
c5:
	iC = 397
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[69])))
	dG = Fn11990(m, Ji)
	a = m.M
	if dG == 0 {
		y = iC
		goto d
	}
	e1 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[232])))
	Jk = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[78])))
	Jl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[55])))
	Jm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[233])))
	dH = Fn11995(m, e1+873216, Jj, Jk, Jl, Jm)
	a = m.M
	if dH == 0 {
		gt = 0
		aW = iC
		aX = e
		aY = gt
		aZ = gt
		a0 = j
		a1 = k
		a2 = dG
		a3 = gt
		a4 = gt
		goto r
	}
	Jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tw
	bT = Fn11996(m, dG, b+68, -2147483647, tw)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tx {
		goto c6
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ty
	if ty != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
c6:
	tz = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < tz {
		goto c7
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = tA
	if tA != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
c7:
	if bT == 0 {
		y = iC
		goto d
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Jp = m.G23
	Jq = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[234])))
	if Jo != Jp {
		goto gV
	}
	Jr = m.Env.PyDict_SetItem(m, e, tB, bT)
	a = m.M
	tC = Jr
gW:
	tD = 0
	if tD <= tC {
		goto gX
	}
	B = 397
	C = e
	D = bT
	E = j
	F = k
	G = tD
	goto e
gV:
	Js = m.Env.PyObject_SetItem(m, e, tB, bT)
	a = m.M
	tC = Js
	goto gW
gX:
	tE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tE {
		goto c8
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tF
	if tF != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
c8:
	iD = 402
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[69])))
	dI = Fn11990(m, Ju)
	a = m.M
	if dI == 0 {
		y = iD
		goto d
	}
	e2 = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[235])))
	Jw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[78])))
	Jx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[55])))
	Jy = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[236])))
	dJ = Fn11995(m, e2+873232, Jv, Jw, Jx, Jy)
	a = m.M
	if dJ == 0 {
		e7 = iD
		e8 = e
		e9 = dI
		fa = j
		fb = k
		fc = 0
		goto w
	}
	Jz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	tG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tG
	bU = Fn11996(m, dI, b+68, -2147483647, tG)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < tH {
		goto c9
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = tI
	if tI != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
c9:
	tJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < tJ {
		goto da
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = tK
	if tK != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
da:
	if bU == 0 {
		y = iD
		goto d
	}
	JA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JB = m.G23
	JC = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[237])))
	if JA != JB {
		goto gY
	}
	JD = m.Env.PyDict_SetItem(m, e, tL, bU)
	a = m.M
	tM = JD
gZ:
	tN = 0
	if tN <= tM {
		goto g0
	}
	B = 402
	C = e
	D = bU
	E = j
	F = k
	G = tN
	goto e
gY:
	JE = m.Env.PyObject_SetItem(m, e, tL, bU)
	a = m.M
	tM = JE
	goto gZ
g0:
	tO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tO {
		goto db
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tP
	if tP != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
db:
	iE = 407
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[69])))
	dK = Fn11990(m, JG)
	a = m.M
	if dK == 0 {
		y = iE
		goto d
	}
	e3 = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[238])))
	JI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[78])))
	JJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[55])))
	JK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[239])))
	dL = Fn11995(m, e3+873248, JH, JI, JJ, JK)
	a = m.M
	if dL == 0 {
		tQ = 0
		dQ = iE
		dR = e
		dS = tQ
		dT = j
		dU = k
		dV = dK
		dW = tQ
		goto s
	}
	JL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tR
	bV = Fn11996(m, dK, b+68, -2147483647, tR)
	a = m.M
	tS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tS {
		goto dc
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tT
	if tT != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dc:
	tU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tU {
		goto dd
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tV
	if tV != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dd:
	if bV == 0 {
		y = iE
		goto d
	}
	JM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JN = m.G23
	JO = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[240])))
	if JM != JN {
		goto g1
	}
	JP = m.Env.PyDict_SetItem(m, e, tW, bV)
	a = m.M
	tX = JP
g2:
	tY = 0
	if tY <= tX {
		goto g3
	}
	B = 407
	C = e
	D = bV
	E = j
	F = k
	G = tY
	goto e
g1:
	JQ = m.Env.PyObject_SetItem(m, e, tW, bV)
	a = m.M
	tX = JQ
	goto g2
g3:
	tZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < tZ {
		goto de
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t0
	if t0 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
de:
	e4 = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[241])))
	JS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[78])))
	JT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[55])))
	JU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[242])))
	aU = Fn11995(m, e4+873264, JR, JS, JT, JU)
	a = m.M
	if aU == 0 {
		al = 413
		am = e
		an = j
		ao = k
		ap = 0
		goto k
	}
	JV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	JW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JX = m.G23
	JY = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[145])))
	if JW != JX {
		goto g4
	}
	JZ = m.Env.PyDict_SetItem(m, e, t1, aU)
	a = m.M
	t2 = JZ
g5:
	t3 = 0
	if t3 <= t2 {
		goto g6
	}
	B = 413
	C = e
	D = aU
	E = j
	F = k
	G = t3
	goto e
g4:
	J0 = m.Env.PyObject_SetItem(m, e, t1, aU)
	a = m.M
	t2 = J0
	goto g5
g6:
	t4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < t4 {
		goto df
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = t5
	if t5 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
df:
	t6 = 417
	e5 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[243])))
	J2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[78])))
	J3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[55])))
	J4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[244])))
	dM = Fn11995(m, e5+873280, J1, J2, J3, J4)
	a = m.M
	if dM == 0 {
		y = t6
		goto d
	}
	J5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t7
	J6 = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[91])))
	bW = Fn11996(m, J7, b+68, -2147483647, t7)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < t8 {
		goto dg
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = t9
	if t9 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dg:
	if bW == 0 {
		y = t6
		goto d
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J9 = m.G23
	Ka = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[193])))
	if J8 != J9 {
		goto g7
	}
	Kb = m.Env.PyDict_SetItem(m, e, ua, bW)
	a = m.M
	ub = Kb
g8:
	uc = 0
	if uc <= ub {
		goto g9
	}
	B = 417
	C = e
	D = bW
	E = j
	F = k
	G = uc
	goto e
g7:
	Kc = m.Env.PyObject_SetItem(m, e, ua, bW)
	a = m.M
	ub = Kc
	goto g8
g9:
	ud = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ud {
		goto dh
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ue
	if ue != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dh:
	uf = 422
	e6 = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[245])))
	Ke = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[78])))
	Kf = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[55])))
	Kg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[246])))
	dN = Fn11995(m, e6+873296, Kd, Ke, Kf, Kg)
	a = m.M
	if dN == 0 {
		y = uf
		goto d
	}
	Kh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ug
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[91])))
	bX = Fn11996(m, Kj, b+68, -2147483647, ug)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < uh {
		goto di
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ui
	if ui != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
di:
	if bX == 0 {
		y = uf
		goto d
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kl = m.G23
	Km = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[196])))
	if Kk != Kl {
		goto ha
	}
	Kn = m.Env.PyDict_SetItem(m, e, uj, bX)
	a = m.M
	uk = Kn
hb:
	ul = 0
	if ul <= uk {
		goto hc
	}
	B = 422
	C = e
	D = bX
	E = j
	F = k
	G = ul
	goto e
ha:
	Ko = m.Env.PyObject_SetItem(m, e, uj, bX)
	a = m.M
	uk = Ko
	goto hb
hc:
	um = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < um {
		goto dj
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = un
	if un != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dj:
	iF = 0
	Kp = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[76])))
	bY = Fn11992(m, k, Kq, j, e, iF, iF)
	a = m.M
	if bY == 0 {
		al = 328
		am = e
		an = j
		ao = k
		ap = iF
		goto k
	}
	Kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	uo = 0
	up = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[55])))
	Kt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[76])))
	Ku = m.Env.PyDict_SetItem(m, Ks, Kt, bY)
	a = m.M
	if !(uo <= Ku) {
		B = 328
		C = e
		D = bY
		E = j
		F = k
		G = uo
		goto e
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uq {
		goto dk
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ur
	if ur != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dk:
	us = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < us {
		goto dl
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ut
	if ut != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dl:
	uu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uu {
		goto dm
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = uv
	if uv != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dm:
	uw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uw {
		goto dn
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ux
	if ux != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dn:
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[76])))
	aV = Fn11990(m, Kw)
	a = m.M
	if aV == 0 {
		goto do
	}
	Kx = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[141])))
	Ky = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(Ky)+72))
	if uz == 0 {
		goto hd
	}
	Kz = m.T0[uz].(func(*base.Module, int32, int32) int32)(m, aV, uy)
	a = m.M
	dO = Kz
he:
	if dO != 0 {
		goto hf
	}
	iG = 0
	al = 427
	am = aV
	an = iG
	ao = iG
	ap = iG
	goto k
do:
	r = 1
	s = 427
	goto b
hd:
	KA = m.Env.PyObject_GetAttr(m, aV, uy)
	a = m.M
	dO = KA
	goto he
hf:
	uA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uA {
		goto dp
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uB
	if uB != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dp:
	KB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = KB
	uC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uC
	gu = Fn11996(m, dO, b+68, -2147483647, uC)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < uD {
		goto dq
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = uE
	if uE != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
dq:
	if gu == 0 {
		goto do
	}
	uF = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < uF {
		goto dr
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = uG
	if uG != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
dr:
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	uH = 0
	uI = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[55])))
	KD = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[247])))
	KE = m.Env.PyDict_SetItem(m, KC, KD, dP)
	a = m.M
	if !(uH <= KE) {
		uT = 1
		uU = dP
		uV = uH
		goto ap
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < uJ {
		goto m
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = uK
	if uK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	goto m
dw:
	KQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if KQ != 0 {
		goto m
	}
	KR = m.G1
	KS = m.G3
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	m.Env.PyErr_SetString(m, KT, KR+17774)
	a = m.M
	goto m
dy:
	wJ = 0
	goto dz
}
