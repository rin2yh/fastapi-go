//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p10"
	"unsafe"
)

func Fn1563(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn1500(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G38
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+39158)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn6290(m *base.Module, l0 int32) int32 {
	a := m.M
	var Ez, b, EA, lm, EB, EC, ED, ln, lo, h5, i8, lp, lq, lr, ls, lt int32
	var lu, i9, EE, EF, EG, EH, ja, lv, jb, lw, EI, lx, jc, EJ, ly, EK int32
	var lz, lA, lB, lC, lD, lE, lF, jd, aJ, fk, lG, lH, je, EL, EM, ed int32
	var h6, dw, EN, EO, lI, lJ, EP, lK, lL, jf, fl, EQ, ER, jg, h7, jh int32
	var ji, h8, h9, jj, jk, ia, jl, ES, ET, lM, lN, ib, EU, ic, lO, lP int32
	var EV, lQ, lR, jm, id, lS, EW, lT, lU, jn, jo, lV, lW, lX, lY, lZ int32
	var jp, l1, EX, EY, EZ, l2, dx, E0, l3, fm, E1, l4, E2, l5, E3, l6 int32
	var E4, l7, E5, l8, fn, l9, ma, mb, mc, E6, E7, jq, E8, E9, Fa, md int32
	var me, mf, mg, mh, mi, mj, Fb, Fc, Fd, Fe, mk, Ff, fo, fp, ml, mm int32
	var mn, mo, mp, Fg, mq, Fh, Fi, Fj, Fk, jr, Fl, Fm, Fn, Fo, js, Fp int32
	var Fq, mr, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE int32
	var FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ, FR, aT, FS, FT int32
	var ms, ee, mt, mu, FU, FV, FW, mv, mw, jt, FX, FY, ef, mx, FZ, F0 int32
	var F1, my, mz, ju, F2, F3, eg, mA, F4, F5, F6, mB, mC, jv, F7, F8 int32
	var eh, mD, F9, Ga, Gb, mE, mF, jw, Gc, Gd, ei, mG, Ge, Gf, Gg, mH int32
	var mI, jx, Gh, Gi, ej, mJ, Gj, Gk, Gl, mK, mL, ie, Gm, Gn, ek, mM int32
	var Go, Gp, Gq, mN, mO, fq, Gr, Gs, Gt, Gu, W, fr, mP, mQ, mR, mS int32
	var bG, mT, el, mU, Gv, Gw, Gx, mV, mW, em, mX, Gy, Gz, GA, mY, mZ int32
	var en, m0, GB, GC, GD, m1, m2, eo, m3, GE, GF, GG, m4, m5, ep, GH int32
	var GI, GJ, m6, m7, m8, m9, jy, GK, GL, aU, jz, na, nb, eq, nc, er int32
	var nd, GM, GN, GO, ne, nf, es, ng, GP, GQ, GR, nh, ni, et, GS, GT int32
	var GU, nj, nk, nl, nm, nn, GV, GW, dy, no, GX, np, eu, GY, GZ, G2 int32
	var nq, nr, ns, nt, nu, G4, Ha, dz, nv, Hb, nw, ev, Hc, Hd, He, nx int32
	var ny, nz, nA, jA, Hf, Hg, Hh, bH, nB, nC, ig, nD, ew, nE, Hi, Hj int32
	var Hk, nF, nG, ex, Hl, Hm, Hn, nH, nI, nJ, nK, nL, Ho, Hp, dA, nM int32
	var Hq, nN, ey, Hr, Hs, Ht, nO, nP, nQ, nR, ih, Hu, Hv, Hw, Hx, aV int32
	var jB, nS, nT, ez, nU, eA, nV, Hy, Hz, HA, nW, nX, eB, nY, HB, HC int32
	var HD, nZ, n0, eC, HE, HF, HG, n1, n2, n3, n4, n5, HH, HI, dB, n6 int32
	var HJ, n7, eD, HK, HL, HM, n8, n9, oa, ob, jC, HN, HO, HP, bI, oc int32
	var od, ii, oe, eE, of, HQ, HR, HS, og, oh, eF, HT, HU, HV, oi, oj int32
	var ok, ol, ij, HW, HX, HY, HZ, aW, jD, om, on, eG, oo, eH, op, H0 int32
	var H1, H2, oq, or, eI, os, H3, H4, H5, ot, ou, eJ, H6, H7, H8, ov int32
	var ow, ox, oy, jE, H9, Ia, Ib, bJ, oz, oA, ik, oB, eK, oC, Ic, Id int32
	var Ie, oD, oE, eL, If, Ig, Ih, oF, oG, oH, oI, oJ, Ii, Ij, dC, oK int32
	var Ik, oL, eM, Il, Im, In, oM, oN, oO, oP, oQ, Io, Ip, dD, oR, Iq int32
	var oS, eN, Ir, Is, It, oT, oU, oV, oW, oX, Iu, Iv, dE, oY, Iw, oZ int32
	var eO, Ix, Iy, Iz, o0, o1, o2, o3, il, IA, IB, IC, ID, aX, jF, o4 int32
	var o5, eP, o6, eQ, o7, IE, IF, IG, o8, o9, eR, pa, IH, II, IJ, pb int32
	var pc, eS, IK, IL, IM, pd, pe, pf, pg, fs, IN, IO, IP, IQ, X, ft int32
	var ph, pi, pj, pk, bK, pl, eT, pm, IR, IS, IT, pn, po, eU, pp, IU int32
	var IV, IW, pq, pr, eV, ps, IX, IY, IZ, pt, pu, eW, pv, I0, I1, I2 int32
	var pw, px, eX, I3, I4, I5, py, pz, pA, pB, pC, I6, bL, pD, pE, im int32
	var pF, eY, pG, I7, I8, I9, pH, pI, eZ, jG, Ja, Jb, Jc, pJ, pK, pL int32
	var pM, pN, Jd, Je, ae, pO, in, Q, io, pP, pQ, pR, af, pS, jH, pT int32
	var Jf, Jg, Y, jI, Jh, Ji, jJ, pU, pV, pW, aY, e0, aZ, pX, Jj, Jk int32
	var Jl, pY, Jm, Jn, Jo, pZ, Jp, Jq, Jr, fu, jK, Js, Jt, Ju, Jv, bM int32
	var Jw, Jx, fv, Jy, Jz, JA, p0, JB, JC, p1, p2, p3, p4, JD, JE, c1 int32
	var JF, p5, p6, p7, p8, JG, JH, JI, p9, qa, qb, qc, qd, qe, qf, qg int32
	var JJ, JK, e1, al, qh, qi, qj, ip, am, qk, ql, a0, qm, qn, JL, O int32
	var JM, JN, qo, qp, JO, JP, qq, qr, qs, JQ, JR, qt, qu, JS, JT, qv int32
	var qw, qx, JU, JV, qy, qz, JW, JX, qA, qB, qC, JY, JZ, qD, jL, J0 int32
	var J1, dF, J2, qE, qF, J3, J4, J5, qG, qH, qI, qJ, qK, qL, qM, qN int32
	var b0, qO, J6, J7, J8, qP, J9, Ka, Kb, fw, jM, Kc, Kd, Ke, Kf, c2 int32
	var Kg, fx, qQ, qR, Kh, Ki, Kj, qS, qT, b1, qU, Kk, Kl, Km, qV, Kn int32
	var Ko, Kp, fy, jN, Kq, Kr, Ks, Kt, c3, Ku, fz, qW, qX, Kv, Kw, Kx int32
	var qY, qZ, b2, q0, Ky, Kz, KA, q1, KB, KC, KD, fA, jO, KE, KF, KG int32
	var KH, c4, KI, fB, q2, q3, KJ, KK, KL, q4, q5, a7, q6, KM, KN, KO int32
	var q7, KP, KQ, KR, q8, KS, KT, KU, q9, KV, KW, KX, fC, jP, KY, KZ int32
	var K0, K1, c5, K2, fD, ra, rb, K3, K4, K5, rc, rd, K6, K7, c6, K8 int32
	var re, K9, rf, La, Lb, e2, rg, rh, ri, Lc, Ld, e3, rj, rk, rl, rm int32
	var Le, Lf, Lg, rn, ro, Lh, Li, c7, Lj, rp, Lk, rq, Ll, Lm, e4, rr int32
	var rs, rt, Ln, Lo, e5, ru, rv, rw, rx, Lp, Lq, Lr, ry, rz, b3, rA int32
	var Ls, Lt, Lu, rB, Lv, Lw, Lx, fE, jQ, Ly, Lz, LA, LB, c8, LC, fF int32
	var rC, LD, LE, LF, rD, rE, rF, jR, LG, rG, LH, y, b4, rH, LI, LJ int32
	var LK, rI, LL, LM, LN, fG, jS, LO, LP, LQ, LR, b5, LS, fH, LT, LU int32
	var LV, rJ, LW, LX, rK, rL, rM, rN, a1, iq, rO, LY, LZ, L0, rP, L3 int32
	var L5, L7, rQ, Ma, Mb, Mc, fI, jT, Md, Me, Mf, Mg, b6, Mh, fJ, Mi int32
	var Mj, Mk, rR, Ml, Mm, rS, rT, rU, rV, a8, rW, Mn, Mo, Mp, rX, Mq int32
	var Mr, Ms, rY, Mt, Mu, Mv, rZ, Mw, Mx, My, fK, Mz, r0, MA, MB, MC int32
	var b7, MD, fL, ME, MF, MG, r1, MH, MI, r2, r3, r4, r5, ap, fM, r6 int32
	var MJ, MK, ML, r7, MM, MN, MO, r8, MP, MQ, MR, r9, MS, MT, MU, fN int32
	var MV, sa, MW, MX, MY, b8, MZ, fO, M0, M1, M2, sb, M3, M4, sc, sd int32
	var se, sf, sg, M5, M6, M7, dG, M8, sh, si, M9, Na, Nb, sj, sk, sl int32
	var sm, Nc, Nd, e6, ag, sn, so, sp, x, sq, sr, ss, ir, G, st, su int32
	var Ne, h, Nf, Ng, sv, sw, R, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np int32
	var Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, ah, sx, sy, NB, NC int32
	var ND, sz, sA, NE, NF, NG, sB, sC, NH, NI, NJ, sD, sE, NK, NL, NM int32
	var sF, sG, NN, NO, NP, sH, sI, NQ, NR, NS, sJ, sK, NT, NU, NV, sL int32
	var sM, NW, NX, NY, fP, sN, NZ, N0, N1, N2, bN, N3, sO, sP, sQ, sR int32
	var sS, sT, N4, N5, N6, sU, N7, N8, sV, sW, sX, sY, b9, sZ, s0, N9 int32
	var Oa, Ob, s1, Oc, Od, Oe, fQ, jU, Of, Og, Oh, Oi, ca, Oj, fR, Ok int32
	var Ol, Om, s2, On, Oo, s3, s4, s5, s6, a9, s7, s8, Op, Oq, Or, s9 int32
	var ta, Os, Ot, Ou, tb, tc, Ov, Ow, Ox, fS, td, Oy, Oz, OA, OB, cb int32
	var OC, fT, OD, OE, OF, te, OG, OH, tf, tg, th, ti, ba, tj, tk, OI int32
	var OJ, OK, tl, OL, OM, ON, tm, OO, OP, OQ, tn, OR, OS, OT, fU, OU int32
	var to, OV, OW, OX, cc, OY, fV, OZ, O0, O1, tp, O2, O3, tq, tr, ts int32
	var tt, bO, tu, tv, O4, O5, O6, tw, tx, O7, O8, O9, fW, ty, Pa, Pb int32
	var Pc, Pd, cd, Pe, fX, Pf, Pg, Ph, tz, Pi, Pj, tA, tB, tC, tD, c9 int32
	var tE, tF, Pk, Pl, Pm, fY, jV, Pn, Po, Pp, Pq, ce, Pr, fZ, Ps, Pt int32
	var Pu, tG, Pv, Pw, tH, tI, tJ, tK, Px, Py, dH, Pz, tL, tM, PA, PB int32
	var PC, tN, tO, tP, tQ, tR, tS, tT, tU, PD, PE, e7, tV, ai, jW, tW int32
	var tX, tY, s, tZ, t0, t1, v, t2, t3, t4, PF, f, t5, PG, PH, t6 int32
	var t7, is, bb, t8, PI, PJ, PK, PL, jX, PM, PN, PO, PP, a2, t9, ua int32
	var PQ, PR, PS, ub, uc, PT, PU, PV, ud, ue, PW, PX, PY, uf, ug, PZ int32
	var P0, P1, uh, ui, P2, P3, P4, it, f0, P5, P6, P7, P8, bP, P9, uj int32
	var uk, ul, um, un, uo, Qa, Qb, Qc, up, Qd, Qe, uq, jY, ur, us, f1 int32
	var bc, ut, uu, Qf, Qg, Qh, uv, uw, Qi, Qj, Qk, iu, f2, Ql, Qm, Qn int32
	var Qo, cf, Qp, f3, Qq, Qr, Qs, ux, Qt, Qu, uy, jZ, uz, uA, e8, a3 int32
	var uB, uC, Qv, Qw, Qx, uD, uE, Qy, Qz, QA, uF, uG, QB, QC, QD, iv int32
	var f4, QE, QF, QG, QH, cg, QI, f5, QJ, QK, QL, uH, QM, QN, uI, j0 int32
	var uJ, uK, dI, aq, uL, uM, QO, QP, QQ, uN, uO, QR, QS, QT, uP, uQ int32
	var QU, QV, QW, uR, uS, QX, QY, QZ, j1, f6, Q0, Q1, Q2, Q3, ch, Q4 int32
	var f7, Q5, Q6, Q7, uT, Q8, Q9, uU, j2, uV, uW, f8, bd, uX, uY, Ra int32
	var Rb, Rc, uZ, u0, Rd, Re, Rf, iw, f9, Rg, Rh, Ri, Rj, ci, Rk, ga int32
	var Rl, Rm, Rn, u1, Ro, Rp, u2, j3, u3, u4, ix, cj, u5, u6, Rq, Rr int32
	var Rs, iy, gb, Rt, Ru, Rv, Rw, ck, Rx, gc, Ry, Rz, RA, u7, RB, RC int32
	var u8, j4, u9, va, vb, RD, RE, dJ, RF, vc, RG, RH, RI, j5, vd, ve int32
	var vf, vg, vh, vi, vj, vk, RJ, RK, e9, an, vl, vm, vn, z, vo, vp int32
	var gd, K, j6, vq, vr, vs, RL, g, j7, vt, RM, RN, vu, vv, be, vw int32
	var RO, RP, RQ, RR, j8, RS, RT, RU, RV, ar, vx, RW, RX, RY, vy, RZ int32
	var R0, R1, vz, R2, R3, R4, vA, R5, R6, R7, vB, R8, R9, Sa, vC, Sb int32
	var Sc, Sd, vD, Se, Sf, Sg, ge, j9, Sh, Si, Sj, Sk, bf, Sl, Sm, ka int32
	var vE, vF, vG, vH, vI, vJ, vK, Sn, So, Sp, vL, Sq, Sr, vM, vN, vO int32
	var vP, vQ, da, vR, vS, Ss, St, Su, iz, gf, Sv, Sw, Sx, Sy, dK, Sz int32
	var gg, kb, SA, SB, dL, vT, vU, SC, SD, SE, vV, SF, SG, vW, vX, vY int32
	var vZ, v0, cl, v1, v2, SH, SI, SJ, v3, v4, SK, SL, SM, iA, gh, SN int32
	var SO, SP, SQ, cm, SR, gi, SS, ST, SU, v5, SV, SW, v6, v7, v8, v9 int32
	var bQ, wa, wb, SX, SY, SZ, wc, wd, S0, S1, S2, we, wf, S3, S4, S5 int32
	var iB, gj, S6, S7, S8, S9, cn, Ta, gk, Tb, Tc, Td, wg, Te, Tf, wh int32
	var wi, wj, wk, wl, bg, wm, wn, Tg, Th, Ti, wo, wp, Tj, Tk, Tl, wq int32
	var wr, Tm, Tn, To, ws, wt, Tp, Tq, Tr, kc, gl, Ts, Tt, Tu, Tv, co int32
	var Tw, gm, Tx, Ty, Tz, wu, TA, TB, wv, ww, wx, wy, cp, wz, wA, TC int32
	var TD, TE, wB, wC, TF, TG, TH, iC, gn, TI, TJ, TK, TL, cq, TM, gp int32
	var TN, TO, TP, wD, TQ, TR, wE, wF, wG, wH, wI, db, wJ, wK, TS, TT int32
	var TU, iD, gq, TV, TW, TX, TY, cr, TZ, gr, T1, T2, T3, wL, T4, T5 int32
	var wM, wN, wO, wP, T6, T7, dM, dc, dd, T8, wQ, wR, T9, Ua, Ub, wS int32
	var wT, wU, wV, wW, wX, wY, wZ, Uc, Ud, fa, w0, w1, aj, kd, w2, w3 int32
	var w4, L, iE, w5, w6, P, w7, w8, w9, Ue, r, xa, Uf, Ug, xb, xc int32
	var ke, bh, xd, xe, Uh, Ui, Uj, xf, xg, Uk, Ul, Um, xh, xi, Un, Uo int32
	var Up, xj, xk, Uq, Ur, Us, iF, gs, Ut, Uu, Uv, Uw, bR, Ux, Uy, kf int32
	var xl, gt, Uz, UA, UB, xm, UC, UD, xn, xo, xp, xq, iG, de, xr, xs int32
	var UE, UF, UG, iH, gu, UH, UI, UJ, UK, dN, UL, gv, kg, UM, UN, dO int32
	var xt, xu, UO, UP, UQ, xv, UR, US, xw, xx, xy, xz, kh, cs, xA, xB int32
	var UT, UU, UV, xC, xD, UW, UX, UY, iI, gw, UZ, U0, U1, U2, ct, U3 int32
	var gx, U4, U5, U6, xE, U7, U8, xF, xG, xH, fb, a4, xI, xJ, U9, Va int32
	var Vb, xK, xL, Vc, Vd, Ve, xM, xN, Vf, Vg, Vh, iJ, gy, Vi, Vj, Vk int32
	var Vl, cu, Vm, gz, Vn, Vo, Vp, xO, Vq, Vr, xP, xQ, xR, xS, ki, bi int32
	var xT, xU, Vs, Vt, Vu, xV, xW, Vv, Vw, Vx, xX, xY, Vy, Vz, VA, xZ int32
	var x0, VB, VC, VD, kj, gA, VE, VF, VG, VH, cv, VI, gB, VJ, VK, VL int32
	var x1, VM, VN, x2, x3, x4, gC, bj, x5, x6, VO, VP, VQ, x7, x8, VR int32
	var VS, VT, iK, gD, VU, VV, VW, VX, cw, VY, gE, VZ, V0, V1, x9, V2 int32
	var V3, ya, yb, yc, yd, kk, df, ye, yf, V4, V5, V6, iL, gF, V7, V8 int32
	var V9, Wa, cx, Wb, gG, Wc, Wd, We, yg, Wf, Wg, yh, yi, yj, Wh, Wi int32
	var dP, Wj, yk, Wk, Wl, Wm, yl, ym, yn, yo, yp, yq, yr, ys, yt, Wn int32
	var Wo, gH, yu, Wp, Wq, fc, yv, yw, iM, yx, Wr, Ws, Wt, yy, yz, Wu int32
	var Wv, dQ, yA, Ww, Wx, fd, fe, yB, yC, yD, yE, kl, yF, ak, yG, yH int32
	var yI, Z, iN, yJ, yK, ao, yL, yM, yN, Wy, N, yO, Wz, WA, yP, yQ int32
	var km, dg, yR, yS, WB, WC, WD, iO, gI, WE, WF, WG, WH, cy, WI, gJ int32
	var WJ, WK, WL, yT, WM, WN, yU, yV, yW, kn, dh, yX, yY, WO, WP, WQ int32
	var ko, gK, WR, WS, WT, WU, cz, WV, gL, WW, WX, WY, yZ, WZ, W0, y0 int32
	var y1, y2, kp, bk, y3, y4, W1, W2, W3, y5, y6, W4, W5, W6, y7, y8 int32
	var W7, W8, W9, y9, za, Xa, Xb, Xc, kq, gM, Xd, Xe, Xf, Xg, cA, Xh int32
	var gN, Xi, Xj, Xk, zb, Xl, Xm, zc, zd, ze, Xn, Xo, dR, Xp, zf, Xq int32
	var Xr, Xs, zg, zh, zi, zj, zk, zl, zm, zn, cB, zo, Xt, Xu, Xv, zp int32
	var Xw, Xx, Xy, gO, kr, Xz, XA, XB, XC, di, XD, gP, zq, zr, XE, XF int32
	var XG, zs, zt, ks, kt, XH, zu, XI, w, ku, dj, kv, zv, zw, XJ, XK int32
	var XL, iP, gQ, XM, XN, XO, XP, cC, XQ, gR, XR, XS, XT, zx, XU, XV int32
	var zy, zz, zA, iQ, cD, zB, zC, XW, XX, XY, kw, gS, XZ, X0, X1, X2 int32
	var cE, X3, gT, X4, X5, X6, zD, X7, X8, zE, zF, zG, zH, zI, kx, cF int32
	var zJ, zK, X9, Ya, Yb, zL, zM, Yc, Yd, Ye, ky, gU, Yf, Yg, Yh, Yi int32
	var cG, Yj, gV, Yk, Yl, Ym, zN, Yn, Yo, zO, zP, zQ, ff, a5, zR, zS int32
	var Yp, Yq, Yr, zT, zU, Ys, Yt, Yu, zV, zW, Yv, Yw, Yx, iR, gW, Yy int32
	var Yz, YA, YB, cH, YC, gX, YD, YE, YF, zX, YG, YH, zY, zZ, z0, z1 int32
	var z2, z3, YI, YJ, z4, YK, dS, YL, z5, z6, YM, YN, YO, z7, z8, z9 int32
	var Aa, Ab, kz, kA, YP, Ac, YQ, c, iS, bl, Ad, YR, YS, YT, YU, kB int32
	var YV, YW, YX, YY, as, Ae, Af, YZ, Y0, Y1, Ag, Ah, Y2, Y3, Y4, Ai int32
	var Aj, Y5, Y6, Y7, Ak, Al, Y8, Y9, Za, Am, An, Zb, Zc, Zd, Ao, Ap int32
	var Ze, Zf, Zg, Aq, Ar, Zh, Zi, Zj, iT, gY, Zk, Zl, Zm, Zn, bm, Zo int32
	var Zp, kC, As, At, Au, Av, Aw, Ax, Ay, Zq, Zr, Zs, Az, Zt, Zu, AA int32
	var AB, AC, AD, AE, kD, bn, AF, AG, Zv, Zw, Zx, AH, AI, Zy, Zz, ZA int32
	var AJ, AK, ZB, ZC, ZD, AL, AM, ZE, ZF, ZG, kE, gZ, ZH, ZI, ZJ, ZK int32
	var cI, ZL, g0, ZM, ZN, ZO, AN, ZP, ZQ, AO, AP, AQ, fg, a6, AR, AS int32
	var ZR, ZS, ZT, AT, AU, ZU, ZV, ZW, AV, AW, ZX, ZY, ZZ, iU, g1, Z0 int32
	var Z1, Z2, Z3, cJ, Z4, g2, Z5, Z6, Z7, AX, Z8, Z9, AY, AZ, A0, A1 int32
	var A2, kF, bo, A3, A4, aaa, aab, aac, A5, A6, aad, aae, aaf, A7, A8, aag int32
	var aah, aai, A9, Ba, aaj, aak, aal, kG, g3, aam, aan, aao, aap, cK, aaq, g4 int32
	var aar, aas, aat, Bb, aau, aav, Bc, Bd, Be, dT, at, Bf, Bg, aaw, aax, aay int32
	var Bh, Bi, aaz, aaA, aaB, Bj, Bk, aaC, aaD, aaE, Bl, Bm, aaF, aaG, aaH, kH int32
	var g5, aaI, aaJ, aaK, aaL, cL, aaM, g6, aaN, aaO, aaP, Bn, aaQ, aaR, Bo, Bp int32
	var Bq, Br, Bs, kI, bp, Bt, Bu, aaS, aaT, aaU, Bv, Bw, aaV, aaW, aaX, Bx int32
	var By, aaY, aaZ, aa0, Bz, BA, aa1, aa2, aa3, kJ, g7, aa4, aa5, aa6, aa7, cM int32
	var aa8, g8, aa9, aba, abb, BB, abc, abd, BC, BD, BE, g9, bq, BF, BG, abe int32
	var abf, abg, BH, BI, abh, abi, abj, iV, ha, abk, abl, abm, abn, cN, abo, hb int32
	var abp, abq, abr, BJ, abs, abt, BK, BL, BM, BN, BO, kK, br, BP, BQ, abu int32
	var abv, abw, BR, BS, abx, aby, abz, BT, BU, abA, abB, abC, BV, BW, abD, abE int32
	var abF, iW, hc, abG, abH, abI, abJ, bS, abK, abL, kL, BX, hd, abM, abN, abO int32
	var BY, abP, abQ, BZ, B0, B1, fh, aK, B2, B3, abR, abS, abT, B4, B5, abU int32
	var abV, abW, B6, B7, abX, abY, abZ, B8, ab0, ab1, ab2, he, kM, ab3, ab4, ab5 int32
	var ab6, bT, ab7, ab8, kN, B9, hf, ab9, aca, acb, Ca, acc, acd, Cb, Cc, Cd int32
	var Ce, Cf, iX, aL, Cg, Ch, ace, acf, acg, Ci, Cj, ach, aci, acj, Ck, Cl int32
	var ack, acl, acm, Cm, Cn, acn, aco, acp, Co, Cp, acq, acr, acs, Cq, Cr, act int32
	var acu, acv, iY, hg, acw, acx, acy, acz, bU, acA, acB, kO, Cs, hh, acC, acD int32
	var acE, Ct, acF, acG, Cu, hi, Cv, Cw, dU, au, Cx, acH, acI, acJ, Cy, acK int32
	var acL, acM, Cz, acN, acO, acP, CA, acQ, acR, acS, hj, kP, acT, acU, acV, acW int32
	var bV, acX, acY, kQ, CB, hk, acZ, ac0, ac1, CC, ac2, ac3, CD, CE, CF, CG int32
	var CH, CI, ac4, ac5, CJ, ac6, dV, ac7, CK, CL, ac8, ac9, ada, CM, CN, CO int32
	var CP, CQ, fi, CR, CS, adb, adc, add, kR, CT, CU, kS, CV, iZ, CW, kT int32
	var hl, CX, hm, CY, hn, CZ, ho, C0, dk, kU, kV, C1, aa, ab, ac, ad int32
	var i0, kW, C2, kX, kY, kZ, C3, av, aw, C4, C5, C6, C7, C8, C9, hp int32
	var Da, Db, Dc, k0, Dd, De, Df, Dg, Dh, k1, Di, hq, dW, dX, dY, dl int32
	var dm, dn, do, dp, dq, Dj, i1, i2, k2, Dk, Dl, hr, dZ, Dm, Dn, ax int32
	var ay, az, aA, aB, aC, Do, Dp, Dq, k3, hs, Dr, i3, k4, Ds, Dt, Du int32
	var Dv, Dw, Dx, ht, hu, hv, hw, hx, hy, Dy, Dz, DA, k5, aD, aE, aF int32
	var aG, aH, aI, DB, fj, k6, DC, d0, i4, DD, DE, DF, DG, DH, DI, DJ int32
	var DK, DL, DM, DN, DO, k7, k8, d1, d2, d3, d4, d5, d6, DP, DQ, DR int32
	var dr, d7, DS, cO, cP, DT, DU, DV, DW, i5, i6, hz, hA, hB, k9, d8 int32
	var d9, ea, DX, bs, bt, bu, bv, bw, DY, DZ, D0, D1, D2, D3, la, D4 int32
	var cQ, cR, cS, cT, cU, cV, D5, lb, lc, ld, le, lf, lg, D6, hC, hD int32
	var hE, hF, hG, D7, H, I, J, lh, t, u, D8, bW, bX, bY, bZ, D9 int32
	var hH, hI, hJ, hK, hL, hM, Ea, S, T, U, V, Eb, A, B, C, D int32
	var E, F, Ec, j, i, k, l, n, o, p, q, Ed, Ee, aM, aN, aO int32
	var aP, aQ, aR, aS, Ef, Eg, hN, hO, hP, hQ, hR, hS, bx, by, bz, bA int32
	var bB, bC, Eh, Ei, hT, hU, hV, hW, hX, cW, cX, cY, cZ, c0, Ej, Ek int32
	var hY, hZ, h0, h1, ds, dt, du, dv, El, Em, h2, h3, h4, bD, bE, bF int32
	var En, Eo, eb, ec, Ep, Eq, Er, ade, adf, adg, li, lj, Es, Et, d, e int32
	var adh, Eu, adi, adj, lk, Ev, i7, adk, Ew, Ex, adl, adm, adn, ado, adp, adq int32
	var Ey, ll int32
	var adr, ads, adt, adu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EI, Jw, Jx, JF, J2, Kg, Ku, KI, K2, LC, LS, Mh, MD, MZ, M8, N3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Oj, OC, OY, Pe, Pr, Pz, P9, Qp, QI, Q4, Rk, Rx, RF, Sl, Sz, SR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ta, Tw, TM, TZ, T8, Ux, UL, U3, Vm, VI, VY, Wb, Wj, WI, WV, Xh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Xp, XD, XQ, X3, Yj, YC, YL, Zo, ZL, Z4, aaq, aaM, aa8, abo, abK, ab7
	_, _, _ = acA, acX, ac7
	Ez = m.G0
	b = Ez - 256
	m.G0 = b
	EA = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[0])))
	if lm == 0 {
		goto eZ
	}
	if lm != l0 {
		goto e0
	}
	ll = 0
bn:
	m.G0 = b + 256
	return ll
eZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ln {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ln + 1
e1:
	lo = m.G1
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[0]))) = l0
	h5 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[1]))) = h5
	i8 = 0
	if h5 != 0 {
		goto e2
	}
	d = i8
	e = 1
a:
	adh = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[0])))
	if Eu == 0 {
		goto e3
	}
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[1])))
	if d^1|base.B2i32(adj == 0) != 0 {
		i7 = Eu
		goto e4
	}
	lk = m.G1
	Fn6328(m, lk+39129, e, lk+2057)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[0])))
	if Ev == 0 {
		goto q
	}
	i7 = Ev
e4:
	adk = m.G1
	*(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[0]))) = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < Ew {
		goto q
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Ex
	if Ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
q:
	adp = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[0])))
	if adq != 0 {
		goto e5
	}
	Ey = -1
e6:
	ll = Ey
	goto bn
e0:
	EB = m.G1
	EC = m.G6
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	m.Env.PyErr_SetString(m, ED, EB+87349)
	a = m.M
	ll = -1
	goto bn
e2:
	lp = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < lp {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = lp + 1
e7:
	lq = m.G1
	lr = m.Env.PyImport_AddModuleRef(m, lq+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[2]))) = lr
	if lr == 0 {
		d = i8
		e = 1
		goto a
	}
	ls = m.G1
	lt = m.Env.PyImport_AddModuleRef(m, ls+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[3]))) = lt
	if lt == 0 {
		d = i8
		e = 1
		goto a
	}
	lu = 0
	i9 = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[0])))
	EF = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[2])))
	EG = m.Env.PyObject_SetAttrString(m, EE, i9+71284, EF)
	a = m.M
	if !(lu <= EG) {
		d = lu
		e = 1
		goto a
	}
	EH = m.G7
	ja = *(*int32)(unsafe.Add(a, uint32(EH)))
	if ja&-65536 == 51314688 {
		goto e8
	}
	lv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ja) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ja)>>(uint(lv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jb + 39134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jb + 38923
	lw = b + 48
	EI = m.Env.PyOS_snprintf(m, lw, int32(200), jb+58098, b+lv)
	a = m.M
	lx = 1
	jc = 0
	EJ = m.Env.PyErr_WarnEx(m, jc, lw, lx)
	a = m.M
	if EJ < jc {
		d = jc
		e = lx
		goto a
	}
e8:
	ly = 0
	EK = m.G1
	lz = m.Env.PyTuple_New(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[4]))) = lz
	if lz == 0 {
		d = ly
		e = 1
		goto a
	}
	lA = 0
	lB = m.G1
	lC = m.Env.PyBytes_FromStringAndSize(m, lB+89434, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[5]))) = lC
	if lC == 0 {
		d = lA
		e = 1
		goto a
	}
	lD = 0
	lE = m.G1
	lF = m.Env.PyUnicode_FromStringAndSize(m, lE+89434, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[6]))) = lF
	if lF == 0 {
		d = lD
		e = 1
		goto a
	}
	jd = 0
	aJ = m.Env.PyBytes_FromStringAndSize(m, jd, int32(9362))
	a = m.M
	if aJ == jd {
		d = jd
		e = 1
		goto a
	}
	fk = aJ + 16
	lG = 0
	lH = lG
	je = lG
e9:
	EL = m.G1
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(EL+395840+je))))
	ed = lH
	h6 = EM | 65280
	dw = je + 1
fa:
	if h6&1 == 0 {
		goto fb
	}
	EN = m.G1
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(EN+395840+dw))))
	*(*uint8)(unsafe.Add(a, uint32(fk+ed))) = uint8(EO)
	lI = 1
	h8 = ed + lI
	h9 = dw + lI
fc:
	if 9362 <= uint32(h8) {
		goto fd
	}
	if h6&512 == 0 {
		lH = h8
		je = h9
		goto e9
	}
	ed = h8
	h6 = int32(uint32(h6) >> 1)
	dw = h9
	goto fa
fd:
	if h9 != 5737 {
		goto fe
	}
	jj = 0
	jk = jj
	ia = jj
	jl = jj
ff:
	ES = m.G1
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(ES+394016+ia))))
	lM = ET & 127
	lN = 0
	ib = m.Env.PyUnicode_DecodeUTF8(m, fk+jk, lM, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	if ib == lN {
		ic = ib
		goto bo
	}
	if uint32(jl) < 81 {
		ic = ib
		goto bo
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ic = EU
bo:
	if ic != 0 {
		goto fg
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lO {
		goto bp
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lP
	if lP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bp:
	d = 0
	e = 1
	goto a
fb:
	lJ = dw + 2
	EP = m.G1
	lK = EP + 395840 + dw
	lL = int32(*(*int8)(unsafe.Add(a, uint32(lK))))
	jf = lL & 255
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(lK+1))))
	if lL <= -1 {
		goto fh
	}
	jg = lJ
	h7 = fl
	jh = jf
bq:
	ji = h7 + 3
	if ji == 0 {
		goto fi
	}
	base.MemoryCopy(m, fk+ed, fk+(ed-(jh+h7))+-3, ji)
fi:
	h8 = ji + ed
	h9 = jg
	goto fc
fh:
	if !(base.I32_extend8_s(fl) < 0) {
		jg = lJ
		h7 = fl & 31
		jh = fl<<2&384 + jf
		goto bq
	}
	EQ = m.G1
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(EQ+395840+dw+2))))
	jg = dw + 3
	h7 = ER
	jh = fl<<7&16256 + jf
	goto bq
fe:
	ade = m.G1
	adf = m.G6
	adg = *(*int32)(unsafe.Add(a, uint32(adf)))
	m.Env.PyErr_SetString(m, adg, ade+57320)
	a = m.M
	li = 1
	lj = 0
	Es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Es {
		d = lj
		e = li
		goto a
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Et
	if Et != 0 {
		d = lj
		e = li
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = lj
	e = li
	goto a
fj:
	jm = lQ
	id = -196
fk:
	lS = m.G1
	EW = int32(*(*uint16)(unsafe.Add(a, uint32(lS+395632+id+196))))
	lT = EW & 511
	lU = m.Env.PyBytes_FromStringAndSize(m, fk+jm, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS+806180+id+2432))) = lU
	if lU != 0 {
		goto fl
	}
	jn = 1
	jo = 0
	lV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lV {
		d = jo
		e = jn
		goto a
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lW
	if lW != 0 {
		d = jo
		e = jn
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = jo
	e = jn
	goto a
fg:
	EV = m.G1
	*(*int32)(unsafe.Add(a, uint32(EV+806180+ia+632))) = ic
	lQ = jk + lM
	lR = jl + 1
	if lR != 401 {
		jk = lQ
		ia = ia + 4
		jl = lR
		goto ff
	}
	goto fj
fm:
	lY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lY {
		goto br
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lZ
	if lZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
br:
	jp = 632
fn:
	l1 = 1
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX+806180+jp)))
	EZ = m.Env.PyObject_Hash(m, EY)
	a = m.M
	if EZ == -1 {
		goto fo
	}
	l2 = jp + 4
	if l2 == 2432 {
		goto fp
	}
	jp = l2
	goto fn
fl:
	lX = id + 4
	if lX != 0 {
		jm = jm + lT
		id = lX
		goto fk
	}
	goto fm
fp:
	dx = 0
	E0 = m.G1
	l3 = m.Env.PyLong_FromLong(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[7]))) = l3
	if l3 == dx {
		d = dx
		e = l1
		goto a
	}
	fm = 1
	E1 = m.G1
	l4 = m.Env.PyLong_FromLong(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[8]))) = l4
	if l4 == 0 {
		d = dx
		e = fm
		goto a
	}
	E2 = m.G1
	l5 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[9]))) = l5
	if l5 == 0 {
		d = dx
		e = fm
		goto a
	}
	E3 = m.G1
	l6 = m.Env.PyLong_FromLong(m, int32(404))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[10]))) = l6
	if l6 == 0 {
		d = dx
		e = fm
		goto a
	}
	E4 = m.G1
	l7 = m.Env.PyLong_FromLong(m, int32(405))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[11]))) = l7
	if l7 == 0 {
		d = dx
		e = fm
		goto a
	}
	E5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = E5
	l8 = 1
	fn = m.Env.PyTuple_Pack(m, l8, b)
	a = m.M
	if fn == 0 {
		goto fq
	}
	l9 = m.G1
	ma = Fn6291(m, 0, l9+688768, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[12]))) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mb {
		jq = ma
		goto fr
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mc
	if mc != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
fs:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[12])))
	jq = E7
fr:
	if jq != 0 {
		md = jq
		goto bs
	}
fq:
	E8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if E8 == 0 {
		goto ft
	}
	d = l8
	e = 1
	goto a
fo:
	d = 0
	e = l1
	goto a
bs:
	me = m.G1
	mf = 0
	mg = Fn6291(m, md, me+688856, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[13]))) = mg
	if mg == mf {
		goto fu
	}
	mh = m.G1
	mi = 0
	mj = Fn6291(m, mi, mh+688876, mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[14]))) = mj
	if mj != 0 {
		goto fv
	}
fu:
	Fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fb != 0 {
		goto d
	}
fv:
	Fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fc != 0 {
		goto d
	}
	Fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fd != 0 {
		goto d
	}
	Fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fe != 0 {
		goto d
	}
	mk = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if mk == 0 {
		goto V
	}
	Ff = m.G1
	fo = m.Env.PyUnicode_FromStringAndSize(m, Ff+80167, int32(9))
	a = m.M
	if fo == 0 {
		goto V
	}
	fp = m.Env.PyObject_GetItem(m, mk, fo)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ml {
		goto bt
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mm
	if mm != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bt:
	if fp == 0 {
		goto V
	}
	mn = m.Env.PyObject_IsTrue(m, fp)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mo {
		goto bu
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mp
	if mp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bu:
	if mn == -1 {
		goto V
	}
	Fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[15]))) = mn
fw:
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[16])))
	if Fk == 0 {
		goto fx
	}
	jr = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[0])))
	Fm = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[17])))
	Fn = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[18])))
	Fo = m.Env.PyObject_SetAttr(m, Fl, Fm, Fn)
	a = m.M
	if Fo < 0 {
		goto d
	}
fx:
	js = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if js == 0 {
		goto d
	}
	Fp = m.G1
	Fq = m.Env.PyDict_GetItemString(m, js, Fp+39134)
	a = m.M
	if Fq != 0 {
		goto fy
	}
	mr = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[0])))
	Fs = m.Env.PyDict_SetItemString(m, js, mr+39134, Fr)
	a = m.M
	if Fs < 0 {
		goto d
	}
fy:
	Ft = Fn6292(m)
	a = m.M
	if Ft < 0 {
		goto d
	}
	Fu = Fn6293(m)
	a = m.M
	if Fu < 0 {
		goto d
	}
	Fv = Fn6294(m)
	a = m.M
	if Fv < 0 {
		goto d
	}
	Fw = Fn6295(m)
	a = m.M
	if Fw < 0 {
		goto d
	}
	Fx = Fn6296(m)
	a = m.M
	if Fx < 0 {
		goto d
	}
	Fy = Fn6297(m)
	a = m.M
	if Fy < 0 {
		goto d
	}
	Fz = Fn6298(m)
	a = m.M
	if Fz < 0 {
		goto d
	}
	FA = Fn6299(m)
	a = m.M
	if FA < 0 {
		goto d
	}
	FB = Fn6300(m)
	a = m.M
	if FB < 0 {
		goto d
	}
	FC = Fn6301(m)
	a = m.M
	if FC < 0 {
		goto d
	}
	FD = Fn6302(m)
	a = m.M
	if FD < 0 {
		goto d
	}
	FE = Fn6303(m)
	a = m.M
	if FE < 0 {
		goto d
	}
	FF = Fn6304(m)
	a = m.M
	if FF < 0 {
		goto d
	}
	FG = Fn6305(m)
	a = m.M
	if FG < 0 {
		goto d
	}
	FH = Fn6306(m)
	a = m.M
	if FH < 0 {
		goto d
	}
	FI = Fn6307(m)
	a = m.M
	if FI < 0 {
		goto d
	}
	FJ = Fn6308(m)
	a = m.M
	if FJ < 0 {
		goto d
	}
	FK = Fn6309(m)
	a = m.M
	if FK < 0 {
		goto d
	}
	FL = Fn6310(m)
	a = m.M
	if FL < 0 {
		goto d
	}
	FM = Fn6311(m)
	a = m.M
	if FM < 0 {
		goto d
	}
	FN = Fn6312(m)
	a = m.M
	if FN < 0 {
		goto d
	}
	FO = Fn6313(m)
	a = m.M
	if FO < 0 {
		goto d
	}
	FP = Fn6314(m)
	a = m.M
	if FP < 0 {
		goto d
	}
	FQ = Fn6315(m)
	a = m.M
	if FQ < 0 {
		goto d
	}
	FR = Fn6316(m)
	a = m.M
	if FR < 0 {
		goto d
	}
	aT = 1
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[19])))
	ms = 0
	ee = Fn6317(m, FT, ms, ms)
	a = m.M
	if ee != 0 {
		goto fz
	}
	d = aT
	e = 3
	goto a
ft:
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[12])))
	md = Fa
	goto bs
d:
	Er = 1
	d = Er
	e = Er
	goto a
V:
	mq = 1
	Fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[15]))) = mq
	Fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fi == 0 {
		goto fw
	}
	d = mq
	e = 1
	goto a
fz:
	mt = 0
	mu = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[1])))
	FV = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[19])))
	FW = m.Env.PyDict_SetItem(m, FU, FV, ee)
	a = m.M
	if mt <= FW {
		goto fA
	}
	bW = 3
	bX = ee
	bY = mt
	bZ = 0
n:
	D9 = 0
	hH = bW
	hI = bX
	hJ = D9
	hK = bY
	hL = D9
	hM = bZ
W:
	Ea = 0
	j = hH
	i = hI
	k = hJ
	l = hK
	n = Ea
	o = Ea
	p = hL
	q = hM
b:
	Ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Ed {
		goto bv
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Ee
	if Ee != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bv:
	if o == 0 {
		hN = j
		hO = k
		hP = l
		hQ = n
		hR = p
		hS = q
		goto aa
	}
	aM = j
	aN = k
	aO = l
	aP = n
	aQ = o
	aR = p
	aS = q
l:
	Ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Ef {
		hN = aM
		hO = aN
		hP = aO
		hQ = aP
		hR = aR
		hS = aS
		goto aa
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Eg
	if Eg != 0 {
		hN = aM
		hO = aN
		hP = aO
		hQ = aP
		hR = aR
		hS = aS
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	hN = aM
	hO = aN
	hP = aO
	hQ = aP
	hR = aR
	hS = aS
aa:
	if hQ == 0 {
		hT = hN
		hU = hO
		hV = hP
		hW = hR
		hX = hS
		goto ab
	}
	bx = hN
	by = hO
	bz = hP
	bA = hQ
	bB = hR
	bC = hS
r:
	Eh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Eh {
		hT = bx
		hU = by
		hV = bz
		hW = bB
		hX = bC
		goto ab
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Ei
	if Ei != 0 {
		hT = bx
		hU = by
		hV = bz
		hW = bB
		hX = bC
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	hT = bx
	hU = by
	hV = bz
	hW = bB
	hX = bC
ab:
	if hU == 0 {
		hY = hT
		hZ = hV
		h0 = hW
		h1 = hX
		goto ac
	}
	cW = hT
	cX = hU
	cY = hV
	cZ = hW
	c0 = hX
E:
	Ej = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Ej {
		hY = cW
		hZ = cY
		h0 = cZ
		h1 = c0
		goto ac
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Ek
	if Ek != 0 {
		hY = cW
		hZ = cY
		h0 = cZ
		h1 = c0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	hY = cW
	hZ = cY
	h0 = cZ
	h1 = c0
ac:
	if h0 == 0 {
		h2 = hY
		h3 = hZ
		h4 = h1
		goto ad
	}
	ds = hY
	dt = hZ
	du = h0
	dv = h1
G:
	El = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < El {
		h2 = ds
		h3 = dt
		h4 = dv
		goto ad
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Em
	if Em != 0 {
		h2 = ds
		h3 = dt
		h4 = dv
		goto ad
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	h2 = ds
	h3 = dt
	h4 = dv
ad:
	if h4 == 0 {
		eb = h2
		ec = h3
		goto ae
	}
	bD = h2
	bE = h3
	bF = h4
s:
	En = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < En {
		eb = bD
		ec = bE
		goto ae
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Eo
	if Eo != 0 {
		eb = bD
		ec = bE
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	eb = bD
	ec = bE
ae:
	if ec == 0 {
		d = aT
		e = eb
		goto a
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Ep {
		d = aT
		e = eb
		goto a
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Eq
	if Eq != 0 {
		d = aT
		e = eb
		goto a
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	d = aT
	e = eb
	goto a
e:
	Ec = 0
	j = A
	i = B
	k = Ec
	l = C
	n = Ec
	o = D
	p = E
	q = F
	goto b
g:
	Eb = 0
	A = S
	B = T
	C = Eb
	D = U
	E = V
	F = Eb
	goto e
fA:
	mv = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mv {
		goto bw
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mw
	if mw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bw:
	jt = 0
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[20])))
	ef = Fn6317(m, FY, jt, jt)
	a = m.M
	if ef == 0 {
		d = aT
		e = 4
		goto a
	}
	mx = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[1])))
	F0 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[20])))
	F1 = m.Env.PyDict_SetItem(m, FZ, F0, ef)
	a = m.M
	if !(0 <= F1) {
		bW = 4
		bX = ef
		bY = jt
		bZ = 0
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < my {
		goto bx
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mz
	if mz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bx:
	ju = 0
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[21])))
	eg = Fn6317(m, F3, ju, ju)
	a = m.M
	if eg == 0 {
		d = aT
		e = 5
		goto a
	}
	mA = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[1])))
	F5 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[21])))
	F6 = m.Env.PyDict_SetItem(m, F4, F5, eg)
	a = m.M
	if !(0 <= F6) {
		bW = 5
		bX = eg
		bY = ju
		bZ = 0
		goto n
	}
	mB = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mB {
		goto by
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mC
	if mC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
by:
	jv = 0
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[22])))
	eh = Fn6317(m, F8, jv, jv)
	a = m.M
	if eh == 0 {
		d = aT
		e = 6
		goto a
	}
	mD = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[22])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, eh)
	a = m.M
	if !(0 <= Gb) {
		bW = 6
		bX = eh
		bY = jv
		bZ = 0
		goto n
	}
	mE = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < mE {
		goto bz
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = mF
	if mF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bz:
	jw = 0
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[23])))
	ei = Fn6317(m, Gd, jw, jw)
	a = m.M
	if ei == 0 {
		d = aT
		e = 7
		goto a
	}
	mG = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	Gf = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[23])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, ei)
	a = m.M
	if !(0 <= Gg) {
		bW = 7
		bX = ei
		bY = jw
		bZ = 0
		goto n
	}
	mH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mH {
		goto bA
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mI
	if mI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bA:
	jx = 0
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[24])))
	ej = Fn6317(m, Gi, jx, jx)
	a = m.M
	if ej == 0 {
		d = aT
		e = 8
		goto a
	}
	mJ = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	Gk = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[24])))
	Gl = m.Env.PyDict_SetItem(m, Gj, Gk, ej)
	a = m.M
	if !(0 <= Gl) {
		bW = 8
		bX = ej
		bY = jx
		bZ = 0
		goto n
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mK {
		goto bB
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = mL
	if mL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bB:
	ie = 0
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[25])))
	ek = Fn6317(m, Gn, ie, ie)
	a = m.M
	if ek == 0 {
		d = aT
		e = 9
		goto a
	}
	mM = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	Gp = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[25])))
	Gq = m.Env.PyDict_SetItem(m, Go, Gp, ek)
	a = m.M
	if !(0 <= Gq) {
		bW = 9
		bX = ek
		bY = ie
		bZ = 0
		goto n
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < mN {
		goto bC
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = mO
	if mO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bC:
	fq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gr
	adr = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = adr
	Gs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[30])))
	W = Fn6317(m, Gu, b+48, 5)
	a = m.M
	if W == 0 {
		d = aT
		e = 10
		goto a
	}
	fr = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[29])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[28])))
	mR = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[31])))
	mS = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[27])))
	bG = 10
	mT = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[26])))
	el = Fn6318(m, W, mT)
	a = m.M
	if el == 0 {
		bW = bG
		bX = W
		bY = ie
		bZ = 0
		goto n
	}
	mU = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[1])))
	Gx = m.Env.PyDict_SetItem(m, Gw, mT, el)
	a = m.M
	if Gx < mU {
		S = bG
		T = W
		U = el
		V = mU
		goto g
	}
	mV = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mV {
		goto bD
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = mW
	if mW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bD:
	em = Fn6318(m, W, mS)
	a = m.M
	if em == 0 {
		t = bG
		u = W
		goto c
	}
	mX = 0
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[1])))
	GA = m.Env.PyDict_SetItem(m, Gz, mS, em)
	a = m.M
	if GA < mX {
		S = bG
		T = W
		U = em
		V = mX
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bE:
	en = Fn6318(m, W, mR)
	a = m.M
	if en == 0 {
		t = bG
		u = W
		goto c
	}
	m0 = 0
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[1])))
	GD = m.Env.PyDict_SetItem(m, GC, mR, en)
	a = m.M
	if GD < m0 {
		S = bG
		T = W
		U = en
		V = m0
		goto g
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < m1 {
		goto bF
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = m2
	if m2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bF:
	eo = Fn6318(m, W, mQ)
	a = m.M
	if eo == 0 {
		t = bG
		u = W
		goto c
	}
	m3 = 0
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[1])))
	GG = m.Env.PyDict_SetItem(m, GF, mQ, eo)
	a = m.M
	if GG < m3 {
		S = bG
		T = W
		U = eo
		V = m3
		goto g
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < m4 {
		goto bG
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = m5
	if m5 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bG:
	ep = Fn6318(m, W, mP)
	a = m.M
	if ep == 0 {
		t = bG
		u = W
		goto c
	}
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[1])))
	GJ = m.Env.PyDict_SetItem(m, GI, mP, ep)
	a = m.M
	if GJ < 0 {
		H = bG
		I = W
		J = ep
		goto f
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < m6 {
		goto bH
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = m7
	if m7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bH:
	m8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m8 {
		goto bI
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = m9
	if m9 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bI:
	jy = m.G1
	ads = *(*int64)(unsafe.Add(a, uint32(jy)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ads
	GK = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GK
	GL = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[19])))
	aU = Fn6317(m, GL, b+48, 3)
	a = m.M
	if aU != 0 {
		goto fB
	}
	d = aT
	e = 11
	goto a
c:
	D8 = 0
	bW = t
	bX = u
	bY = D8
	bZ = D8
	goto n
f:
	lh = 0
	A = H
	B = I
	C = lh
	D = J
	E = lh
	F = lh
	goto e
fB:
	jz = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[33])))
	nb = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[34])))
	eq = 11
	nc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[32])))
	er = Fn6318(m, aU, nc)
	a = m.M
	if er == 0 {
		t = eq
		u = aU
		goto c
	}
	nd = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[1])))
	GO = m.Env.PyDict_SetItem(m, GN, nc, er)
	a = m.M
	if GO < nd {
		S = eq
		T = aU
		U = er
		V = nd
		goto g
	}
	ne = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ne {
		goto bJ
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = nf
	if nf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bJ:
	es = Fn6318(m, aU, nb)
	a = m.M
	if es == 0 {
		t = eq
		u = aU
		goto c
	}
	ng = 0
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[1])))
	GR = m.Env.PyDict_SetItem(m, GQ, nb, es)
	a = m.M
	if GR < ng {
		S = eq
		T = aU
		U = es
		V = ng
		goto g
	}
	nh = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nh {
		goto bK
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = ni
	if ni != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bK:
	et = Fn6318(m, aU, na)
	a = m.M
	if et == 0 {
		t = eq
		u = aU
		goto c
	}
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[1])))
	GU = m.Env.PyDict_SetItem(m, GT, na, et)
	a = m.M
	if GU < 0 {
		H = eq
		I = aU
		J = et
		goto f
	}
	nj = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < nj {
		goto bL
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = nk
	if nk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bL:
	nl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bM:
	nn = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[36])))
	dy = Fn6317(m, GW, b+48, 1)
	a = m.M
	if dy == 0 {
		d = 1
		e = 12
		goto a
	}
	no = 12
	GX = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[35])))
	eu = Fn6318(m, dy, np)
	a = m.M
	if eu == 0 {
		t = no
		u = dy
		goto c
	}
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[1])))
	G2 = m.Env.PyDict_SetItem(m, GZ, np, eu)
	a = m.M
	if G2 < 0 {
		H = no
		I = dy
		J = eu
		goto f
	}
	nq = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nq {
		goto bN
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = nr
	if nr != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bN:
	ns = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ns {
		goto bO
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nt
	if nt != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bO:
	nu = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G4
	Ha = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[22])))
	dz = Fn6317(m, Ha, b+48, 1)
	a = m.M
	if dz == 0 {
		d = 1
		e = 13
		goto a
	}
	nv = 13
	Hb = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[37])))
	ev = Fn6318(m, dz, nw)
	a = m.M
	if ev == 0 {
		t = nv
		u = dz
		goto c
	}
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[1])))
	He = m.Env.PyDict_SetItem(m, Hd, nw, ev)
	a = m.M
	if He < 0 {
		H = nv
		I = dz
		J = ev
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < nx {
		goto bP
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ny
	if ny != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bP:
	nz = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nz {
		goto bQ
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = nA
	if nA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bQ:
	jA = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hg
	Hh = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[40])))
	bH = Fn6317(m, Hh, b+48, 2)
	a = m.M
	if bH == 0 {
		d = 1
		e = 14
		goto a
	}
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[39])))
	ig = 14
	nD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[38])))
	ew = Fn6318(m, bH, nD)
	a = m.M
	if ew == 0 {
		t = ig
		u = bH
		goto c
	}
	nE = 0
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[1])))
	Hk = m.Env.PyDict_SetItem(m, Hj, nD, ew)
	a = m.M
	if Hk < nE {
		S = ig
		T = bH
		U = ew
		V = nE
		goto g
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nF {
		goto bR
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = nG
	if nG != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bR:
	ex = Fn6318(m, bH, nC)
	a = m.M
	if ex == 0 {
		t = ig
		u = bH
		goto c
	}
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[1])))
	Hn = m.Env.PyDict_SetItem(m, Hm, nC, ex)
	a = m.M
	if Hn < 0 {
		H = ig
		I = bH
		J = ex
		goto f
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < nH {
		goto bS
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = nI
	if nI != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bS:
	nJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nJ {
		goto bT
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nK
	if nK != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bT:
	nL = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ho
	Hp = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[42])))
	dA = Fn6317(m, Hp, b+48, 1)
	a = m.M
	if dA == 0 {
		d = 1
		e = 16
		goto a
	}
	nM = 16
	Hq = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[41])))
	ey = Fn6318(m, dA, nN)
	a = m.M
	if ey == 0 {
		t = nM
		u = dA
		goto c
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[1])))
	Ht = m.Env.PyDict_SetItem(m, Hs, nN, ey)
	a = m.M
	if Ht < 0 {
		H = nM
		I = dA
		J = ey
		goto f
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < nO {
		goto bU
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = nP
	if nP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bU:
	nQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nQ {
		goto bV
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nR
	if nR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bV:
	ih = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[46])))
	aV = Fn6317(m, Hx, b+48, 3)
	a = m.M
	if aV == 0 {
		d = 1
		e = 17
		goto a
	}
	jB = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[45])))
	nT = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[44])))
	ez = 17
	nU = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[43])))
	eA = Fn6318(m, aV, nU)
	a = m.M
	if eA == 0 {
		t = ez
		u = aV
		goto c
	}
	nV = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[1])))
	HA = m.Env.PyDict_SetItem(m, Hz, nU, eA)
	a = m.M
	if HA < nV {
		S = ez
		T = aV
		U = eA
		V = nV
		goto g
	}
	nW = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < nW {
		goto bW
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = nX
	if nX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bW:
	eB = Fn6318(m, aV, nT)
	a = m.M
	if eB == 0 {
		t = ez
		u = aV
		goto c
	}
	nY = 0
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[1])))
	HD = m.Env.PyDict_SetItem(m, HC, nT, eB)
	a = m.M
	if HD < nY {
		S = ez
		T = aV
		U = eB
		V = nY
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < nZ {
		goto bX
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = n0
	if n0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bX:
	eC = Fn6318(m, aV, nS)
	a = m.M
	if eC == 0 {
		t = ez
		u = aV
		goto c
	}
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[1])))
	HG = m.Env.PyDict_SetItem(m, HF, nS, eC)
	a = m.M
	if HG < 0 {
		H = ez
		I = aV
		J = eC
		goto f
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < n1 {
		goto bY
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = n2
	if n2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bY:
	n3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < n3 {
		goto bZ
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = n4
	if n4 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bZ:
	n5 = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HH
	HI = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[48])))
	dB = Fn6317(m, HI, b+48, 1)
	a = m.M
	if dB == 0 {
		d = 1
		e = 18
		goto a
	}
	n6 = 18
	HJ = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[47])))
	eD = Fn6318(m, dB, n7)
	a = m.M
	if eD == 0 {
		t = n6
		u = dB
		goto c
	}
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[1])))
	HM = m.Env.PyDict_SetItem(m, HL, n7, eD)
	a = m.M
	if HM < 0 {
		H = n6
		I = dB
		J = eD
		goto f
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < n8 {
		goto b0
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = n9
	if n9 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
b0:
	oa = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < oa {
		goto b1
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ob
	if ob != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
b1:
	jC = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HN
	HO = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HO
	HP = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[51])))
	bI = Fn6317(m, HP, b+48, 2)
	a = m.M
	if bI == 0 {
		d = 1
		e = 19
		goto a
	}
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[50])))
	ii = 19
	oe = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[49])))
	eE = Fn6318(m, bI, oe)
	a = m.M
	if eE == 0 {
		t = ii
		u = bI
		goto c
	}
	of = 0
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[1])))
	HS = m.Env.PyDict_SetItem(m, HR, oe, eE)
	a = m.M
	if HS < of {
		S = ii
		T = bI
		U = eE
		V = of
		goto g
	}
	og = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < og {
		goto b2
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = oh
	if oh != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
b2:
	eF = Fn6318(m, bI, od)
	a = m.M
	if eF == 0 {
		t = ii
		u = bI
		goto c
	}
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[1])))
	HV = m.Env.PyDict_SetItem(m, HU, od, eF)
	a = m.M
	if HV < 0 {
		H = ii
		I = bI
		J = eF
		goto f
	}
	oi = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oi {
		goto b3
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = oj
	if oj != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
b3:
	ok = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ok {
		goto b4
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ol
	if ol != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b4:
	ij = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HX
	HY = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HY
	HZ = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[55])))
	aW = Fn6317(m, HZ, b+48, 3)
	a = m.M
	if aW == 0 {
		d = 1
		e = 20
		goto a
	}
	jD = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[54])))
	on = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[53])))
	eG = 20
	oo = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[52])))
	eH = Fn6318(m, aW, oo)
	a = m.M
	if eH == 0 {
		t = eG
		u = aW
		goto c
	}
	op = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[1])))
	H2 = m.Env.PyDict_SetItem(m, H1, oo, eH)
	a = m.M
	if H2 < op {
		S = eG
		T = aW
		U = eH
		V = op
		goto g
	}
	oq = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < oq {
		goto b5
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = or
	if or != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
b5:
	eI = Fn6318(m, aW, on)
	a = m.M
	if eI == 0 {
		t = eG
		u = aW
		goto c
	}
	os = 0
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[1])))
	H5 = m.Env.PyDict_SetItem(m, H4, on, eI)
	a = m.M
	if H5 < os {
		S = eG
		T = aW
		U = eI
		V = os
		goto g
	}
	ot = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ot {
		goto b6
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ou
	if ou != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
b6:
	eJ = Fn6318(m, aW, om)
	a = m.M
	if eJ == 0 {
		t = eG
		u = aW
		goto c
	}
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[1])))
	H8 = m.Env.PyDict_SetItem(m, H7, om, eJ)
	a = m.M
	if H8 < 0 {
		H = eG
		I = aW
		J = eJ
		goto f
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ov {
		goto b7
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ow
	if ow != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
b7:
	ox = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ox {
		goto b8
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oy
	if oy != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b8:
	jE = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H9
	Ia = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[58])))
	bJ = Fn6317(m, Ib, b+48, 2)
	a = m.M
	if bJ == 0 {
		d = 1
		e = 21
		goto a
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[57])))
	ik = 21
	oB = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[56])))
	eK = Fn6318(m, bJ, oB)
	a = m.M
	if eK == 0 {
		t = ik
		u = bJ
		goto c
	}
	oC = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[1])))
	Ie = m.Env.PyDict_SetItem(m, Id, oB, eK)
	a = m.M
	if Ie < oC {
		S = ik
		T = bJ
		U = eK
		V = oC
		goto g
	}
	oD = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < oD {
		goto b9
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = oE
	if oE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
b9:
	eL = Fn6318(m, bJ, oA)
	a = m.M
	if eL == 0 {
		t = ik
		u = bJ
		goto c
	}
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[1])))
	Ih = m.Env.PyDict_SetItem(m, Ig, oA, eL)
	a = m.M
	if Ih < 0 {
		H = ik
		I = bJ
		J = eL
		goto f
	}
	oF = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < oF {
		goto ca
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = oG
	if oG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ca:
	oH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oH {
		goto cb
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oI
	if oI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cb:
	oJ = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ii
	Ij = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[60])))
	dC = Fn6317(m, Ij, b+48, 1)
	a = m.M
	if dC == 0 {
		d = 1
		e = 22
		goto a
	}
	oK = 22
	Ik = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[59])))
	eM = Fn6318(m, dC, oL)
	a = m.M
	if eM == 0 {
		t = oK
		u = dC
		goto c
	}
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[1])))
	In = m.Env.PyDict_SetItem(m, Im, oL, eM)
	a = m.M
	if In < 0 {
		H = oK
		I = dC
		J = eM
		goto f
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < oM {
		goto cc
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = oN
	if oN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cc:
	oO = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oO {
		goto cd
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oP
	if oP != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cd:
	oQ = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Io
	Ip = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[62])))
	dD = Fn6317(m, Ip, b+48, 1)
	a = m.M
	if dD == 0 {
		d = 1
		e = 23
		goto a
	}
	oR = 23
	Iq = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[61])))
	eN = Fn6318(m, dD, oS)
	a = m.M
	if eN == 0 {
		t = oR
		u = dD
		goto c
	}
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[1])))
	It = m.Env.PyDict_SetItem(m, Is, oS, eN)
	a = m.M
	if It < 0 {
		H = oR
		I = dD
		J = eN
		goto f
	}
	oT = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < oT {
		goto ce
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = oU
	if oU != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ce:
	oV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < oV {
		goto cf
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = oW
	if oW != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cf:
	oX = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[64])))
	dE = Fn6317(m, Iv, b+48, 1)
	a = m.M
	if dE == 0 {
		d = 1
		e = 24
		goto a
	}
	oY = 24
	Iw = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[63])))
	eO = Fn6318(m, dE, oZ)
	a = m.M
	if eO == 0 {
		t = oY
		u = dE
		goto c
	}
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[1])))
	Iz = m.Env.PyDict_SetItem(m, Iy, oZ, eO)
	a = m.M
	if Iz < 0 {
		H = oY
		I = dE
		J = eO
		goto f
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < o0 {
		goto cg
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = o1
	if o1 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cg:
	o2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < o2 {
		goto ch
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = o3
	if o3 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ch:
	il = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IC
	ID = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[68])))
	aX = Fn6317(m, ID, b+48, 3)
	a = m.M
	if aX == 0 {
		d = 1
		e = 25
		goto a
	}
	jF = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[67])))
	o5 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[66])))
	eP = 25
	o6 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[65])))
	eQ = Fn6318(m, aX, o6)
	a = m.M
	if eQ == 0 {
		t = eP
		u = aX
		goto c
	}
	o7 = 0
	IE = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[1])))
	IG = m.Env.PyDict_SetItem(m, IF, o6, eQ)
	a = m.M
	if IG < o7 {
		S = eP
		T = aX
		U = eQ
		V = o7
		goto g
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < o8 {
		goto ci
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = o9
	if o9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ci:
	eR = Fn6318(m, aX, o5)
	a = m.M
	if eR == 0 {
		t = eP
		u = aX
		goto c
	}
	pa = 0
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[1])))
	IJ = m.Env.PyDict_SetItem(m, II, o5, eR)
	a = m.M
	if IJ < pa {
		S = eP
		T = aX
		U = eR
		V = pa
		goto g
	}
	pb = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < pb {
		goto cj
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = pc
	if pc != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cj:
	eS = Fn6318(m, aX, o4)
	a = m.M
	if eS == 0 {
		t = eP
		u = aX
		goto c
	}
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[1])))
	IM = m.Env.PyDict_SetItem(m, IL, o4, eS)
	a = m.M
	if IM < 0 {
		H = eP
		I = aX
		J = eS
		goto f
	}
	pd = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < pd {
		goto ck
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = pe
	if pe != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ck:
	pf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pf {
		goto cl
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pg
	if pg != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cl:
	fs = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IN
	IO = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IO
	IP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IP
	adt = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = adt
	IQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[73])))
	X = Fn6317(m, IQ, b+48, 5)
	a = m.M
	if X == 0 {
		d = 1
		e = 26
		goto a
	}
	ft = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[74])))
	pi = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[72])))
	pj = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[71])))
	pk = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[70])))
	bK = 26
	pl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[69])))
	eT = Fn6318(m, X, pl)
	a = m.M
	if eT == 0 {
		t = bK
		u = X
		goto c
	}
	pm = 0
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[1])))
	IT = m.Env.PyDict_SetItem(m, IS, pl, eT)
	a = m.M
	if IT < pm {
		S = bK
		T = X
		U = eT
		V = pm
		goto g
	}
	pn = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < pn {
		goto cm
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = po
	if po != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cm:
	eU = Fn6318(m, X, pk)
	a = m.M
	if eU == 0 {
		t = bK
		u = X
		goto c
	}
	pp = 0
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[1])))
	IW = m.Env.PyDict_SetItem(m, IV, pk, eU)
	a = m.M
	if IW < pp {
		S = bK
		T = X
		U = eU
		V = pp
		goto g
	}
	pq = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < pq {
		goto cn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = pr
	if pr != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cn:
	eV = Fn6318(m, X, pj)
	a = m.M
	if eV == 0 {
		t = bK
		u = X
		goto c
	}
	ps = 0
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[1])))
	IZ = m.Env.PyDict_SetItem(m, IY, pj, eV)
	a = m.M
	if IZ < ps {
		S = bK
		T = X
		U = eV
		V = ps
		goto g
	}
	pt = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < pt {
		goto co
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = pu
	if pu != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
co:
	eW = Fn6318(m, X, pi)
	a = m.M
	if eW == 0 {
		t = bK
		u = X
		goto c
	}
	pv = 0
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[1])))
	I2 = m.Env.PyDict_SetItem(m, I1, pi, eW)
	a = m.M
	if I2 < pv {
		S = bK
		T = X
		U = eW
		V = pv
		goto g
	}
	pw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < pw {
		goto cp
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = px
	if px != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cp:
	eX = Fn6318(m, X, ph)
	a = m.M
	if eX == 0 {
		t = bK
		u = X
		goto c
	}
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[1])))
	I5 = m.Env.PyDict_SetItem(m, I4, ph, eX)
	a = m.M
	if I5 < 0 {
		H = bK
		I = X
		J = eX
		goto f
	}
	py = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < py {
		goto cq
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = pz
	if pz != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cq:
	pA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pA {
		goto cr
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pB
	if pB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cr:
	pC = m.G1
	adu = *(*int64)(unsafe.Add(a, uint32(pC)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = adu
	I6 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[76])))
	bL = Fn6317(m, I6, b+48, 2)
	a = m.M
	if bL == 0 {
		d = 1
		e = 27
		goto a
	}
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[77])))
	im = 27
	pF = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[75])))
	eY = Fn6318(m, bL, pF)
	a = m.M
	if eY == 0 {
		t = im
		u = bL
		goto c
	}
	pG = 0
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[1])))
	I9 = m.Env.PyDict_SetItem(m, I8, pF, eY)
	a = m.M
	if I9 < pG {
		S = im
		T = bL
		U = eY
		V = pG
		goto g
	}
	pH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < pH {
		goto cs
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = pI
	if pI != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cs:
	eZ = Fn6318(m, bL, pE)
	a = m.M
	if eZ == 0 {
		t = im
		u = bL
		goto c
	}
	jG = 0
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[1])))
	Jc = m.Env.PyDict_SetItem(m, Jb, pE, eZ)
	a = m.M
	if !(jG <= Jc) {
		pJ = 0
		A = im
		B = bL
		C = pJ
		D = eZ
		E = jG
		F = pJ
		goto e
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < pK {
		goto ct
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = pL
	if pL != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ct:
	pM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pM {
		goto cu
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pN
	if pN != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cu:
	Jd = m.G15
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Je
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		d = 1
		e = 30
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pO {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = pO + 1
fC:
	in = 30
	Q = Fn6319(m, ae)
	a = m.M
	if Q == 0 {
		io = 0
		j = in
		i = ae
		k = io
		l = io
		n = io
		o = ae
		p = jG
		q = io
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pP {
		goto cv
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pQ
	if pQ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cv:
	pR = 0
	af = Fn6320(m, Q)
	a = m.M
	if af != 0 {
		goto fD
	}
	pS = 0
	ax = in
	ay = ae
	az = pS
	aA = Q
	aB = pR
	aC = pS
k:
	Do = 0
	j = ax
	i = ay
	k = Do
	l = az
	n = aA
	o = Do
	p = aB
	q = aC
	goto b
H:
	D7 = 0
	aM = hC
	aN = hD
	aO = D7
	aP = hE
	aQ = hF
	aR = hG
	aS = D7
	goto l
af:
	D6 = 0
	j = lb
	i = lc
	k = ld
	l = D6
	n = le
	o = lf
	p = D6
	q = lg
	goto b
o:
	D5 = 0
	j = cQ
	i = cR
	k = cS
	l = D5
	n = cT
	o = cU
	p = cV
	q = D5
	goto b
cw:
	D4 = 0
	hC = D3
	hD = D4
	hE = la
	hF = la
	hG = D4
	goto H
cx:
	D2 = 0
	hC = DZ
	hD = D0
	hE = D2
	hF = D1
	hG = D2
	goto H
m:
	DY = 0
	aM = bs
	aN = bt
	aO = DY
	aP = bu
	aQ = bv
	aR = DY
	aS = bw
	goto l
x:
	DX = 0
	cW = d8
	cX = d9
	cY = DX
	cZ = ea
	c0 = DX
	goto E
ag:
	d8 = 47
	d9 = b0
	ea = 0
	goto x
I:
	k9 = 0
	bx = hz
	by = k9
	bz = k9
	bA = hA
	bB = k9
	bC = hB
	goto r
ah:
	i6 = 0
	bx = 70
	by = i6
	bz = i6
	bA = b1
	bB = i6
	bC = i6
	goto r
ai:
	d8 = 89
	d9 = b2
	ea = 0
	goto x
J:
	i5 = 0
	bx = 93
	by = i5
	bz = i5
	bA = a7
	bB = i5
	bC = i5
	goto r
cy:
	d = 1
	e = 111
	goto a
cz:
	d = 1
	e = 113
	goto a
aj:
	d8 = 116
	d9 = b3
	ea = 0
	goto x
cA:
	DW = 0
	cW = DU
	cX = DV
	cY = DW
	cZ = DW
	c0 = y
	goto E
ak:
	DU = 191
	DV = b4
	goto cA
p:
	DT = 0
	bs = cO
	bt = DT
	bu = DT
	bv = cP
	bw = y
	goto m
K:
	DU = 197
	DV = a8
	goto cA
y:
	DS = 0
	aM = 221
	aN = d7
	aO = DS
	aP = h
	aQ = x
	aR = DS
	aS = G
	goto l
t:
	j = 221
	i = ah
	k = R
	l = 0
	n = h
	o = x
	p = dr
	q = G
	goto b
cB:
	aM = 265
	aN = DQ
	aO = 0
	aP = h
	aQ = x
	aR = DR
	aS = G
	goto l
al:
	DQ = 0
	DR = b9
	goto cB
z:
	DP = 0
	j = d1
	i = d2
	k = DP
	l = DP
	n = d3
	o = d4
	p = d5
	q = d6
	goto b
am:
	d1 = 283
	d2 = a9
	d3 = h
	d4 = x
	d5 = k8
	d6 = G
	goto z
cC:
	k7 = 0
	j = DN
	i = DO
	k = k7
	l = k7
	n = h
	o = x
	p = k7
	q = G
	goto b
cD:
	aM = 294
	aN = DL
	aO = 0
	aP = h
	aQ = x
	aR = DM
	aS = G
	goto l
L:
	DL = 0
	DM = ba
	goto cD
cE:
	d1 = 305
	d2 = bO
	d3 = h
	d4 = x
	d5 = DK
	d6 = G
	goto z
cF:
	aM = 313
	aN = DI
	aO = 0
	aP = h
	aQ = x
	aR = DJ
	aS = G
	goto l
cG:
	DI = 0
	DJ = c9
	goto cF
cH:
	DH = 0
	bx = DD
	by = DH
	bz = DH
	bA = DE
	bB = DF
	bC = DG
	goto r
A:
	i4 = 0
	j = d0
	i = f
	k = i4
	l = i4
	n = s
	o = v
	p = i4
	q = i4
	goto b
an:
	DC = 0
	j = is
	i = f
	k = DC
	l = DC
	n = s
	o = v
	p = k6
	q = bb
	goto b
F:
	j = is
	i = f
	k = fj
	l = 0
	n = s
	o = v
	p = a2
	q = bb
	goto b
i:
	DB = 0
	j = aD
	i = aE
	k = aF
	l = DB
	n = aG
	o = aH
	p = aI
	q = DB
	goto b
ao:
	aD = 387
	aE = z
	aF = k5
	aG = K
	aH = be
	aI = g
	goto i
u:
	DA = 0
	j = 387
	i = z
	k = ar
	l = DA
	n = K
	o = be
	p = g
	q = DA
	goto b
cI:
	aD = 413
	aE = z
	aF = Dz
	aG = K
	aH = da
	aI = g
	goto i
M:
	Dy = 0
	j = ht
	i = hu
	k = hv
	l = hw
	n = hx
	o = Dy
	p = hy
	q = Dy
	goto b
cJ:
	ht = Dt
	hu = Du
	hv = Dv
	hw = 0
	hx = Dw
	hy = Dx
	goto M
ap:
	Ds = 0
	j = 417
	i = z
	k = k4
	l = Ds
	n = K
	o = Ds
	p = g
	q = cl
	goto b
X:
	ht = 450
	hu = z
	hv = i3
	hw = bQ
	hx = K
	hy = g
	goto M
N:
	Dr = 0
	j = 477
	i = z
	k = hs
	l = Dr
	n = K
	o = Dr
	p = g
	q = bg
	goto b
aq:
	ht = 480
	hu = z
	hv = k3
	hw = cp
	hx = K
	hy = g
	goto M
cK:
	Dq = 0
	j = 483
	i = z
	k = Dp
	l = Dq
	n = K
	o = Dq
	p = g
	q = db
	goto b
fD:
	jH = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[78])))
	Jf = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[79])))
	Jg = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[80])))
	Y = Fn6321(m, af, Q, pT, pT, Jf, Jg)
	a = m.M
	if Y == 0 {
		jI = 0
		j = in
		i = ae
		k = jI
		l = jI
		n = Q
		o = af
		p = pR
		q = jI
		goto b
	}
	if Q == ae {
		goto fE
	}
	Jh = m.G1
	Ji = m.Env.PyDict_SetItemString(m, Y, Jh+71720, ae)
	a = m.M
	if !(0 <= Ji) {
		jJ = 0
		j = in
		i = ae
		k = Y
		l = jJ
		n = Q
		o = af
		p = jJ
		q = jJ
		goto b
	}
fE:
	pU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pU {
		goto cL
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pV
	if pV != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cL:
	pW = 0
	aY = m.Env.PyList_New(m, pW)
	a = m.M
	if aY == 0 {
		hC = 30
		hD = Y
		hE = Q
		hF = af
		hG = pW
		goto H
	}
	e0 = 36
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		lb = e0
		lc = aY
		ld = Y
		le = Q
		lf = af
		lg = 0
		goto af
	}
	pX = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[81])))
	Jk = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[82])))
	Jl = m.Env.PyDict_SetItem(m, aZ, Jj, Jk)
	a = m.M
	if Jl < 0 {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	pY = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[83])))
	Jn = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[84])))
	Jo = m.Env.PyDict_SetItem(m, aZ, Jm, Jn)
	a = m.M
	if Jo < 0 {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	pZ = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[85])))
	Jq = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[86])))
	Jr = m.Env.PyDict_SetItem(m, aZ, Jp, Jq)
	a = m.M
	if Jr < 0 {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	fu = m.G1
	jK = 0
	Js = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[87])))
	Jt = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[79])))
	Ju = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[1])))
	Jv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[88])))
	bM = Fn6322(m, fu+687888, jK, Js, jK, Jt, Ju, Jv)
	a = m.M
	if bM == jK {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	Jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Jx = m.Env.PyList_Append(m, aY, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = aZ
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv + 1
	if fv == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	Jy = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Jz = m.G9
	JA = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[89])))
	if Jy != Jz {
		goto fF
	}
	JB = m.Env.PyDict_SetItem(m, Y, p0, bM)
	a = m.M
	p1 = JB
fG:
	if 0 <= p1 {
		goto fH
	}
	p2 = 0
	j = e0
	i = aY
	k = Y
	l = p2
	n = Q
	o = af
	p = p2
	q = bM
	goto b
fF:
	JC = m.Env.PyObject_SetItem(m, Y, p0, bM)
	a = m.M
	p1 = JC
	goto fG
fH:
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < p3 {
		goto cM
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p4
	if p4 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cM:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[78])))
	c1 = Fn6323(m, af, JE, Q, Y)
	a = m.M
	if c1 == 0 {
		lb = 30
		lc = aY
		ld = Y
		le = Q
		lf = af
		lg = 0
		goto af
	}
	JF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	Fn6324(m, aY, c1)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p5 {
		goto cN
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p6
	if p6 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cN:
	p7 = 0
	p8 = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	JH = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[78])))
	JI = m.Env.PyDict_SetItem(m, JG, JH, c1)
	a = m.M
	if !(p7 <= JI) {
		aM = 30
		aN = Y
		aO = 0
		aP = Q
		aQ = af
		aR = p7
		aS = c1
		goto l
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < p9 {
		goto cO
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qa
	if qa != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cO:
	qb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qb {
		goto cP
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qc
	if qc != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cP:
	qd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < qd {
		goto cQ
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = qe
	if qe != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cQ:
	qf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qf {
		goto cR
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qg
	if qg != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cR:
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[35])))
	e1 = Fn6325(m, JK)
	a = m.M
	if e1 == 0 {
		d = 1
		e = 41
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e1
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		hz = 41
		hA = e1
		hB = 0
		goto I
	}
	qh = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < qh {
		goto cS
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = qi
	if qi != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cS:
	qj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qj {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = qj + 1
fI:
	ip = 41
	am = Fn6319(m, al)
	a = m.M
	if am == 0 {
		D3 = ip
		la = al
		goto cw
	}
	qk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qk {
		goto cT
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ql
	if ql != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cT:
	a0 = Fn6320(m, am)
	a = m.M
	if a0 == 0 {
		DZ = ip
		D0 = am
		D1 = al
		goto cx
	}
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[90])))
	JL = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[79])))
	O = Fn6321(m, a0, am, qn, qn, JL, 0)
	a = m.M
	if O == 0 {
		hC = ip
		hD = am
		hE = a0
		hF = al
		hG = 0
		goto H
	}
	if am == al {
		goto fJ
	}
	JM = m.G1
	JN = m.Env.PyDict_SetItemString(m, O, JM+71720, al)
	a = m.M
	if JN < 0 {
		bs = ip
		bt = am
		bu = a0
		bv = al
		bw = O
		goto m
	}
fJ:
	qo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qo {
		goto cU
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qp
	if qp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cU:
	JO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	JP = m.G9
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[7])))
	qs = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[91])))
	if JO != JP {
		goto fK
	}
	JQ = m.Env.PyDict_SetItem(m, O, qs, qr)
	a = m.M
	qt = JQ
fL:
	qu = 0
	if qu <= qt {
		goto fM
	}
	bx = 42
	by = am
	bz = 0
	bA = a0
	bB = qu
	bC = O
	goto r
fK:
	JR = m.Env.PyObject_SetItem(m, O, qs, qr)
	a = m.M
	qt = JR
	goto fL
fM:
	JS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	JT = m.G9
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[8])))
	qx = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[92])))
	if JS != JT {
		goto fN
	}
	JU = m.Env.PyDict_SetItem(m, O, qx, qw)
	a = m.M
	qy = JU
fO:
	qz = 0
	if qz <= qy {
		goto fP
	}
	bx = 43
	by = am
	bz = 0
	bA = a0
	bB = qz
	bC = O
	goto r
fN:
	JV = m.Env.PyObject_SetItem(m, O, qx, qw)
	a = m.M
	qy = JV
	goto fO
fP:
	JW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	JX = m.G9
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[9])))
	qC = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[93])))
	if JW != JX {
		goto fQ
	}
	JY = m.Env.PyDict_SetItem(m, O, qC, qB)
	a = m.M
	qD = JY
fR:
	jL = 0
	if jL <= qD {
		goto fS
	}
	bx = 44
	by = am
	bz = 0
	bA = a0
	bB = jL
	bC = O
	goto r
fQ:
	JZ = m.Env.PyObject_SetItem(m, O, qC, qB)
	a = m.M
	qD = JZ
	goto fR
fS:
	J0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[90])))
	dF = Fn6323(m, a0, J1, am, O)
	a = m.M
	if dF == 0 {
		bx = 41
		by = am
		bz = 0
		bA = a0
		bB = jL
		bC = O
		goto r
	}
	J2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	qE = 0
	qF = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1])))
	J4 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[90])))
	J5 = m.Env.PyDict_SetItem(m, J3, J4, dF)
	a = m.M
	if !(qE <= J5) {
		aM = 41
		aN = am
		aO = 0
		aP = a0
		aQ = dF
		aR = qE
		aS = O
		goto l
	}
	qG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qG {
		goto cV
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = qH
	if qH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
cV:
	qI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < qI {
		goto cW
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = qJ
	if qJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cW:
	qK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qK {
		goto cX
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qL
	if qL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cX:
	qM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qM {
		goto cY
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qN
	if qN != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cY:
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		d = 1
		e = 47
		goto a
	}
	qO = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[94])))
	J7 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[95])))
	J8 = m.Env.PyDict_SetItem(m, b0, J6, J7)
	a = m.M
	if J8 < 0 {
		goto ag
	}
	qP = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[85])))
	Ka = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[69])))
	Kb = m.Env.PyDict_SetItem(m, b0, J9, Ka)
	a = m.M
	if Kb < 0 {
		goto ag
	}
	fw = m.G1
	jM = 0
	Kc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[96])))
	Kd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[79])))
	Ke = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	Kf = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[97])))
	c2 = Fn6322(m, fw+687904, jM, Kc, jM, Kd, Ke, Kf)
	a = m.M
	if c2 == jM {
		goto ag
	}
	Kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = b0
	fx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fx {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fx + 1
	if fx == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
as:
	qQ = 0
	qR = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[1])))
	Ki = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[96])))
	Kj = m.Env.PyDict_SetItem(m, Kh, Ki, c2)
	a = m.M
	if !(qQ <= Kj) {
		hz = 47
		hA = c2
		hB = qQ
		goto I
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qS {
		goto cZ
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qT
	if qT != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cZ:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		d = 1
		e = 70
		goto a
	}
	qU = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[94])))
	Kl = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[98])))
	Km = m.Env.PyDict_SetItem(m, b1, Kk, Kl)
	a = m.M
	if Km < 0 {
		goto ah
	}
	qV = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[85])))
	Ko = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[69])))
	Kp = m.Env.PyDict_SetItem(m, b1, Kn, Ko)
	a = m.M
	if Kp < 0 {
		goto ah
	}
	fy = m.G1
	jN = 0
	Kq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[99])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[79])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[1])))
	Kt = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[100])))
	c3 = Fn6322(m, fy+687920, jN, Kq, jN, Kr, Ks, Kt)
	a = m.M
	if c3 == jN {
		goto ah
	}
	Ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = b1
	fz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fz {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fz + 1
	if fz == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fz
	if fz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
at:
	qW = 0
	qX = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[1])))
	Kw = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[99])))
	Kx = m.Env.PyDict_SetItem(m, Kv, Kw, c3)
	a = m.M
	if !(qW <= Kx) {
		d8 = 70
		d9 = c3
		ea = qW
		goto x
	}
	qY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qY {
		goto c0
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qZ
	if qZ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
c0:
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		d = 1
		e = 89
		goto a
	}
	q0 = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[101])))
	Kz = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[102])))
	KA = m.Env.PyDict_SetItem(m, b2, Ky, Kz)
	a = m.M
	if KA < 0 {
		goto ai
	}
	q1 = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[85])))
	KC = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[82])))
	KD = m.Env.PyDict_SetItem(m, b2, KB, KC)
	a = m.M
	if KD < 0 {
		goto ai
	}
	fA = m.G1
	jO = 0
	KE = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[103])))
	KF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[79])))
	KG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	KH = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[104])))
	c4 = Fn6322(m, fA+687936, jO, KE, jO, KF, KG, KH)
	a = m.M
	if c4 == jO {
		goto ai
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = b2
	fB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB + 1
	if fB == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB
	if fB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
au:
	q2 = 0
	q3 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[1])))
	KK = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[103])))
	KL = m.Env.PyDict_SetItem(m, KJ, KK, c4)
	a = m.M
	if !(q2 <= KL) {
		hz = 89
		hA = c4
		hB = q2
		goto I
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < q4 {
		goto c1
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = q5
	if q5 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
c1:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		d = 1
		e = 93
		goto a
	}
	q6 = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[105])))
	KN = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[82])))
	KO = m.Env.PyDict_SetItem(m, a7, KM, KN)
	a = m.M
	if KO < 0 {
		goto J
	}
	q7 = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[106])))
	KQ = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[107])))
	KR = m.Env.PyDict_SetItem(m, a7, KP, KQ)
	a = m.M
	if KR < 0 {
		goto J
	}
	q8 = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[83])))
	KT = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[108])))
	KU = m.Env.PyDict_SetItem(m, a7, KS, KT)
	a = m.M
	if KU < 0 {
		goto J
	}
	q9 = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[85])))
	KW = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[109])))
	KX = m.Env.PyDict_SetItem(m, a7, KV, KW)
	a = m.M
	if KX < 0 {
		goto J
	}
	fC = m.G1
	jP = 0
	KY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[110])))
	KZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[79])))
	K0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	K1 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[111])))
	c5 = Fn6322(m, fC+687952, jP, KY, jP, KZ, K0, K1)
	a = m.M
	if c5 == jP {
		goto J
	}
	K2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = a7
	fD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fD + 1
	if fD == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fD
	if fD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
av:
	ra = 0
	rb = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[1])))
	K4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[110])))
	K5 = m.Env.PyDict_SetItem(m, K3, K4, c5)
	a = m.M
	if !(ra <= K5) {
		d8 = 93
		d9 = c5
		ea = ra
		goto x
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rc {
		goto c2
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = rd
	if rd != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
c2:
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[22])))
	c6 = Fn6325(m, K7)
	a = m.M
	if c6 == 0 {
		goto cy
	}
	K8 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[112])))
	K9 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(K9)+72))
	if rf == 0 {
		goto fT
	}
	La = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, c6, re)
	a = m.M
	e2 = La
fU:
	if e2 != 0 {
		goto fV
	}
	bD = 111
	bE = 0
	bF = c6
	goto s
fT:
	Lb = m.Env.PyObject_GetAttr(m, c6, re)
	a = m.M
	e2 = Lb
	goto fU
fV:
	rg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rg {
		goto c3
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = rh
	if rh != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
c3:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ri
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ld
	e3 = Fn6326(m, e2, b+52, -2147483647, ri)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rj {
		goto c4
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = rk
	if rk != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
c4:
	if e3 == 0 {
		goto cy
	}
	rl = 0
	rm = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[1])))
	Lf = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[114])))
	Lg = m.Env.PyDict_SetItem(m, Le, Lf, e3)
	a = m.M
	if !(rl <= Lg) {
		d8 = 111
		d9 = e3
		ea = rl
		goto x
	}
	rn = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < rn {
		goto c5
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ro
	if ro != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
c5:
	Lh = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[22])))
	c7 = Fn6325(m, Li)
	a = m.M
	if c7 == 0 {
		goto cz
	}
	Lj = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[112])))
	Lk = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(Lk)+72))
	if rq == 0 {
		goto fW
	}
	Ll = m.T0[rq].(func(*base.Module, int32, int32) int32)(m, c7, rp)
	a = m.M
	e4 = Ll
fX:
	if e4 != 0 {
		goto fY
	}
	hz = 113
	hA = c7
	hB = 0
	goto I
fW:
	Lm = m.Env.PyObject_GetAttr(m, c7, rp)
	a = m.M
	e4 = Lm
	goto fX
fY:
	rr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rr {
		goto c6
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = rs
	if rs != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
c6:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rt
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lo
	e5 = Fn6326(m, e4, b+52, -2147483647, rt)
	a = m.M
	ru = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ru {
		goto c7
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = rv
	if rv != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
c7:
	if e5 == 0 {
		goto cz
	}
	rw = 0
	rx = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[1])))
	Lq = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[116])))
	Lr = m.Env.PyDict_SetItem(m, Lp, Lq, e5)
	a = m.M
	if !(rw <= Lr) {
		d8 = 113
		d9 = e5
		ea = rw
		goto x
	}
	ry = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ry {
		goto c8
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = rz
	if rz != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
c8:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		d = 1
		e = 116
		goto a
	}
	rA = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[105])))
	Lt = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[82])))
	Lu = m.Env.PyDict_SetItem(m, b3, Ls, Lt)
	a = m.M
	if Lu < 0 {
		goto aj
	}
	rB = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[85])))
	Lw = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[117])))
	Lx = m.Env.PyDict_SetItem(m, b3, Lv, Lw)
	a = m.M
	if Lx < 0 {
		goto aj
	}
	fE = m.G1
	jQ = 0
	Ly = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[118])))
	Lz = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[79])))
	LA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[1])))
	LB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[119])))
	c8 = Fn6322(m, fE+687968, jQ, Ly, jQ, Lz, LA, LB)
	a = m.M
	if c8 == jQ {
		goto aj
	}
	LC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = b3
	fF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF + 1
	if fF == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF
	if fF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aw:
	rC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[1])))
	LE = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[118])))
	LF = m.Env.PyDict_SetItem(m, LD, LE, c8)
	a = m.M
	if !(0 <= LF) {
		bD = 116
		bE = 0
		bF = c8
		goto s
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < rD {
		goto c9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = rE
	if rE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
c9:
	rF = 0
	jR = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[4])))
	rG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[120])))
	LH = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[79])))
	y = Fn6321(m, rF, LG, rG, rG, LH, rF)
	a = m.M
	if y == 0 {
		d = 1
		e = 190
		goto a
	}
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		bD = 191
		bE = 0
		bF = y
		goto s
	}
	rH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[121])))
	LJ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[72])))
	LK = m.Env.PyDict_SetItem(m, b4, LI, LJ)
	a = m.M
	if LK < 0 {
		goto ak
	}
	rI = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[85])))
	LM = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[122])))
	LN = m.Env.PyDict_SetItem(m, b4, LL, LM)
	a = m.M
	if LN < 0 {
		goto ak
	}
	fG = m.G1
	jS = 0
	LO = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[123])))
	LP = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[79])))
	LQ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	LR = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[124])))
	b5 = Fn6322(m, fG+687984, jS, LO, jS, LP, LQ, LR)
	a = m.M
	if b5 == jS {
		goto ak
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = b4
	fH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fH + 1
	if fH == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ax:
	LT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LU = m.G9
	LV = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[125])))
	if LT != LU {
		goto fZ
	}
	LW = m.Env.PyDict_SetItem(m, y, rJ, b5)
	a = m.M
	rK = LW
f0:
	rL = 0
	if rL <= rK {
		goto f1
	}
	bs = 191
	bt = 0
	bu = rL
	bv = b5
	bw = y
	goto m
fZ:
	LX = m.Env.PyObject_SetItem(m, y, rJ, b5)
	a = m.M
	rK = LX
	goto f0
f1:
	rM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rM {
		goto da
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rN
	if rN != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
da:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		bD = 194
		bE = 0
		bF = y
		goto s
	}
	iq = 194
	rO = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[81])))
	LZ = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[82])))
	L0 = m.Env.PyDict_SetItem(m, a1, LY, LZ)
	a = m.M
	if L0 < 0 {
		cO = iq
		cP = a1
		goto p
	}
	rP = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[83])))
	L5 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[38])))
	L7 = m.Env.PyDict_SetItem(m, a1, L3, L5)
	a = m.M
	if L7 < 0 {
		cO = iq
		cP = a1
		goto p
	}
	rQ = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[85])))
	Mb = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[54])))
	Mc = m.Env.PyDict_SetItem(m, a1, Ma, Mb)
	a = m.M
	if Mc < 0 {
		cO = iq
		cP = a1
		goto p
	}
	fI = m.G1
	jT = 0
	Md = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[126])))
	Me = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[79])))
	Mf = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	Mg = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[127])))
	b6 = Fn6322(m, fI+688000, jT, Md, jT, Me, Mf, Mg)
	a = m.M
	if b6 == jT {
		cO = iq
		cP = a1
		goto p
	}
	Mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = a1
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ + 1
	if fJ == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ay:
	Mi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Mj = m.G9
	Mk = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[128])))
	if Mi != Mj {
		goto f2
	}
	Ml = m.Env.PyDict_SetItem(m, y, rR, b6)
	a = m.M
	rS = Ml
f3:
	rT = 0
	if rT <= rS {
		goto f4
	}
	cW = 194
	cX = b6
	cY = 0
	cZ = rT
	c0 = y
	goto E
f2:
	Mm = m.Env.PyObject_SetItem(m, y, rR, b6)
	a = m.M
	rS = Mm
	goto f3
f4:
	rU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rU {
		goto db
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rV
	if rV != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
db:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		bD = 197
		bE = 0
		bF = y
		goto s
	}
	rW = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[121])))
	Mo = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[72])))
	Mp = m.Env.PyDict_SetItem(m, a8, Mn, Mo)
	a = m.M
	if Mp < 0 {
		goto K
	}
	rX = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[129])))
	Mr = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[71])))
	Ms = m.Env.PyDict_SetItem(m, a8, Mq, Mr)
	a = m.M
	if Ms < 0 {
		goto K
	}
	rY = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[130])))
	Mu = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[74])))
	Mv = m.Env.PyDict_SetItem(m, a8, Mt, Mu)
	a = m.M
	if Mv < 0 {
		goto K
	}
	rZ = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[85])))
	Mx = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[86])))
	My = m.Env.PyDict_SetItem(m, a8, Mw, Mx)
	a = m.M
	if My < 0 {
		goto K
	}
	fK = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[131])))
	r0 = 0
	MA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[79])))
	MB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	MC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[132])))
	b7 = Fn6322(m, fK+688016, 8, Mz, r0, MA, MB, MC)
	a = m.M
	if b7 == r0 {
		goto K
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = a8
	fL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL + 1
	if fL == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL
	if fL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
az:
	ME = *(*int32)(unsafe.Add(a, uint32(y)+4))
	MF = m.G9
	MG = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[133])))
	if ME != MF {
		goto f5
	}
	MH = m.Env.PyDict_SetItem(m, y, r1, b7)
	a = m.M
	r2 = MH
f6:
	r3 = 0
	if r3 <= r2 {
		goto f7
	}
	bs = 197
	bt = 0
	bu = r3
	bv = b7
	bw = y
	goto m
f5:
	MI = m.Env.PyObject_SetItem(m, y, r1, b7)
	a = m.M
	r2 = MI
	goto f6
f7:
	r4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < r4 {
		goto dc
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = r5
	if r5 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dc:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		bD = 200
		bE = 0
		bF = y
		goto s
	}
	fM = 200
	r6 = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[121])))
	MK = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[72])))
	ML = m.Env.PyDict_SetItem(m, ap, MJ, MK)
	a = m.M
	if ML < 0 {
		cO = fM
		cP = ap
		goto p
	}
	r7 = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[129])))
	MN = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[71])))
	MO = m.Env.PyDict_SetItem(m, ap, MM, MN)
	a = m.M
	if MO < 0 {
		cO = fM
		cP = ap
		goto p
	}
	r8 = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[130])))
	MQ = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[74])))
	MR = m.Env.PyDict_SetItem(m, ap, MP, MQ)
	a = m.M
	if MR < 0 {
		cO = fM
		cP = ap
		goto p
	}
	r9 = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[85])))
	MT = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[86])))
	MU = m.Env.PyDict_SetItem(m, ap, MS, MT)
	a = m.M
	if MU < 0 {
		cO = fM
		cP = ap
		goto p
	}
	fN = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[134])))
	sa = 0
	MW = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[79])))
	MX = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	MY = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[135])))
	b8 = Fn6322(m, fN+688032, 8, MV, sa, MW, MX, MY)
	a = m.M
	if b8 == sa {
		cO = fM
		cP = ap
		goto p
	}
	MZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = ap
	fO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fO {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO + 1
	if fO == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO
	if fO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	M0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	M1 = m.G9
	M2 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[136])))
	if M0 != M1 {
		goto f8
	}
	M3 = m.Env.PyDict_SetItem(m, y, sb, b8)
	a = m.M
	sc = M3
f9:
	sd = 0
	if sd <= sc {
		goto ga
	}
	cW = 200
	cX = b8
	cY = 0
	cZ = sd
	c0 = y
	goto E
f8:
	M4 = m.Env.PyObject_SetItem(m, y, sb, b8)
	a = m.M
	sc = M4
	goto f9
ga:
	se = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < se {
		goto dd
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sf
	if sf != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dd:
	sg = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[4])))
	M6 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[120])))
	M7 = m.G8
	dG = Fn6323(m, M7, M6, M5, y)
	a = m.M
	if dG == 0 {
		bD = 190
		bE = 0
		bF = y
		goto s
	}
	M8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	sh = 0
	si = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[1])))
	Na = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[120])))
	Nb = m.Env.PyDict_SetItem(m, M9, Na, dG)
	a = m.M
	if !(sh <= Nb) {
		cW = 190
		cX = dG
		cY = 0
		cZ = sh
		c0 = y
		goto E
	}
	sj = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < sj {
		goto de
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = sk
	if sk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
de:
	sl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < sl {
		goto df
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = sm
	if sm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
df:
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[120])))
	e6 = Fn6325(m, Nd)
	a = m.M
	if e6 == 0 {
		d = 1
		e = 220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	ag = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ag == 0 {
		bD = 220
		bE = 0
		bF = e6
		goto s
	}
	sn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < sn {
		goto dg
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = so
	if so != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dg:
	sp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sp {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = sp + 1
gb:
	x = Fn6319(m, ag)
	a = m.M
	if x == 0 {
		sq = 0
		cW = 220
		cX = ag
		cY = sq
		cZ = sq
		c0 = ag
		goto E
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sr {
		goto dh
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ss
	if ss != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
dh:
	ir = 220
	G = Fn6320(m, x)
	a = m.M
	if G == 0 {
		DZ = ir
		D0 = ag
		D1 = x
		goto cx
	}
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[137])))
	Ne = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[79])))
	h = Fn6321(m, G, x, su, su, Ne, 0)
	a = m.M
	if h == 0 {
		bs = ir
		bt = ag
		bu = 0
		bv = x
		bw = G
		goto m
	}
	if x == ag {
		goto gc
	}
	Nf = m.G1
	Ng = m.Env.PyDict_SetItemString(m, h, Nf+71720, ag)
	a = m.M
	if Ng < 0 {
		bs = ir
		bt = ag
		bu = h
		bv = x
		bw = G
		goto m
	}
gc:
	sv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sv {
		goto di
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sw
	if sw != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
di:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d7 = 0
		goto y
	}
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[138])))
	Nj = m.G5
	Nk = m.Env.PyDict_SetItem(m, R, Ni, Nj)
	a = m.M
	if Nk < 0 {
		d7 = R
		goto y
	}
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[81])))
	Nn = m.G5
	No = m.Env.PyDict_SetItem(m, R, Nm, Nn)
	a = m.M
	if No < 0 {
		d7 = R
		goto y
	}
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[139])))
	Nr = m.G11
	Ns = m.Env.PyDict_SetItem(m, R, Nq, Nr)
	a = m.M
	if Ns < 0 {
		d7 = R
		goto y
	}
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[140])))
	Nv = m.G5
	Nw = m.Env.PyDict_SetItem(m, R, Nu, Nv)
	a = m.M
	if Nw < 0 {
		d7 = R
		goto y
	}
	Nx = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[141])))
	Nz = m.G5
	NA = m.Env.PyDict_SetItem(m, R, Ny, Nz)
	a = m.M
	if NA < 0 {
		d7 = R
		goto y
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d7 = R
		goto y
	}
	sx = 0
	sy = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[105])))
	NC = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[82])))
	ND = m.Env.PyDict_SetItem(m, ah, NB, NC)
	a = m.M
	if ND < sx {
		dr = sx
		goto t
	}
	sz = 0
	sA = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[101])))
	NF = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[102])))
	NG = m.Env.PyDict_SetItem(m, ah, NE, NF)
	a = m.M
	if NG < sz {
		dr = sz
		goto t
	}
	sB = 0
	sC = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[138])))
	NI = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[142])))
	NJ = m.Env.PyDict_SetItem(m, ah, NH, NI)
	a = m.M
	if NJ < sB {
		dr = sB
		goto t
	}
	sD = 0
	sE = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[81])))
	NL = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[143])))
	NM = m.Env.PyDict_SetItem(m, ah, NK, NL)
	a = m.M
	if NM < sD {
		dr = sD
		goto t
	}
	sF = 0
	sG = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[139])))
	NO = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[144])))
	NP = m.Env.PyDict_SetItem(m, ah, NN, NO)
	a = m.M
	if NP < sF {
		dr = sF
		goto t
	}
	sH = 0
	sI = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[140])))
	NR = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[145])))
	NS = m.Env.PyDict_SetItem(m, ah, NQ, NR)
	a = m.M
	if NS < sH {
		dr = sH
		goto t
	}
	sJ = 0
	sK = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[141])))
	NU = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[146])))
	NV = m.Env.PyDict_SetItem(m, ah, NT, NU)
	a = m.M
	if NV < sJ {
		dr = sJ
		goto t
	}
	sL = 0
	sM = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[85])))
	NX = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[86])))
	NY = m.Env.PyDict_SetItem(m, ah, NW, NX)
	a = m.M
	if NY < sL {
		dr = sL
		goto t
	}
	fP = m.G1
	sN = 0
	NZ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[147])))
	N0 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[79])))
	N1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	N2 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[148])))
	bN = Fn6322(m, fP+688048, sN, NZ, sN, N0, N1, N2)
	a = m.M
	if bN == 0 {
		lb = 221
		lc = ah
		ld = R
		le = h
		lf = x
		lg = G
		goto af
	}
	N3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = R
	sO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sO {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = sO + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = ah
	sP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < sP {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = sP + 1
ge:
	sQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sQ {
		goto dj
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sR
	if sR != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dj:
	sS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < sS {
		goto dk
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = sT
	if sT != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dk:
	N4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N5 = m.G9
	N6 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[89])))
	if N4 != N5 {
		goto gf
	}
	N7 = m.Env.PyDict_SetItem(m, h, sU, bN)
	a = m.M
	sV = N7
gg:
	sW = 0
	if sW <= sV {
		goto gh
	}
	aM = 221
	aN = sW
	aO = 0
	aP = h
	aQ = x
	aR = bN
	aS = G
	goto l
gf:
	N8 = m.Env.PyObject_SetItem(m, h, sU, bN)
	a = m.M
	sV = N8
	goto gg
gh:
	sX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sX {
		goto dl
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = sY
	if sY != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dl:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		sZ = 0
		DQ = sZ
		DR = sZ
		goto cB
	}
	s0 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[121])))
	Oa = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[72])))
	Ob = m.Env.PyDict_SetItem(m, b9, N9, Oa)
	a = m.M
	if Ob < 0 {
		goto al
	}
	s1 = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[85])))
	Od = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[122])))
	Oe = m.Env.PyDict_SetItem(m, b9, Oc, Od)
	a = m.M
	if Oe < 0 {
		goto al
	}
	fQ = m.G1
	jU = 0
	Of = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[149])))
	Og = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[79])))
	Oh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	Oi = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[150])))
	ca = Fn6322(m, fQ+688064, jU, Of, jU, Og, Oh, Oi)
	a = m.M
	if ca == jU {
		goto al
	}
	Oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = b9
	fR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fR + 1
	if fR == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aB:
	Ok = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ol = m.G9
	Om = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[125])))
	if Ok != Ol {
		goto gi
	}
	On = m.Env.PyDict_SetItem(m, h, s2, ca)
	a = m.M
	s3 = On
gj:
	s4 = 0
	if s4 <= s3 {
		goto gk
	}
	d1 = 265
	d2 = ca
	d3 = h
	d4 = x
	d5 = s4
	d6 = G
	goto z
gi:
	Oo = m.Env.PyObject_SetItem(m, h, s2, ca)
	a = m.M
	s3 = Oo
	goto gj
gk:
	s5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < s5 {
		goto dm
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = s6
	if s6 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dm:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		bs = 283
		bt = 0
		bu = h
		bv = x
		bw = G
		goto m
	}
	s7 = 0
	s8 = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[81])))
	Oq = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[82])))
	Or = m.Env.PyDict_SetItem(m, a9, Op, Oq)
	a = m.M
	if Or < s7 {
		k8 = s7
		goto am
	}
	s9 = 0
	ta = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[83])))
	Ot = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[38])))
	Ou = m.Env.PyDict_SetItem(m, a9, Os, Ot)
	a = m.M
	if Ou < s9 {
		k8 = s9
		goto am
	}
	tb = 0
	tc = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[85])))
	Ow = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[54])))
	Ox = m.Env.PyDict_SetItem(m, a9, Ov, Ow)
	a = m.M
	if Ox < tb {
		k8 = tb
		goto am
	}
	fS = m.G1
	td = 0
	Oy = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[151])))
	Oz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[79])))
	OA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	OB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[152])))
	cb = Fn6322(m, fS+688080, td, Oy, td, Oz, OA, OB)
	a = m.M
	if cb == 0 {
		DN = 283
		DO = a9
		goto cC
	}
	OC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = a9
	fT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT + 1
	if fT == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aC:
	OD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	OE = m.G9
	OF = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[128])))
	if OD != OE {
		goto gl
	}
	OG = m.Env.PyDict_SetItem(m, h, te, cb)
	a = m.M
	tf = OG
gm:
	tg = 0
	if tg <= tf {
		goto gn
	}
	aM = 283
	aN = tg
	aO = 0
	aP = h
	aQ = x
	aR = cb
	aS = G
	goto l
gl:
	OH = m.Env.PyObject_SetItem(m, h, te, cb)
	a = m.M
	tf = OH
	goto gm
gn:
	th = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < th {
		goto dn
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ti
	if ti != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dn:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		tj = 0
		DL = tj
		DM = tj
		goto cD
	}
	tk = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[121])))
	OJ = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[72])))
	OK = m.Env.PyDict_SetItem(m, ba, OI, OJ)
	a = m.M
	if OK < 0 {
		goto L
	}
	tl = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[129])))
	OM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[71])))
	ON = m.Env.PyDict_SetItem(m, ba, OL, OM)
	a = m.M
	if ON < 0 {
		goto L
	}
	tm = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[130])))
	OP = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[74])))
	OQ = m.Env.PyDict_SetItem(m, ba, OO, OP)
	a = m.M
	if OQ < 0 {
		goto L
	}
	tn = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[85])))
	OS = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[86])))
	OT = m.Env.PyDict_SetItem(m, ba, OR, OS)
	a = m.M
	if OT < 0 {
		goto L
	}
	fU = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[153])))
	to = 0
	OV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[79])))
	OW = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	OX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[154])))
	cc = Fn6322(m, fU+688096, 8, OU, to, OV, OW, OX)
	a = m.M
	if cc == to {
		goto L
	}
	OY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = ba
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV + 1
	if fV == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV
	if fV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aD:
	OZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O0 = m.G9
	O1 = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[133])))
	if OZ != O0 {
		goto gp
	}
	O2 = m.Env.PyDict_SetItem(m, h, tp, cc)
	a = m.M
	tq = O2
gq:
	tr = 0
	if tr <= tq {
		goto gr
	}
	d1 = 294
	d2 = cc
	d3 = h
	d4 = x
	d5 = tr
	d6 = G
	goto z
gp:
	O3 = m.Env.PyObject_SetItem(m, h, tp, cc)
	a = m.M
	tq = O3
	goto gq
gr:
	ts = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ts {
		goto do
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tt
	if tt != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
do:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		bs = 305
		bt = 0
		bu = h
		bv = x
		bw = G
		goto m
	}
	tu = 0
	tv = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[155])))
	O5 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[38])))
	O6 = m.Env.PyDict_SetItem(m, bO, O4, O5)
	a = m.M
	if O6 < tu {
		DK = tu
		goto cE
	}
	tw = 0
	tx = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[85])))
	O8 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[144])))
	O9 = m.Env.PyDict_SetItem(m, bO, O7, O8)
	a = m.M
	if O9 < tw {
		DK = tw
		goto cE
	}
	fW = m.G1
	ty = 0
	Pa = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[156])))
	Pb = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[79])))
	Pc = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	Pd = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[157])))
	cd = Fn6322(m, fW+688112, ty, Pa, ty, Pb, Pc, Pd)
	a = m.M
	if cd == 0 {
		DN = 305
		DO = bO
		goto cC
	}
	Pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bO
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fX + 1
	if fX == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aE:
	Pf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Pg = m.G9
	Ph = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[158])))
	if Pf != Pg {
		goto gs
	}
	Pi = m.Env.PyDict_SetItem(m, h, tz, cd)
	a = m.M
	tA = Pi
gt:
	tB = 0
	if tB <= tA {
		goto gu
	}
	aM = 305
	aN = tB
	aO = 0
	aP = h
	aQ = x
	aR = cd
	aS = G
	goto l
gs:
	Pj = m.Env.PyObject_SetItem(m, h, tz, cd)
	a = m.M
	tA = Pj
	goto gt
gu:
	tC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tC {
		goto dp
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tD
	if tD != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dp:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		tE = 0
		DI = tE
		DJ = tE
		goto cF
	}
	tF = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[85])))
	Pl = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[82])))
	Pm = m.Env.PyDict_SetItem(m, c9, Pk, Pl)
	a = m.M
	if Pm < 0 {
		goto cG
	}
	fY = m.G1
	jV = 0
	Pn = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[159])))
	Po = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[79])))
	Pp = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	Pq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[160])))
	ce = Fn6322(m, fY+688128, jV, Pn, jV, Po, Pp, Pq)
	a = m.M
	if ce == jV {
		goto cG
	}
	Pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = c9
	fZ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fZ + 1
	if fZ == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fZ
	if fZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aF:
	Ps = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Pt = m.G9
	Pu = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[161])))
	if Ps != Pt {
		goto gv
	}
	Pv = m.Env.PyDict_SetItem(m, h, tG, ce)
	a = m.M
	tH = Pv
gw:
	tI = 0
	if tI <= tH {
		goto gx
	}
	d1 = 313
	d2 = ce
	d3 = h
	d4 = x
	d5 = tI
	d6 = G
	goto z
gv:
	Pw = m.Env.PyObject_SetItem(m, h, tG, ce)
	a = m.M
	tH = Pw
	goto gw
gx:
	tJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < tJ {
		goto dq
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = tK
	if tK != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dq:
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[137])))
	dH = Fn6323(m, G, Py, x, h)
	a = m.M
	if dH == 0 {
		bs = ir
		bt = 0
		bu = h
		bv = x
		bw = G
		goto m
	}
	Pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	tL = 0
	tM = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[1])))
	PB = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[137])))
	PC = m.Env.PyDict_SetItem(m, PA, PB, dH)
	a = m.M
	if !(tL <= PC) {
		d1 = 220
		d2 = dH
		d3 = h
		d4 = x
		d5 = tL
		d6 = G
		goto z
	}
	tN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tN {
		goto dr
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = tO
	if tO != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
dr:
	tP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < tP {
		goto ds
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = tQ
	if tQ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ds:
	tR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tR {
		goto dt
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = tS
	if tS != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dt:
	tT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tT {
		goto du
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = tU
	if tU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
du:
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[120])))
	e7 = Fn6325(m, PE)
	a = m.M
	if e7 == 0 {
		d = 1
		e = 320
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	tV = 320
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		jW = 0
		hC = tV
		hD = jW
		hE = jW
		hF = e7
		hG = jW
		goto H
	}
	tW = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < tW {
		goto dv
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = tX
	if tX != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dv:
	tY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tY {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = tY + 1
gy:
	s = Fn6319(m, ai)
	a = m.M
	if s == 0 {
		tZ = 0
		bs = tV
		bt = tZ
		bu = tZ
		bv = ai
		bw = ai
		goto m
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < t0 {
		goto dw
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = t1
	if t1 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dw:
	v = Fn6320(m, s)
	a = m.M
	if v == 0 {
		DD = 320
		DE = s
		DF = 0
		DG = ai
		goto cH
	}
	t2 = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[162])))
	PF = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[79])))
	f = Fn6321(m, v, s, t4, t4, PF, t2)
	a = m.M
	if f == 0 {
		bs = 320
		bt = t2
		bu = s
		bv = v
		bw = ai
		goto m
	}
	if s == ai {
		goto gz
	}
	t5 = 0
	PG = m.G1
	PH = m.Env.PyDict_SetItemString(m, f, PG+71720, ai)
	a = m.M
	if !(t5 <= PH) {
		d1 = 320
		d2 = f
		d3 = s
		d4 = v
		d5 = t5
		d6 = ai
		goto z
	}
gz:
	t6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < t6 {
		goto dx
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = t7
	if t7 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dx:
	is = 321
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		d0 = is
		goto A
	}
	t8 = 0
	PI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[81])))
	PK = m.G5
	PL = m.Env.PyDict_SetItem(m, bb, PJ, PK)
	a = m.M
	if PL < t8 {
		k6 = t8
		goto an
	}
	jX = 0
	PM = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[140])))
	PO = m.G5
	PP = m.Env.PyDict_SetItem(m, bb, PN, PO)
	a = m.M
	if PP < jX {
		k6 = jX
		goto an
	}
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		k6 = jX
		goto an
	}
	t9 = 0
	ua = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[105])))
	PR = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[82])))
	PS = m.Env.PyDict_SetItem(m, a2, PQ, PR)
	a = m.M
	if PS < t9 {
		fj = t9
		goto F
	}
	ub = 0
	uc = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[101])))
	PU = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[102])))
	PV = m.Env.PyDict_SetItem(m, a2, PT, PU)
	a = m.M
	if PV < ub {
		fj = ub
		goto F
	}
	ud = 0
	ue = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[81])))
	PX = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[143])))
	PY = m.Env.PyDict_SetItem(m, a2, PW, PX)
	a = m.M
	if PY < ud {
		fj = ud
		goto F
	}
	uf = 0
	ug = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[140])))
	P0 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[145])))
	P1 = m.Env.PyDict_SetItem(m, a2, PZ, P0)
	a = m.M
	if P1 < uf {
		fj = uf
		goto F
	}
	uh = 0
	ui = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[85])))
	P3 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[86])))
	P4 = m.Env.PyDict_SetItem(m, a2, P2, P3)
	a = m.M
	if P4 < uh {
		fj = uh
		goto F
	}
	it = 0
	f0 = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[163])))
	P6 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[79])))
	P7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	P8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[164])))
	bP = Fn6322(m, f0+688144, it, P5, it, P6, P7, P8)
	a = m.M
	if bP == it {
		fj = it
		goto F
	}
	P9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = bb
	uj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < uj {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = uj + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = a2
	uk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < uk {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = uk + 1
gB:
	ul = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ul {
		goto dy
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = um
	if um != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dy:
	un = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < un {
		goto dz
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = uo
	if uo != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dz:
	Qa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qb = m.G9
	Qc = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[89])))
	if Qa != Qb {
		goto gC
	}
	Qd = m.Env.PyDict_SetItem(m, f, up, bP)
	a = m.M
	uq = Qd
gD:
	if 0 <= uq {
		goto gE
	}
	jY = 0
	j = is
	i = f
	k = bP
	l = jY
	n = s
	o = v
	p = jY
	q = jY
	goto b
gC:
	Qe = m.Env.PyObject_SetItem(m, f, up, bP)
	a = m.M
	uq = Qe
	goto gD
gE:
	ur = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ur {
		goto dA
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = us
	if us != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dA:
	f1 = 350
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		d0 = f1
		goto A
	}
	ut = 0
	uu = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[121])))
	Qg = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[72])))
	Qh = m.Env.PyDict_SetItem(m, bc, Qf, Qg)
	a = m.M
	if Qh < ut {
		cQ = f1
		cR = f
		cS = bc
		cT = s
		cU = v
		cV = ut
		goto o
	}
	uv = 0
	uw = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[85])))
	Qj = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[122])))
	Qk = m.Env.PyDict_SetItem(m, bc, Qi, Qj)
	a = m.M
	if Qk < uv {
		cQ = f1
		cR = f
		cS = bc
		cT = s
		cU = v
		cV = uv
		goto o
	}
	iu = 0
	f2 = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[165])))
	Qm = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[79])))
	Qn = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	Qo = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[166])))
	cf = Fn6322(m, f2+688160, iu, Ql, iu, Qm, Qn, Qo)
	a = m.M
	if cf == iu {
		cQ = f1
		cR = f
		cS = bc
		cT = s
		cU = v
		cV = iu
		goto o
	}
	Qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = bc
	f3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = f3 + 1
	if f3 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = f3
	if f3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aG:
	Qq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qr = m.G9
	Qs = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[125])))
	if Qq != Qr {
		goto gF
	}
	Qt = m.Env.PyDict_SetItem(m, f, ux, cf)
	a = m.M
	uy = Qt
gG:
	if 0 <= uy {
		goto gH
	}
	jZ = 0
	j = f1
	i = f
	k = jZ
	l = jZ
	n = s
	o = v
	p = cf
	q = jZ
	goto b
gF:
	Qu = m.Env.PyObject_SetItem(m, f, ux, cf)
	a = m.M
	uy = Qu
	goto gG
gH:
	uz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < uz {
		goto dB
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uA
	if uA != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
dB:
	e8 = 365
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		d0 = e8
		goto A
	}
	uB = 0
	uC = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[81])))
	Qw = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[82])))
	Qx = m.Env.PyDict_SetItem(m, a3, Qv, Qw)
	a = m.M
	if Qx < uB {
		cQ = e8
		cR = f
		cS = uB
		cT = s
		cU = v
		cV = a3
		goto o
	}
	uD = 0
	uE = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[83])))
	Qz = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[38])))
	QA = m.Env.PyDict_SetItem(m, a3, Qy, Qz)
	a = m.M
	if QA < uD {
		cQ = e8
		cR = f
		cS = uD
		cT = s
		cU = v
		cV = a3
		goto o
	}
	uF = 0
	uG = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[85])))
	QC = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[54])))
	QD = m.Env.PyDict_SetItem(m, a3, QB, QC)
	a = m.M
	if QD < uF {
		aD = e8
		aE = f
		aF = uF
		aG = s
		aH = v
		aI = a3
		goto i
	}
	iv = 0
	f4 = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[167])))
	QF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[79])))
	QG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	QH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[168])))
	cg = Fn6322(m, f4+688176, iv, QE, iv, QF, QG, QH)
	a = m.M
	if cg == iv {
		aD = e8
		aE = f
		aF = iv
		aG = s
		aH = v
		aI = a3
		goto i
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = a3
	f5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f5 + 1
	if f5 == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aH:
	QJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	QK = m.G9
	QL = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[128])))
	if QJ != QK {
		goto gI
	}
	QM = m.Env.PyDict_SetItem(m, f, uH, cg)
	a = m.M
	uI = QM
gJ:
	if 0 <= uI {
		goto gK
	}
	j0 = 0
	j = e8
	i = f
	k = cg
	l = j0
	n = s
	o = v
	p = j0
	q = j0
	goto b
gI:
	QN = m.Env.PyObject_SetItem(m, f, uH, cg)
	a = m.M
	uI = QN
	goto gJ
gK:
	uJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < uJ {
		goto dC
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = uK
	if uK != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
dC:
	dI = 376
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		d0 = dI
		goto A
	}
	uL = 0
	uM = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[121])))
	QP = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[72])))
	QQ = m.Env.PyDict_SetItem(m, aq, QO, QP)
	a = m.M
	if QQ < uL {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uL
		goto i
	}
	uN = 0
	uO = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[129])))
	QS = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[71])))
	QT = m.Env.PyDict_SetItem(m, aq, QR, QS)
	a = m.M
	if QT < uN {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uN
		goto i
	}
	uP = 0
	uQ = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[130])))
	QV = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[74])))
	QW = m.Env.PyDict_SetItem(m, aq, QU, QV)
	a = m.M
	if QW < uP {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uP
		goto i
	}
	uR = 0
	uS = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[85])))
	QY = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[86])))
	QZ = m.Env.PyDict_SetItem(m, aq, QX, QY)
	a = m.M
	if QZ < uR {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uR
		goto i
	}
	j1 = 0
	f6 = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[169])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[79])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[170])))
	ch = Fn6322(m, f6+688192, 8, Q0, j1, Q1, Q2, Q3)
	a = m.M
	if ch == j1 {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = j1
		goto i
	}
	Q4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = aq
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7 + 1
	if f7 == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7
	if f7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	Q5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q6 = m.G9
	Q7 = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[133])))
	if Q5 != Q6 {
		goto gL
	}
	Q8 = m.Env.PyDict_SetItem(m, f, uT, ch)
	a = m.M
	uU = Q8
gM:
	if 0 <= uU {
		goto gN
	}
	j2 = 0
	j = dI
	i = f
	k = j2
	l = j2
	n = s
	o = v
	p = ch
	q = j2
	goto b
gL:
	Q9 = m.Env.PyObject_SetItem(m, f, uT, ch)
	a = m.M
	uU = Q9
	goto gM
gN:
	uV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < uV {
		goto dD
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = uW
	if uW != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dD:
	f8 = 379
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		d0 = f8
		goto A
	}
	uX = 0
	uY = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[155])))
	Rb = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[38])))
	Rc = m.Env.PyDict_SetItem(m, bd, Ra, Rb)
	a = m.M
	if Rc < uX {
		aD = f8
		aE = f
		aF = uX
		aG = s
		aH = v
		aI = bd
		goto i
	}
	uZ = 0
	u0 = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[85])))
	Re = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[144])))
	Rf = m.Env.PyDict_SetItem(m, bd, Rd, Re)
	a = m.M
	if Rf < uZ {
		aD = f8
		aE = f
		aF = uZ
		aG = s
		aH = v
		aI = bd
		goto i
	}
	iw = 0
	f9 = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[171])))
	Rh = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[79])))
	Ri = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	Rj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[172])))
	ci = Fn6322(m, f9+688208, iw, Rg, iw, Rh, Ri, Rj)
	a = m.M
	if ci == iw {
		aD = f8
		aE = f
		aF = iw
		aG = s
		aH = v
		aI = bd
		goto i
	}
	Rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = bd
	ga = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ga {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ga + 1
	if ga == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ga
	if ga != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aJ:
	Rl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Rm = m.G9
	Rn = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[158])))
	if Rl != Rm {
		goto gO
	}
	Ro = m.Env.PyDict_SetItem(m, f, u1, ci)
	a = m.M
	u2 = Ro
gP:
	if 0 <= u2 {
		goto gQ
	}
	j3 = 0
	j = f8
	i = f
	k = ci
	l = j3
	n = s
	o = v
	p = j3
	q = j3
	goto b
gO:
	Rp = m.Env.PyObject_SetItem(m, f, u1, ci)
	a = m.M
	u2 = Rp
	goto gP
gQ:
	u3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < u3 {
		goto dE
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = u4
	if u4 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
dE:
	ix = 382
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		d0 = ix
		goto A
	}
	u5 = 0
	u6 = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[85])))
	Rr = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[82])))
	Rs = m.Env.PyDict_SetItem(m, cj, Rq, Rr)
	a = m.M
	if Rs < u5 {
		aD = ix
		aE = f
		aF = cj
		aG = s
		aH = v
		aI = u5
		goto i
	}
	iy = 0
	gb = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[173])))
	Ru = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[79])))
	Rv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	Rw = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[174])))
	ck = Fn6322(m, gb+688224, iy, Rt, iy, Ru, Rv, Rw)
	a = m.M
	if ck == iy {
		aD = ix
		aE = f
		aF = cj
		aG = s
		aH = v
		aI = iy
		goto i
	}
	Rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = cj
	gc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gc + 1
	if gc == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aK:
	Ry = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Rz = m.G9
	RA = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[161])))
	if Ry != Rz {
		goto gR
	}
	RB = m.Env.PyDict_SetItem(m, f, u7, ck)
	a = m.M
	u8 = RB
gS:
	if 0 <= u8 {
		goto gT
	}
	j4 = 0
	j = ix
	i = f
	k = j4
	l = j4
	n = s
	o = v
	p = ck
	q = j4
	goto b
gR:
	RC = m.Env.PyObject_SetItem(m, f, u7, ck)
	a = m.M
	u8 = RC
	goto gS
gT:
	u9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < u9 {
		goto dF
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = va
	if va != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dF:
	vb = 320
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[162])))
	dJ = Fn6323(m, v, RE, s, f)
	a = m.M
	if dJ == 0 {
		d0 = vb
		goto A
	}
	RF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	vc = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[1])))
	RH = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[162])))
	RI = m.Env.PyDict_SetItem(m, RG, RH, dJ)
	a = m.M
	if !(0 <= RI) {
		j5 = 0
		j = vb
		i = f
		k = j5
		l = j5
		n = s
		o = v
		p = dJ
		q = j5
		goto b
	}
	vd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vd {
		goto dG
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ve
	if ve != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dG:
	vf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < vf {
		goto dH
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = vg
	if vg != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dH:
	vh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vh {
		goto dI
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vi
	if vi != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dI:
	vj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < vj {
		goto dJ
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = vk
	if vk != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dJ:
	RJ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[120])))
	e9 = Fn6325(m, RK)
	a = m.M
	if e9 == 0 {
		d = 1
		e = 386
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	an = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if an == 0 {
		hz = 386
		hA = e9
		hB = 0
		goto I
	}
	vl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < vl {
		goto dK
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = vm
	if vm != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dK:
	vn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vn {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = vn + 1
gU:
	z = Fn6319(m, an)
	a = m.M
	if z == 0 {
		D3 = 386
		la = an
		goto cw
	}
	vo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vo {
		goto dL
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vp
	if vp != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dL:
	gd = 386
	K = Fn6320(m, z)
	a = m.M
	if K == 0 {
		j6 = 0
		A = gd
		B = z
		C = j6
		D = an
		E = j6
		F = j6
		goto e
	}
	vq = 0
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[175])))
	RL = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[79])))
	g = Fn6321(m, K, z, vs, vs, RL, vq)
	a = m.M
	if g == 0 {
		j7 = 0
		j = gd
		i = z
		k = vq
		l = j7
		n = K
		o = an
		p = j7
		q = j7
		goto b
	}
	if z == an {
		goto gV
	}
	vt = 0
	RM = m.G1
	RN = m.Env.PyDict_SetItemString(m, g, RM+71720, an)
	a = m.M
	if RN < vt {
		aD = gd
		aE = z
		aF = vt
		aG = K
		aH = an
		aI = g
		goto i
	}
gV:
	vu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vu {
		goto dM
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vv
	if vv != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dM:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto gW
	}
	dc = 387
	dd = 0
B:
	ax = dc
	ay = z
	az = 0
	aA = K
	aB = g
	aC = dd
	goto k
dN:
	hH = Dm
	hI = P
	hJ = 0
	hK = r
	hL = L
	hM = Dn
	goto W
C:
	Dm = dZ
	Dn = 0
	goto dN
O:
	ht = ke
	hu = P
	hv = hr
	hw = r
	hx = bh
	hy = L
	goto M
dO:
	Dl = 0
	j = iG
	i = P
	k = de
	l = r
	n = Dk
	o = Dl
	p = L
	q = Dl
	goto b
aL:
	ax = kh
	ay = P
	az = r
	aA = k2
	aB = L
	aC = cs
	goto k
Y:
	A = i1
	B = P
	C = r
	D = i2
	E = L
	F = 0
	goto e
v:
	Dj = 0
	j = dl
	i = dm
	k = Dj
	l = dn
	n = do
	o = dp
	p = dq
	q = Dj
	goto b
gX:
	T8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	wQ = 0
	wR = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[1])))
	Ua = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[175])))
	Ub = m.Env.PyDict_SetItem(m, T9, Ua, dM)
	a = m.M
	if wQ <= Ub {
		goto gY
	}
	dl = gd
	dm = z
	dn = dM
	do = K
	dp = wQ
	dq = g
	goto v
gW:
	vw = 0
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[140])))
	RQ = m.G5
	RR = m.Env.PyDict_SetItem(m, be, RP, RQ)
	a = m.M
	if RR < vw {
		k5 = vw
		goto ao
	}
	j8 = 0
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[141])))
	RU = m.G5
	RV = m.Env.PyDict_SetItem(m, be, RT, RU)
	a = m.M
	if RV < j8 {
		k5 = j8
		goto ao
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		k5 = j8
		goto ao
	}
	vx = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[105])))
	RX = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[82])))
	RY = m.Env.PyDict_SetItem(m, ar, RW, RX)
	a = m.M
	if RY < 0 {
		goto u
	}
	vy = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[176])))
	R0 = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[177])))
	R1 = m.Env.PyDict_SetItem(m, ar, RZ, R0)
	a = m.M
	if R1 < 0 {
		goto u
	}
	vz = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[178])))
	R3 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[179])))
	R4 = m.Env.PyDict_SetItem(m, ar, R2, R3)
	a = m.M
	if R4 < 0 {
		goto u
	}
	vA = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[81])))
	R6 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[143])))
	R7 = m.Env.PyDict_SetItem(m, ar, R5, R6)
	a = m.M
	if R7 < 0 {
		goto u
	}
	vB = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[140])))
	R9 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[145])))
	Sa = m.Env.PyDict_SetItem(m, ar, R8, R9)
	a = m.M
	if Sa < 0 {
		goto u
	}
	vC = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[141])))
	Sc = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[146])))
	Sd = m.Env.PyDict_SetItem(m, ar, Sb, Sc)
	a = m.M
	if Sd < 0 {
		goto u
	}
	vD = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[85])))
	Sf = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[86])))
	Sg = m.Env.PyDict_SetItem(m, ar, Se, Sf)
	a = m.M
	if Sg < 0 {
		goto u
	}
	ge = m.G1
	j9 = 0
	Sh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[180])))
	Si = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[79])))
	Sj = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	Sk = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[181])))
	bf = Fn6322(m, ge+688240, j9, Sh, j9, Si, Sj, Sk)
	a = m.M
	if bf == j9 {
		goto u
	}
	Sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Sm = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = ka
	vE = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < vE {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = vE + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bf)+68)) = be
	vF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < vF {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = vF + 1
g0:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = ar
	vG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vG {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = vG + 1
g1:
	vH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < vH {
		goto dP
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = vI
	if vI != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dP:
	vJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vJ {
		goto dQ
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vK
	if vK != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dQ:
	Sn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	So = m.G9
	Sp = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[89])))
	if Sn != So {
		goto g2
	}
	Sq = m.Env.PyDict_SetItem(m, g, vL, bf)
	a = m.M
	vM = Sq
g3:
	vN = 0
	if vN <= vM {
		goto g4
	}
	vO = 0
	j = 387
	i = z
	k = vO
	l = vO
	n = K
	o = vN
	p = g
	q = bf
	goto b
g2:
	Sr = m.Env.PyObject_SetItem(m, g, vL, bf)
	a = m.M
	vM = Sr
	goto g3
g4:
	vP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < vP {
		goto dR
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = vQ
	if vQ != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dR:
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		dc = 413
		dd = 0
		goto B
	}
	vR = 0
	vS = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[85])))
	St = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[183])))
	Su = m.Env.PyDict_SetItem(m, da, Ss, St)
	a = m.M
	if Su < vR {
		Dz = vR
		goto cI
	}
	iz = 0
	gf = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[184])))
	Sw = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[79])))
	Sx = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	Sy = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[185])))
	dK = Fn6322(m, gf+688256, iz, Sv, iz, Sw, Sx, Sy)
	a = m.M
	if dK == iz {
		Dz = iz
		goto cI
	}
	Sz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = da
	gg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gg + 1
	if gg == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gg
	if gg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aM:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kb
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	dL = Fn6326(m, SB, b+52, -2147483647, kb)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < vT {
		goto dS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = vU
	if vU != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dS:
	if dL == 0 {
		Dt = 413
		Du = z
		Dv = kb
		Dw = K
		Dx = g
		goto cJ
	}
	SC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	SD = m.G9
	SE = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[178])))
	if SC != SD {
		goto g5
	}
	SF = m.Env.PyDict_SetItem(m, g, vV, dL)
	a = m.M
	vW = SF
g6:
	vX = 0
	if vX <= vW {
		goto g7
	}
	vY = 0
	j = 413
	i = z
	k = vY
	l = vY
	n = K
	o = vX
	p = g
	q = dL
	goto b
g5:
	SG = m.Env.PyObject_SetItem(m, g, vV, dL)
	a = m.M
	vW = SG
	goto g6
g7:
	vZ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vZ {
		goto dT
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = v0
	if v0 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dT:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		dc = 417
		dd = 0
		goto B
	}
	v1 = 0
	v2 = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[121])))
	SI = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[72])))
	SJ = m.Env.PyDict_SetItem(m, cl, SH, SI)
	a = m.M
	if SJ < v1 {
		k4 = v1
		goto ap
	}
	v3 = 0
	v4 = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[85])))
	SL = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[122])))
	SM = m.Env.PyDict_SetItem(m, cl, SK, SL)
	a = m.M
	if SM < v3 {
		k4 = v3
		goto ap
	}
	iA = 0
	gh = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[187])))
	SO = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[79])))
	SP = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	SQ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[188])))
	cm = Fn6322(m, gh+688272, iA, SN, iA, SO, SP, SQ)
	a = m.M
	if cm == iA {
		k4 = iA
		goto ap
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = cl
	gi = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gi + 1
	if gi == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gi
	if gi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aN:
	SS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ST = m.G9
	SU = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[125])))
	if SS != ST {
		goto g8
	}
	SV = m.Env.PyDict_SetItem(m, g, v5, cm)
	a = m.M
	v6 = SV
g9:
	v7 = 0
	if v7 <= v6 {
		goto ha
	}
	dl = 417
	dm = z
	dn = cm
	do = K
	dp = v7
	dq = g
	goto v
g8:
	SW = m.Env.PyObject_SetItem(m, g, v5, cm)
	a = m.M
	v6 = SW
	goto g9
ha:
	v8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < v8 {
		goto dU
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = v9
	if v9 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dU:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		dc = 450
		dd = 0
		goto B
	}
	wa = 0
	wb = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[81])))
	SY = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[82])))
	SZ = m.Env.PyDict_SetItem(m, bQ, SX, SY)
	a = m.M
	if SZ < wa {
		i3 = wa
		goto X
	}
	wc = 0
	wd = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[83])))
	S1 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[38])))
	S2 = m.Env.PyDict_SetItem(m, bQ, S0, S1)
	a = m.M
	if S2 < wc {
		i3 = wc
		goto X
	}
	we = 0
	wf = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[85])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[54])))
	S5 = m.Env.PyDict_SetItem(m, bQ, S3, S4)
	a = m.M
	if S5 < we {
		i3 = we
		goto X
	}
	iB = 0
	gj = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[189])))
	S7 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[79])))
	S8 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	S9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[190])))
	cn = Fn6322(m, gj+688288, iB, S6, iB, S7, S8, S9)
	a = m.M
	if cn == iB {
		i3 = iB
		goto X
	}
	Ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = bQ
	gk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gk {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk + 1
	if gk == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk
	if gk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aO:
	Tb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Tc = m.G9
	Td = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[128])))
	if Tb != Tc {
		goto hb
	}
	Te = m.Env.PyDict_SetItem(m, g, wg, cn)
	a = m.M
	wh = Te
hc:
	wi = 0
	if wi <= wh {
		goto hd
	}
	wj = 0
	j = 450
	i = z
	k = wj
	l = wj
	n = K
	o = wi
	p = g
	q = cn
	goto b
hb:
	Tf = m.Env.PyObject_SetItem(m, g, wg, cn)
	a = m.M
	wh = Tf
	goto hc
hd:
	wk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < wk {
		goto dV
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = wl
	if wl != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dV:
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		dc = 477
		dd = 0
		goto B
	}
	wm = 0
	wn = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[121])))
	Th = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[72])))
	Ti = m.Env.PyDict_SetItem(m, bg, Tg, Th)
	a = m.M
	if Ti < wm {
		hs = wm
		goto N
	}
	wo = 0
	wp = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[129])))
	Tk = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[71])))
	Tl = m.Env.PyDict_SetItem(m, bg, Tj, Tk)
	a = m.M
	if Tl < wo {
		hs = wo
		goto N
	}
	wq = 0
	wr = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[130])))
	Tn = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[74])))
	To = m.Env.PyDict_SetItem(m, bg, Tm, Tn)
	a = m.M
	if To < wq {
		hs = wq
		goto N
	}
	ws = 0
	wt = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[85])))
	Tq = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[86])))
	Tr = m.Env.PyDict_SetItem(m, bg, Tp, Tq)
	a = m.M
	if Tr < ws {
		hs = ws
		goto N
	}
	kc = 0
	gl = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[191])))
	Tt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[79])))
	Tu = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	Tv = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[192])))
	co = Fn6322(m, gl+688304, 8, Ts, kc, Tt, Tu, Tv)
	a = m.M
	if co == kc {
		hs = kc
		goto N
	}
	Tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bg
	gm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm + 1
	if gm == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aP:
	Tx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ty = m.G9
	Tz = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[133])))
	if Tx != Ty {
		goto he
	}
	TA = m.Env.PyDict_SetItem(m, g, wu, co)
	a = m.M
	wv = TA
hf:
	ww = 0
	if ww <= wv {
		goto hg
	}
	dl = 477
	dm = z
	dn = co
	do = K
	dp = ww
	dq = g
	goto v
he:
	TB = m.Env.PyObject_SetItem(m, g, wu, co)
	a = m.M
	wv = TB
	goto hf
hg:
	wx = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < wx {
		goto dW
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = wy
	if wy != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dW:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		dc = 480
		dd = 0
		goto B
	}
	wz = 0
	wA = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[155])))
	TD = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[38])))
	TE = m.Env.PyDict_SetItem(m, cp, TC, TD)
	a = m.M
	if TE < wz {
		k3 = wz
		goto aq
	}
	wB = 0
	wC = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[85])))
	TG = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[144])))
	TH = m.Env.PyDict_SetItem(m, cp, TF, TG)
	a = m.M
	if TH < wB {
		k3 = wB
		goto aq
	}
	iC = 0
	gn = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[193])))
	TJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[79])))
	TK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	TL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[194])))
	cq = Fn6322(m, gn+688320, iC, TI, iC, TJ, TK, TL)
	a = m.M
	if cq == iC {
		k3 = iC
		goto aq
	}
	TM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = cp
	gp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gp + 1
	if gp == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gp
	if gp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aQ:
	TN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	TO = m.G9
	TP = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[158])))
	if TN != TO {
		goto hh
	}
	TQ = m.Env.PyDict_SetItem(m, g, wD, cq)
	a = m.M
	wE = TQ
hi:
	wF = 0
	if wF <= wE {
		goto hj
	}
	wG = 0
	j = 480
	i = z
	k = wG
	l = wG
	n = K
	o = wF
	p = g
	q = cq
	goto b
hh:
	TR = m.Env.PyObject_SetItem(m, g, wD, cq)
	a = m.M
	wE = TR
	goto hi
hj:
	wH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < wH {
		goto dX
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = wI
	if wI != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dX:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		dc = 483
		dd = 0
		goto B
	}
	wJ = 0
	wK = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[85])))
	TT = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[82])))
	TU = m.Env.PyDict_SetItem(m, db, TS, TT)
	a = m.M
	if TU < wJ {
		Dp = wJ
		goto cK
	}
	iD = 0
	gq = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[195])))
	TW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[79])))
	TX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	TY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[196])))
	cr = Fn6322(m, gq+688336, iD, TV, iD, TW, TX, TY)
	a = m.M
	if cr == iD {
		Dp = iD
		goto cK
	}
	TZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+76)) = db
	gr = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gr {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gr + 1
	if gr == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gr
	if gr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aR:
	T1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T2 = m.G9
	T3 = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[161])))
	if T1 != T2 {
		goto hk
	}
	T4 = m.Env.PyDict_SetItem(m, g, wL, cr)
	a = m.M
	wM = T4
hl:
	wN = 0
	if wN <= wM {
		goto hm
	}
	dl = 483
	dm = z
	dn = cr
	do = K
	dp = wN
	dq = g
	goto v
hk:
	T5 = m.Env.PyObject_SetItem(m, g, wL, cr)
	a = m.M
	wM = T5
	goto hl
hm:
	wO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < wO {
		goto dY
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = wP
	if wP != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dY:
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[175])))
	dM = Fn6323(m, K, T7, z, g)
	a = m.M
	if dM != 0 {
		goto gX
	}
	dc = gd
	dd = 0
	goto B
gY:
	wS = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < wS {
		goto dZ
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = wT
	if wT != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dZ:
	wU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < wU {
		goto d0
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = wV
	if wV != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d0:
	wW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < wW {
		goto d1
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = wX
	if wX != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d1:
	wY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < wY {
		goto d2
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = wZ
	if wZ != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d2:
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[120])))
	fa = Fn6325(m, Ud)
	a = m.M
	if fa == 0 {
		d = 1
		e = 489
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fa
	w0 = 0
	w1 = 489
	aj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aj == 0 {
		kd = 0
		hH = w1
		hI = fa
		hJ = w0
		hK = kd
		hL = kd
		hM = kd
		goto W
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < w2 {
		goto d3
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = w3
	if w3 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
d3:
	w4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < w4 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = w4 + 1
hn:
	L = Fn6319(m, aj)
	a = m.M
	if L == 0 {
		iE = 0
		j = w1
		i = aj
		k = w0
		l = iE
		n = aj
		o = iE
		p = iE
		q = iE
		goto b
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < w5 {
		goto d4
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = w6
	if w6 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
d4:
	P = Fn6320(m, L)
	a = m.M
	if P == 0 {
		DD = 489
		DE = aj
		DF = L
		DG = 0
		goto cH
	}
	w7 = 0
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[197])))
	Ue = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[79])))
	r = Fn6321(m, P, L, w9, w9, Ue, w7)
	a = m.M
	if r == 0 {
		Dt = 489
		Du = P
		Dv = w7
		Dw = aj
		Dx = L
		goto cJ
	}
	if L == aj {
		goto ho
	}
	xa = 0
	Uf = m.G1
	Ug = m.Env.PyDict_SetItemString(m, r, Uf+71720, aj)
	a = m.M
	if !(xa <= Ug) {
		ht = 489
		hu = P
		hv = xa
		hw = r
		hx = aj
		hy = L
		goto M
	}
ho:
	xb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xb {
		goto d5
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xc
	if xc != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
d5:
	ke = 490
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		dZ = ke
		goto C
	}
	xd = 0
	xe = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[198])))
	Ui = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[82])))
	Uj = m.Env.PyDict_SetItem(m, bh, Uh, Ui)
	a = m.M
	if Uj < xd {
		hr = xd
		goto O
	}
	xf = 0
	xg = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[176])))
	Ul = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[69])))
	Um = m.Env.PyDict_SetItem(m, bh, Uk, Ul)
	a = m.M
	if Um < xf {
		hr = xf
		goto O
	}
	xh = 0
	xi = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[81])))
	Uo = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[143])))
	Up = m.Env.PyDict_SetItem(m, bh, Un, Uo)
	a = m.M
	if Up < xh {
		hr = xh
		goto O
	}
	xj = 0
	xk = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[85])))
	Ur = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[86])))
	Us = m.Env.PyDict_SetItem(m, bh, Uq, Ur)
	a = m.M
	if Us < xj {
		hr = xj
		goto O
	}
	iF = 0
	gs = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[199])))
	Uu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[79])))
	Uv = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	Uw = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[200])))
	bR = Fn6322(m, gs+688352, iF, Ut, iF, Uu, Uv, Uw)
	a = m.M
	if bR == iF {
		hr = iF
		goto O
	}
	Ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	Uy = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = kf
	xl = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < xl {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = xl + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = bh
	gt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt + 1
	if gt == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	Uz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	UA = m.G9
	UB = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[89])))
	if Uz != UA {
		goto hq
	}
	UC = m.Env.PyDict_SetItem(m, r, xm, bR)
	a = m.M
	xn = UC
hr:
	xo = 0
	if xo <= xn {
		goto hs
	}
	A = ke
	B = P
	C = r
	D = xo
	E = L
	F = bR
	goto e
hq:
	UD = m.Env.PyObject_SetItem(m, r, xm, bR)
	a = m.M
	xn = UD
	goto hr
hs:
	xp = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xp {
		goto d6
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xq
	if xq != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d6:
	iG = 497
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		dZ = iG
		goto C
	}
	xr = 0
	xs = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[85])))
	UF = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[183])))
	UG = m.Env.PyDict_SetItem(m, de, UE, UF)
	a = m.M
	if UG < xr {
		Dk = xr
		goto dO
	}
	iH = 0
	gu = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[202])))
	UI = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[79])))
	UJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	UK = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[203])))
	dN = Fn6322(m, gu+688368, iH, UH, iH, UI, UJ, UK)
	a = m.M
	if dN == iH {
		Dk = iH
		goto dO
	}
	UL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = de
	gv = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gv {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gv + 1
	if gv == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gv
	if gv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aT:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kg
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	dO = Fn6326(m, UN, b+52, -2147483647, kg)
	a = m.M
	xt = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < xt {
		goto d7
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = xu
	if xu != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
d7:
	if dO == 0 {
		ax = iG
		ay = P
		az = r
		aA = kg
		aB = L
		aC = 0
		goto k
	}
	UO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	UP = m.G9
	UQ = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[178])))
	if UO != UP {
		goto ht
	}
	UR = m.Env.PyDict_SetItem(m, r, xv, dO)
	a = m.M
	xw = UR
hu:
	xx = 0
	if xx <= xw {
		goto hv
	}
	A = iG
	B = P
	C = r
	D = xx
	E = L
	F = dO
	goto e
ht:
	US = m.Env.PyObject_SetItem(m, r, xv, dO)
	a = m.M
	xw = US
	goto hu
hv:
	xy = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < xy {
		goto d8
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = xz
	if xz != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
d8:
	kh = 501
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		dZ = kh
		goto C
	}
	xA = 0
	xB = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[121])))
	UU = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[72])))
	UV = m.Env.PyDict_SetItem(m, cs, UT, UU)
	a = m.M
	if UV < xA {
		k2 = xA
		goto aL
	}
	xC = 0
	xD = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[85])))
	UX = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[122])))
	UY = m.Env.PyDict_SetItem(m, cs, UW, UX)
	a = m.M
	if UY < xC {
		k2 = xC
		goto aL
	}
	iI = 0
	gw = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[204])))
	U0 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[79])))
	U1 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[1])))
	U2 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[205])))
	ct = Fn6322(m, gw+688384, iI, UZ, iI, U0, U1, U2)
	a = m.M
	if ct == iI {
		k2 = iI
		goto aL
	}
	U3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = cs
	gx = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gx {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gx + 1
	if gx == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gx
	if gx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aU:
	U4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U5 = m.G9
	U6 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[125])))
	if U4 != U5 {
		goto hw
	}
	U7 = m.Env.PyDict_SetItem(m, r, xE, ct)
	a = m.M
	xF = U7
hx:
	if xF < 0 {
		i1 = kh
		i2 = ct
		goto Y
	}
	xG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < xG {
		goto d9
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = xH
	if xH != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
d9:
	fb = 520
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		dZ = fb
		goto C
	}
	xI = 0
	xJ = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[81])))
	Va = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[82])))
	Vb = m.Env.PyDict_SetItem(m, a4, U9, Va)
	a = m.M
	if Vb < xI {
		dW = fb
		dX = xI
		dY = a4
		goto D
	}
	xK = 0
	xL = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[83])))
	Vd = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[38])))
	Ve = m.Env.PyDict_SetItem(m, a4, Vc, Vd)
	a = m.M
	if Ve < xK {
		dW = fb
		dX = xK
		dY = a4
		goto D
	}
	xM = 0
	xN = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[85])))
	Vg = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[54])))
	Vh = m.Env.PyDict_SetItem(m, a4, Vf, Vg)
	a = m.M
	if Vh < xM {
		dW = fb
		dX = xM
		dY = a4
		goto D
	}
	iJ = 0
	gy = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[206])))
	Vj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[79])))
	Vk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	Vl = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[207])))
	cu = Fn6322(m, gy+688400, iJ, Vi, iJ, Vj, Vk, Vl)
	a = m.M
	if cu == iJ {
		dW = fb
		dX = iJ
		dY = a4
		goto D
	}
	Vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = a4
	gz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gz + 1
	if gz == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gz
	if gz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aV:
	Vn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Vo = m.G9
	Vp = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[128])))
	if Vn != Vo {
		goto hy
	}
	Vq = m.Env.PyDict_SetItem(m, r, xO, cu)
	a = m.M
	xP = Vq
hz:
	xQ = 0
	if xQ <= xP {
		goto hA
	}
	A = fb
	B = P
	C = r
	D = xQ
	E = L
	F = cu
	goto e
hw:
	U8 = m.Env.PyObject_SetItem(m, r, xE, ct)
	a = m.M
	xF = U8
	goto hx
D:
	dl = dW
	dm = P
	dn = r
	do = dX
	dp = dY
	dq = L
	goto v
hy:
	Vr = m.Env.PyObject_SetItem(m, r, xO, cu)
	a = m.M
	xP = Vr
	goto hz
hA:
	xR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < xR {
		goto ea
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = xS
	if xS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ea:
	ki = 543
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		dZ = ki
		goto C
	}
	xT = 0
	xU = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[121])))
	Vt = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[72])))
	Vu = m.Env.PyDict_SetItem(m, bi, Vs, Vt)
	a = m.M
	if Vu < xT {
		hq = xT
		goto P
	}
	xV = 0
	xW = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[129])))
	Vw = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[71])))
	Vx = m.Env.PyDict_SetItem(m, bi, Vv, Vw)
	a = m.M
	if Vx < xV {
		hq = xV
		goto P
	}
	xX = 0
	xY = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[130])))
	Vz = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[74])))
	VA = m.Env.PyDict_SetItem(m, bi, Vy, Vz)
	a = m.M
	if VA < xX {
		hq = xX
		goto P
	}
	xZ = 0
	x0 = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[85])))
	VC = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[86])))
	VD = m.Env.PyDict_SetItem(m, bi, VB, VC)
	a = m.M
	if VD < xZ {
		hq = xZ
		goto P
	}
	kj = 0
	gA = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[208])))
	VF = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[79])))
	VG = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	VH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[209])))
	cv = Fn6322(m, gA+688416, 8, VE, kj, VF, VG, VH)
	a = m.M
	if cv == kj {
		hq = kj
		goto P
	}
	VI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = bi
	gB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gB + 1
	if gB == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gB
	if gB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aW:
	VJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	VK = m.G9
	VL = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[133])))
	if VJ != VK {
		goto hB
	}
	VM = m.Env.PyDict_SetItem(m, r, x1, cv)
	a = m.M
	x2 = VM
hC:
	if x2 < 0 {
		i1 = ki
		i2 = cv
		goto Y
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < x3 {
		goto eb
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = x4
	if x4 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eb:
	gC = 546
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		dZ = gC
		goto C
	}
	x5 = 0
	x6 = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[155])))
	VP = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[38])))
	VQ = m.Env.PyDict_SetItem(m, bj, VO, VP)
	a = m.M
	if VQ < x5 {
		dW = gC
		dX = x5
		dY = bj
		goto D
	}
	x7 = 0
	x8 = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[85])))
	VS = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[144])))
	VT = m.Env.PyDict_SetItem(m, bj, VR, VS)
	a = m.M
	if VT < x7 {
		dW = gC
		dX = x7
		dY = bj
		goto D
	}
	iK = 0
	gD = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[210])))
	VV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[79])))
	VW = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[1])))
	VX = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[211])))
	cw = Fn6322(m, gD+688432, iK, VU, iK, VV, VW, VX)
	a = m.M
	if cw == iK {
		dW = gC
		dX = iK
		dY = bj
		goto D
	}
	VY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = bj
	gE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE + 1
	if gE == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE
	if gE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aX:
	VZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V0 = m.G9
	V1 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[158])))
	if VZ != V0 {
		goto hD
	}
	V2 = m.Env.PyDict_SetItem(m, r, x9, cw)
	a = m.M
	ya = V2
hE:
	yb = 0
	if yb <= ya {
		goto hF
	}
	A = gC
	B = P
	C = r
	D = yb
	E = L
	F = cw
	goto e
P:
	ax = ki
	ay = P
	az = r
	aA = hq
	aB = L
	aC = bi
	goto k
hB:
	VN = m.Env.PyObject_SetItem(m, r, x1, cv)
	a = m.M
	x2 = VN
	goto hC
hD:
	V3 = m.Env.PyObject_SetItem(m, r, x9, cw)
	a = m.M
	ya = V3
	goto hE
hF:
	yc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < yc {
		goto ec
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = yd
	if yd != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ec:
	kk = 549
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		dZ = kk
		goto C
	}
	ye = 0
	yf = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[85])))
	V5 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[82])))
	V6 = m.Env.PyDict_SetItem(m, df, V4, V5)
	a = m.M
	if V6 < ye {
		Di = ye
		goto ed
	}
	iL = 0
	gF = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[212])))
	V8 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[79])))
	V9 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
	Wa = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[213])))
	cx = Fn6322(m, gF+688448, iL, V7, iL, V8, V9, Wa)
	a = m.M
	if cx == iL {
		Di = iL
		goto ed
	}
	Wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = df
	gG = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gG {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gG + 1
	if gG == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gG
	if gG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aY:
	Wc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Wd = m.G9
	We = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[161])))
	if Wc != Wd {
		goto hG
	}
	Wf = m.Env.PyDict_SetItem(m, r, yg, cx)
	a = m.M
	yh = Wf
hH:
	if yh < 0 {
		i1 = kk
		i2 = cx
		goto Y
	}
	yi = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < yi {
		goto ee
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = yj
	if yj != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ee:
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[197])))
	dP = Fn6323(m, P, Wi, L, r)
	a = m.M
	if dP != 0 {
		goto hI
	}
	Dm = 489
	Dn = 0
	goto dN
ed:
	ax = kk
	ay = P
	az = r
	aA = Di
	aB = L
	aC = df
	goto k
hG:
	Wg = m.Env.PyObject_SetItem(m, r, yg, cx)
	a = m.M
	yh = Wg
	goto hH
hI:
	Wj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	yk = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[1])))
	Wl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[197])))
	Wm = m.Env.PyDict_SetItem(m, Wk, Wl, dP)
	a = m.M
	if !(0 <= Wm) {
		i1 = 489
		i2 = dP
		goto Y
	}
	yl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < yl {
		goto ef
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ym
	if ym != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ef:
	yn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < yn {
		goto eg
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = yo
	if yo != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
eg:
	yp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < yp {
		goto eh
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = yq
	if yq != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
eh:
	yr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < yr {
		goto ei
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ys
	if ys != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ei:
	yt = 555
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[39])))
	gH = Fn6325(m, Wo)
	a = m.M
	if gH == 0 {
		d = 1
		e = yt
		goto a
	}
	yu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yu
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wq
	fc = Fn6326(m, gH, b+52, -2147483647, yu)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < yv {
		goto ej
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = yw
	if yw != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
ej:
	if fc == 0 {
		d = 1
		e = yt
		goto a
	}
	iM = 0
	yx = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[1])))
	Ws = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[214])))
	Wt = m.Env.PyDict_SetItem(m, Wr, Ws, fc)
	a = m.M
	if !(iM <= Wt) {
		ds = 555
		dt = 0
		du = fc
		dv = iM
		goto G
	}
	yy = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < yy {
		goto ek
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = yz
	if yz != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ek:
	Wu = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[32])))
	dQ = Fn6325(m, Wv)
	a = m.M
	if dQ == 0 {
		d = 1
		e = 558
		goto a
	}
	yA = 558
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[214])))
	fd = Fn6325(m, Wx)
	a = m.M
	if fd == 0 {
		ds = yA
		dt = 0
		du = dQ
		dv = iM
		goto G
	}
	fe = Fn6327(m, dQ, fd)
	a = m.M
	if fe == 0 {
		ds = yA
		dt = fd
		du = dQ
		dv = iM
		goto G
	}
	yB = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < yB {
		goto el
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = yC
	if yC != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
el:
	yD = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < yD {
		goto em
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = yE
	if yE != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
em:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe
	kl = 0
	yF = 558
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == kl {
		Df = yF
		Dg = fe
		Dh = kl
		goto en
	}
	yG = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < yG {
		goto eo
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = yH
	if yH != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eo:
	yI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yI {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = yI + 1
hJ:
	Z = Fn6319(m, ak)
	a = m.M
	if Z != 0 {
		goto hK
	}
	iN = 0
	j = yF
	i = ak
	k = iN
	l = ak
	n = kl
	o = iN
	p = iN
	q = iN
	goto b
en:
	k1 = 0
	ax = Df
	ay = Dg
	az = k1
	aA = Dh
	aB = k1
	aC = k1
	goto k
hK:
	yJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yJ {
		goto ep
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yK
	if yK != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ep:
	ao = Fn6320(m, Z)
	a = m.M
	if ao == 0 {
		ds = 558
		dt = ak
		du = Z
		dv = 0
		goto G
	}
	yL = 0
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[215])))
	Wy = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[79])))
	N = Fn6321(m, ao, Z, yN, yN, Wy, yL)
	a = m.M
	if N == 0 {
		ax = 558
		ay = ao
		az = ak
		aA = yL
		aB = Z
		aC = 0
		goto k
	}
	if Z == ak {
		goto hL
	}
	yO = 0
	Wz = m.G1
	WA = m.Env.PyDict_SetItemString(m, N, Wz+71720, ak)
	a = m.M
	if !(yO <= WA) {
		dl = 558
		dm = ao
		dn = ak
		do = yO
		dp = N
		dq = Z
		goto v
	}
hL:
	yP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yP {
		goto eq
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yQ
	if yQ != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
eq:
	km = 559
	dg = m.Env.PyDict_New(m)
	a = m.M
	if dg == 0 {
		k0 = km
		goto aZ
	}
	yR = 0
	yS = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[216])))
	WC = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[217])))
	WD = m.Env.PyDict_SetItem(m, dg, WB, WC)
	a = m.M
	if WD < yR {
		Dc = yR
		goto er
	}
	iO = 0
	gI = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[218])))
	WF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[79])))
	WG = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[1])))
	WH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[219])))
	cy = Fn6322(m, gI+688464, iO, WE, iO, WF, WG, WH)
	a = m.M
	if cy == iO {
		Dc = iO
		goto er
	}
	WI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = dg
	gJ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gJ + 1
	if gJ == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gJ
	if gJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
a0:
	WJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	WK = m.G9
	WL = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[89])))
	if WJ != WK {
		goto hM
	}
	WM = m.Env.PyDict_SetItem(m, N, yT, cy)
	a = m.M
	yU = WM
hN:
	if 0 <= yU {
		goto hO
	}
	A = km
	B = ao
	C = 0
	D = N
	E = Z
	F = cy
	goto e
es:
	A = Dd
	B = ao
	C = 0
	D = N
	E = Z
	F = De
	goto e
aZ:
	Dd = k0
	De = 0
	goto es
er:
	dl = km
	dm = ao
	dn = dg
	do = Dc
	dp = N
	dq = Z
	goto v
hM:
	WN = m.Env.PyObject_SetItem(m, N, yT, cy)
	a = m.M
	yU = WN
	goto hN
hO:
	yV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < yV {
		goto et
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = yW
	if yW != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
et:
	kn = 562
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		k0 = kn
		goto aZ
	}
	yX = 0
	yY = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[85])))
	WP = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[214])))
	WQ = m.Env.PyDict_SetItem(m, dh, WO, WP)
	a = m.M
	if WQ < yX {
		Da = yX
		goto eu
	}
	ko = 0
	gK = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[220])))
	WS = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[79])))
	WT = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[1])))
	WU = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[221])))
	cz = Fn6322(m, gK+688480, 8, WR, ko, WS, WT, WU)
	a = m.M
	if cz == ko {
		Da = ko
		goto eu
	}
	WV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+76)) = dh
	gL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gL + 1
	if gL == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gL
	if gL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a1:
	WW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	WX = m.G9
	WY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[222])))
	if WW != WX {
		goto hP
	}
	WZ = m.Env.PyDict_SetItem(m, N, yZ, cz)
	a = m.M
	y0 = WZ
hQ:
	if 0 <= y0 {
		goto hR
	}
	A = kn
	B = ao
	C = cz
	D = N
	E = Z
	F = 0
	goto e
eu:
	Db = 0
	j = kn
	i = ao
	k = Db
	l = Db
	n = Da
	o = N
	p = Z
	q = dh
	goto b
hP:
	W0 = m.Env.PyObject_SetItem(m, N, yZ, cz)
	a = m.M
	y0 = W0
	goto hQ
hR:
	y1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < y1 {
		goto ev
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = y2
	if y2 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ev:
	kp = 565
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		k0 = kp
		goto aZ
	}
	y3 = 0
	y4 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[223])))
	W2 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[224])))
	W3 = m.Env.PyDict_SetItem(m, bk, W1, W2)
	a = m.M
	if W3 < y3 {
		hp = y3
		goto Q
	}
	y5 = 0
	y6 = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[225])))
	W5 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[226])))
	W6 = m.Env.PyDict_SetItem(m, bk, W4, W5)
	a = m.M
	if W6 < y5 {
		hp = y5
		goto Q
	}
	y7 = 0
	y8 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[23])))
	W8 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[227])))
	W9 = m.Env.PyDict_SetItem(m, bk, W7, W8)
	a = m.M
	if W9 < y7 {
		hp = y7
		goto Q
	}
	y9 = 0
	za = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[85])))
	Xb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[228])))
	Xc = m.Env.PyDict_SetItem(m, bk, Xa, Xb)
	a = m.M
	if Xc < y9 {
		hp = y9
		goto Q
	}
	kq = 0
	gM = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[229])))
	Xe = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[79])))
	Xf = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[1])))
	Xg = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[230])))
	cA = Fn6322(m, gM+688496, 8, Xd, kq, Xe, Xf, Xg)
	a = m.M
	if cA == kq {
		hp = kq
		goto Q
	}
	Xh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = bk
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gN + 1
	if gN == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gN
	if gN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	Xi = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Xj = m.G9
	Xk = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[231])))
	if Xi != Xj {
		goto hS
	}
	Xl = m.Env.PyDict_SetItem(m, N, zb, cA)
	a = m.M
	zc = Xl
hT:
	if 0 <= zc {
		goto hU
	}
	A = kp
	B = ao
	C = 0
	D = N
	E = Z
	F = cA
	goto e
Q:
	dl = kp
	dm = ao
	dn = bk
	do = hp
	dp = N
	dq = Z
	goto v
hS:
	Xm = m.Env.PyObject_SetItem(m, N, zb, cA)
	a = m.M
	zc = Xm
	goto hT
hU:
	zd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < zd {
		goto ew
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ze
	if ze != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ew:
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[215])))
	dR = Fn6323(m, ao, Xo, Z, N)
	a = m.M
	if dR == 0 {
		Dd = 558
		De = 0
		goto es
	}
	Xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	zf = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[1])))
	Xr = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[215])))
	Xs = m.Env.PyDict_SetItem(m, Xq, Xr, dR)
	a = m.M
	if !(0 <= Xs) {
		A = 558
		B = ao
		C = 0
		D = N
		E = Z
		F = dR
		goto e
	}
	zg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < zg {
		goto ex
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = zh
	if zh != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ex:
	zi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < zi {
		goto ey
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = zj
	if zj != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ey:
	zk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < zk {
		goto ez
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = zl
	if zl != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ez:
	zm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < zm {
		goto eA
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = zn
	if zn != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
eA:
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		d = 1
		e = 574
		goto a
	}
	zo = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[232])))
	Xu = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[233])))
	Xv = m.Env.PyDict_SetItem(m, cB, Xt, Xu)
	a = m.M
	if Xv < 0 {
		goto a3
	}
	zp = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[85])))
	Xx = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[234])))
	Xy = m.Env.PyDict_SetItem(m, cB, Xw, Xx)
	a = m.M
	if Xy < 0 {
		goto a3
	}
	gO = m.G1
	kr = 0
	Xz = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[235])))
	XA = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[79])))
	XB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[1])))
	XC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[236])))
	di = Fn6322(m, gO+688512, kr, Xz, kr, XA, XB, XC)
	a = m.M
	if di == kr {
		goto a3
	}
	XD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = cB
	gP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gP + 1
	if gP == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gP
	if gP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	zq = 0
	zr = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[1])))
	XF = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[235])))
	XG = m.Env.PyDict_SetItem(m, XE, XF, di)
	a = m.M
	if zq <= XG {
		goto hV
	}
	C6 = 574
	C7 = di
	C8 = zq
hW:
	bW = C6
	bX = C7
	bY = 0
	bZ = C8
	goto n
a3:
	C9 = 0
	ds = 574
	dt = C9
	du = cB
	dv = C9
	goto G
hV:
	zs = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < zs {
		goto eB
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = zt
	if zt != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
eB:
	ks = 0
	kt = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[4])))
	zu = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[237])))
	XI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[79])))
	w = Fn6321(m, ks, XH, zu, zu, XI, ks)
	a = m.M
	if w == 0 {
		d = 1
		e = 586
		goto a
	}
	ku = 587
	dj = m.Env.PyDict_New(m)
	a = m.M
	if dj == 0 {
		kv = 0
		hH = ku
		hI = w
		hJ = kv
		hK = kv
		hL = ks
		hM = kv
		goto W
	}
	zv = 0
	zw = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[238])))
	XK = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[239])))
	XL = m.Env.PyDict_SetItem(m, dj, XJ, XK)
	a = m.M
	if XL < zv {
		C4 = zv
		goto eC
	}
	iP = 0
	gQ = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[240])))
	XN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[79])))
	XO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[1])))
	XP = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[241])))
	cC = Fn6322(m, gQ+688528, iP, XM, iP, XN, XO, XP)
	a = m.M
	if cC == iP {
		C4 = iP
		goto eC
	}
	XQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = dj
	gR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gR + 1
	if gR == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gR
	if gR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a5:
	XR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	XS = m.G9
	XT = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[89])))
	if XR != XS {
		goto hX
	}
	XU = m.Env.PyDict_SetItem(m, w, zx, cC)
	a = m.M
	zy = XU
hY:
	if zy < 0 {
		H = ku
		I = w
		J = cC
		goto f
	}
	zz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < zz {
		goto eD
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = zA
	if zA != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
eD:
	iQ = 590
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		av = iQ
		aw = w
		goto j
	}
	zB = 0
	zC = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[85])))
	XX = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[86])))
	XY = m.Env.PyDict_SetItem(m, cD, XW, XX)
	a = m.M
	if XY < zB {
		kX = iQ
		kY = cD
		kZ = zB
		goto a6
	}
	kw = 0
	gS = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[242])))
	X0 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[79])))
	X1 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[1])))
	X2 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[243])))
	cE = Fn6322(m, gS+688544, 8, XZ, kw, X0, X1, X2)
	a = m.M
	if cE == kw {
		kX = iQ
		kY = cD
		kZ = kw
		goto a6
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = cD
	gT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gT + 1
	if gT == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a7:
	X4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X5 = m.G9
	X6 = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[222])))
	if X4 != X5 {
		goto hZ
	}
	X7 = m.Env.PyDict_SetItem(m, w, zD, cE)
	a = m.M
	zE = X7
h0:
	zF = 0
	if zF <= zE {
		goto h1
	}
	zG = 0
	A = iQ
	B = w
	C = zG
	D = zF
	E = cE
	F = zG
	goto e
eC:
	C5 = 0
	ax = ku
	ay = w
	az = C5
	aA = C4
	aB = dj
	aC = C5
	goto k
hX:
	XV = m.Env.PyObject_SetItem(m, w, zx, cC)
	a = m.M
	zy = XV
	goto hY
j:
	C6 = av
	C7 = aw
	C8 = 0
	goto hW
a6:
	C3 = 0
	A = kX
	B = w
	C = C3
	D = kY
	E = kZ
	F = C3
	goto e
hZ:
	X8 = m.Env.PyObject_SetItem(m, w, zD, cE)
	a = m.M
	zE = X8
	goto h0
h1:
	zH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zH {
		goto eE
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = zI
	if zI != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
eE:
	kx = 593
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		av = kx
		aw = w
		goto j
	}
	zJ = 0
	zK = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[244])))
	Ya = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[245])))
	Yb = m.Env.PyDict_SetItem(m, cF, X9, Ya)
	a = m.M
	if Yb < zJ {
		kW = zJ
		goto a8
	}
	zL = 0
	zM = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[85])))
	Yd = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[86])))
	Ye = m.Env.PyDict_SetItem(m, cF, Yc, Yd)
	a = m.M
	if Ye < zL {
		kW = zL
		goto a8
	}
	ky = 0
	gU = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[246])))
	Yg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[79])))
	Yh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	Yi = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[247])))
	cG = Fn6322(m, gU+688560, 8, Yf, ky, Yg, Yh, Yi)
	a = m.M
	if cG == ky {
		kW = ky
		goto a8
	}
	Yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = cF
	gV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gV + 1
	if gV == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gV
	if gV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a9:
	Yk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Yl = m.G9
	Ym = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[231])))
	if Yk != Yl {
		goto h2
	}
	Yn = m.Env.PyDict_SetItem(m, w, zN, cG)
	a = m.M
	zO = Yn
h3:
	if zO < 0 {
		H = kx
		I = w
		J = cG
		goto f
	}
	zP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < zP {
		goto eF
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = zQ
	if zQ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eF:
	ff = 596
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		av = ff
		aw = w
		goto j
	}
	zR = 0
	zS = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[248])))
	Yq = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[214])))
	Yr = m.Env.PyDict_SetItem(m, a5, Yp, Yq)
	a = m.M
	if Yr < zR {
		kX = ff
		kY = a5
		kZ = zR
		goto a6
	}
	zT = 0
	zU = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[176])))
	Yt = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[245])))
	Yu = m.Env.PyDict_SetItem(m, a5, Ys, Yt)
	a = m.M
	if Yu < zT {
		aa = ff
		ab = w
		ac = zT
		ad = a5
		goto h
	}
	zV = 0
	zW = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[85])))
	Yw = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[214])))
	Yx = m.Env.PyDict_SetItem(m, a5, Yv, Yw)
	a = m.M
	if Yx < zV {
		aa = ff
		ab = w
		ac = zV
		ad = a5
		goto h
	}
	iR = 0
	gW = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[249])))
	Yz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[79])))
	YA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[1])))
	YB = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[250])))
	cH = Fn6322(m, gW+688576, iR, Yy, iR, Yz, YA, YB)
	a = m.M
	if cH == iR {
		aa = ff
		ab = w
		ac = iR
		ad = a5
		goto h
	}
	YC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = a5
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX + 1
	if gX == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX
	if gX != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ba:
	YD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	YE = m.G9
	YF = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[136])))
	if YD != YE {
		goto h4
	}
	YG = m.Env.PyDict_SetItem(m, w, zX, cH)
	a = m.M
	zY = YG
h5:
	zZ = 0
	if zZ <= zY {
		goto h6
	}
	z0 = 0
	A = ff
	B = w
	C = z0
	D = zZ
	E = cH
	F = z0
	goto e
a8:
	C2 = 0
	ax = kx
	ay = w
	az = C2
	aA = kW
	aB = cF
	aC = C2
	goto k
h2:
	Yo = m.Env.PyObject_SetItem(m, w, zN, cG)
	a = m.M
	zO = Yo
	goto h3
h:
	i0 = 0
	j = aa
	i = ab
	k = i0
	l = i0
	n = ac
	o = ad
	p = i0
	q = i0
	goto b
h4:
	YH = m.Env.PyObject_SetItem(m, w, zX, cH)
	a = m.M
	zY = YH
	goto h5
h6:
	z1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < z1 {
		goto eG
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = z2
	if z2 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eG:
	z3 = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[4])))
	YJ = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[237])))
	z4 = 586
	YK = m.G8
	dS = Fn6323(m, YK, YJ, YI, w)
	a = m.M
	if dS == 0 {
		av = z4
		aw = w
		goto j
	}
	YL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	z5 = 0
	z6 = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[237])))
	YO = m.Env.PyDict_SetItem(m, YM, YN, dS)
	a = m.M
	if !(z5 <= YO) {
		z7 = 0
		A = z4
		B = w
		C = z7
		D = z5
		E = dS
		F = z7
		goto e
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < z8 {
		goto eH
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = z9
	if z9 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
eH:
	Aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Aa {
		goto eI
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Ab
	if Ab != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
eI:
	kz = 0
	kA = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[4])))
	Ac = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[239])))
	YQ = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[79])))
	c = Fn6321(m, kz, YP, Ac, Ac, YQ, kz)
	a = m.M
	if c == 0 {
		d = 1
		e = 600
		goto a
	}
	iS = 601
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		Df = iS
		Dg = c
		Dh = kz
		goto en
	}
	Ad = 0
	YR = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[140])))
	YT = m.G5
	YU = m.Env.PyDict_SetItem(m, bl, YS, YT)
	a = m.M
	if YU < Ad {
		kV = Ad
		goto bb
	}
	kB = 0
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[141])))
	YX = m.G5
	YY = m.Env.PyDict_SetItem(m, bl, YW, YX)
	a = m.M
	if YY < kB {
		kV = kB
		goto bb
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		kV = kB
		goto bb
	}
	Ae = 0
	Af = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[178])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[179])))
	Y1 = m.Env.PyDict_SetItem(m, as, YZ, Y0)
	a = m.M
	if Y1 < Ae {
		dk = Ae
		goto w
	}
	Ag = 0
	Ah = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[251])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[144])))
	Y4 = m.Env.PyDict_SetItem(m, as, Y2, Y3)
	a = m.M
	if Y4 < Ag {
		dk = Ag
		goto w
	}
	Ai = 0
	Aj = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[252])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[177])))
	Y7 = m.Env.PyDict_SetItem(m, as, Y5, Y6)
	a = m.M
	if Y7 < Ai {
		dk = Ai
		goto w
	}
	Ak = 0
	Al = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[253])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[254])))
	Za = m.Env.PyDict_SetItem(m, as, Y8, Y9)
	a = m.M
	if Za < Ak {
		dk = Ak
		goto w
	}
	Am = 0
	An = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[140])))
	Zc = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[145])))
	Zd = m.Env.PyDict_SetItem(m, as, Zb, Zc)
	a = m.M
	if Zd < Am {
		dk = Am
		goto w
	}
	Ao = 0
	Ap = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[141])))
	Zf = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[146])))
	Zg = m.Env.PyDict_SetItem(m, as, Ze, Zf)
	a = m.M
	if Zg < Ao {
		dk = Ao
		goto w
	}
	Aq = 0
	Ar = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[85])))
	Zi = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[86])))
	Zj = m.Env.PyDict_SetItem(m, as, Zh, Zi)
	a = m.M
	if Zj < Aq {
		dk = Aq
		goto w
	}
	iT = 0
	gY = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[255])))
	Zl = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[79])))
	Zm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[1])))
	Zn = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[256])))
	bm = Fn6322(m, gY+688592, iT, Zk, iT, Zl, Zm, Zn)
	a = m.M
	if bm == iT {
		dk = iT
		goto w
	}
	Zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	Zp = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(bm)+64)) = kC
	As = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < As {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = As + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(bm)+68)) = bl
	At = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < At {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = At + 1
h8:
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = as
	Au = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Au {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = Au + 1
h9:
	Av = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Av {
		goto eJ
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Aw
	if Aw != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
eJ:
	Ax = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Ax {
		goto eK
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Ay
	if Ay != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
eK:
	Zq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zr = m.G9
	Zs = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[89])))
	if Zq != Zr {
		goto ia
	}
	Zt = m.Env.PyDict_SetItem(m, c, Az, bm)
	a = m.M
	AA = Zt
ib:
	AB = 0
	if AB <= AA {
		goto ic
	}
	AC = 0
	A = iS
	B = c
	C = AC
	D = AB
	E = AC
	F = bm
	goto e
bb:
	C1 = 0
	ax = iS
	ay = c
	az = C1
	aA = kV
	aB = bl
	aC = C1
	goto k
w:
	kU = 0
	j = iS
	i = c
	k = kU
	l = kU
	n = dk
	o = as
	p = bl
	q = kU
	goto b
ia:
	Zu = m.Env.PyObject_SetItem(m, c, Az, bm)
	a = m.M
	AA = Zu
	goto ib
ic:
	AD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < AD {
		goto eL
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = AE
	if AE != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
eL:
	kD = 643
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		av = kD
		aw = c
		goto j
	}
	AF = 0
	AG = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[121])))
	Zw = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[72])))
	Zx = m.Env.PyDict_SetItem(m, bn, Zv, Zw)
	a = m.M
	if Zx < AF {
		ho = AF
		goto R
	}
	AH = 0
	AI = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[129])))
	Zz = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[71])))
	ZA = m.Env.PyDict_SetItem(m, bn, Zy, Zz)
	a = m.M
	if ZA < AH {
		ho = AH
		goto R
	}
	AJ = 0
	AK = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[130])))
	ZC = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[74])))
	ZD = m.Env.PyDict_SetItem(m, bn, ZB, ZC)
	a = m.M
	if ZD < AJ {
		ho = AJ
		goto R
	}
	AL = 0
	AM = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[85])))
	ZF = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[86])))
	ZG = m.Env.PyDict_SetItem(m, bn, ZE, ZF)
	a = m.M
	if ZG < AL {
		ho = AL
		goto R
	}
	kE = 0
	gZ = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[258])))
	ZI = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[79])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[1])))
	ZK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[259])))
	cI = Fn6322(m, gZ+688608, 8, ZH, kE, ZI, ZJ, ZK)
	a = m.M
	if cI == kE {
		ho = kE
		goto R
	}
	ZL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = bn
	g0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g0 + 1
	if g0 == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g0
	if g0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	ZM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ZN = m.G9
	ZO = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[260])))
	if ZM != ZN {
		goto id
	}
	ZP = m.Env.PyDict_SetItem(m, c, AN, cI)
	a = m.M
	AO = ZP
ie:
	if AO < 0 {
		H = kD
		I = c
		J = cI
		goto f
	}
	AP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AP {
		goto eM
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = AQ
	if AQ != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eM:
	fg = 658
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		av = fg
		aw = c
		goto j
	}
	AR = 0
	AS = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[81])))
	ZS = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[82])))
	ZT = m.Env.PyDict_SetItem(m, a6, ZR, ZS)
	a = m.M
	if ZT < AR {
		aa = fg
		ab = c
		ac = AR
		ad = a6
		goto h
	}
	AT = 0
	AU = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[83])))
	ZV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[38])))
	ZW = m.Env.PyDict_SetItem(m, a6, ZU, ZV)
	a = m.M
	if ZW < AT {
		aa = fg
		ab = c
		ac = AT
		ad = a6
		goto h
	}
	AV = 0
	AW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[85])))
	ZY = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[54])))
	ZZ = m.Env.PyDict_SetItem(m, a6, ZX, ZY)
	a = m.M
	if ZZ < AV {
		aa = fg
		ab = c
		ac = AV
		ad = a6
		goto h
	}
	iU = 0
	g1 = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[261])))
	Z1 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[79])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[262])))
	cJ = Fn6322(m, g1+688624, iU, Z0, iU, Z1, Z2, Z3)
	a = m.M
	if cJ == iU {
		aa = fg
		ab = c
		ac = iU
		ad = a6
		goto h
	}
	Z4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = a6
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g2 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = g2 + 1
	if g2 == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = g2
	if g2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	Z5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z6 = m.G9
	Z7 = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[128])))
	if Z5 != Z6 {
		goto ig
	}
	Z8 = m.Env.PyDict_SetItem(m, c, AX, cJ)
	a = m.M
	AY = Z8
ih:
	AZ = 0
	if AZ <= AY {
		goto ii
	}
	A0 = 0
	A = fg
	B = c
	C = A0
	D = AZ
	E = A0
	F = cJ
	goto e
R:
	C0 = 0
	ax = kD
	ay = c
	az = C0
	aA = ho
	aB = C0
	aC = bn
	goto k
id:
	ZQ = m.Env.PyObject_SetItem(m, c, AN, cI)
	a = m.M
	AO = ZQ
	goto ie
ig:
	Z9 = m.Env.PyObject_SetItem(m, c, AX, cJ)
	a = m.M
	AY = Z9
	goto ih
ii:
	A1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < A1 {
		goto eN
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A2
	if A2 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eN:
	kF = 666
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		av = kF
		aw = c
		goto j
	}
	A3 = 0
	A4 = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[121])))
	aab = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[72])))
	aac = m.Env.PyDict_SetItem(m, bo, aaa, aab)
	a = m.M
	if aac < A3 {
		hn = A3
		goto S
	}
	A5 = 0
	A6 = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[129])))
	aae = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[71])))
	aaf = m.Env.PyDict_SetItem(m, bo, aad, aae)
	a = m.M
	if aaf < A5 {
		hn = A5
		goto S
	}
	A7 = 0
	A8 = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[130])))
	aah = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[74])))
	aai = m.Env.PyDict_SetItem(m, bo, aag, aah)
	a = m.M
	if aai < A7 {
		hn = A7
		goto S
	}
	A9 = 0
	Ba = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[85])))
	aak = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[86])))
	aal = m.Env.PyDict_SetItem(m, bo, aaj, aak)
	a = m.M
	if aal < A9 {
		hn = A9
		goto S
	}
	kG = 0
	g3 = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[263])))
	aan = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[79])))
	aao = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[1])))
	aap = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[264])))
	cK = Fn6322(m, g3+688640, 8, aam, kG, aan, aao, aap)
	a = m.M
	if cK == kG {
		hn = kG
		goto S
	}
	aaq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = bo
	g4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4 + 1
	if g4 == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	aar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aas = m.G9
	aat = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[253])))
	if aar != aas {
		goto ij
	}
	aau = m.Env.PyDict_SetItem(m, c, Bb, cK)
	a = m.M
	Bc = aau
ik:
	if Bc < 0 {
		H = kF
		I = c
		J = cK
		goto f
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Bd {
		goto eO
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Be
	if Be != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eO:
	dT = 693
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		av = dT
		aw = c
		goto j
	}
	Bf = 0
	Bg = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[121])))
	aax = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[72])))
	aay = m.Env.PyDict_SetItem(m, at, aaw, aax)
	a = m.M
	if aay < Bf {
		aa = dT
		ab = c
		ac = Bf
		ad = at
		goto h
	}
	Bh = 0
	Bi = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[129])))
	aaA = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[71])))
	aaB = m.Env.PyDict_SetItem(m, at, aaz, aaA)
	a = m.M
	if aaB < Bh {
		aa = dT
		ab = c
		ac = Bh
		ad = at
		goto h
	}
	Bj = 0
	Bk = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[130])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[74])))
	aaE = m.Env.PyDict_SetItem(m, at, aaC, aaD)
	a = m.M
	if aaE < Bj {
		aa = dT
		ab = c
		ac = Bj
		ad = at
		goto h
	}
	Bl = 0
	Bm = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[85])))
	aaG = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[86])))
	aaH = m.Env.PyDict_SetItem(m, at, aaF, aaG)
	a = m.M
	if aaH < Bl {
		aa = dT
		ab = c
		ac = Bl
		ad = at
		goto h
	}
	kH = 0
	g5 = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[265])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[79])))
	aaK = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[1])))
	aaL = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[266])))
	cL = Fn6322(m, g5+688656, 8, aaI, kH, aaJ, aaK, aaL)
	a = m.M
	if cL == kH {
		aa = dT
		ab = c
		ac = kH
		ad = at
		goto h
	}
	aaM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = at
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g6 + 1
	if g6 == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bf:
	aaN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaO = m.G9
	aaP = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[136])))
	if aaN != aaO {
		goto il
	}
	aaQ = m.Env.PyDict_SetItem(m, c, Bn, cL)
	a = m.M
	Bo = aaQ
im:
	Bp = 0
	if Bp <= Bo {
		goto in
	}
	Bq = 0
	A = dT
	B = c
	C = Bq
	D = Bp
	E = Bq
	F = cL
	goto e
S:
	CZ = 0
	ax = kF
	ay = c
	az = CZ
	aA = hn
	aB = CZ
	aC = bo
	goto k
ij:
	aav = m.Env.PyObject_SetItem(m, c, Bb, cK)
	a = m.M
	Bc = aav
	goto ik
il:
	aaR = m.Env.PyObject_SetItem(m, c, Bn, cL)
	a = m.M
	Bo = aaR
	goto im
in:
	Br = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < Br {
		goto eP
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = Bs
	if Bs != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
eP:
	kI = 699
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		av = kI
		aw = c
		goto j
	}
	Bt = 0
	Bu = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[121])))
	aaT = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[72])))
	aaU = m.Env.PyDict_SetItem(m, bp, aaS, aaT)
	a = m.M
	if aaU < Bt {
		hm = Bt
		goto T
	}
	Bv = 0
	Bw = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[129])))
	aaW = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[71])))
	aaX = m.Env.PyDict_SetItem(m, bp, aaV, aaW)
	a = m.M
	if aaX < Bv {
		hm = Bv
		goto T
	}
	Bx = 0
	By = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[130])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[74])))
	aa0 = m.Env.PyDict_SetItem(m, bp, aaY, aaZ)
	a = m.M
	if aa0 < Bx {
		hm = Bx
		goto T
	}
	Bz = 0
	BA = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[85])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[86])))
	aa3 = m.Env.PyDict_SetItem(m, bp, aa1, aa2)
	a = m.M
	if aa3 < Bz {
		hm = Bz
		goto T
	}
	kJ = 0
	g7 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[267])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[79])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[268])))
	cM = Fn6322(m, g7+688672, 8, aa4, kJ, aa5, aa6, aa7)
	a = m.M
	if cM == kJ {
		hm = kJ
		goto T
	}
	aa8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = bp
	g8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8 + 1
	if g8 == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bg:
	aa9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aba = m.G9
	abb = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[176])))
	if aa9 != aba {
		goto io
	}
	abc = m.Env.PyDict_SetItem(m, c, BB, cM)
	a = m.M
	BC = abc
ip:
	if BC < 0 {
		H = kI
		I = c
		J = cM
		goto f
	}
	BD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < BD {
		goto eQ
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = BE
	if BE != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
eQ:
	g9 = 751
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		av = g9
		aw = c
		goto j
	}
	BF = 0
	BG = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[155])))
	abf = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[38])))
	abg = m.Env.PyDict_SetItem(m, bq, abe, abf)
	a = m.M
	if abg < BF {
		aa = g9
		ab = c
		ac = BF
		ad = bq
		goto h
	}
	BH = 0
	BI = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[85])))
	abi = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[144])))
	abj = m.Env.PyDict_SetItem(m, bq, abh, abi)
	a = m.M
	if abj < BH {
		aa = g9
		ab = c
		ac = BH
		ad = bq
		goto h
	}
	iV = 0
	ha = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[269])))
	abl = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[79])))
	abm = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[1])))
	abn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[270])))
	cN = Fn6322(m, ha+688688, iV, abk, iV, abl, abm, abn)
	a = m.M
	if cN == iV {
		aa = g9
		ab = c
		ac = iV
		ad = bq
		goto h
	}
	abo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = bq
	hb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hb {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb + 1
	if hb == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bh:
	abp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abq = m.G9
	abr = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[158])))
	if abp != abq {
		goto iq
	}
	abs = m.Env.PyDict_SetItem(m, c, BJ, cN)
	a = m.M
	BK = abs
ir:
	BL = 0
	if BL <= BK {
		goto is
	}
	BM = 0
	A = g9
	B = c
	C = BM
	D = BL
	E = BM
	F = cN
	goto e
T:
	CY = 0
	ax = kI
	ay = c
	az = CY
	aA = hm
	aB = CY
	aC = bp
	goto k
io:
	abd = m.Env.PyObject_SetItem(m, c, BB, cM)
	a = m.M
	BC = abd
	goto ip
iq:
	abt = m.Env.PyObject_SetItem(m, c, BJ, cN)
	a = m.M
	BK = abt
	goto ir
is:
	BN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < BN {
		goto eR
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = BO
	if BO != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
eR:
	kK = 754
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		av = kK
		aw = c
		goto j
	}
	BP = 0
	BQ = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[105])))
	abv = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[82])))
	abw = m.Env.PyDict_SetItem(m, br, abu, abv)
	a = m.M
	if abw < BP {
		hl = BP
		goto U
	}
	BR = 0
	BS = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[176])))
	aby = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[69])))
	abz = m.Env.PyDict_SetItem(m, br, abx, aby)
	a = m.M
	if abz < BR {
		hl = BR
		goto U
	}
	BT = 0
	BU = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[81])))
	abB = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[143])))
	abC = m.Env.PyDict_SetItem(m, br, abA, abB)
	a = m.M
	if abC < BT {
		hl = BT
		goto U
	}
	BV = 0
	BW = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[85])))
	abE = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[86])))
	abF = m.Env.PyDict_SetItem(m, br, abD, abE)
	a = m.M
	if abF < BV {
		hl = BV
		goto U
	}
	iW = 0
	hc = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[271])))
	abH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[79])))
	abI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[1])))
	abJ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[272])))
	bS = Fn6322(m, hc+688704, iW, abG, iW, abH, abI, abJ)
	a = m.M
	if bS == iW {
		hl = iW
		goto U
	}
	abK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	abL = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(abL)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(bS)+64)) = kL
	BX = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < BX {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = BX + 1
it:
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = br
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hd + 1
	if hd == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bi:
	abM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abN = m.G9
	abO = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(abO)+uint32(_consts[273])))
	if abM != abN {
		goto iu
	}
	abP = m.Env.PyDict_SetItem(m, c, BY, bS)
	a = m.M
	BZ = abP
iv:
	if BZ < 0 {
		H = kK
		I = c
		J = bS
		goto f
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < B0 {
		goto eS
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = B1
	if B1 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
eS:
	fh = 758
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		av = fh
		aw = c
		goto j
	}
	B2 = 0
	B3 = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[198])))
	abS = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[82])))
	abT = m.Env.PyDict_SetItem(m, aK, abR, abS)
	a = m.M
	if abT < B2 {
		aa = fh
		ab = c
		ac = B2
		ad = aK
		goto h
	}
	B4 = 0
	B5 = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[176])))
	abV = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[69])))
	abW = m.Env.PyDict_SetItem(m, aK, abU, abV)
	a = m.M
	if abW < B4 {
		aa = fh
		ab = c
		ac = B4
		ad = aK
		goto h
	}
	B6 = 0
	B7 = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[81])))
	abY = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[143])))
	abZ = m.Env.PyDict_SetItem(m, aK, abX, abY)
	a = m.M
	if abZ < B6 {
		aa = fh
		ab = c
		ac = B6
		ad = aK
		goto h
	}
	B8 = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[85])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[86])))
	ab2 = m.Env.PyDict_SetItem(m, aK, ab0, ab1)
	a = m.M
	if ab2 < 0 {
		goto eT
	}
	he = m.G1
	kM = 0
	ab3 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[274])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[79])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[1])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[275])))
	bT = Fn6322(m, he+688720, kM, ab3, kM, ab4, ab5, ab6)
	a = m.M
	if bT == kM {
		goto eT
	}
	ab7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	ab8 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(bT)+64)) = kN
	B9 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < B9 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = B9 + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = aK
	hf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hf + 1
	if hf == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hf
	if hf != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bj:
	ab9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aca = m.G9
	acb = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[198])))
	if ab9 != aca {
		goto ix
	}
	acc = m.Env.PyDict_SetItem(m, c, Ca, bT)
	a = m.M
	Cb = acc
iy:
	Cc = 0
	if Cc <= Cb {
		goto iz
	}
	Cd = 0
	A = fh
	B = c
	C = Cd
	D = Cc
	E = Cd
	F = bT
	goto e
U:
	CX = 0
	ax = kK
	ay = c
	az = CX
	aA = hl
	aB = CX
	aC = br
	goto k
iu:
	abQ = m.Env.PyObject_SetItem(m, c, BY, bS)
	a = m.M
	BZ = abQ
	goto iv
eT:
	kT = 0
	A = fh
	B = c
	C = kT
	D = aK
	E = kT
	F = kT
	goto e
ix:
	acd = m.Env.PyObject_SetItem(m, c, Ca, bT)
	a = m.M
	Cb = acd
	goto iy
iz:
	Ce = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Ce {
		goto eU
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Cf
	if Cf != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
eU:
	iX = 762
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		av = iX
		aw = c
		goto j
	}
	Cg = 0
	Ch = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[105])))
	acf = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[82])))
	acg = m.Env.PyDict_SetItem(m, aL, ace, acf)
	a = m.M
	if acg < Cg {
		iZ = Cg
		goto Z
	}
	Ci = 0
	Cj = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[101])))
	aci = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[95])))
	acj = m.Env.PyDict_SetItem(m, aL, ach, aci)
	a = m.M
	if acj < Ci {
		iZ = Ci
		goto Z
	}
	Ck = 0
	Cl = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[138])))
	acl = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[142])))
	acm = m.Env.PyDict_SetItem(m, aL, ack, acl)
	a = m.M
	if acm < Ck {
		iZ = Ck
		goto Z
	}
	Cm = 0
	Cn = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[81])))
	aco = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[143])))
	acp = m.Env.PyDict_SetItem(m, aL, acn, aco)
	a = m.M
	if acp < Cm {
		iZ = Cm
		goto Z
	}
	Co = 0
	Cp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[139])))
	acr = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[144])))
	acs = m.Env.PyDict_SetItem(m, aL, acq, acr)
	a = m.M
	if acs < Co {
		kS = Co
		goto bk
	}
	Cq = 0
	Cr = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[85])))
	acu = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[86])))
	acv = m.Env.PyDict_SetItem(m, aL, act, acu)
	a = m.M
	if acv < Cq {
		kS = Cq
		goto bk
	}
	iY = 0
	hg = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[276])))
	acx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[79])))
	acy = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	acz = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[277])))
	bU = Fn6322(m, hg+688736, iY, acw, iY, acx, acy, acz)
	a = m.M
	if bU == iY {
		kS = iY
		goto bk
	}
	acA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	acB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(bU)+64)) = kO
	Cs = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < Cs {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = Cs + 1
iA:
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aL
	hh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hh + 1
	if hh == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hh
	if hh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bl:
	acC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acD = m.G9
	acE = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[279])))
	if acC != acD {
		goto iB
	}
	acF = m.Env.PyDict_SetItem(m, c, Ct, bU)
	a = m.M
	Cu = acF
iC:
	if 0 <= Cu {
		goto iD
	}
	hi = 0
	j = iX
	i = c
	k = hi
	l = hi
	n = hi
	o = bU
	p = hi
	q = hi
	goto b
Z:
	CW = 0
	A = iX
	B = c
	C = CW
	D = iZ
	E = CW
	F = aL
	goto e
bk:
	CV = 0
	A = iX
	B = c
	C = CV
	D = kS
	E = CV
	F = aL
	goto e
iB:
	acG = m.Env.PyObject_SetItem(m, c, Ct, bU)
	a = m.M
	Cu = acG
	goto iC
iD:
	Cv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Cv {
		goto eV
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = Cw
	if Cw != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
eV:
	dU = 779
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		av = dU
		aw = c
		goto j
	}
	Cx = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[105])))
	acI = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[82])))
	acJ = m.Env.PyDict_SetItem(m, au, acH, acI)
	a = m.M
	if acJ < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	Cy = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[101])))
	acL = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[98])))
	acM = m.Env.PyDict_SetItem(m, au, acK, acL)
	a = m.M
	if acM < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	Cz = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[81])))
	acO = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[143])))
	acP = m.Env.PyDict_SetItem(m, au, acN, acO)
	a = m.M
	if acP < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	CA = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[85])))
	acR = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[86])))
	acS = m.Env.PyDict_SetItem(m, au, acQ, acR)
	a = m.M
	if acS < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	hj = m.G1
	kP = 0
	acT = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[280])))
	acU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[79])))
	acV = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[1])))
	acW = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[281])))
	bV = Fn6322(m, hj+688752, kP, acT, kP, acU, acV, acW)
	a = m.M
	if bV == kP {
		H = dU
		I = c
		J = au
		goto f
	}
	acX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	acY = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(bV)+64)) = kQ
	CB = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < CB {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = CB + 1
iE:
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = au
	hk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hk {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hk + 1
	if hk == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	acZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac0 = m.G9
	ac1 = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[282])))
	if acZ != ac0 {
		goto iF
	}
	ac2 = m.Env.PyDict_SetItem(m, c, CC, bV)
	a = m.M
	CD = ac2
iG:
	CE = 0
	if CE <= CD {
		goto iH
	}
	CF = 0
	A = dU
	B = c
	C = CF
	D = CE
	E = CF
	F = bV
	goto e
iF:
	ac3 = m.Env.PyObject_SetItem(m, c, CC, bV)
	a = m.M
	CD = ac3
	goto iG
iH:
	CG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < CG {
		goto eW
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = CH
	if CH != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
eW:
	CI = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[4])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[239])))
	CJ = 600
	ac6 = m.G8
	dV = Fn6323(m, ac6, ac5, ac4, c)
	a = m.M
	if dV == 0 {
		av = CJ
		aw = c
		goto j
	}
	ac7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	CK = 0
	CL = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[1])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[239])))
	ada = m.Env.PyDict_SetItem(m, ac8, ac9, dV)
	a = m.M
	if !(CK <= ada) {
		CM = 0
		A = CJ
		B = c
		C = CM
		D = CK
		E = CM
		F = dV
		goto e
	}
	CN = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < CN {
		goto eX
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = CO
	if CO != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
eX:
	CP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < CP {
		goto eY
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = CQ
	if CQ != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eY:
	fi = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		goto d
	}
	CR = 0
	CS = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[1])))
	adc = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[283])))
	add = m.Env.PyDict_SetItem(m, adb, adc, fi)
	a = m.M
	if !(CR <= add) {
		kR = 0
		hH = 1
		hI = fi
		hJ = kR
		hK = kR
		hL = CR
		hM = kR
		goto W
	}
	CT = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < CT {
		goto q
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = CU
	if CU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	goto q
e3:
	adl = m.Env.PyErr_Occurred(m)
	a = m.M
	if adl != 0 {
		goto q
	}
	adm = m.G1
	adn = m.G3
	ado = *(*int32)(unsafe.Add(a, uint32(adn)))
	m.Env.PyErr_SetString(m, ado, adm+39129)
	a = m.M
	goto q
e5:
	Ey = 0
	goto e6
}
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var eA, sV, b, ht, c9, hu, sW, hv, hw, bT, sX, sY, hx, hy, hz, hA int32
	var hB, hC, d, hD, hE, eB, hF, hG, sZ, hH, s0, s1, s2, s3, bU, eC int32
	var hI, hJ, s4, hK, s5, s6, s7, s8, s9, hL, ta, hM, tb, bV, hN, tc int32
	var hO, td, te, tf, tg, hP, th, hQ, ti, tj, tk, bW, eD, hR, hS, tl int32
	var hT, tm, tn, to, tp, tq, hU, tr, hV, ts, bX, hW, tt, hX, hY, bY int32
	var hZ, h0, bZ, tu, tv, tw, tx, b0, ty, da, a7, h1, h2, eE, h3, tz int32
	var tA, tB, h4, tC, h5, h6, h7, tD, h8, tE, tF, tG, tH, b1, eF, h9 int32
	var ia, tI, ib, tJ, tK, tL, tM, tN, ic, tO, id, tP, b2, ie, tQ, ig int32
	var b3, tR, tS, tT, tU, b4, tV, db, a8, ih, ii, tW, ij, eG, tX, ik int32
	var tY, tZ, K, il, t0, t1, t2, t3, im, in, io, ip, iq, b5, t4, t5 int32
	var t6, t7, b6, t8, dc, a9, ir, is, it, t9, eH, ua, b7, iu, iv, ub int32
	var uc, ud, iw, ax, ix, iy, iz, iA, ue, iB, uf, ug, uh, ui, b8, eI int32
	var iC, iD, uj, iE, uk, ul, um, un, uo, iF, up, iG, uq, b9, iH, ur int32
	var iI, iJ, iK, us, eJ, ut, ca, iL, iM, uu, uv, uw, iN, aa, ux, uy int32
	var eK, eL, iO, iP, iQ, iR, iS, cb, iT, uz, z, dd, iU, iV, eM, iW int32
	var iX, uA, iY, eN, uB, iZ, uC, uD, ag, uE, i0, uF, i1, uG, uH, i2 int32
	var i3, i4, uI, i5, eO, uJ, i6, uK, uL, ah, uM, i7, uN, i8, uO, uP int32
	var i9, ja, jb, jc, ba, jd, uQ, uR, je, jf, jg, jh, c, uS, ji, uT int32
	var uU, uV, uW, cc, eP, jj, jk, uX, jl, uY, uZ, u0, u1, u2, jm, u3 int32
	var jn, u4, cd, jo, u5, jp, ay, jq, u6, ce, jr, u7, js, u8, u9, jt int32
	var ju, jv, eQ, jw, jx, jy, jz, bb, va, jA, eR, vb, jB, vc, vd, L int32
	var jC, ve, vf, vg, vh, jD, jE, jF, jG, cf, vi, vj, vk, vl, cg, vm int32
	var de, bc, jH, jI, vn, jJ, eS, vo, jK, vp, vq, A, jL, jM, vr, vs int32
	var ch, eT, jN, jO, jP, vt, vu, vv, vw, vx, vy, vz, vA, jQ, jR, vB int32
	var bd, jS, jT, vC, jU, jV, eU, vD, jW, vE, vF, jX, jY, eV, jZ, j0 int32
	var j1, j2, vG, eW, vH, ci, j3, j4, vI, vJ, vK, j5, E, vL, j6, eX int32
	var vM, j7, vN, vO, ai, eY, df, j8, j9, ka, cj, vP, kb, vQ, kc, vR int32
	var vS, dg, be, vT, kd, eZ, vU, ke, vV, vW, az, bf, vX, kf, e0, vY int32
	var kg, vZ, v0, e1, e2, ck, v1, v2, v3, v4, cl, v5, v6, e3, e4, kh int32
	var ki, kj, kk, cm, bg, kl, km, v7, v8, kn, ko, kp, kq, e5, kr, ks int32
	var kt, ku, e6, kv, kw, kx, ky, kz, kA, e, N, O, P, dh, di, v9 int32
	var e7, aA, wa, kB, e8, kC, e9, kD, wb, fa, bh, bi, kE, kF, wc, fb int32
	var wd, cn, kG, kH, we, wf, wg, kI, bj, wh, wi, wj, kJ, kK, kL, kM int32
	var aB, dj, co, cp, kN, kO, kP, wk, fc, wl, cq, kQ, kR, wm, wn, wo int32
	var kS, B, wp, C, kT, kU, kV, wq, dk, fd, kW, kX, kY, kZ, k0, wr int32
	var ws, wt, wu, fe, k1, wv, cr, k2, ff, fg, fh, ww, wx, k3, k4, wy int32
	var wz, aj, R, k5, k6, k7, k8, fi, cs, wA, wB, ak, wC, wD, fj, ct int32
	var k9, la, fk, fl, lb, lc, aC, dl, dm, wE, wF, wG, cu, wH, ld, le int32
	var lf, bk, lg, lh, li, wI, fm, wJ, cv, lj, lk, wK, wL, wM, ll, fn int32
	var dn, wN, lm, wO, ln, wP, wQ, fo, fp, fq, lo, lp, lq, lr, wR, fr int32
	var wS, do, ls, lt, wT, wU, wV, lu, lv, fs, wW, wX, ft, cw, lw, lx int32
	var fu, fv, fw, ly, lz, dp, al, dq, wY, wZ, f, lA, lB, fx, lC, lD int32
	var bl, fy, lE, lF, lG, lH, lI, lJ, w0, fz, w1, cx, lK, lL, w2, w3 int32
	var w4, lM, ab, lN, lO, lP, lQ, w5, w6, w7, w8, dr, ds, lR, lS, lT int32
	var w9, fA, xa, cy, lU, lV, xb, xc, xd, lW, aD, lX, xe, lY, fB, lZ int32
	var l5, l6, l7, fC, xf, xg, cz, dt, xh, xi, fD, fE, l8, l9, fF, fG int32
	var fH, ma, mb, du, dv, xj, xk, xl, xm, cA, xn, mc, fI, md, me, mf int32
	var cB, mg, mh, mi, mj, xo, fJ, xp, cC, mk, ml, xq, xr, xs, mm, fK int32
	var mn, dw, mo, mp, mq, mr, xt, xu, xv, xw, aE, ms, mt, fL, mu, mv int32
	var fM, xx, xy, xz, k, dx, mw, mx, my, mz, S, mA, xA, fN, xB, cD int32
	var mB, mC, xC, xD, xE, mD, ac, mE, mF, mG, mH, xF, xG, xH, xI, F int32
	var mI, mJ, mK, xJ, xK, xL, xM, mL, mM, mN, mO, mP, mQ, mR, xN, xO int32
	var fO, fP, mS, fQ, mT, mU, xP, mV, xQ, cE, mW, xR, mX, xS, xT, dy int32
	var fR, mY, mZ, m0, fS, m1, m2, m3, m4, m5, xU, m6, xV, m7, xW, xX int32
	var am, dz, xY, xZ, fT, m8, m9, na, fU, nb, nc, x0, bm, x1, x2, x3 int32
	var nd, ne, x4, dA, nf, ng, nh, cF, dB, x5, x6, x7, x8, x9, ya, ni int32
	var nj, dC, fV, nk, nl, nm, yb, nn, yc, no, yd, ye, fW, dD, yf, yg int32
	var fX, yh, T, fY, np, nq, fZ, nr, ns, yi, yj, yk, yl, nt, nu, nv int32
	var nw, nx, cG, ym, yn, yo, yp, cH, yq, f0, cI, ny, nz, cJ, cK, yr int32
	var ys, bn, nA, nB, nC, yt, yu, bo, yv, nD, f1, nE, nF, nG, nH, yw int32
	var bp, yx, yy, yz, nI, nJ, yA, dE, nK, nL, nM, dF, nN, yB, nO, yC int32
	var yD, nP, yE, nQ, f2, yF, nR, yG, yH, n, nS, nT, yI, yJ, yK, yL int32
	var nU, nV, nW, nX, nY, dG, nZ, yM, f3, n0, yN, yO, n1, n2, n3, yP int32
	var n4, yQ, yR, yS, f4, n5, n6, n7, n8, Q, n9, yT, oa, yU, ob, yV int32
	var yW, dH, oc, od, oe, f5, of, og, aF, oh, f6, yX, yY, G, yZ, oi int32
	var y0, oj, y1, y2, aG, ok, y3, dI, y4, y5, y6, ol, ad, om, on, y7 int32
	var dJ, y8, y9, za, oo, an, f7, zb, zc, zd, op, ze, zf, oq, or, os int32
	var ot, ou, bq, ov, ow, ox, oy, zg, zh, f8, cL, oz, oA, f9, ga, oB int32
	var oC, aH, dK, dL, zi, zj, zk, oD, oE, oF, oG, oH, dM, gb, oI, oJ int32
	var zl, oK, zm, oL, zn, zo, aI, oM, oN, oO, zp, oP, cM, zq, zr, zs int32
	var cN, zt, zu, oQ, zv, oR, zw, zx, aJ, gc, zy, br, gd, oS, oT, oU int32
	var oV, zz, oW, zA, oX, zB, zC, aK, oY, oZ, o0, o1, o2, o3, o4, zD int32
	var o5, zE, o6, zF, zG, ao, ge, gf, zH, o7, zI, o8, zJ, zK, aL, o9 int32
	var pa, pb, pc, pd, pe, gg, zL, zM, dN, o, pf, zN, pg, zO, ph, zP int32
	var zQ, dO, gh, pi, zR, dP, gi, zS, zT, zU, pj, gj, pk, pl, gk, gl int32
	var pm, zV, zW, pn, zX, po, pp, gm, pq, pr, gn, gp, zY, zZ, ap, ps int32
	var z0, pt, z1, pu, z2, z3, D, pv, pw, px, py, pz, z4, z5, cO, z6 int32
	var z7, z8, pA, pB, pC, pD, pE, pF, gq, z9, aM, Aa, Ab, Ac, cP, pG int32
	var Ad, pH, Ae, Af, cQ, gr, pI, pJ, pK, pL, gs, pM, pN, gt, pO, pP int32
	var pQ, pR, pS, aq, Ag, pT, Ah, pU, Ai, dQ, gu, Aj, Ak, U, Al, pV int32
	var Am, pW, An, Ao, dR, Ap, dS, Aq, Ar, As, pX, ar, gv, pY, pZ, p0 int32
	var p1, At, Au, p2, Av, p3, p4, p5, p6, Aw, Ax, gw, cR, p7, p8, gx int32
	var gy, p9, qa, aN, dT, dU, Ay, Az, bs, AA, gz, qb, qc, qd, qe, dV int32
	var qf, qg, AB, aO, qh, AC, AD, bt, qi, qj, qk, ql, qm, as, AE, AF int32
	var AG, AH, qn, qo, qp, AI, qq, qr, AJ, qs, AK, qt, AL, qu, AM, AN int32
	var qv, AO, qw, gA, AP, qx, AQ, AR, dW, qy, qz, l, AS, AT, AU, qA int32
	var AV, qB, qC, qD, dX, AW, AX, qE, AY, qF, AZ, A0, ae, gB, bu, A1 int32
	var gC, A2, qG, A3, A4, A5, A6, gD, qH, qI, gE, A7, A8, A9, qJ, gF int32
	var qK, qL, Ba, gG, qM, bv, gH, qN, qO, Bb, qP, qQ, qR, Bc, gI, Bd int32
	var qS, Be, Bf, Bg, Bh, bw, qT, Bi, Bj, Bk, Bl, Bm, qU, qV, qW, dY int32
	var qX, bx, gJ, qY, qZ, at, Bn, Bo, q0, gK, gL, Bp, Bq, by, gM, Br int32
	var Bs, gN, cS, q1, q2, gO, gP, gQ, q3, q4, cT, dZ, d0, Bt, Bu, Bv int32
	var q5, q6, q7, gR, q8, q9, ra, aP, aQ, aR, bz, aS, cU, cV, cW, cX int32
	var rb, gS, gT, gU, rc, rd, re, rf, gV, gW, gX, gY, rg, d1, d2, d3 int32
	var rh, cY, cZ, ri, rj, d4, d5, d6, rk, rl, rm, gZ, g0, g1, g2, aT int32
	var aU, aV, aW, aX, rn, c0, c1, c2, ro, V, W, X, Y, Z, rp, rq int32
	var rr, rs, d7, d8, d9, ea, eb, g3, c3, c4, au, av, aw, bA, rt, ru int32
	var H, I, g4, g5, g6, bB, g7, rv, rw, rx, ry, rz, c5, p, q, r int32
	var J, s, t, u, v, w, x, y, ec, rA, rB, rC, rD, rE, ed, rF int32
	var rG, rH, rI, rJ, rK, rL, ee, rM, rN, rO, rP, rQ, rR, rS, rT, Bw int32
	var Bx, ef, rU, rV, rW, rX, rY, bC, eg, eh, By, Bz, ei, rZ, r0, r1 int32
	var r2, r3, r4, g8, c6, r5, ej, r6, r7, r8, r9, c7, sa, sb, sc, c8 int32
	var sd, se, sf, sg, sh, si, sj, sk, af, aY, aZ, sl, sm, g, h, i int32
	var j, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, sn, g9, ha int32
	var hb, hc, bP, hd, he, hf, bQ, hg, hh, hi, bR, ek, so, sp, sq, sr int32
	var ss, st, el, su, sv, sw, sx, em, sy, sz, sA, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var sB, sC, ey, a0, a1, ez, bS, a2, a3, a4, a5, a6, sD, sE, sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS int32
	var BA, BB, sT, sU int64
	var BC float64
	_, _ = sX, Bz
	eA = 0
	sV = m.G0
	b = sV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	ht = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[284])))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[285])))
	if hu < 1 {
		goto aD
	}
	sW = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if sW != 12 {
		goto aD
	}
	hv = m.G1
	hw = hu + -1
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[285]))) = hw
	bT = *(*int32)(unsafe.Add(a, uint32(hv+836212+hw<<2)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bT))) = 0
	sX = m.Env.PyObject_Init(m, bT, c9)
	a = m.M
	m.Env.PyObject_GC_Track(m, bT)
	a = m.M
	d = bT
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hD {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hD + 1
c7:
	hE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hE {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hE + 1
c8:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eB {
		hG = eB
		goto c9
	}
	hF = eB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hF
	hG = hF
c9:
	sZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[287])))
	if l2 == hH {
		eE = hG
		goto aE
	}
	s0 = m.G5
	if l2 == s0 {
		goto da
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s2 = m.G10
	if s1 != s2 {
		goto db
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s3 != 1 {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eC = bU & 32
	hI = int32(uint32(bU)>>2) & 7
	if hI == 1 {
		goto dc
	}
	if hI != 2 {
		goto dd
	}
	if eC == 0 {
		goto de
	}
	if bU&64 != 0 {
		goto df
	}
	hJ = 28
dg:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hJ))))
	bV = s4
t:
	if bV == 114 {
		goto aG
	}
aF:
	hP = 0
	th = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[288])))
	if l2 == hQ {
		bY = hP
		goto u
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tj = m.G10
	if ti != tj {
		goto dh
	}
	tk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tk != 1 {
		goto di
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eD = bW & 32
	hR = int32(uint32(bW)>>2) & 7
	if hR == 1 {
		goto dj
	}
	if hR != 2 {
		goto dk
	}
	if eD == 0 {
		goto dl
	}
	if bW&64 != 0 {
		goto dm
	}
	hS = 28
dn:
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hS))))
	bX = tl
v:
	if bX == 119 {
		bY = hP
		goto u
	}
di:
	bY = 1
u:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hZ {
		goto aH
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h0
	if h0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aH:
	if bY == 0 {
		goto w
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G38
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	b0 = Fn9476(m, tx, b+20, -2147483647)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, ty)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	da = 1735
	if b0 == bZ {
		N = bZ
		O = d
		P = da
		goto b
	}
	a7 = 0
	Fn9517(m, b0, a7, a7, a7)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		N = a7
		O = d
		P = da
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		N = a7
		O = d
		P = da
		goto b
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	g = a7
	h = d
	i = 0
	j = da
a:
	bD = 0
	bE = g
	bF = l3
	bG = bD
	bH = h
	bI = bD
	bJ = i
	bK = j
	bL = bD
	bM = bD
	bN = bD
	bO = bD
l:
	sn = 0
	g9 = bE
	ha = bF
	hb = bG
	hc = bH
	bP = bI
	hd = bJ
	he = bK
	hf = bL
	bQ = sn
	hg = bM
	hh = bN
	hi = bO
	bR = sn
aI:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ek == 0 {
		goto G
	}
	so = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < so {
		goto G
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sp
	if sp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
G:
	if bP == 0 {
		goto H
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sq {
		goto H
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = sr
	if sr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
H:
	if bQ == 0 {
		goto I
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ss {
		goto I
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = st
	if st != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
I:
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if el == 0 {
		goto J
	}
	su = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < su {
		goto J
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sv
	if sv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sw {
		goto K
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sx
	if sx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	em = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if em == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sy {
		goto L
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sz
	if sz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
L:
	sA = m.G1
	Fn9467(m, sA+35097, he, sA+2593)
	a = m.M
	hj = g9
	hk = 0
	hl = ha
	hm = hb
	hn = hc
	ho = hd
	hp = hf
	hq = hg
	hr = hh
	hs = hi
do:
	if hj == 0 {
		ey = hk
		a0 = hl
		a1 = hm
		ez = b
		bS = hn
		a2 = ho
		a3 = hp
		a4 = hq
		a5 = hr
		a6 = hs
		goto M
	}
	en = hj
	eo = hk
	ep = hl
	eq = hm
	er = b
	es = hn
	et = ho
	eu = hp
	ev = hq
	ew = hr
	ex = hs
dp:
	sB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sB {
		ey = eo
		a0 = ep
		a1 = eq
		ez = er
		bS = es
		a2 = et
		a3 = eu
		a4 = ev
		a5 = ew
		a6 = ex
		goto M
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sC
	if sC != 0 {
		ey = eo
		a0 = ep
		a1 = eq
		ez = er
		bS = es
		a2 = et
		a3 = eu
		a4 = ev
		a5 = ew
		a6 = ex
		goto M
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	ey = eo
	a0 = ep
	a1 = eq
	ez = er
	bS = es
	a2 = et
	a3 = eu
	a4 = ev
	a5 = ew
	a6 = ex
M:
	if a2 == 0 {
		goto N
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sD {
		goto N
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sE
	if sE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	if a1 == 0 {
		goto O
	}
	sF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < sF {
		goto O
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sG
	if sG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	if a3 == 0 {
		goto P
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < sH {
		goto P
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = sI
	if sI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	if a4 == 0 {
		goto Q
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < sJ {
		goto Q
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = sK
	if sK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	if a5 == 0 {
		goto R
	}
	sL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < sL {
		goto R
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sM
	if sM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
R:
	if a6 == 0 {
		goto S
	}
	sN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sN {
		goto S
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sO
	if sO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
S:
	if a0 == 0 {
		goto T
	}
	sP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sP {
		goto T
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sQ
	if sQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	sR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sR {
		goto aJ
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sS
	if sS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aJ:
	m.G0 = ez + 64
	return ey
g:
	sl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < sl {
		goto aK
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = sm
	if sm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	g = aZ
	h = d
	i = 0
	j = aY
	goto a
aL:
	g = sk
	h = d
	i = 0
	j = 1736
	goto a
aM:
	g = il
	h = d
	i = 0
	j = 1743
	goto a
aN:
	g = c
	h = d
	i = 0
	j = 1764
	goto a
aO:
	g9 = c
	ha = l3
	hb = sd
	hc = d
	bP = E
	hd = se
	he = 1765
	hf = sf
	bQ = ai
	hg = sg
	hh = sh
	hi = si
	bR = sj
	goto aI
aP:
	c8 = 0
	sd = c8
	se = sc
	sf = c8
	sg = c8
	sh = c8
	si = c8
	sj = az
	goto aO
dq:
	dh = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	di = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v9 = *(*int32)(unsafe.Add(a, uint32(di)+92))
	e7 = v9
dr:
	aA = *(*int32)(unsafe.Add(a, uint32(e7)))
	if aA == 0 {
		goto ds
	}
	wa = m.G5
	if aA != wa {
		goto dt
	}
ds:
	kB = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if kB != 0 {
		e7 = kB
		goto dr
	}
	e8 = 0
	fa = e8
	bh = e8
	bi = e8
du:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kE {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kE + 1
dv:
	kF = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[290])))
	fb = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[291])))
	wd = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, wc, fb, wd)
	a = m.M
	if cn == 0 {
		goto dw
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kG {
		bj = cn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = kG + 1
	bj = cn
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	wj = m.Env.PyObject_VectorcallMethod(m, wi, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wj
	kJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kJ {
		goto aR
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kK
	if kK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	kL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kL {
		goto aS
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kM
	if kM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB != 0 {
		goto dx
	}
	dj = 0
	rv = dj
	rw = 1768
	rx = dj
	ry = dj
	rz = dj
dy:
	c5 = 0
	p = l3
	q = c5
	r = rv
	J = rw
	s = c5
	t = c5
	u = c5
	v = c5
	w = rx
	x = ry
	y = rz
c:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ec == 0 {
		goto U
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < rA {
		goto U
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rB
	if rB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
U:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rC
	if x == rC {
		goto V
	}
	rD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rD {
		goto V
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rE
	if rE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ed == 0 {
		goto W
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rF {
		goto W
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rG
	if rG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
W:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rH
	if r == rH {
		goto X
	}
	rI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rI {
		goto X
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rJ
	if rJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if y == 0 {
		goto Y
	}
	rK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < rK {
		goto Y
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = rL
	if rL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ee == 0 {
		goto Z
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rM {
		goto Z
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rN
	if rN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Z:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rO
	if w == rO {
		goto aa
	}
	rP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rP {
		goto aa
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rQ
	if rQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	rR = m.G1
	Fn9467(m, rR+35097, J, rR+2593)
	a = m.M
	Fn9468(m, di, b+52, b+60, b+56)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rS {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = rS + 1
dz:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rT
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ef = m.Env.PyObject_VectorcallMethod(m, Bx, b+8, int32(-2147483647), rT)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rU {
		goto aT
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rV
	if rV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	if ef != 0 {
		goto dA
	}
	c6 = 1826
dB:
	r5 = *(*int32)(unsafe.Add(a, uint32(di)+92))
	ej = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = fa
	if ej == 0 {
		goto ab
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < r6 {
		goto ab
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = r7
	if r7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ab:
	if bh == 0 {
		goto ac
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < r8 {
		goto ac
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = r9
	if r9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ac:
	c7 = 0
	if bi == c7 {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	sa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sa {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sb
	if sb != 0 {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	bE = c
	bF = p
	bG = q
	bH = d
	bI = c7
	bJ = e
	bK = c6
	bL = s
	bM = t
	bN = u
	bO = v
	goto l
b:
	g = N
	h = O
	i = 0
	j = P
	goto a
aD:
	sY = *(*int32)(unsafe.Add(a, uint32(c9)+152))
	hx = m.T0[sY].(func(*base.Module, int32, int32) int32)(m, c9, 0)
	a = m.M
	if hx != 0 {
		d = hx
		goto c6
	}
	hy = 1718
	hz = 0
	hA = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < hB {
		N = hz
		O = hA
		P = hy
		goto b
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(hC))) = hB + 1
	g = hz
	h = hC
	i = 0
	j = hy
	goto a
w:
	tz = m.G5
	tA = m.G12
	tB = m.G11
	h4 = base.B2i32(l3 == tB) | (base.B2i32(l3 == tA) | base.B2i32(l3 == tz))
	if h4 != 1 {
		goto dC
	}
	tC = m.G11
	h7 = base.B2i32(l3 == tC)
dD:
	if h7 == 0 {
		goto x
	}
	tD = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[288])))
	if l2 == h8 {
		goto ad
	}
	tE = m.G5
	if l2 == tE {
		goto x
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tG = m.G10
	if tF != tG {
		goto dE
	}
	tH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tH != 1 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eF = b1 & 32
	h9 = int32(uint32(b1)>>2) & 7
	if h9 == 1 {
		goto dF
	}
	if h9 != 2 {
		goto dG
	}
	if eF == 0 {
		goto dH
	}
	if b1&64 != 0 {
		goto dI
	}
	ia = 28
dJ:
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(l2+ia))))
	b2 = tI
y:
	if b2 == 119 {
		goto ad
	}
x:
	tW = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[294])))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if ik == 0 {
		goto dK
	}
	tY = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, eG, ij)
	a = m.M
	K = tY
dL:
	il = 0
	if K != 0 {
		goto dM
	}
	g = il
	h = d
	i = 0
	j = 1738
	goto a
aE:
	if 1073741823 < eE {
		goto w
	}
	h3 = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h3
	if h3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto w
aU:
	af = l2
	aY = 1734
	aZ = hY
	goto g
da:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[288])))
	tg = m.G5
	bY = base.B2i32(tf != tg)
	goto u
aG:
	td = *(*int32)(unsafe.Add(a, uint32(l2)))
	eE = td
	goto aE
db:
	hN = 0
	tc = m.Env.PyObject_RichCompare(m, l2, hH, int32(3))
	a = m.M
	hO = Fn9640(m, tc)
	a = m.M
	if hO < hN {
		hY = hN
		goto aU
	}
	if hO != 0 {
		goto aF
	}
	goto aG
dd:
	if eC == 0 {
		goto dN
	}
	if bU&64 != 0 {
		goto dO
	}
	hL = 28
dP:
	hM = l2 + hL
dQ:
	tb = *(*int32)(unsafe.Add(a, uint32(hM)))
	bV = tb
	goto t
de:
	s8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(s8))))
	bV = s9
	goto t
dc:
	if eC == 0 {
		goto dR
	}
	if bU&64 != 0 {
		goto dS
	}
	hK = 28
dT:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hK))))
	bV = s5
	goto t
df:
	hJ = 20
	goto dg
dR:
	s6 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	bV = s7
	goto t
dS:
	hK = 20
	goto dT
dN:
	ta = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hM = ta
	goto dQ
dO:
	hL = 20
	goto dP
dh:
	hW = 0
	tt = m.Env.PyObject_RichCompare(m, l2, hQ, int32(3))
	a = m.M
	hX = Fn9640(m, tt)
	a = m.M
	if hW <= hX {
		bY = hX
		goto u
	}
	hY = hW
	goto aU
dk:
	if eD == 0 {
		goto dU
	}
	if bW&64 != 0 {
		goto dV
	}
	hU = 28
dW:
	hV = l2 + hU
dX:
	ts = *(*int32)(unsafe.Add(a, uint32(hV)))
	bX = ts
	goto v
dl:
	tp = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(tp))))
	bX = tq
	goto v
dj:
	if eD == 0 {
		goto dY
	}
	if bW&64 != 0 {
		goto dZ
	}
	hT = 28
d0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hT))))
	bX = tm
	goto v
dm:
	hS = 20
	goto dn
dY:
	tn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(tn))))
	bX = to
	goto v
dZ:
	hT = 20
	goto d0
dU:
	tr = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hV = tr
	goto dX
dV:
	hU = 20
	goto dW
dC:
	h5 = 0
	h6 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if h6 < h5 {
		sk = h5
		goto aL
	}
	h7 = h6
	goto dD
ad:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tS
	tT = m.G38
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	b4 = Fn9476(m, tU, b+20, -2147483647)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, tV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	db = 1737
	if b4 == b3 {
		N = b3
		O = d
		P = db
		goto b
	}
	a8 = 0
	Fn9517(m, b4, a8, a8, a8)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ih {
		N = a8
		O = d
		P = db
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ii
	if ii != 0 {
		N = a8
		O = d
		P = db
		goto b
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	g = a8
	h = d
	i = 0
	j = db
	goto a
dE:
	ie = 0
	tQ = m.Env.PyObject_RichCompare(m, l2, h8, int32(2))
	a = m.M
	ig = Fn9640(m, tQ)
	a = m.M
	if ig < ie {
		sk = ie
		goto aL
	}
	if ig == 0 {
		goto x
	}
	goto ad
dG:
	if eF == 0 {
		goto d1
	}
	if b1&64 != 0 {
		goto d2
	}
	ic = 28
d3:
	id = l2 + ic
d4:
	tP = *(*int32)(unsafe.Add(a, uint32(id)))
	b2 = tP
	goto y
dH:
	tM = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(tM))))
	b2 = tN
	goto y
dF:
	if eF == 0 {
		goto d5
	}
	if b1&64 != 0 {
		goto d6
	}
	ib = 28
d7:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ib))))
	b2 = tJ
	goto y
dI:
	ia = 20
	goto dJ
d5:
	tK = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(tK))))
	b2 = tL
	goto y
d6:
	ib = 20
	goto d7
d1:
	tO = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	id = tO
	goto d4
d2:
	ic = 20
	goto d3
dK:
	tZ = m.Env.PyObject_GetAttr(m, eG, ij)
	a = m.M
	K = tZ
	goto dL
dM:
	t0 = m.G11
	if K == t0 {
		goto aV
	}
	t1 = m.G12
	if K == t1 {
		goto aV
	}
	t2 = m.G5
	if K != t2 {
		goto d8
	}
aV:
	t3 = m.G11
	io = base.B2i32(K == t3)
d9:
	ip = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ip {
		goto aW
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iq
	if iq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	if io != 0 {
		goto ea
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t5
	t6 = m.G38
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	b6 = Fn9476(m, t7, b+20, -2147483647)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	dc = 1739
	if b6 == b5 {
		N = b5
		O = d
		P = dc
		goto b
	}
	a9 = 0
	Fn9517(m, b6, a9, a9, a9)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ir {
		N = a9
		O = d
		P = dc
		goto b
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = is
	if is != 0 {
		N = a9
		O = d
		P = dc
		goto b
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	g = a9
	h = d
	i = 0
	j = dc
	goto a
d8:
	im = 0
	in = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if im <= in {
		io = in
		goto d9
	}
	af = K
	aY = 1738
	aZ = im
	goto g
ea:
	it = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[290])))
	eH = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[297])))
	ua = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, t9, eH, ua)
	a = m.M
	if b7 == 0 {
		goto eb
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iu {
		ax = b7
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = iu + 1
	ax = b7
aX:
	ix = m.Env.PyObject_IsInstance(m, l1, ax)
	a = m.M
	if ix != -1 {
		goto ec
	}
	af = ax
	aY = 1743
	aZ = 0
	goto g
eb:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto ed
	}
	ub = m.G15
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_GivenExceptionMatches(m, iv, uc)
	a = m.M
	if ud == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	iw = Fn9486(m, eH)
	a = m.M
	if iw == 0 {
		goto aM
	}
	ax = iw
	goto aX
ec:
	iy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iy {
		goto aY
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iz
	if iz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aY:
	if ix == 0 {
		goto ee
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iA {
		c = l1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iA + 1
	c = l1
m:
	uS = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[288])))
	if l2 == ji {
		goto ae
	}
	uT = m.G5
	if l2 == uT {
		goto af
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uV = m.G10
	if uU != uV {
		goto ef
	}
	uW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uW != 1 {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eP = cc & 32
	jj = int32(uint32(cc)>>2) & 7
	if jj == 1 {
		goto eg
	}
	if jj != 2 {
		goto eh
	}
	if eP == 0 {
		goto ei
	}
	if cc&64 != 0 {
		goto ej
	}
	jk = 28
ek:
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(l2+jk))))
	cd = uX
z:
	if cd == 119 {
		goto ae
	}
af:
	va = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[298])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if jB == 0 {
		goto el
	}
	vc = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, eR, jA)
	a = m.M
	L = vc
em:
	jC = 0
	if L != 0 {
		goto en
	}
	g = c
	h = d
	i = jC
	j = 1757
	goto a
ee:
	ue = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[288])))
	if l2 == iB {
		goto ag
	}
	uf = m.G5
	if l2 == uf {
		goto ah
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uh = m.G10
	if ug != uh {
		goto eo
	}
	ui = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ui != 1 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eI = b8 & 32
	iC = int32(uint32(b8)>>2) & 7
	if iC == 1 {
		goto ep
	}
	if iC != 2 {
		goto eq
	}
	if eI == 0 {
		goto er
	}
	if b8&64 != 0 {
		goto es
	}
	iD = 28
et:
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(l2+iD))))
	b9 = uj
A:
	if b9 == 119 {
		goto ag
	}
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = jd + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	je = 0
	jf = m.Env.PyObject_VectorcallMethod(m, uR, b+16, int32(-2147483646), je)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jg {
		goto aZ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jh
	if jh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	if jf != 0 {
		c = jf
		goto m
	}
	g = 0
	h = d
	i = je
	j = 1752
	goto a
ag:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iJ
	iK = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[290])))
	eJ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[297])))
	ut = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, us, eJ, ut)
	a = m.M
	if ca == iJ {
		goto ev
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iL {
		aa = ca
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iL + 1
	aa = ca
a0:
	ux = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	uy = m.G28
	if ux == uy {
		goto ew
	}
	iS = b + 20
	cb = aa
	iT = -2147483647
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	uz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uz
	z = Fn9476(m, cb, iS, iT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dd == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iU {
		goto ai
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV
	if iV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ai:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	iW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iW {
		goto a1
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iX
	if iX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a1:
	if z != 0 {
		goto ey
	}
	g = 0
	h = d
	i = eM
	j = 1747
	goto a
eo:
	iH = 0
	ur = m.Env.PyObject_RichCompare(m, l2, iB, int32(2))
	a = m.M
	iI = Fn9640(m, ur)
	a = m.M
	if iH <= iI {
		goto ez
	}
	g = iH
	h = d
	i = 0
	j = 1746
	goto a
eq:
	if eI == 0 {
		goto eA
	}
	if b8&64 != 0 {
		goto eB
	}
	iF = 28
eC:
	iG = l2 + iF
eD:
	uq = *(*int32)(unsafe.Add(a, uint32(iG)))
	b9 = uq
	goto A
er:
	un = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(un))))
	b9 = uo
	goto A
ep:
	if eI == 0 {
		goto eE
	}
	if b8&64 != 0 {
		goto eF
	}
	iE = 28
eG:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+iE))))
	b9 = uk
	goto A
es:
	iD = 20
	goto et
eE:
	ul = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	b9 = um
	goto A
eF:
	iE = 20
	goto eG
eA:
	up = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iG = up
	goto eD
eB:
	iF = 20
	goto eC
ez:
	if iI == 0 {
		goto ah
	}
	goto ag
a2:
	jc = 0
	g = jc
	h = d
	i = jc
	j = 1747
	goto a
ev:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto eH
	}
	uu = m.G15
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = m.Env.PyErr_GivenExceptionMatches(m, iM, uv)
	a = m.M
	if uw == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eH:
	iN = Fn9486(m, eJ)
	a = m.M
	if iN == 0 {
		goto a2
	}
	aa = iN
	goto a0
ew:
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < iO {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = iO + 1
eI:
	iP = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iP {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iP + 1
eJ:
	iQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iQ {
		goto a3
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iR
	if iR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a3:
	iS = b + 16
	cb = eL
	iT = 2
	goto ex
ey:
	uA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[300])))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uB = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if iZ == 0 {
		goto eK
	}
	uC = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, eN, iY)
	a = m.M
	ag = uC
eL:
	if ag != 0 {
		goto eM
	}
	g = z
	h = d
	i = eM
	j = 1748
	goto a
eK:
	uD = m.Env.PyObject_GetAttr(m, eN, iY)
	a = m.M
	ag = uD
	goto eL
eM:
	uE = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[301])))
	uF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(uF)+76))
	if i1 == 0 {
		goto eN
	}
	uG = m.T0[i1].(func(*base.Module, int32, int32, int32) int32)(m, z, i0, ag)
	a = m.M
	i2 = uG
eO:
	if 0 <= i2 {
		goto eP
	}
	af = ag
	aY = 1748
	aZ = z
	goto g
eN:
	uH = m.Env.PyObject_SetAttr(m, z, i0, ag)
	a = m.M
	i2 = uH
	goto eO
eP:
	i3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i3 {
		goto a4
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i4
	if i4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	uI = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[302])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if i6 == 0 {
		goto eQ
	}
	uK = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, eO, i5)
	a = m.M
	ah = uK
eR:
	if ah != 0 {
		goto eS
	}
	g = z
	h = d
	i = 0
	j = 1749
	goto a
eQ:
	uL = m.Env.PyObject_GetAttr(m, eO, i5)
	a = m.M
	ah = uL
	goto eR
eS:
	uM = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[303])))
	uN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(uN)+76))
	if i8 == 0 {
		goto eT
	}
	uO = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, z, i7, ah)
	a = m.M
	i9 = uO
eU:
	if 0 <= i9 {
		goto eV
	}
	af = ah
	aY = 1749
	aZ = z
	goto g
eT:
	uP = m.Env.PyObject_SetAttr(m, z, i7, ah)
	a = m.M
	i9 = uP
	goto eU
eV:
	ja = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ja {
		c = z
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jb
	if jb != 0 {
		c = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = z
	goto m
eW:
	vP = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[304])))
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if kc == 0 {
		goto eX
	}
	vR = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, c, kb)
	a = m.M
	dg = vR
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	if dg != 0 {
		goto eZ
	}
	be = 0
	g9 = c
	ha = l3
	hb = be
	hc = d
	bP = E
	hd = df
	he = eY
	hf = be
	bQ = ai
	hg = be
	hh = be
	hi = be
	bR = be
	goto aI
a5:
	cj = 0
	bE = c
	bF = l3
	bG = cj
	bH = d
	bI = j8
	bJ = j9
	bK = ka
	bL = cj
	bM = cj
	bN = cj
	bO = cj
	goto l
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jq {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = jq + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	u6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	if ce == 0 {
		jz = ay
		goto e1
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jr {
		js = ce
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jr + 1
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	js = u7
e2:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[306])))
	jt = m.Env.PyObject_VectorcallMethod(m, u9, b+16, int32(-2147483646), js)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ju {
		goto a6
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jv
	if jv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jw {
		goto a7
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jx
	if jx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a7:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	if jt != 0 {
		goto e3
	}
	jz = jy
e1:
	j8 = jz
	j9 = 0
	ka = 1755
	goto a5
ef:
	jo = 0
	u5 = m.Env.PyObject_RichCompare(m, l2, ji, int32(2))
	a = m.M
	jp = Fn9640(m, u5)
	a = m.M
	if jo <= jp {
		goto e4
	}
	g = c
	h = d
	i = jo
	j = 1754
	goto a
eh:
	if eP == 0 {
		goto e5
	}
	if cc&64 != 0 {
		goto e6
	}
	jm = 28
e7:
	jn = l2 + jm
e8:
	u4 = *(*int32)(unsafe.Add(a, uint32(jn)))
	cd = u4
	goto z
ei:
	u1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(u1))))
	cd = u2
	goto z
eg:
	if eP == 0 {
		goto e9
	}
	if cc&64 != 0 {
		goto fa
	}
	jl = 28
fb:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+jl))))
	cd = uY
	goto z
ej:
	jk = 20
	goto ek
e9:
	uZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(uZ))))
	cd = u0
	goto z
fa:
	jl = 20
	goto fb
e5:
	u3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	jn = u3
	goto e8
e6:
	jm = 20
	goto e7
e4:
	if jp == 0 {
		goto af
	}
	goto ae
e3:
	bb = 0
	en = c
	eo = jt
	ep = l3
	eq = bb
	er = b
	es = d
	et = bb
	eu = bb
	ev = bb
	ew = bb
	ex = bb
	goto dp
el:
	vd = m.Env.PyObject_GetAttr(m, eR, jA)
	a = m.M
	L = vd
	goto em
en:
	ve = m.G11
	if L == ve {
		goto a8
	}
	vf = m.G12
	if L == vf {
		goto a8
	}
	vg = m.G5
	if L != vg {
		goto fc
	}
a8:
	vh = m.G11
	jE = base.B2i32(L == vh)
fd:
	jF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jF {
		goto a9
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jG
	if jG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	if jE == 0 {
		goto fe
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vj
	vk = m.G38
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	cg = Fn9476(m, vl, b+20, -2147483647)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	de = 1758
	if cg == cf {
		g = c
		h = d
		i = cf
		j = de
		goto a
	}
	bc = 0
	Fn9517(m, cg, bc, bc, bc)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jH {
		g = c
		h = d
		i = bc
		j = de
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jI
	if jI != 0 {
		g = c
		h = d
		i = bc
		j = de
		goto a
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	g = c
	h = d
	i = bc
	j = de
	goto a
fc:
	jD = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= jD {
		jE = jD
		goto fd
	}
	af = L
	aY = 1757
	aZ = c
	goto g
fe:
	vn = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[308])))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vo = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(vo)+72))
	if jK == 0 {
		goto ff
	}
	vp = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, eS, jJ)
	a = m.M
	A = vp
fg:
	jL = 1763
	if A == 0 {
		g = c
		h = d
		i = jC
		j = jL
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	vr = m.G26
	vs = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[309])))
	if jM != vr {
		goto fh
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if eT&1 == 0 {
		goto fi
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jN {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jN + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
fk:
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ba
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jT
	if jT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	vC = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[308])))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(vD)+76))
	if jW == 0 {
		goto fl
	}
	vE = m.T0[jW].(func(*base.Module, int32, int32, int32) int32)(m, eU, jU, jV)
	a = m.M
	jX = vE
fm:
	jY = 0
	if jX < jY {
		g = c
		h = d
		i = jY
		j = jL
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jZ {
		goto bb
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = j0
	if j0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bb:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j1
	j2 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[290])))
	eW = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[310])))
	vH = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, vG, eW, vH)
	a = m.M
	if ci == j1 {
		goto fn
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		E = ci
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = j3 + 1
	E = ci
bc:
	vL = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[294])))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if j7 == 0 {
		goto fo
	}
	vN = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, eX, j6)
	a = m.M
	ai = vN
fp:
	eY = 1764
	df = 0
	if ai != 0 {
		goto eW
	}
	j8 = E
	j9 = df
	ka = eY
	goto a5
ff:
	vq = m.Env.PyObject_GetAttr(m, eS, jJ)
	a = m.M
	A = vq
	goto fg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	if bd != 0 {
		goto fk
	}
	af = A
	aY = 1763
	aZ = c
	goto g
fq:
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if jO != 0 {
		goto fr
	}
	jR = jQ
fs:
	vB = m.Env.PyLong_FromLong(m, jR+1)
	a = m.M
	bd = vB
	goto n
fh:
	vy = m.G27
	if jM != vy {
		goto ft
	}
	BC = *(*float64)(unsafe.Add(a, uint32(A)+8))
	vz = m.Env.PyFloat_FromDouble(m, base.F64_add(BC, float64(1)))
	a = m.M
	bd = vz
	goto n
fi:
	jO = eT & 2
	jP = int32(uint32(eT) >> 3)
	if jP == 1 {
		goto fq
	}
	if jP != 2 {
		goto fu
	}
	BA = int64(*(*uint32)(unsafe.Add(a, uint32(A)+16)))
	BB = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	sT = BA<<30 | BB
	if jO != 0 {
		goto fv
	}
	sU = sT
fw:
	vt = m.Env.PyLong_FromLongLong(m, sU+1)
	a = m.M
	bd = vt
	goto n
fu:
	vu = m.G26
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+48))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = m.T0[vw].(func(*base.Module, int32, int32) int32)(m, A, ch)
	a = m.M
	bd = vx
	goto n
fv:
	sU = 0 - sT
	goto fw
ft:
	vA = m.Env.PyNumber_InPlaceAdd(m, A, ch)
	a = m.M
	bd = vA
	goto n
fr:
	jR = 0 - jQ
	goto fs
fl:
	vF = m.Env.PyObject_SetAttr(m, eU, jU, jV)
	a = m.M
	jX = vF
	goto fm
fn:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		goto fx
	}
	vI = m.G15
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_GivenExceptionMatches(m, j4, vJ)
	a = m.M
	if vK == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	j5 = Fn9486(m, eW)
	a = m.M
	if j5 == 0 {
		goto aN
	}
	E = j5
	goto bc
fo:
	vO = m.Env.PyObject_GetAttr(m, eX, j6)
	a = m.M
	ai = vO
	goto fp
eX:
	vS = m.Env.PyObject_GetAttr(m, c, kb)
	a = m.M
	dg = vS
	goto eY
eZ:
	vT = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[311])))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vU = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(vU)+72))
	if ke == 0 {
		goto fy
	}
	vV = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, eZ, kd)
	a = m.M
	az = vV
fz:
	if az != 0 {
		goto fA
	}
	bf = 0
	sd = bf
	se = df
	sf = bf
	sg = bf
	sh = bf
	si = bf
	sj = bf
	goto aO
fy:
	vW = m.Env.PyObject_GetAttr(m, eZ, kd)
	a = m.M
	az = vW
	goto fz
fA:
	vX = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[312])))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vY = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if kg == 0 {
		goto fB
	}
	vZ = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, e0, kf)
	a = m.M
	e1 = vZ
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		sc = df
		goto aP
	}
	e2 = 0
	ck = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[313])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[314])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[290])))
	v4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[315])))
	cl = Fn9477(m, ck+742392, e2, v1, d, v2, v3, v4)
	a = m.M
	if cl == e2 {
		sc = e2
		goto aP
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v6 = m.G28
	if v5 == v6 {
		goto fD
	}
	cm = E
	bg = 0
	kl = -2147483643
	km = b + 16 | 4
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v7
	v8 = Fn9476(m, cm, km, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v8
	if bg == 0 {
		goto aj
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kn {
		goto aj
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ko
	if ko != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	kp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kp {
		goto bd
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kq
	if kq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kr {
		goto be
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ks
	if ks != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kt {
		goto bf
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ku
	if ku != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bf:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kv = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kv {
		goto bg
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = kw
	if kw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kx {
		goto bh
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ky
	if ky != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bh:
	kz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kz {
		goto bi
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kA
	if kA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bi:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e != 0 {
		goto dq
	}
	N = c
	O = d
	P = eY
	goto b
fB:
	v0 = m.Env.PyObject_GetAttr(m, e0, kf)
	a = m.M
	e1 = v0
	goto fC
fD:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kh {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kh + 1
fF:
	ki = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ki {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = ki + 1
fG:
	kj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kj {
		goto bj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kk
	if kk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bj:
	cm = e3
	bg = e4
	kl = 6
	km = b + 16
	goto fE
dt:
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kC {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kC + 1
fH:
	e9 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kD {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = kD + 1
fI:
	wb = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	fa = aA
	bh = e9
	bi = wb
	goto du
bk:
	g7 = 0
	rv = e
	rw = 1768
	rx = g7
	ry = g7
	rz = g7
	goto dy
dw:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto fJ
	}
	we = m.G15
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = m.Env.PyErr_GivenExceptionMatches(m, kH, wf)
	a = m.M
	if wg == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fJ:
	kI = Fn9486(m, fb)
	a = m.M
	if kI == 0 {
		goto bk
	}
	bj = kI
	goto aQ
dx:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	cp = 1769
	kN = m.Env.PyObject_Size(m, aB)
	a = m.M
	if kN == -1 {
		H = cp
		I = co
		goto d
	}
	kO = m.Env.PyLong_FromSsize_t(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kO
	if kO == 0 {
		H = cp
		I = co
		goto d
	}
	kP = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[290])))
	fc = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[291])))
	wl = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, wk, fc, wl)
	a = m.M
	if cq == 0 {
		goto fK
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kQ {
		B = cq
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kQ + 1
	B = cq
bl:
	wp = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if wp != C {
		goto fL
	}
	kT = m.G5
	if B != kT {
		goto bm
	}
	aj = 1
	R = kT
h:
	k5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k5 {
		goto bn
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k6
	if k6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k7 {
		goto bo
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k8
	if k8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	if aj != 0 {
		goto fM
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	cs = 1770
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[316])))
	ak = Fn9465(m, wB)
	a = m.M
	if ak == fi {
		H = cs
		I = fi
		goto d
	}
	wC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	wD = m.G28
	if wC == wD {
		goto fN
	}
	aC = ak
	dl = -2147483647
	dm = dh
ak:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wE
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wG
	cu = Fn9476(m, aC, dm, dl)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, wH)
	a = m.M
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < le {
		goto bp
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	if lf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bp:
	if cu == 0 {
		rt = cs
		ru = ld
		goto bq
	}
	bk = 0
	Fn9517(m, cu, bk, bk, bk)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lg {
		H = cs
		I = bk
		goto d
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lh
	if lh != 0 {
		H = cs
		I = bk
		goto d
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	H = cs
	I = bk
d:
	g4 = H
	g5 = 0
	g6 = I
br:
	bB = 0
	p = l3
	q = aB
	r = bB
	J = g4
	s = bB
	t = bB
	u = bB
	v = bB
	w = g5
	x = g6
	y = bB
	goto c
fK:
	kR = m.Env.PyErr_Occurred(m)
	a = m.M
	if kR == 0 {
		goto fO
	}
	wm = m.G15
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_GivenExceptionMatches(m, kR, wn)
	a = m.M
	if wo == 0 {
		H = cp
		I = co
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fO:
	kS = Fn9486(m, fc)
	a = m.M
	if kS == 0 {
		H = cp
		I = co
		goto d
	}
	B = kS
	goto bl
bs:
	if cr == 0 {
		aj = kU
		R = C
		goto h
	}
	if cr == 1 {
		goto fP
	}
	k2 = cr<<2 + 8
	ff = C + k2
	fg = cr
	fh = B + k2
fQ:
	ww = *(*int32)(unsafe.Add(a, uint32(ff)))
	wx = *(*int32)(unsafe.Add(a, uint32(fh)))
	k3 = ww - wx
	if uint32(fg) < 2 {
		goto fR
	}
	k4 = -4
	if k3 == 0 {
		ff = ff + k4
		fg = fg + -1
		fh = fh + k4
		goto fQ
	}
fR:
	aj = base.B2i32(k3 == 0)
	R = C
	goto h
bt:
	k1 = 0
	if k1 <= fe {
		goto fS
	}
	g4 = cp
	g5 = k1
	g6 = B
	goto br
bm:
	wt = m.Env.PyObject_RichCompare(m, C, B, int32(3))
	a = m.M
	wu = Fn9640(m, wt)
	a = m.M
	fe = wu
	goto bt
fL:
	kU = 1
	if C == B {
		aj = kU
		R = C
		goto h
	}
	kV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	wq = m.G26
	if kV != wq {
		goto fT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dk != fd {
		goto fU
	}
	cr = int32(uint32(dk) >> 3)
	goto bs
fT:
	wr = m.G27
	if kV != wr {
		goto bm
	}
	ws = Fn9674(m, C, B)
	a = m.M
	fe = ws
	goto bt
fU:
	kW = 3
	kX = dk & kW
	if kX != fd&kW {
		aj = 0
		R = C
		goto h
	}
	kY = 3
	kZ = int32(uint32(dk) >> (uint(kY) % 32))
	k0 = 0
	if base.B2i32(kZ-int32(uint32(fd)>>(uint(kY)%32)) != k0)&base.B2i32(kX != 1) == k0 {
		cr = kZ
		goto bs
	}
	aj = 0
	R = C
	goto h
fS:
	wv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = base.B2i32(fe == 0)
	R = wv
	goto h
fP:
	wy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	wz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aj = base.B2i32(wy-wz == 0)
	R = C
	goto h
bq:
	g4 = rt
	g5 = ru
	g6 = 0
	goto br
fM:
	li = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[290])))
	fm = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[318])))
	wJ = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, wI, fm, wJ)
	a = m.M
	if cv == 0 {
		goto fV
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lj {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lj + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	dn = cv
fX:
	wN = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[319])))
	wO = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(wO)+72))
	if ln == 0 {
		goto fY
	}
	wP = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, dn, lm)
	a = m.M
	fo = wP
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = 1771
	if fo == 0 {
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lo = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lo {
		goto bv
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = lp
	if lp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[290])))
	fr = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[320])))
	wS = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, wR, fr, wS)
	a = m.M
	if do == lq {
		goto f0
	}
	ls = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ls {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ls + 1
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
f2:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wW = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	wX = m.G28
	if wW == wX {
		goto f3
	}
	dp = -2147483646
	al = 0
	dq = dh
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	wY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = Fn9476(m, wZ, dq, dp)
	a = m.M
	if al == 0 {
		goto am
	}
	lA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lA {
		goto am
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lB
	if lB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lC = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < lC {
		goto bw
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = lD
	if lD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	fy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lE = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < lE {
		goto bx
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lF
	if lF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bx:
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lG
	if f == lG {
		rt = fp
		ru = bl
		goto bq
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lH {
		goto by
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lI
	if lI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
by:
	lJ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[290])))
	fz = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[321])))
	w1 = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, w0, fz, w1)
	a = m.M
	if cx == 0 {
		goto f4
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lK {
		ab = cx
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lK + 1
	ab = cx
bz:
	lN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+52))
	lP = *(*int32)(unsafe.Add(a, uint32(lN)+56))
	if lP == 0 {
		goto bA
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	if lQ == 0 {
		goto bA
	}
	w5 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	dr = w5
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	ds = 1772
	if dr != 0 {
		goto f5
	}
	au = ds
	av = bl
	aw = ab
i:
	bA = 0
	p = l3
	q = f
	r = bA
	J = au
	s = bA
	t = bA
	u = bA
	v = bA
	w = av
	x = aw
	y = bA
	goto c
fN:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < k9 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = k9 + 1
f6:
	la = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < la {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = la + 1
f7:
	fk = 2
	fl = b + 16
	lb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lb {
		aC = ct
		dl = fk
		dm = fl
		goto ak
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lc
	if lc != 0 {
		aC = ct
		dl = fk
		dm = fl
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ct
	dl = fk
	dm = fl
	goto ak
fV:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto bC
	}
	wK = m.G15
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.Env.PyErr_GivenExceptionMatches(m, lk, wL)
	a = m.M
	if wM != 0 {
		goto f8
	}
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ll
	H = 1771
	I = ll
	goto d
bC:
	fn = Fn9486(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	if fn != 0 {
		dn = fn
		goto fX
	}
	H = 1771
	I = 0
	goto d
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fY:
	wQ = m.Env.PyObject_GetAttr(m, dn, lm)
	a = m.M
	fo = wQ
	goto fZ
bu:
	H = fp
	I = 0
	goto d
f0:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt == 0 {
		goto bD
	}
	wT = m.G15
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, lt, wU)
	a = m.M
	if wV != 0 {
		goto f9
	}
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lu
	H = fp
	I = lu
	goto d
bD:
	lv = Fn9486(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lv
	if lv == 0 {
		goto bu
	}
	goto f2
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
f3:
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lw {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lw + 1
ga:
	lx = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lx {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lx + 1
gb:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ft
	fv = 3
	fw = b + 16
	ly = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ly {
		dp = fv
		al = cw
		dq = fw
		goto al
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = lz
	if lz != 0 {
		dp = fv
		al = cw
		dq = fw
		goto al
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	dp = fv
	al = cw
	dq = fw
	goto al
bE:
	au = 1772
	av = bl
	aw = 0
	goto i
f4:
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == 0 {
		goto gc
	}
	w2 = m.G15
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_GivenExceptionMatches(m, lL, w3)
	a = m.M
	if w4 == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gc:
	lM = Fn9486(m, fz)
	a = m.M
	if lM == 0 {
		goto bE
	}
	ab = lM
	goto bz
bA:
	if lO == 0 {
		goto gd
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if w6 != 0 {
		w7 = Fn9638(m, f, ab)
		a = m.M
		dr = w7
		goto bB
	}
gd:
	w8 = Fn9639(m, f, ab)
	a = m.M
	dr = w8
	goto bB
f5:
	lR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lR {
		goto bF
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lS
	if lS != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bF:
	lT = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[290])))
	fA = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[322])))
	xa = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, w9, fA, xa)
	a = m.M
	if cy == 0 {
		goto ge
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lU {
		aD = cy
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = lU + 1
	aD = cy
bG:
	lX = 0
	xe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lY = Fn9675(m, xe, aD)
	a = m.M
	if lX <= lY {
		goto gf
	}
	au = ds
	av = lX
	aw = aD
	goto i
o:
	au = c3
	av = c4
	aw = 0
	goto i
ge:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV == 0 {
		goto gg
	}
	xb = m.G15
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, lV, xc)
	a = m.M
	if xd == 0 {
		c3 = ds
		c4 = bl
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	lW = Fn9486(m, fA)
	a = m.M
	if lW == 0 {
		c3 = ds
		c4 = bl
		goto o
	}
	aD = lW
	goto bG
gf:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lZ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lZ {
		goto bH
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = l5
	if l5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < l6 {
		goto bI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = l7
	if l7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bI:
	if lY == 0 {
		goto gh
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fC
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[316])))
	cz = Fn9465(m, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	dt = 1773
	if cz == fC {
		c3 = dt
		c4 = fC
		goto o
	}
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	xi = m.G28
	if xh != xi {
		du = -2147483647
		dv = dh
		goto an
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < l8 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = l8 + 1
gi:
	l9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < l9 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = l9 + 1
gj:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fE
	fG = 2
	fH = b + 16
	ma = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < ma {
		du = fG
		dv = fH
		goto an
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mb
	if mb != 0 {
		du = fG
		dv = fH
		goto an
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	du = fG
	dv = fH
an:
	xj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xj
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cA = Fn9476(m, xm, dv, du)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, xn)
	a = m.M
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mc
	fI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	md = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < md {
		goto bJ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = me
	if me != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bJ:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mf
	if cA == mf {
		c3 = dt
		c4 = mc
		goto o
	}
	cB = 0
	Fn9517(m, cA, cB, cB, cB)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto gk
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mh
	if mh == 0 {
		m.Env.X_Py_Dealloc(m, cA)
		a = m.M
		au = dt
		av = 0
		aw = cB
		goto i
	}
gk:
	au = dt
	av = 0
	aw = cB
	goto i
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	mi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mi {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mi + 1
gl:
	mj = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[290])))
	fJ = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[324])))
	xp = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, xo, fJ, xp)
	a = m.M
	if cC == 0 {
		goto gm
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mk {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mk + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	dw = cC
gp:
	mo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+52))
	mq = *(*int32)(unsafe.Add(a, uint32(mo)+56))
	if mq == 0 {
		goto bK
	}
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	if mr == 0 {
		goto bK
	}
	xt = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, f, dw)
	a = m.M
	aE = xt
bL:
	ms = 1775
	if aE != 0 {
		goto gq
	}
	mt = 0
	au = ms
	av = mt
	aw = mt
	goto i
gm:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto bM
	}
	xq = m.G15
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = m.Env.PyErr_GivenExceptionMatches(m, ml, xr)
	a = m.M
	if xs != 0 {
		goto gr
	}
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mm
	mn = mm
gs:
	au = 1775
	av = 0
	aw = mn
	goto i
bM:
	fK = Fn9486(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fK
	if fK != 0 {
		dw = fK
		goto gp
	}
	mn = 0
	goto gs
gr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
bK:
	if mp == 0 {
		goto gt
	}
	xu = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	if xu != 0 {
		xv = Fn9638(m, f, dw)
		a = m.M
		aE = xv
		goto bL
	}
gt:
	xw = Fn9639(m, f, dw)
	a = m.M
	aE = xw
	goto bL
gq:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mu = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mu {
		goto bN
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = mv
	if mv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bN:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	xx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xx
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[292])))
	k = m.Env.PyObject_VectorcallMethod(m, xz, b+16, int32(-2147483646), fM)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dx == fM {
		goto ao
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mw {
		goto ao
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mx
	if mx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < my {
		goto bO
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mz
	if mz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bO:
	S = 0
	if k == S {
		c3 = ms
		c4 = S
		goto o
	}
	mA = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[290])))
	fN = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[325])))
	xB = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, xA, fN, xB)
	a = m.M
	if cD == 0 {
		goto gu
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mB {
		ac = cD
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mB + 1
	ac = cD
bP:
	mE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+52))
	mG = *(*int32)(unsafe.Add(a, uint32(mE)+56))
	if mG == 0 {
		goto bQ
	}
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	if mH == 0 {
		goto bQ
	}
	xF = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	F = xF
bR:
	mI = 1776
	if F != 0 {
		goto gv
	}
	X = mI
	Y = S
	Z = ac
f:
	rp = X
	rq = Y
	rr = Z
	rs = 0
gw:
	d7 = 0
	d8 = rp
	d9 = rq
	ea = rr
	eb = rs
ap:
	g3 = 0
	p = l3
	q = f
	r = d7
	J = d8
	s = k
	t = g3
	u = g3
	v = g3
	w = d9
	x = ea
	y = eb
	goto c
bS:
	X = 1776
	Y = S
	Z = 0
	goto f
gu:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto gx
	}
	xC = m.G15
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_GivenExceptionMatches(m, mC, xD)
	a = m.M
	if xE == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	mD = Fn9486(m, fN)
	a = m.M
	if mD == 0 {
		goto bS
	}
	ac = mD
	goto bP
bQ:
	if mF == 0 {
		goto gy
	}
	xG = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if xG != 0 {
		xH = Fn9638(m, f, ac)
		a = m.M
		F = xH
		goto bR
	}
gy:
	xI = Fn9639(m, f, ac)
	a = m.M
	F = xI
	goto bR
gv:
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mJ {
		goto bT
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mK
	if mK != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bT:
	xJ = m.G11
	if F == xJ {
		goto bU
	}
	xK = m.G12
	if F == xK {
		goto bU
	}
	xL = m.G5
	if F != xL {
		goto gz
	}
bU:
	xM = m.G11
	mO = base.B2i32(F == xM)
gA:
	mP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mP {
		goto bV
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mQ
	if mQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bV:
	if mO == 0 {
		goto aq
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mR {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mR + 1
gB:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[325])))
	fO = Fn9465(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fO
	fP = 1777
	if fO == 0 {
		goto bW
	}
	mS = Fn9649(m, f, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mS
	if mS == 0 {
		goto bW
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mT {
		goto bX
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mU
	if mU != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	xP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xP
	mV = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xQ
	cE = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	if cE == 0 {
		X = fP
		Y = S
		Z = e
		goto f
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mW {
		mX = cE
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = mW + 1
	xR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mX = xR
gC:
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[327])))
	dy = m.Env.PyObject_VectorcallMethod(m, xT, b+16, int32(-2147483646), mX)
	a = m.M
	Fn9445(m, e)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mY = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mY {
		goto bY
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = mZ
	if mZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bY:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	fS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m1 {
		goto bZ
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = m2
	if m2 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
bZ:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m3
	if dy == m3 {
		X = fP
		Y = S
		Z = m0
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < m4 {
		goto aq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = m5
	if m5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aq:
	xU = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[328])))
	xV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if m7 == 0 {
		goto gD
	}
	xW = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, c, m6)
	a = m.M
	am = xW
gE:
	dz = 1779
	if am == 0 {
		V = dz
		W = S
		goto e
	}
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[329])))
	fT = Fn9465(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fT
	if fT == 0 {
		c0 = am
		c1 = dz
		c2 = S
		goto p
	}
	m8 = Fn9710(m, am, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m8
	if m8 == 0 {
		c0 = am
		c1 = dz
		c2 = S
		goto p
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m9 {
		goto b0
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = na
	if na != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b0:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto b1
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nc
	if nc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	x0 = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x0 == bm {
		goto b2
	}
	x1 = m.G12
	if bm == x1 {
		goto b2
	}
	x2 = m.G5
	if bm != x2 {
		goto gF
	}
b2:
	x3 = m.G11
	dA = bm
	nf = base.B2i32(bm != x3)
gG:
	ng = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ng {
		goto b3
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nh
	if nh != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b3:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	if nf != 0 {
		goto gH
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dB
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x6
	x7 = m.G59
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = Fn9476(m, x8, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	ni = 1781
	nj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if nj == dB {
		V = ni
		W = cF
		goto e
	}
	dC = 0
	Fn9517(m, nj, dC, dC, dC)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nk {
		goto b4
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nl
	if nl != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
b4:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nm
	X = ni
	Y = nm
	Z = dC
	goto f
gz:
	mL = 0
	mM = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if mL <= mM {
		mO = mM
		goto gA
	}
	mN = 0
	d7 = F
	d8 = mI
	d9 = mN
	ea = mN
	eb = mL
	goto ap
bW:
	X = fP
	Y = S
	Z = e
	goto f
gD:
	xX = m.Env.PyObject_GetAttr(m, c, m6)
	a = m.M
	am = xX
	goto gE
e:
	X = V
	Y = W
	Z = 0
	goto f
p:
	ro = 0
	d7 = c0
	d8 = c1
	d9 = c2
	ea = ro
	eb = ro
	goto ap
gF:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	if ne < nd {
		V = dz
		W = nd
		goto e
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dA = x4
	nf = base.B2i32(ne == 0)
	goto gG
gH:
	yb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[328])))
	yc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	no = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if no == 0 {
		goto gI
	}
	yd = m.T0[no].(func(*base.Module, int32, int32) int32)(m, c, nn)
	a = m.M
	fW = yd
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	dD = 1783
	if fW == 0 {
		V = dD
		W = cF
		goto e
	}
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[331])))
	fX = Fn9465(m, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	if fX == 0 {
		V = dD
		W = cF
		goto e
	}
	yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = Fn9710(m, yh, fX)
	a = m.M
	if T == 0 {
		V = dD
		W = cF
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	np = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < np {
		goto b5
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = nq
	if nq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nr = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nr {
		goto b6
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ns
	if ns != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	yi = m.G11
	if T == yi {
		goto b7
	}
	yj = m.G12
	if T == yj {
		goto b7
	}
	yk = m.G5
	if T != yk {
		goto gK
	}
b7:
	yl = m.G11
	nv = base.B2i32(T == yl)
gL:
	nw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nw {
		goto b8
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nx
	if nx != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b8:
	if nv == 0 {
		goto gM
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yn
	yo = m.G59
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	cH = Fn9476(m, yp, b+20, -2147483647)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	f0 = 1785
	if cH == cG {
		V = f0
		W = cG
		goto e
	}
	cI = 0
	Fn9517(m, cH, cI, cI, cI)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ny {
		goto b9
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nz
	if nz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	X = f0
	Y = 0
	Z = cI
	goto f
gI:
	ye = m.Env.PyObject_GetAttr(m, c, nn)
	a = m.M
	fW = ye
	goto gJ
gK:
	nt = 0
	nu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if nu < nt {
		c0 = T
		c1 = dD
		c2 = nt
		goto p
	}
	nv = nu
	goto gL
b9:
	X = f0
	Y = 0
	Z = cI
	goto f
gM:
	cJ = 0
	cK = 1787
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[333])))
	bn = Fn9465(m, ys)
	a = m.M
	if bn == cJ {
		V = cK
		W = cJ
		goto e
	}
	nA = Fn9649(m, f, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nA
	if nA == 0 {
		c0 = bn
		c1 = cK
		c2 = cJ
		goto p
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nB {
		goto ca
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nC
	if nC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ca:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[334])))
	bo = Fn9465(m, yu)
	a = m.M
	if bo == 0 {
		V = cK
		W = cJ
		goto e
	}
	yv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nD = Fn9710(m, yv, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD
	if nD == 0 {
		c0 = bo
		c1 = cK
		c2 = cJ
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nE = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nE {
		goto cb
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = nF
	if nF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nG {
		goto cc
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nH
	if nH != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cc:
	yw = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if yw == bp {
		goto cd
	}
	yx = m.G12
	if bp == yx {
		goto cd
	}
	yy = m.G5
	if bp != yy {
		goto gN
	}
cd:
	yz = m.G11
	dE = bp
	nK = base.B2i32(bp != yz)
gO:
	nL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nL {
		goto ce
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nM
	if nM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if nK != 0 {
		goto gP
	}
	if 1073741823 < dF {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	nN = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yB
	nO = 0
	yC = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[336])))
	yD = m.Env.PyObject_VectorcallMethod(m, yC, b+16, int32(-2147483646), nO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yD
	Fn9445(m, k)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if nP != 0 {
		Q = nP
		goto cf
	}
	X = 1789
	Y = 0
	Z = nO
	goto f
gN:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if nJ < nI {
		V = cK
		W = nI
		goto e
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dE = yA
	nK = base.B2i32(nJ == 0)
	goto gO
cf:
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n9
	yT = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[337])))
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if ob == n9 {
		goto gR
	}
	yV = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, oa)
	a = m.M
	dH = yV
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	oc = 1793
	if dH == 0 {
		d4 = oc
		goto B
	}
	od = 0
	oe = Fn9675(m, Q, dH)
	a = m.M
	if oe < od {
		cY = oc
		cZ = od
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	of = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < of {
		goto cg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = og
	if og != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cg:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	if oe == aF {
		goto gT
	}
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oh
	f6 = 1794
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[316])))
	G = Fn9465(m, yY)
	a = m.M
	if G == oh {
		ri = f6
		goto ch
	}
	yZ = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[337])))
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if oj == 0 {
		goto gU
	}
	y1 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, c, oi)
	a = m.M
	aG = y1
gV:
	if aG != 0 {
		goto gW
	}
	ok = 0
	aT = G
	aU = 1796
	aV = ok
	aW = ok
	aX = aF
k:
	rn = 0
	p = l3
	q = f
	r = aT
	J = aU
	s = k
	t = Q
	u = rn
	v = rn
	w = aV
	x = aW
	y = aX
	goto c
gP:
	if 1073741823 < dF {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF + 1
gX:
	yE = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[338])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	yF = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(yF)+72))
	if nR == 0 {
		goto gY
	}
	yG = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, f2, nQ)
	a = m.M
	n = yG
gZ:
	nS = 1791
	if n != 0 {
		goto g0
	}
	nT = 0
	nW = nT
	nX = nT
g1:
	d7 = k
	d8 = nS
	d9 = nW
	ea = nX
	eb = 0
	goto ap
gY:
	yH = m.Env.PyObject_GetAttr(m, f2, nQ)
	a = m.M
	n = yH
	goto gZ
ci:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if nY != 0 {
		goto g2
	}
	if 1073741823 < dG {
		goto cj
	}
	nZ = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nZ
	if nZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cj:
	yM = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[339])))
	n0 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < n0 {
		n1 = f3
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = n0 + 1
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[339])))
	n1 = yO
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	yP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yP
	n4 = 0
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[336])))
	yS = m.Env.PyObject_VectorcallMethod(m, yR, b+16, int32(-2147483646), n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yS
	Fn9445(m, k)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < n5 {
		goto ck
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = n6
	if n6 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n7 != 0 {
		Q = n7
		goto cf
	}
	n8 = 0
	rp = nS
	rq = n8
	rr = n8
	rs = n4
	goto gw
g0:
	yI = m.G11
	if n == yI {
		goto cl
	}
	yJ = m.G12
	if n == yJ {
		goto cl
	}
	yK = m.G5
	if n != yK {
		goto g4
	}
cl:
	yL = m.G11
	nY = base.B2i32(n == yL)
	goto ci
g4:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if nU <= nV {
		nY = nV
		goto ci
	}
	nW = nU
	nX = n
	goto g1
g2:
	if 1073741823 < dG {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	n2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < n2 {
		goto ar
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = n3
	if n3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto ar
gR:
	yW = m.Env.PyObject_GetAttr(m, c, oa)
	a = m.M
	dH = yW
	goto gS
as:
	aT = 0
	aU = gZ
	aV = g0
	aW = g1
	aX = g2
	goto k
cm:
	gZ = rk
	g0 = rl
	g1 = rm
	g2 = 0
	goto as
C:
	rk = d5
	rl = 0
	rm = d6
	goto cm
B:
	d5 = d4
	d6 = 0
	goto C
ch:
	rj = 0
	gZ = ri
	g0 = rj
	g1 = rj
	g2 = aF
	goto as
cn:
	aT = G
	aU = 1796
	aV = 0
	aW = aG
	aX = aF
	goto k
co:
	aT = G
	aU = 1796
	aV = ad
	aW = 0
	aX = aF
	goto k
q:
	rk = cY
	rl = cZ
	rm = 0
	goto cm
gT:
	zl = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[340])))
	zm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if oL == 0 {
		goto g6
	}
	zn = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, c, oK)
	a = m.M
	aI = zn
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	if aI != 0 {
		goto g8
	}
	ri = 1798
	goto ch
gU:
	y2 = m.Env.PyObject_GetAttr(m, c, oi)
	a = m.M
	aG = y2
	goto gV
gW:
	y3 = m.G1
	dI = m.Env.PyObject_Repr(m, aG)
	a = m.M
	if dI == 0 {
		goto cn
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[341])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	y6 = m.G10
	if y5 == y6 {
		ad = dI
		goto g9
	}
	ol = Fn9702(m, dI, y4)
	a = m.M
	if ol == 0 {
		goto cn
	}
	ad = ol
g9:
	om = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < om {
		goto cp
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = on
	if on != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cp:
	y7 = m.G1
	dJ = m.Env.PyObject_Repr(m, k)
	a = m.M
	if dJ == 0 {
		goto co
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[341])))
	y9 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	za = m.G10
	if y9 == za {
		an = dJ
		goto ha
	}
	oo = Fn9702(m, dJ, y8)
	a = m.M
	if oo == 0 {
		goto co
	}
	an = oo
ha:
	f7 = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = zc
	zd = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	op = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ze = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	zf = *(*int32)(unsafe.Add(a, uint32(an)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(an)+16))
	or = 25
	os = 31
	ot = 2
	ou = 7
	bq = Fn9703(m, b+16, 5, ze+zf+43, oq<<(uint(or)%32)>>(uint(os)%32)+int32(uint32(oq)>>(uint(ot)%32))&ou|(op<<(uint(or)%32)>>(uint(os)%32)+int32(uint32(op)>>(uint(ot)%32))&ou))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	if bq == 0 {
		aT = G
		aU = 1795
		aV = ad
		aW = an
		aX = aF
		goto k
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ov {
		goto cq
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ow
	if ow != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cq:
	ox = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ox {
		goto cr
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oy
	if oy != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cr:
	zg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	zh = m.G28
	if zg == zh {
		goto hb
	}
	aH = G
	dK = -2147483647
	dL = b + 44
at:
	zi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zi
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	zj = Fn9476(m, aH, dL, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oD {
		goto cs
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oE
	if oE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oF {
		goto ct
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oG
	if oG != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ct:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if oH == 0 {
		d4 = f6
		goto B
	}
	dM = 0
	Fn9517(m, oH, dM, dM, dM)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oI = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < oI {
		goto cu
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = oJ
	if oJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d5 = f6
	d6 = dM
	goto C
hb:
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	cL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < oz {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = oz + 1
hc:
	oA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oA {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = oA + 1
hd:
	f9 = 2
	ga = b + 40
	oB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oB {
		aH = cL
		dK = f9
		dL = ga
		goto at
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oC
	if oC != 0 {
		aH = cL
		dK = f9
		dL = ga
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aH = cL
	dK = f9
	dL = ga
	goto at
g6:
	zo = m.Env.PyObject_GetAttr(m, c, oK)
	a = m.M
	aI = zo
	goto g7
g8:
	oM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oM {
		goto cv
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oN
	if oN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cv:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oO
	zp = m.G5
	if aI == zp {
		aq = oO
		goto r
	}
	oP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oP {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = oP + 1
he:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[345])))
	zs = m.Env.PyObject_VectorcallMethod(m, zr, b+16, int32(-2147483647), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zs
	Fn9445(m, e)
	a = m.M
	cN = 1799
	zt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if zt == cM {
		cY = cN
		cZ = cM
		goto q
	}
	zu = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[346])))
	zv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(zv)+72))
	if oR == 0 {
		goto hf
	}
	zw = m.T0[oR].(func(*base.Module, int32, int32) int32)(m, c, oQ)
	a = m.M
	aJ = zw
hg:
	if aJ == 0 {
		cY = cN
		cZ = cM
		goto q
	}
	gc = 0
	zy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	br = Fn9667(m, zy, aJ, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	if br == gc {
		d1 = aJ
		d2 = cN
		d3 = gc
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oS = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oS {
		goto cw
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = oT
	if oT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oU {
		goto cx
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oV
	if oV != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cx:
	zz = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[340])))
	zA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(zA)+72))
	if oX == 0 {
		goto hh
	}
	zB = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, c, oW)
	a = m.M
	aK = zB
hi:
	if aK == 0 {
		d4 = cN
		goto B
	}
	oY = 0
	oZ = Fn9677(m, br, aK)
	a = m.M
	if oZ < oY {
		d1 = aK
		d2 = cN
		d3 = oY
		goto D
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < o0 {
		goto cy
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = o1
	if o1 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cy:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < o3 {
		goto cz
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = o4
	if o4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cz:
	if oZ == 0 {
		aq = o2
		goto r
	}
	zD = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[340])))
	zE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(zE)+72))
	if o6 == 0 {
		goto hj
	}
	zF = m.T0[o6].(func(*base.Module, int32, int32) int32)(m, c, o5)
	a = m.M
	ao = zF
hk:
	ge = 0
	gf = 1800
	if ao == ge {
		cY = gf
		cZ = ge
		goto q
	}
	zH = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[304])))
	zI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if o8 == 0 {
		goto hl
	}
	zJ = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, c, o7)
	a = m.M
	aL = zJ
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL == 0 {
		d1 = ao
		d2 = gf
		d3 = ge
		goto D
	}
	o9 = 0
	pa = Fn9641(m, ao, aL)
	a = m.M
	if pa < o9 {
		d1 = ao
		d2 = gf
		d3 = o9
		goto D
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pb {
		goto cA
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pc
	if pc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cA:
	pd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pd {
		goto cB
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = pe
	if pe != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cB:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	if pa == gg {
		goto hn
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[347])))
	dN = 0
	o = Fn9463(m, zM, dN, dN, dN, dN)
	a = m.M
	if o != 0 {
		goto ho
	}
	d5 = 1801
	d6 = gg
	goto C
D:
	rh = 0
	aT = d1
	aU = d2
	aV = d3
	aW = rh
	aX = rh
	goto k
au:
	rg = 0
	p = l3
	q = f
	r = o
	J = gW
	s = k
	t = Q
	u = o
	v = rg
	w = gX
	x = gY
	y = rg
	goto c
av:
	gW = pi
	gX = gV
	gY = 0
	goto au
cC:
	gW = gp
	gX = 0
	gY = gq
	goto au
aw:
	gZ = 1808
	g0 = dQ
	g1 = 0
	g2 = U
	goto as
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	qh = 0
	if aO == qh {
		goto cE
	}
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[348])))
	bt = Fn9465(m, AD)
	a = m.M
	if bt == 0 {
		goto cE
	}
	qi = Fn9710(m, aO, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qi
	if qi != 0 {
		goto hp
	}
	rd = 0
	re = bt
hq:
	rf = 0
	p = l3
	q = f
	r = rf
	J = 1812
	s = k
	t = Q
	u = aq
	v = rf
	w = qh
	x = rd
	y = re
	goto c
hr:
	AB = m.Env.PyObject_GetAttr(m, c, pT)
	a = m.M
	aO = AB
	goto cD
hn:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	gu = 1807
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[316])))
	U = Fn9465(m, Ak)
	a = m.M
	if U == dQ {
		cY = gu
		cZ = dQ
		goto q
	}
	Al = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[337])))
	Am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if pW == 0 {
		goto hs
	}
	An = m.T0[pW].(func(*base.Module, int32, int32) int32)(m, c, pV)
	a = m.M
	dR = An
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	if dR == 0 {
		goto aw
	}
	Ap = m.G1
	dS = m.Env.PyObject_Repr(m, dR)
	a = m.M
	if dS == 0 {
		goto aw
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[341])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	As = m.G10
	if Ar == As {
		ar = dS
		goto hu
	}
	pX = Fn9702(m, dS, Aq)
	a = m.M
	if pX == 0 {
		goto aw
	}
	ar = pX
hu:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pY = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pY {
		goto cF
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = pZ
	if pZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cF:
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p0
	p1 = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = At
	Au = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	p2 = 40
	Av = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	p4 = Fn9703(m, b+p2, 3, Av+p2, p3<<25>>31+int32(uint32(p3)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p4
	if p4 != 0 {
		goto hv
	}
	aT = ar
	aU = 1808
	aV = p0
	aW = 0
	aX = U
	goto k
r:
	Ag = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[328])))
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(Ah)+72))
	if pU == 0 {
		goto hr
	}
	Ai = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, c, pT)
	a = m.M
	aO = Ai
	goto cD
hf:
	zx = m.Env.PyObject_GetAttr(m, c, oQ)
	a = m.M
	aJ = zx
	goto hg
hh:
	zC = m.Env.PyObject_GetAttr(m, c, oW)
	a = m.M
	aK = zC
	goto hi
hj:
	zG = m.Env.PyObject_GetAttr(m, c, o5)
	a = m.M
	ao = zG
	goto hk
hl:
	zK = m.Env.PyObject_GetAttr(m, c, o7)
	a = m.M
	aL = zK
	goto hm
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pf {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = pf + 1
hw:
	zN = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[337])))
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if ph == 0 {
		goto hx
	}
	zP = m.T0[ph].(func(*base.Module, int32, int32) int32)(m, c, pg)
	a = m.M
	dO = zP
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	gh = 0
	pi = 1803
	if dO == gh {
		gV = gh
		goto av
	}
	zR = m.G1
	dP = m.Env.PyObject_Repr(m, dO)
	a = m.M
	if dP != 0 {
		goto hz
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	gW = pi
	gX = gi
	gY = gi
	goto au
hx:
	zQ = m.Env.PyObject_GetAttr(m, c, pg)
	a = m.M
	dO = zQ
	goto hy
hz:
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[341])))
	zT = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	zU = m.G10
	if zT != zU {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
hB:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < pk {
		goto cG
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = pl
	if pl != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cG:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	pm = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zW
	pn = 40
	zX = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	po = *(*int32)(unsafe.Add(a, uint32(gl)+16))
	pp = Fn9703(m, b+pn, 3, zX+pn, po<<25>>31+int32(uint32(po)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pp
	if pp == gk {
		gV = gk
		goto av
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pq = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pq {
		goto cH
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pr
	if pr != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cH:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gn
	gp = 1805
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[351])))
	ap = Fn9465(m, zZ)
	a = m.M
	if ap != 0 {
		goto hC
	}
	ps = 0
	pv = ps
	pw = ps
hD:
	p = l3
	q = f
	r = o
	J = gp
	s = k
	t = Q
	u = o
	v = gn
	w = pv
	x = pw
	y = 0
	goto c
hA:
	pj = Fn9702(m, dP, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pj
	if pj == 0 {
		gV = gh
		goto av
	}
	goto hB
hE:
	px = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < px {
		goto cI
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = py
	if py != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	pz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pz {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pz + 1
hF:
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[352])))
	cO = Fn9465(m, z5)
	a = m.M
	if cO != 0 {
		goto hG
	}
	p = l3
	q = f
	r = o
	J = gp
	s = k
	t = Q
	u = o
	v = gn
	w = 0
	x = D
	y = D
	goto c
hC:
	z0 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[353])))
	z1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(z1)+72))
	if pu == 0 {
		goto hH
	}
	z2 = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, ap, pt)
	a = m.M
	D = z2
hI:
	if D != 0 {
		goto hE
	}
	pv = ap
	pw = 0
	goto hD
hH:
	z3 = m.Env.PyObject_GetAttr(m, ap, pt)
	a = m.M
	D = z3
	goto hI
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	z8 = m.Env.PyObject_VectorcallMethod(m, z7, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z8
	pA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pA {
		goto cJ
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pB
	if pB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cJ:
	pC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pC {
		goto cK
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pD
	if pD != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cK:
	pE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pE {
		goto cL
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pF
	if pF != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cL:
	gq = 0
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z9 == gq {
		goto cC
	}
	aM = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aM == 0 {
		goto cC
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = Aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Ab
	Ac = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	if cP != 0 {
		goto hJ
	}
	pO = o
	pP = aM
hK:
	pQ = 0
	p = l3
	q = f
	r = pO
	J = 1802
	s = k
	t = Q
	u = o
	v = pQ
	w = pQ
	x = gq
	y = pP
	goto c
hL:
	pR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pR {
		aq = o
		goto r
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pS
	if pS != 0 {
		aq = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = o
	goto r
hJ:
	pG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pG {
		pH = cP
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pG + 1
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pH = Ad
hM:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[356])))
	cQ = m.Env.PyObject_VectorcallMethod(m, Af, b+16, int32(-2147483646), pH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn9445(m, o)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pI = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pI {
		goto cM
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pJ
	if pJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	pK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pK {
		goto cN
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pL
	if pL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cN:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pM {
		goto cO
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = pN
	if pN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cO:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	if cQ != 0 {
		goto hL
	}
	pO = gt
	pP = gt
	goto hK
hs:
	Ao = m.Env.PyObject_GetAttr(m, c, pV)
	a = m.M
	dR = Ao
	goto ht
hv:
	p5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < p5 {
		goto cP
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = p6
	if p6 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cP:
	Aw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Ax = m.G28
	if Aw == Ax {
		goto hN
	}
	aN = U
	dT = -2147483647
	dU = dh
ax:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Az
	bs = Fn9476(m, aN, dU, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	AA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < qb {
		goto cQ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = qc
	if qc != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qd {
		goto cR
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qe
	if qe != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cR:
	if bs == 0 {
		d4 = gu
		goto B
	}
	dV = 0
	Fn9517(m, bs, dV, dV, dV)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qf {
		goto cS
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qg
	if qg != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d5 = gu
	d6 = dV
	goto C
hN:
	gw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gw
	cR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < p7 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = p7 + 1
hO:
	p8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < p8 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = p8 + 1
hP:
	gx = 2
	gy = b + 16
	p9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < p9 {
		aN = cR
		dT = gx
		dU = gy
		goto ax
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = qa
	if qa != 0 {
		aN = cR
		dT = gx
		dU = gy
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aN = cR
	dT = gx
	dU = gy
	goto ax
cE:
	rc = 0
	rd = rc
	re = rc
	goto hq
hp:
	qj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qj {
		goto cT
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qk
	if qk != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ql {
		goto cU
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qm
	if qm != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cU:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	AE = m.G11
	if as == AE {
		goto cV
	}
	AF = m.G12
	if as == AF {
		goto cV
	}
	AG = m.G5
	if as != AG {
		goto hQ
	}
cV:
	AH = m.G11
	qp = base.B2i32(as == AH)
hR:
	if qp == 0 {
		goto hS
	}
	if h4 == 0 {
		goto hT
	}
	AI = m.G11
	qv = base.B2i32(l3 == AI)
hU:
	if qv == 0 {
		goto hV
	}
	l = l3
hW:
	AS = m.G5
	AT = m.G12
	AU = m.G11
	qA = base.B2i32(l == AU) | (base.B2i32(l == AT) | base.B2i32(l == AS))
	if qA != 1 {
		goto hX
	}
	AV = m.G11
	qD = base.B2i32(l == AV)
hY:
	if qD == 0 {
		goto cW
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+87)))
	if AW&8 != 0 {
		goto cW
	}
	AX = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[357])))
	AY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(AY)+72))
	if qF == 0 {
		goto hZ
	}
	AZ = m.T0[qF].(func(*base.Module, int32, int32) int32)(m, dX, qE)
	a = m.M
	ae = AZ
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	gB = 0
	bu = 1817
	if ae == gB {
		aP = bu
		aQ = l
		aR = gB
		goto j
	}
	A1 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[358])))
	A2 = m.G5
	if gC == A2 {
		goto h1
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	A3 = *(*int32)(unsafe.Add(a, uint32(qG)+84))
	A4 = m.G10
	if qG == A4 {
		goto cX
	}
	if A3&268435456 == 0 {
		goto cX
	}
h1:
	A5 = m.Env.PyNumber_Remainder(m, gC, ae)
	a = m.M
	gD = A5
h2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gD
	if gD == 0 {
		aP = bu
		aQ = l
		aR = gB
		goto j
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qH {
		goto cY
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qI
	if qI != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cY:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A7
	A8 = m.G13
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	qJ = Fn9476(m, A9, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qJ
	gF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qK = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < qK {
		gG = qJ
		goto h3
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = qL
	if qL != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
h4:
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gG = Ba
h3:
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qM
	if gG == qM {
		aP = bu
		aQ = l
		aR = gE
		goto j
	}
	bv = 0
	Fn9517(m, gG, bv, bv, bv)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qN {
		bz = bu
		aS = bv
		goto s
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = qO
	if qO != 0 {
		bz = bu
		aS = bv
		goto s
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	bz = bu
	aS = bv
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cU = bz
	cV = l
	cW = 0
	cX = aS
E:
	rb = 0
	p = cV
	q = f
	r = rb
	J = cU
	s = k
	t = Q
	u = aq
	v = as
	w = cW
	x = cX
	y = rb
	goto c
ay:
	gU = 0
	p = l3
	q = f
	r = gU
	J = gS
	s = k
	t = Q
	u = aq
	v = as
	w = gU
	x = gT
	y = gU
	goto c
hQ:
	qn = 0
	qo = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if qn <= qo {
		qp = qo
		goto hR
	}
	gS = 1813
	gT = qn
	goto ay
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn9469(m, di, bh, fa, bi)
	a = m.M
	hj = c
	hk = ra
	hl = at
	hm = f
	hn = d
	ho = e
	hp = k
	hq = Q
	hr = aq
	hs = as
	goto do
j:
	cU = aP
	cV = aQ
	cW = aR
	cX = 0
	goto E
F:
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[359])))
	q0 = Fn9465(m, Bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q0
	gK = 0
	gL = 1824
	if q0 == gK {
		aP = gL
		aQ = at
		aR = gK
		goto j
	}
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[360])))
	by = m.Env.PyNumber_Add(m, l2, Bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if by == 0 {
		aP = gL
		aQ = at
		aR = gK
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Br = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	Bs = m.G28
	if Br == Bs {
		goto h6
	}
	cT = 0
	dZ = -2147483643
	d0 = b + 16 | 4
az:
	Bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Bv = Fn9476(m, Bu, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bv
	Fn9445(m, cT)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < q5 {
		goto cZ
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = q6
	if q6 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cZ:
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q7
	gR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < q8 {
		goto c0
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = q9
	if q9 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ra = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ra != 0 {
		goto h5
	}
	aP = gL
	aQ = at
	aR = q7
	goto j
hS:
	AJ = m.G5
	qs = *(*int32)(unsafe.Add(a, uint32(AJ)))
	if 1073741823 < qs {
		goto h7
	}
	AK = m.G5
	*(*int32)(unsafe.Add(a, uint32(AK))) = qs + 1
h7:
	qt = *(*int32)(unsafe.Add(a, uint32(l3)))
	AL = m.G5
	if 1073741823 < qt {
		at = AL
		goto F
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qu
	AM = m.G5
	if qu != 0 {
		at = AM
		goto F
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	AN = m.G5
	at = AN
	goto F
hT:
	qq = 0
	qr = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if qq <= qr {
		qv = qr
		goto hU
	}
	gS = 1814
	gT = qq
	goto ay
hV:
	AO = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[361])))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	AP = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if qx == 0 {
		goto h8
	}
	AQ = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, gA, qw)
	a = m.M
	dW = AQ
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	if dW != 0 {
		goto ia
	}
	gS = 1815
	gT = 0
	goto ay
h8:
	AR = m.Env.PyObject_GetAttr(m, gA, qw)
	a = m.M
	dW = AR
	goto h9
ia:
	qy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < qy {
		goto c1
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qz
	if qz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = dW
	goto hW
hX:
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if qB <= qC {
		qD = qC
		goto hY
	}
	cU = 1816
	cV = l
	cW = 0
	cX = qB
	goto E
cW:
	if qA == 0 {
		goto ib
	}
	Bb = m.G11
	qR = base.B2i32(l == Bb)
ic:
	if qR != 0 {
		at = l
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Bc = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[362])))
	Bd = m.G5
	if gI == Bd {
		goto id
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(qS)+84))
	Bf = m.G10
	if qS == Bf {
		goto c2
	}
	if Be&268435456 == 0 {
		goto c2
	}
id:
	Bg = m.Env.PyNumber_Remainder(m, gI, l1)
	a = m.M
	bw = Bg
ie:
	if bw != 0 {
		goto ig
	}
	qT = 0
	cU = 1820
	cV = l
	cW = qT
	cX = qT
	goto E
hZ:
	A0 = m.Env.PyObject_GetAttr(m, dX, qE)
	a = m.M
	ae = A0
	goto h0
cX:
	A6 = m.Env.PyUnicode_Format(m, gC, ae)
	a = m.M
	gD = A6
	goto h2
ib:
	qP = 0
	qQ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if qP <= qQ {
		qR = qQ
		goto ic
	}
	cU = 1818
	cV = l
	cW = 0
	cX = qP
	goto E
c2:
	Bh = m.Env.PyUnicode_Format(m, gI, l1)
	a = m.M
	bw = Bh
	goto ie
ig:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	Bj = m.G6
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bl = Fn9476(m, Bk, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, Bm)
	a = m.M
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qV {
		goto c3
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qW
	if qW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c3:
	dY = 1819
	qX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if qX == 0 {
		aP = dY
		aQ = l
		aR = qU
		goto j
	}
	bx = 0
	Fn9517(m, qX, bx, bx, bx)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qY = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qY {
		bz = dY
		aS = bx
		goto s
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qZ
	if qZ != 0 {
		bz = dY
		aS = bx
		goto s
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	bz = dY
	aS = bx
	goto s
h6:
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < q1 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = q1 + 1
ih:
	q2 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < q2 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = q2 + 1
ii:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gN
	gP = 6
	gQ = b + 16
	q3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < q3 {
		cT = cS
		dZ = gP
		d0 = gQ
		goto az
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = q4
	if q4 != 0 {
		cT = cS
		dZ = gP
		d0 = gQ
		goto az
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	cT = cS
	dZ = gP
	d0 = gQ
	goto az
dA:
	rW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rW {
		goto c4
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rX
	if rX != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
c4:
	rY = m.Env.PyThreadState_Get(m)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eh == 0 {
		goto c5
	}
	By = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if By == bC {
		goto c5
	}
	Bz = m.Env.PyException_SetTraceback(m, eh, bC)
	a = m.M
c5:
	ei = *(*int32)(unsafe.Add(a, uint32(rY)+88))
	*(*int32)(unsafe.Add(a, uint32(rY)+88)) = eh
	if ei == 0 {
		goto aA
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rZ {
		goto aA
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r0
	if r0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aA:
	if eg == 0 {
		goto aB
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < r1 {
		goto aB
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = r2
	if r2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aB:
	if bC == 0 {
		goto aC
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < r3 {
		goto aC
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = r4
	if r4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aC:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	c6 = 1827
	goto dB
}
