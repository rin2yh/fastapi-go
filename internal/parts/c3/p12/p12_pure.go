//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p11"
	"unsafe"
)

func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn10674(m *base.Module, l0 int32) int32 {
	a := m.M
	var DI, b, DJ, jc, DK, DL, DM, jd, je, gL, he, jf, jg, jh, ji, jj int32
	var jk, hf, DN, DO, DP, DQ, hg, jl, hh, jm, DR, jn, hi, DS, jo, DT int32
	var jp, jq, jr, js, jt, ju, jv, hj, aB, e2, jw, jx, hk, DU, DV, d4 int32
	var gM, cW, DW, DX, jy, jz, DY, jA, jB, hl, e3, DZ, D0, hm, gN, hn int32
	var ho, gO, gP, hp, hq, gQ, hr, D1, jC, jD, gR, D2, gS, jE, jF, D3 int32
	var jG, jH, hs, gT, jI, D4, jJ, jK, ht, hu, jL, jM, jN, jO, jP, hv int32
	var hw, D5, D6, D7, jQ, bo, D8, jR, D9, jS, d5, Ea, jT, Eb, jU, Ec int32
	var jV, Ed, jW, Ee, jX, Ef, Eg, jY, e4, jZ, j0, j1, j2, Eh, Ei, j3 int32
	var Ej, Ek, hx, El, j4, Em, En, Eo, hy, Ep, Eq, Er, Es, hz, Et, Eu int32
	var j5, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI, EJ int32
	var EK, j6, EL, e, EM, cX, j7, EN, j8, d6, j9, EO, EP, EQ, ka, kb int32
	var kc, kd, hA, ER, ES, d7, ke, ET, EU, EV, kf, kg, hB, EW, EX, d8 int32
	var kh, EY, EZ, E0, ki, kj, hC, E1, E2, d9, kk, E3, E4, E5, kl, km int32
	var hD, E6, E7, ea, kn, E8, E9, Fa, ko, kp, hE, Fb, Fc, eb, kq, Fd int32
	var Fe, Ff, kr, ks, hF, Fg, Fh, ec, kt, Fi, Fj, Fk, ku, kv, T, Fl int32
	var Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB int32
	var ed, kw, kx, FC, FD, FE, ky, kz, U, FF, FG, FH, FI, FJ, FK, FL int32
	var FM, FN, FO, FP, FQ, FR, FS, FT, FU, FV, FW, ee, kA, kB, FX, FY int32
	var FZ, kC, kD, E, F0, F1, F2, F3, F4, F5, F6, F7, F8, F9, Ga, Gb int32
	var Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, ef, kE, kF, Gn, Go int32
	var Gp, kG, kH, aC, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var eg, kI, kJ, GC, GD, GE, kK, kL, bc, GF, GG, GH, GI, GJ, GK, GL int32
	var GM, GN, GO, eh, kM, kN, GP, GQ, GR, kO, kP, a7, GS, GT, GU, GV int32
	var GW, GX, GY, GZ, G4, ei, kQ, kR, Ha, Hb, Hc, kS, kT, aL, Hd, He int32
	var Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, ej, kU, kV, Hq, Hr int32
	var Hs, kW, kX, hG, Ht, Hu, Hv, Hw, hH, Hx, Hy, Hz, HA, hI, HB, HC int32
	var HD, ek, kY, kZ, HE, HF, HG, k0, k1, k2, e5, HH, HI, HJ, HK, cY int32
	var HL, k3, HM, HN, HO, k4, k5, hJ, HP, HQ, HR, HS, hK, HT, HU, HV int32
	var HW, k6, e6, HX, HY, HZ, H0, cZ, H1, k7, H2, H3, H4, k8, k9, gU int32
	var e7, H5, H6, H7, H8, aD, H9, Ia, Ib, la, lb, hL, Ic, Id, lc, Ie int32
	var If, Ig, ld, Ih, Ii, le, lf, Ij, Ik, Il, lg, lh, gV, e8, Im, In int32
	var Io, Ip, aE, Iq, Ir, Is, li, lj, hM, It, Iu, lk, Iv, Iw, Ix, ll int32
	var Iy, Iz, lm, ln, IA, IB, IC, lo, lp, gW, e9, ID, IE, IF, IG, c0 int32
	var IH, lq, II, IJ, IK, lr, ls, IL, IM, aF, gX, a8, hN, lt, IN, IO int32
	var am, IP, lu, lv, IQ, IR, IS, IT, lw, lx, ly, IU, IV, lz, lA, lB int32
	var fa, IW, IX, IY, IZ, bp, I0, I1, hO, lC, I2, I3, I4, lD, I5, I6 int32
	var lE, lF, lG, I7, I8, c1, I9, lH, Ja, Jb, Jc, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, Jd, Je, au, fb, hP, aU, hQ, lQ, Jf, Jg, X, Jh, lR int32
	var lS, Ji, Jj, Jk, Jl, lT, lU, lV, Jm, Jn, lW, lX, hR, fc, Jo, Jp int32
	var Jq, Jr, bq, Js, Jt, hS, lY, Ju, Jv, Jw, lZ, Jx, Jy, l1, l2, l3 int32
	var Jz, JA, c2, JB, l4, JC, JD, JE, l5, l6, l7, l8, l9, ma, mb, mc int32
	var JF, JG, V, fd, hT, an, hU, md, JH, JI, q, JJ, me, mf, JK, JL int32
	var JM, JN, mg, mh, mi, JO, JP, mj, mk, hV, fe, JQ, JR, JS, JT, el int32
	var JU, ml, JV, JW, c3, mm, mn, JX, JY, JZ, mo, J0, J1, mp, mq, mr int32
	var hW, ff, J2, J3, J4, J5, em, J6, ms, J7, J8, c4, mt, mu, J9, Ka int32
	var Kb, mv, Kc, Kd, mw, mx, my, hX, fg, Ke, Kf, Kg, Kh, en, Ki, mz int32
	var Kj, Kk, c5, mA, mB, Kl, Km, Kn, mC, Ko, Kp, mD, mE, mF, hY, fh int32
	var Kq, Kr, Ks, Kt, eo, Ku, mG, Kv, Kw, c6, mH, mI, Kx, Ky, Kz, mJ int32
	var KA, KB, mK, mL, mM, KC, KD, bV, KE, mN, KF, mO, KG, KH, c7, mP int32
	var mQ, c8, mR, mS, KI, KJ, KK, mT, KL, KM, mU, mV, mW, KN, KO, c9 int32
	var KP, mX, KQ, KR, KS, mY, mZ, m0, m1, m2, m3, m4, m5, KT, KU, da int32
	var m6, hZ, KV, KW, ep, ao, m7, m8, m9, na, nb, ap, nc, nd, fi, aM int32
	var ne, nf, KX, ng, N, KY, KZ, nh, ni, K0, K1, nj, nk, nl, K2, K3 int32
	var nm, nn, h0, fj, K4, K5, K6, K7, eq, K8, no, K9, La, db, np, nq int32
	var Lb, Lc, Ld, nr, Le, Lf, ns, nt, nu, h1, fk, Lg, Lh, Li, Lj, er int32
	var Lk, nv, Ll, Lm, dc, nw, nx, Ln, Lo, Lp, ny, Lq, Lr, nz, nA, nB int32
	var Ls, Lt, dd, Lu, nC, Lv, Lw, Lx, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var Ly, Lz, de, nL, h2, LA, LB, es, Y, nM, nN, nO, nP, nQ, Z, nR int32
	var nS, fl, aG, nT, nU, LC, nV, L, LD, LE, nW, nX, LF, LG, nY, nZ int32
	var n0, LH, LI, n1, n2, h3, fm, LJ, LK, LL, LM, et, LN, n3, LO, LP int32
	var df, n4, n5, LQ, LR, LS, n6, LT, LU, n7, n8, n9, h4, fn, LV, LW int32
	var LX, LY, eu, LZ, oa, L0, L3, dg, ob, oc, L5, L7, Ma, od, Mb, Mc int32
	var oe, of, og, oh, Md, Me, dh, Mf, oi, Mg, Mh, Mi, oj, ok, ol, om int32
	var on, oo, op, oq, Mj, Mk, ev, h5, h6, Ml, Mm, di, or, ew, os, ot int32
	var ou, ov, ow, ox, oy, oz, Mn, Mo, Mp, oA, oB, oC, Mq, Mr, Ms, Mt int32
	var oD, h7, Mu, oE, Mv, r, h8, oF, av, oG, Mw, Mx, oH, oI, oJ, My int32
	var Mz, oK, oL, oM, fo, MA, MB, MC, MD, br, ME, MF, MG, MH, MI, oN int32
	var MJ, MK, oO, oP, oQ, oR, fp, ML, MM, MN, MO, bs, MP, MQ, MR, MS int32
	var MT, oS, MU, MV, oT, oU, oV, oW, fq, MW, MX, MY, MZ, bW, M0, M1 int32
	var M2, M3, oX, M4, M5, oY, oZ, o0, o1, fr, M6, M7, M8, M9, bX, Na int32
	var Nb, Nc, Nd, o2, Ne, Nf, o3, o4, o5, o6, fs, Ng, Nh, Ni, Nj, bt int32
	var Nk, Nl, Nm, Nn, No, o7, Np, Nq, o8, o9, pa, pb, Nr, Ns, Nt, bY int32
	var Nu, pc, pd, pe, pf, Nv, Nw, Nx, pg, ph, pi, pj, Ny, Nz, bZ, h9 int32
	var NA, NB, ex, NC, ND, ey, pk, pl, pm, aa, pn, po, pp, pq, pr, aw int32
	var ps, pt, pu, ft, aV, pv, pw, NE, px, ab, NF, NG, py, pz, NH, NI int32
	var pA, pB, pC, NJ, NK, pD, pE, fu, NL, NM, NN, NO, b0, NP, NQ, NR int32
	var NS, pF, NT, NU, pG, pH, pI, NV, NW, dj, NX, pJ, NY, NZ, N0, pK int32
	var pL, pM, pN, pO, pP, pQ, pR, N1, N2, b1, ia, N3, N4, ez, N5, N6 int32
	var pS, eA, pT, pU, aq, pV, pW, pX, pY, pZ, ax, p0, p1, fv, aW, p2 int32
	var p3, N7, ac, N8, N9, p4, p5, Oa, Ob, p6, p7, p8, Oc, Od, p9, qa int32
	var ib, fw, Oe, Of, Og, Oh, b2, Oi, Oj, Ok, Ol, qb, Om, On, qc, qd int32
	var qe, Oo, Op, dk, Oq, qf, Or, Os, Ot, qg, qh, qi, qj, qk, ql, qm int32
	var qn, Ou, Ov, b3, ic, Ow, Ox, eB, qo, Oy, Oz, eC, qp, qq, ad, qr int32
	var qs, qt, qu, qv, ay, qw, qx, fx, aX, qy, qz, OA, ae, OB, OC, qA int32
	var qB, OD, OE, qC, qD, qE, OF, OG, qF, qG, fy, OH, OI, OJ, OK, b4 int32
	var OL, OM, ON, OO, qH, OP, OQ, qI, qJ, qK, OR, OS, dl, OT, qL, OU int32
	var OV, OW, qM, qN, qO, qP, qQ, qR, qS, qT, OX, OY, b5, qU, qV, qW int32
	var OZ, qX, O0, O1, qY, id, qZ, q0, O2, O3, b6, O4, q1, O5, q2, O6 int32
	var O7, bu, q3, q4, q5, q6, q7, O8, q8, O9, Pa, q9, ie, ra, rb, Pb int32
	var Pc, b7, Pd, rc, Pe, rd, Pf, Pg, bv, re, rf, rg, rh, ri, Ph, rj int32
	var Pi, Pj, rk, rl, rm, rn, Pk, Pl, b8, ro, rp, rq, Pm, rr, Pn, Po int32
	var rs, ig, rt, ru, Pp, Pq, b9, Pr, rv, Ps, rw, Pt, Pu, bw, rx, ry int32
	var rz, rA, rB, Pv, rC, Pw, Px, rD, ih, rE, rF, Py, Pz, ca, PA, rG int32
	var PB, rH, PC, PD, bx, rI, rJ, rK, rL, rM, PE, rN, PF, PG, rO, ii int32
	var rP, rQ, PH, PI, cb, PJ, rR, PK, rS, PL, PM, by, rT, rU, rV, rW int32
	var rX, PN, rY, PO, PP, rZ, ij, r0, r1, PQ, PR, cc, PS, r2, PT, r3 int32
	var PU, PV, bz, r4, r5, r6, r7, r8, PW, r9, PX, PY, sa, ik, sb, sc int32
	var PZ, P0, cd, P1, sd, P2, se, P3, P4, bA, sf, sg, sh, si, sj, P5 int32
	var sk, P6, P7, sl, sm, sn, so, P8, P9, ce, sp, sq, sr, Qa, ss, Qb int32
	var Qc, st, il, su, sv, Qd, Qe, cf, Qf, sw, Qg, sx, Qh, Qi, bB, sy int32
	var sz, Qj, sA, Qk, sB, Ql, Qm, bd, sC, sD, Qn, Qo, cg, Qp, sE, Qq int32
	var sF, Qr, Qs, bC, sG, sH, Qt, sI, Qu, sJ, Qv, Qw, sK, sL, sM, sN int32
	var sO, sP, Qx, Qy, ch, Qz, sQ, QA, sR, QB, QC, bD, sS, sT, QD, sU int32
	var QE, sV, QF, QG, be, sW, sX, sY, QH, QI, ci, QJ, sZ, QK, s0, QL int32
	var QM, bE, s1, s2, s3, QN, s4, QO, s5, QP, QQ, s6, s7, s8, s9, ta int32
	var tb, QR, QS, cj, QT, tc, QU, td, QV, QW, bF, te, tf, QX, tg, QY int32
	var th, QZ, Q0, bf, ti, tj, im, Q1, Q2, ck, in, Q3, tk, Q4, tl, Q5 int32
	var Q6, bG, tm, tn, Q7, to, Q8, tp, Q9, Ra, tq, tr, ts, tt, tu, tv int32
	var Rb, Rc, cl, Rd, tw, Re, tx, Rf, Rg, bH, ty, tz, tA, tB, tC, Rh int32
	var tD, Ri, Rj, tE, io, tF, tG, Rk, Rl, cm, Rm, tH, Rn, tI, Ro, Rp int32
	var bI, tJ, tK, Rq, tL, Rr, tM, Rs, Rt, bg, tN, tO, ip, iq, Ru, Rv int32
	var cn, Rw, tP, Rx, tQ, Ry, Rz, bJ, tR, tS, RA, tT, RB, tU, RC, RD int32
	var tV, tW, tX, tY, tZ, t0, RE, RF, co, RG, t1, RH, t2, RI, RJ, bK int32
	var t3, t4, RK, t5, RL, t6, RM, RN, bh, t7, t8, RO, RP, cp, RQ, t9 int32
	var RR, ua, RS, RT, bL, ub, uc, RU, ud, RV, ue, RW, RX, uf, ug, uh int32
	var ui, uj, uk, RY, RZ, eD, ir, ul, R0, R1, R2, um, un, R3, R4, dm int32
	var R5, R6, eE, af, uo, up, uq, ur, us, ut, gY, az, uu, uv, uw, aY int32
	var ux, uy, R7, uz, ag, R8, R9, uA, uB, Sa, Sb, uC, uD, uE, Sc, Sd int32
	var uF, uG, Se, Sf, uH, uI, uJ, Sg, Sh, uK, is, Si, Sj, dn, Sk, uL int32
	var uM, Sl, Sm, Sn, uN, uO, uP, uQ, uR, uS, uT, uU, So, Sp, do, Sq int32
	var Sr, eF, ah, uV, uW, uX, uY, uZ, u0, it, aH, u1, u2, a9, u3, u4 int32
	var Ss, u5, aN, u6, St, Su, u7, u8, Sv, Sw, u9, va, vb, Sx, Sy, vc int32
	var iu, vd, Sz, SA, dp, SB, ve, SC, SD, SE, vf, vg, vh, vi, vj, vk int32
	var vl, vm, SF, SG, dq, SH, SI, eG, ar, vn, vo, vp, vq, vr, vs, gZ int32
	var aO, vt, vu, bi, vv, vw, SJ, vx, aZ, SK, SL, vy, vz, SM, SN, vA int32
	var vB, vC, SO, SP, vD, vE, SQ, SR, dr, SS, vF, vG, ST, SU, SV, vH int32
	var vI, vJ, vK, vL, vM, vN, vO, SW, SX, ds, SY, SZ, eH, ai, vP, vQ int32
	var vR, vS, vT, vU, iv, aA, vV, vW, a0, vX, vY, S0, aj, vZ, S1, S2 int32
	var v0, v1, S3, S4, v2, v3, v4, S5, S6, v5, v6, S7, S8, v7, v8, v9 int32
	var S9, Ta, wa, iw, wb, Tb, Tc, dt, Td, wc, Te, Tf, Tg, wd, we, wf int32
	var wg, wh, wi, wj, wk, Th, Ti, du, Tj, Tk, eI, as, wl, wm, wn, wo int32
	var wp, wq, g0, aP, wr, ws, bj, wt, wu, Tl, wv, a1, Tm, Tn, ww, wx int32
	var To, Tp, wy, wz, wA, Tq, Tr, wB, wC, Ts, Tt, dv, Tu, wD, wE, Tv int32
	var Tw, Tx, wF, wG, wH, wI, wJ, wK, wL, wM, Ty, Tz, dw, TA, TB, eJ int32
	var ak, wN, wO, wP, wQ, wR, wS, ix, aI, wT, wU, ba, wV, wW, TC, aQ int32
	var wX, TD, TE, wY, wZ, TF, TG, w0, w1, w2, TH, TI, w3, iy, w4, TJ int32
	var TK, dx, TL, w5, TM, TN, TO, w6, w7, w8, w9, xa, xb, xc, xd, xe int32
	var fz, TP, TQ, TR, TS, dy, TT, xf, TU, TV, TW, xg, xh, TX, TY, fA int32
	var g1, xi, xj, xk, xl, xm, xn, iz, TZ, xo, T1, T2, xp, fB, T3, T4 int32
	var T5, T6, bk, T7, T8, T9, xq, xr, Ua, Ub, xs, Uc, Ud, xt, Ue, Uf int32
	var Ug, xu, xv, fC, Uh, Ui, Uj, Uk, cq, Ul, Um, iA, xw, xx, xy, Un int32
	var Uo, Up, xz, xA, fD, Uq, Ur, Us, Ut, cr, Uu, Uv, iB, xB, xC, xD int32
	var Uw, Ux, Uy, xE, xF, fE, Uz, UA, UB, UC, cs, UD, UE, iC, xG, xH int32
	var xI, UF, UG, UH, xJ, xK, xL, fF, UI, UJ, UK, UL, dz, UM, xM, UN int32
	var UO, UP, xN, xO, xP, fG, UQ, UR, US, UT, dA, UU, xQ, UV, UW, UX int32
	var xR, xS, xT, fH, UY, UZ, U0, U1, dB, U2, xU, U3, U4, U5, xV, xW int32
	var U6, U7, ct, U8, xX, U9, xY, Va, Vb, dC, xZ, x0, Vc, Vd, dD, x1 int32
	var cu, x2, x3, x4, x5, x6, x7, fI, Ve, x8, Vf, Vg, Vh, bb, Vi, iD int32
	var Vj, Vk, x9, Vl, Vm, ya, Vn, Vo, eK, yb, yc, yd, ye, yf, yg, Vp int32
	var Vq, Vr, yh, yi, fJ, Vs, Vt, Vu, Vv, cv, Vw, Vx, iE, yj, yk, yl int32
	var Vy, Vz, VA, ym, yn, fK, VB, VC, VD, VE, bl, VF, VG, VH, yo, yp int32
	var VI, VJ, yq, VK, VL, yr, VM, VN, VO, ys, yt, fL, VP, VQ, VR, VS int32
	var bm, VT, VU, VV, yu, yv, VW, VX, yw, VY, VZ, yx, V0, V1, V2, yy int32
	var yz, yA, fM, V3, V4, V5, V6, dE, V7, yB, V8, V9, Wa, yC, yD, fN int32
	var Wb, Wc, Wd, We, cw, Wf, Wg, iF, yE, yF, yG, Wh, Wi, Wj, yH, yI int32
	var fO, Wk, Wl, Wm, Wn, bn, Wo, Wp, Wq, yJ, yK, Wr, Ws, yL, Wt, Wu int32
	var yM, Wv, Ww, Wx, yN, yO, iG, Wy, Wz, WA, WB, yP, WC, WD, WE, WF int32
	var yQ, fP, WG, WH, WI, WJ, dF, WK, yR, WL, WM, WN, yS, yT, bM, yU int32
	var WO, WP, WQ, yV, WR, WS, WT, fQ, WU, yW, WV, WW, WX, cx, WY, fR int32
	var yX, yY, WZ, W0, W1, yZ, y0, W2, W3, cy, W4, y1, W5, y2, W6, W7 int32
	var eL, y3, y4, W8, W9, eM, y5, y6, y7, y8, Xa, Xb, Xc, y9, za, zb int32
	var fS, Xd, Xe, Xf, Xg, dG, Xh, zc, Xi, Xj, Xk, zd, ze, fT, Xl, Xm int32
	var Xn, Xo, cz, Xp, Xq, iH, zf, zg, zh, Xr, Xs, Xt, zi, zj, fU, Xu int32
	var Xv, Xw, Xx, cA, Xy, Xz, iI, zk, zl, zm, XA, XB, XC, zn, zo, bN int32
	var zp, zq, XD, XE, XF, fV, XG, zr, XH, XI, XJ, bO, XK, XL, iJ, zs int32
	var fW, zt, zu, XM, XN, XO, zv, zw, fX, XP, XQ, XR, XS, cB, XT, XU int32
	var iK, zx, zy, zz, XV, XW, XX, zA, zB, iL, XY, XZ, X0, X1, X2, X3 int32
	var fY, X4, eN, zC, zD, fZ, zE, X5, X6, X7, g2, zF, zG, X8, al, zH int32
	var g3, W, iM, zI, zJ, at, iN, iO, zK, X9, Ya, K, Yb, Yc, zL, zM int32
	var zN, zO, f0, Yd, Ye, Yf, Yg, cC, Yh, Yi, Yj, Yk, zP, Yl, Ym, zQ int32
	var zR, zS, zT, zU, f1, Yn, Yo, Yp, Yq, cD, Yr, Ys, Yt, Yu, zV, Yv int32
	var Yw, zW, zX, zY, zZ, z0, f2, Yx, Yy, Yz, YA, cE, YB, YC, YD, YE int32
	var z1, YF, YG, z2, z3, z4, z5, YH, YI, dH, YJ, z6, z7, YK, YL, YM int32
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, f3, YN, YO, YP, YQ, cF, YR, YS int32
	var iP, Ag, Ah, Ai, YT, YU, YV, Aj, Ak, f4, YW, YX, YY, YZ, cG, Y0 int32
	var Y1, iQ, Al, Am, An, Y2, Y3, Y4, Ao, Ap, Y5, Y6, cH, Y7, Aq, Y8 int32
	var Ar, Y9, Za, dI, As, At, Au, f5, Zb, Zc, Zd, Ze, eO, Zf, eP, Av int32
	var Aw, Ax, Ay, Az, AA, Zg, Zh, Zi, AB, AC, f6, Zj, Zk, Zl, Zm, cI int32
	var Zn, Zo, iR, AD, AE, AF, Zp, Zq, Zr, AG, AH, iS, f7, Zs, Zt, Zu int32
	var Zv, a2, Zw, Zx, Zy, AI, AJ, AK, Zz, ZA, AL, ZB, ZC, AM, ZD, ZE int32
	var ZF, AN, AO, AP, f8, ZG, ZH, ZI, ZJ, dJ, ZK, AQ, ZL, ZM, ZN, AR int32
	var AS, AT, f9, ZO, ZP, ZQ, ZR, dK, ZS, AU, ZT, ZU, ZV, AV, AW, AX int32
	var ga, ZW, ZX, ZY, ZZ, dL, Z0, AY, Z1, Z2, Z3, AZ, A0, A1, gb, Z4 int32
	var Z5, Z6, Z7, dM, Z8, A2, Z9, aaa, aab, A3, A4, A5, aac, aad, aae, aaf int32
	var gc, aag, aah, aai, aaj, dN, aak, A6, A7, aal, aam, aan, A8, A9, Ba, gd int32
	var aao, aap, aaq, aar, dO, aas, Bb, aat, aau, aav, Bc, Bd, Be, aaw, aax, aay int32
	var aaz, ge, aaA, aaB, aaC, aaD, dP, aaE, Bf, Bg, aaF, aaG, aaH, Bh, Bi, Bj int32
	var gf, aaI, aaJ, aaK, aaL, dQ, aaM, Bk, aaN, aaO, aaP, Bl, Bm, Bn, gg, aaQ int32
	var aaR, aaS, aaT, dR, aaU, Bo, aaV, aaW, aaX, Bp, Bq, Br, gh, aaY, aaZ, aa0 int32
	var aa1, dS, aa2, Bs, aa3, aa4, aa5, Bt, Bu, Bv, gi, aa6, aa7, aa8, aa9, dT int32
	var aba, Bw, abb, abc, abd, Bx, By, Bz, gj, abe, abf, abg, abh, dU, abi, BA int32
	var abj, abk, abl, BB, BC, BD, abm, abn, abo, abp, gk, abq, abr, abs, abt, dV int32
	var abu, BE, BF, abv, abw, abx, BG, BH, gl, aby, abz, abA, abB, cJ, abC, abD int32
	var iT, BI, BJ, BK, abE, abF, abG, BL, BM, gm, abH, abI, abJ, abK, cK, abL int32
	var abM, iU, BN, BO, BP, abN, abO, abP, BQ, BR, BS, gn, abQ, abR, abS, abT int32
	var dW, abU, BT, abV, abW, abX, BU, BV, BW, gp, abY, abZ, ab0, ab1, dX, ab2 int32
	var BX, ab3, ab4, ab5, BY, BZ, B0, gq, ab6, ab7, ab8, ab9, dY, aca, B1, acb int32
	var acc, acd, B2, B3, B4, gr, ace, acf, acg, ach, dZ, aci, B5, acj, ack, acl int32
	var B6, B7, B8, gs, acm, acn, aco, acp, d0, acq, B9, acr, acs, act, Ca, Cb int32
	var Cc, gt, acu, acv, acw, acx, d1, acy, Cd, acz, acA, acB, Ce, Cf, Cg, gu int32
	var acC, acD, acE, acF, d2, acG, Ch, acH, acI, acJ, Ci, Cj, Ck, gv, acK, acL int32
	var acM, acN, d3, acO, Cl, acP, acQ, acR, Cm, Cn, eQ, Co, Cp, acS, acT, acU int32
	var Cq, Cr, cL, cM, cN, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, iV, CA, cO int32
	var cP, cQ, cR, cS, CB, CC, gw, gx, s, t, u, CD, aJ, aK, CE, CF int32
	var CG, CH, CI, iW, iX, iY, CJ, CK, CL, g4, g5, g6, g7, CM, CN, CO int32
	var CP, CQ, CR, CS, CT, CU, CV, CW, CX, CY, CZ, C0, F, G, H, I int32
	var J, C1, C2, C3, iZ, C4, cT, cU, cV, C5, gy, gz, gA, gB, i0, C6 int32
	var i1, C7, aR, aS, aT, C8, C9, i2, a3, a4, a5, a6, Da, i3, Db, Dc int32
	var i4, Dd, i5, De, i6, Df, i7, Dg, eR, eS, eT, eU, Dh, Di, Dj, Dk int32
	var Dl, g8, g9, f, g, h, Dm, v, w, x, y, z, Dn, j, i, k int32
	var l, n, o, p, Do, Dp, bP, bQ, bR, bS, bT, bU, Dq, Dr, eV, eW int32
	var eX, eY, eZ, O, P, Q, R, S, Ds, Dt, gC, gD, gE, gF, A, B int32
	var C, D, Du, Dv, gG, gH, gI, ha, hb, hc, Dw, Dx, e0, e1, gJ, gK int32
	var Dy, Dz, DA, acV, acW, acX, i8, i9, DB, DC, c, d, acY, DD, acZ, ac0 int32
	var ja, DE, hd, ac1, DF, DG, ac2, ac3, ac4, ac5, ac6, ac7, DH, jb int32
	var ac8, ac9, ada, adb, adc, add, ade, adf, adg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DR, HL, H1, H9, Iq, IH, I0, I9, Js, JB, JU, J6, Ki, Ku, KP, K8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Lk, Lu, LN, LZ, Mf, ME, MF, MP, MQ, M0, Na, Nk, Nl, Nu, NP, NX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Oi, Oq, OL, OT, Sk, SB, SS, Td, Tu, TL, TT, T7, Ul, Uu, UD, UM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = UU, U2, Vi, Vw, VF, VT, V7, Wf, Wo, WK, WY, Xh, Xp, Xy, XK, XT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Yh, Yr, YB, YJ, YR, Y0, Zf, Zn, Zw, ZK, ZS, Z0, Z8, aak, aas, aaE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaM, aaU, aa2, aba, abi, abu, abC, abL, abU, ab2, aca, aci, acq, acy, acG, acO
	DI = m.G0
	b = DI - 256
	m.G0 = b
	DJ = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[0])))
	if jc == 0 {
		goto eN
	}
	if jc != l0 {
		goto eO
	}
	jb = 0
P:
	m.G0 = b + 256
	return jb
eN:
	jd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jd {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jd + 1
eP:
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[0]))) = l0
	gL = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1]))) = gL
	he = 0
	if gL != 0 {
		goto eQ
	}
	c = he
	d = 1
a:
	acY = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[0])))
	if DD == 0 {
		goto eR
	}
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[1])))
	if c^1|base.B2i32(ac0 == 0) != 0 {
		hd = DD
		goto eS
	}
	ja = m.G1
	Fn10711(m, ja+53348, d, ja+2414)
	a = m.M
	DE = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[0])))
	if DE == 0 {
		goto m
	}
	hd = DE
eS:
	ac1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[0]))) = 0
	DF = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < DF {
		goto m
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = DG
	if DG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
m:
	ac6 = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[0])))
	if ac7 != 0 {
		goto eT
	}
	DH = -1
eU:
	jb = DH
	goto P
eO:
	DK = m.G1
	DL = m.G6
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	m.Env.PyErr_SetString(m, DM, DK+103234)
	a = m.M
	jb = -1
	goto P
eQ:
	jf = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < jf {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = jf + 1
eV:
	jg = m.G1
	jh = m.Env.PyImport_AddModuleRef(m, jg+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[2]))) = jh
	if jh == 0 {
		c = he
		d = 1
		goto a
	}
	ji = m.G1
	jj = m.Env.PyImport_AddModuleRef(m, ji+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[3]))) = jj
	if jj == 0 {
		c = he
		d = 1
		goto a
	}
	jk = 0
	hf = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[0])))
	DO = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[2])))
	DP = m.Env.PyObject_SetAttrString(m, DN, hf+84169, DO)
	a = m.M
	if !(jk <= DP) {
		c = jk
		d = 1
		goto a
	}
	DQ = m.G7
	hg = *(*int32)(unsafe.Add(a, uint32(DQ)))
	if hg&-65536 == 51314688 {
		goto eW
	}
	jl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(hg) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(hg)>>(uint(jl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh + 53353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hh + 46433
	jm = b + 48
	DR = m.Env.PyOS_snprintf(m, jm, int32(200), hh+68343, b+jl)
	a = m.M
	jn = 1
	hi = 0
	DS = m.Env.PyErr_WarnEx(m, hi, jm, jn)
	a = m.M
	if DS < hi {
		c = hi
		d = jn
		goto a
	}
eW:
	jo = 0
	DT = m.G1
	jp = m.Env.PyTuple_New(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[4]))) = jp
	if jp == 0 {
		c = jo
		d = 1
		goto a
	}
	jq = 0
	jr = m.G1
	js = m.Env.PyBytes_FromStringAndSize(m, jr+104833, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[5]))) = js
	if js == 0 {
		c = jq
		d = 1
		goto a
	}
	jt = 0
	ju = m.G1
	jv = m.Env.PyUnicode_FromStringAndSize(m, ju+104833, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[6]))) = jv
	if jv == 0 {
		c = jt
		d = 1
		goto a
	}
	hj = 0
	aB = m.Env.PyBytes_FromStringAndSize(m, hj, int32(13375))
	a = m.M
	if aB == hj {
		c = hj
		d = 1
		goto a
	}
	e2 = aB + 16
	jw = 0
	jx = jw
	hk = jw
eX:
	DU = m.G1
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(DU+586928+hk))))
	d4 = jx
	gM = DV | 65280
	cW = hk + 1
eY:
	if gM&1 == 0 {
		goto eZ
	}
	DW = m.G1
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(DW+586928+cW))))
	*(*uint8)(unsafe.Add(a, uint32(e2+d4))) = uint8(DX)
	jy = 1
	gO = d4 + jy
	gP = cW + jy
e0:
	if 13375 <= uint32(gO) {
		goto e1
	}
	if gM&512 == 0 {
		jx = gO
		hk = gP
		goto eX
	}
	d4 = gO
	gM = int32(uint32(gM) >> 1)
	cW = gP
	goto eY
e1:
	if gP != 8443 {
		goto e2
	}
	hp = 0
	hq = hp
	gQ = hp
	hr = hp
e3:
	D1 = m.G1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(D1+584752+gQ))))
	jD = 0
	gR = m.Env.PyUnicode_DecodeUTF8(m, e2+hq, jC, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	if gR == jD {
		gS = gR
		goto Q
	}
	if uint32(hr) < 95 {
		gS = gR
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gS = D2
Q:
	if gS != 0 {
		goto e4
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jE {
		goto R
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jF
	if jF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	c = 0
	d = 1
	goto a
eZ:
	jz = cW + 2
	DY = m.G1
	jA = DY + 586928 + cW
	jB = int32(*(*int8)(unsafe.Add(a, uint32(jA))))
	hl = jB & 255
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(jA+1))))
	if jB <= -1 {
		goto e5
	}
	hm = jz
	gN = e3
	hn = hl
S:
	ho = gN + 3
	if ho == 0 {
		goto e6
	}
	base.MemoryCopy(m, e2+d4, e2+(d4-(hn+gN))+-3, ho)
e6:
	gO = ho + d4
	gP = hm
	goto e0
e5:
	if !(base.I32_extend8_s(e3) < 0) {
		hm = jz
		gN = e3 & 31
		hn = e3<<2&384 + hl
		goto S
	}
	DZ = m.G1
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(DZ+586928+cW+2))))
	hm = cW + 3
	gN = D0
	hn = e3<<7&16256 + hl
	goto S
e2:
	acV = m.G1
	acW = m.G6
	acX = *(*int32)(unsafe.Add(a, uint32(acW)))
	m.Env.PyErr_SetString(m, acX, acV+67512)
	a = m.M
	i8 = 0
	i9 = 1
	DB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < DB {
		c = i8
		d = i9
		goto a
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = DC
	if DC != 0 {
		c = i8
		d = i9
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = i8
	d = i9
	goto a
e7:
	hs = jG
	gT = -320
e8:
	jI = m.G1
	D4 = int32(*(*uint16)(unsafe.Add(a, uint32(jI+586608+gT+320))))
	jJ = D4 & 511
	jK = m.Env.PyBytes_FromStringAndSize(m, e2+hs, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jI+967204+gT+2868))) = jK
	if jK != 0 {
		goto e9
	}
	ht = 0
	hu = 1
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jL {
		c = ht
		d = hu
		goto a
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jM
	if jM != 0 {
		c = ht
		d = hu
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = ht
	d = hu
	goto a
e4:
	D3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(D3+967204+gQ+700))) = gS
	jG = hq + jC
	jH = hr + 1
	if jH != 462 {
		hq = jG
		gQ = gQ + 4
		hr = jH
		goto e3
	}
	goto e7
fa:
	jO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jO {
		goto T
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jP
	if jP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	hv = 700
fb:
	hw = 1
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5+967204+hv)))
	D7 = m.Env.PyObject_Hash(m, D6)
	a = m.M
	if D7 == -1 {
		goto fc
	}
	jQ = hv + 4
	if jQ == 2868 {
		goto fd
	}
	hv = jQ
	goto fb
e9:
	jN = gT + 4
	if jN != 0 {
		hs = hs + jJ
		gT = jN
		goto e8
	}
	goto fa
fd:
	bo = 0
	D8 = m.G1
	jR = m.Env.PyLong_FromLong(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[7]))) = jR
	if jR == bo {
		c = bo
		d = hw
		goto a
	}
	D9 = m.G1
	jS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[8]))) = jS
	if jS == 0 {
		c = bo
		d = hw
		goto a
	}
	d5 = 1
	Ea = m.G1
	jT = m.Env.PyLong_FromLong(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[9]))) = jT
	if jT == 0 {
		c = bo
		d = d5
		goto a
	}
	Eb = m.G1
	jU = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[10]))) = jU
	if jU == 0 {
		c = bo
		d = d5
		goto a
	}
	Ec = m.G1
	jV = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[11]))) = jV
	if jV == 0 {
		c = bo
		d = d5
		goto a
	}
	Ed = m.G1
	jW = m.Env.PyLong_FromLong(m, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[12]))) = jW
	if jW == 0 {
		c = bo
		d = d5
		goto a
	}
	Ee = m.G1
	jX = m.Env.PyLong_FromLong(m, int32(65535))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[13]))) = jX
	if jX == 0 {
		c = bo
		d = d5
		goto a
	}
	Ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ef != 0 {
		goto h
	}
	Eg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Eg
	jY = 1
	e4 = m.Env.PyTuple_Pack(m, jY, b)
	a = m.M
	if e4 == 0 {
		goto fe
	}
	jZ = m.G1
	j0 = Fn10675(m, 0, jZ+843104, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[14]))) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < j1 {
		j3 = j0
		goto ff
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = j2
	if j2 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
fg:
	Eh = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[14])))
	j3 = Ei
ff:
	if j3 != 0 {
		goto U
	}
fe:
	Ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ej == 0 {
		goto U
	}
	c = 1
	d = jY
	goto a
fc:
	c = 0
	d = hw
	goto a
h:
	DA = 1
	c = DA
	d = DA
	goto a
U:
	Ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ek != 0 {
		goto h
	}
	hx = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[14])))
	j4 = Fn10675(m, El, hx+843192, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[15]))) = j4
	if j4 != 0 {
		goto fh
	}
	Em = m.Env.PyErr_Occurred(m)
	a = m.M
	if Em != 0 {
		goto h
	}
fh:
	En = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[16])))
	if Eo == 0 {
		goto fi
	}
	hy = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[0])))
	Eq = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[17])))
	Er = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[18])))
	Es = m.Env.PyObject_SetAttr(m, Ep, Eq, Er)
	a = m.M
	if Es < 0 {
		goto h
	}
fi:
	hz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hz == 0 {
		goto h
	}
	Et = m.G1
	Eu = m.Env.PyDict_GetItemString(m, hz, Et+53353)
	a = m.M
	if Eu != 0 {
		goto fj
	}
	j5 = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[0])))
	Ew = m.Env.PyDict_SetItemString(m, hz, j5+53353, Ev)
	a = m.M
	if Ew < 0 {
		goto h
	}
fj:
	Ex = Fn10676(m)
	a = m.M
	if Ex < 0 {
		goto h
	}
	Ey = Fn10677(m)
	a = m.M
	if Ey < 0 {
		goto h
	}
	Ez = Fn10678(m)
	a = m.M
	if Ez < 0 {
		goto h
	}
	EA = Fn10679(m)
	a = m.M
	if EA < 0 {
		goto h
	}
	EB = Fn10680(m)
	a = m.M
	if EB < 0 {
		goto h
	}
	EC = Fn10681(m)
	a = m.M
	if EC < 0 {
		goto h
	}
	ED = Fn10682(m)
	a = m.M
	if ED < 0 {
		goto h
	}
	EE = Fn10683(m)
	a = m.M
	if EE < 0 {
		goto h
	}
	EF = Fn10684(m)
	a = m.M
	if EF < 0 {
		goto h
	}
	EG = Fn10685(m)
	a = m.M
	if EG < 0 {
		goto h
	}
	EH = Fn10686(m)
	a = m.M
	if EH < 0 {
		goto h
	}
	EI = Fn10687(m)
	a = m.M
	if EI < 0 {
		goto h
	}
	EJ = Fn10688(m)
	a = m.M
	if EJ < 0 {
		goto h
	}
	EK = Fn10689(m)
	a = m.M
	if EK < 0 {
		goto h
	}
	j6 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EL
	e = 1
	EM = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[20])))
	cX = Fn10690(m, EM, b+48, e)
	a = m.M
	if cX == 0 {
		c = e
		d = 34
		goto a
	}
	j7 = 34
	EN = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[19])))
	d6 = Fn10691(m, cX, j8)
	a = m.M
	if d6 == 0 {
		g8 = j7
		g9 = cX
		goto u
	}
	j9 = 0
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[1])))
	EQ = m.Env.PyDict_SetItem(m, EP, j8, d6)
	a = m.M
	if j9 <= EQ {
		goto fk
	}
	v = j7
	w = cX
	x = d6
	y = j9
	z = 0
d:
	Dn = 0
	j = v
	i = w
	k = x
	l = Dn
	n = y
	o = z
	p = Dn
c:
	Do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Do {
		goto V
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Dp
	if Dp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if k == 0 {
		eV = j
		eW = l
		eX = n
		eY = o
		eZ = p
		goto v
	}
	bP = j
	bQ = k
	bR = l
	bS = n
	bT = o
	bU = p
q:
	Dq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Dq {
		eV = bP
		eW = bR
		eX = bS
		eY = bT
		eZ = bU
		goto v
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Dr
	if Dr != 0 {
		eV = bP
		eW = bR
		eX = bS
		eY = bT
		eZ = bU
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	eV = bP
	eW = bR
	eX = bS
	eY = bT
	eZ = bU
v:
	if eX == 0 {
		gC = eV
		gD = eW
		gE = eY
		gF = eZ
		goto y
	}
	O = eV
	P = eW
	Q = eX
	R = eY
	S = eZ
i:
	Ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Ds {
		gC = O
		gD = P
		gE = R
		gF = S
		goto y
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = Dt
	if Dt != 0 {
		gC = O
		gD = P
		gE = R
		gF = S
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	gC = O
	gD = P
	gE = R
	gF = S
y:
	if gE == 0 {
		gG = gC
		gH = gD
		gI = gF
		goto z
	}
	A = gC
	B = gD
	C = gE
	D = gF
g:
	Du = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Du {
		gG = A
		gH = B
		gI = D
		goto z
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Dv
	if Dv != 0 {
		gG = A
		gH = B
		gI = D
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	gG = A
	gH = B
	gI = D
z:
	if gI == 0 {
		e0 = gG
		e1 = gH
		goto w
	}
	ha = gG
	hb = gH
	hc = gI
fl:
	Dw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Dw {
		e0 = ha
		e1 = hb
		goto w
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = Dx
	if Dx != 0 {
		e0 = ha
		e1 = hb
		goto w
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	e0 = ha
	e1 = hb
w:
	if e1 == 0 {
		c = e
		d = e0
		goto a
	}
	gJ = e0
	gK = e1
W:
	Dy = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Dy {
		c = e
		d = gJ
		goto a
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = Dz
	if Dz != 0 {
		c = e
		d = gJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	c = e
	d = gJ
	goto a
b:
	Dm = 0
	v = f
	w = g
	x = h
	y = Dm
	z = Dm
	goto d
u:
	f = g8
	g = g9
	h = 0
	goto b
fk:
	ka = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ka {
		goto X
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = kb
	if kb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
X:
	kc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kc {
		goto Y
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kd
	if kd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
Y:
	hA = 0
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[21])))
	d7 = Fn10690(m, ES, hA, hA)
	a = m.M
	if d7 == 0 {
		c = e
		d = 35
		goto a
	}
	ke = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	EU = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[21])))
	EV = m.Env.PyDict_SetItem(m, ET, EU, d7)
	a = m.M
	if !(0 <= EV) {
		f = 35
		g = d7
		h = hA
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kf {
		goto Z
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = kg
	if kg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
Z:
	hB = 0
	EW = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[22])))
	d8 = Fn10690(m, EX, hB, hB)
	a = m.M
	if d8 == 0 {
		c = e
		d = 36
		goto a
	}
	kh = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	EZ = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[22])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, d8)
	a = m.M
	if !(0 <= E0) {
		f = 36
		g = d8
		h = hB
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = kj
	if kj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aa:
	hC = 0
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[23])))
	d9 = Fn10690(m, E2, hC, hC)
	a = m.M
	if d9 == 0 {
		c = e
		d = 37
		goto a
	}
	kk = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	E4 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[23])))
	E5 = m.Env.PyDict_SetItem(m, E3, E4, d9)
	a = m.M
	if !(0 <= E5) {
		f = 37
		g = d9
		h = hC
		goto b
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kl {
		goto ab
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = km
	if km != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ab:
	hD = 0
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[24])))
	ea = Fn10690(m, E7, hD, hD)
	a = m.M
	if ea == 0 {
		c = e
		d = 38
		goto a
	}
	kn = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	E9 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[24])))
	Fa = m.Env.PyDict_SetItem(m, E8, E9, ea)
	a = m.M
	if !(0 <= Fa) {
		f = 38
		g = ea
		h = hD
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ko {
		goto ac
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kp
	if kp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ac:
	hE = 0
	Fb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[25])))
	eb = Fn10690(m, Fc, hE, hE)
	a = m.M
	if eb == 0 {
		c = e
		d = 39
		goto a
	}
	kq = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	Fe = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[25])))
	Ff = m.Env.PyDict_SetItem(m, Fd, Fe, eb)
	a = m.M
	if !(0 <= Ff) {
		f = 39
		g = eb
		h = hE
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kr {
		goto ad
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ks
	if ks != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ad:
	hF = 0
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[26])))
	ec = Fn10690(m, Fh, hF, hF)
	a = m.M
	if ec == 0 {
		c = e
		d = 40
		goto a
	}
	kt = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	Fj = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[26])))
	Fk = m.Env.PyDict_SetItem(m, Fi, Fj, ec)
	a = m.M
	if !(0 <= Fk) {
		f = 40
		g = ec
		h = hF
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ku {
		goto ae
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = kv
	if kv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ae:
	T = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fl
	Fm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Fm
	Fn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Fo
	Fp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Fp
	Fq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Fq
	Fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Fr
	ac8 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ac8
	Fs = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Fs
	Ft = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ft
	Fu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Fu
	Fv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Fv
	ac9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ac9
	Fw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Fw
	Fx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Fx
	Fy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Fy
	Fz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Fz
	FA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = FB
	ed = Fn10692(m, b+48, 21)
	a = m.M
	if ed == 0 {
		c = e
		d = 42
		goto a
	}
	kw = 0
	kx = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	FD = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[46])))
	FE = m.Env.PyDict_SetItem(m, FC, FD, ed)
	a = m.M
	if !(kw <= FE) {
		f = 42
		g = ed
		h = kw
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ky {
		goto af
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = kz
	if kz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
af:
	U = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FF
	FG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FG
	FH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FH
	FI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = FI
	FJ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FJ
	FK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = FK
	FL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = FM
	FN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = FN
	FO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = FO
	FP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = FP
	FQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = FQ
	FR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = FR
	ada = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ada
	FS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = FS
	FT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FT
	FU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = FV
	FW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = FW
	ee = Fn10692(m, b+48, 20)
	a = m.M
	if ee == 0 {
		c = e
		d = 53
		goto a
	}
	kA = 0
	kB = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	FY = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[66])))
	FZ = m.Env.PyDict_SetItem(m, FX, FY, ee)
	a = m.M
	if !(kA <= FZ) {
		f = 53
		g = ee
		h = kA
		goto b
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kC {
		goto ag
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = kD
	if kD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ag:
	E = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F0
	F1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F1
	F2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F2
	F3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F3
	F4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F4
	F5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F5
	F6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F6
	F7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F7
	F8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F8
	F9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F9
	Ga = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Gb
	Gc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Gc
	Gd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Gd
	Ge = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ge
	adb = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = adb
	Gf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gf
	Gg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Gg
	Gh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Gh
	Gi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Gi
	Gj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Gj
	Gk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Gk
	Gl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Gl
	adc = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = adc
	Gm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Gm
	ef = Fn10692(m, b+48, 27)
	a = m.M
	if ef == 0 {
		c = e
		d = 58
		goto a
	}
	kE = 0
	kF = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	Go = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[74])))
	Gp = m.Env.PyDict_SetItem(m, Gn, Go, ef)
	a = m.M
	if !(kE <= Gp) {
		f = 58
		g = ef
		h = kE
		goto b
	}
	kG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < kG {
		goto ah
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = kH
	if kH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ah:
	aC = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gq
	Gr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gr
	Gs = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Gv
	Gw = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Gw
	Gx = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Gx
	Gy = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Gy
	add = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = add
	ade = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ade
	Gz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Gz
	GA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = GA
	GB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = GB
	eg = Fn10692(m, b+48, 16)
	a = m.M
	if eg == 0 {
		c = e
		d = 64
		goto a
	}
	kI = 0
	kJ = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	GD = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[78])))
	GE = m.Env.PyDict_SetItem(m, GC, GD, eg)
	a = m.M
	if !(kI <= GE) {
		f = 64
		g = eg
		h = kI
		goto b
	}
	kK = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < kK {
		goto ai
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = kL
	if kL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ai:
	bc = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GF
	GG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GG
	GH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GH
	GI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GI
	GJ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GJ
	GK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GK
	GL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GL
	GM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = GM
	GN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = GN
	GO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = GO
	eh = Fn10692(m, b+48, 10)
	a = m.M
	if eh == 0 {
		c = e
		d = 71
		goto a
	}
	kM = 0
	kN = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[1])))
	GQ = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[82])))
	GR = m.Env.PyDict_SetItem(m, GP, GQ, eh)
	a = m.M
	if !(kM <= GR) {
		f = 71
		g = eh
		h = kM
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < kO {
		goto aj
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = kP
	if kP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aj:
	a7 = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GW
	GX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GX
	GY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = GZ
	G4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G4
	adf = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = adg
	ei = Fn10692(m, b+48, 13)
	a = m.M
	if ei == 0 {
		c = e
		d = 74
		goto a
	}
	kQ = 0
	kR = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[1])))
	Hb = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[83])))
	Hc = m.Env.PyDict_SetItem(m, Ha, Hb, ei)
	a = m.M
	if !(kQ <= Hc) {
		f = 74
		g = ei
		h = kQ
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kS {
		goto ak
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = kT
	if kT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ak:
	aL = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = He
	Hf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Hg
	Hh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hh
	Hi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hi
	Hj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hj
	Hk = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Hk
	Hl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Hl
	Hm = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hm
	Hn = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Hn
	Ho = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ho
	Hp = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Hp
	ej = Fn10692(m, b+48, 13)
	a = m.M
	if ej == 0 {
		c = e
		d = 77
		goto a
	}
	kU = 0
	kV = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[1])))
	Hr = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[84])))
	Hs = m.Env.PyDict_SetItem(m, Hq, Hr, ej)
	a = m.M
	if !(kU <= Hs) {
		f = 77
		g = ej
		h = kU
		goto b
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < kW {
		goto al
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = kX
	if kX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
al:
	hG = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	Hu = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[85])))
	Hv = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[86])))
	Hw = m.Env.PyDict_SetItem(m, Ht, Hu, Hv)
	a = m.M
	if !(0 <= Hw) {
		c = e
		d = 82
		goto a
	}
	hH = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	Hy = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[87])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[88])))
	HA = m.Env.PyDict_SetItem(m, Hx, Hy, Hz)
	a = m.M
	if !(0 <= HA) {
		c = e
		d = 89
		goto a
	}
	hI = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HD
	ek = Fn10692(m, b+48, 3)
	a = m.M
	if ek == 0 {
		c = e
		d = 92
		goto a
	}
	kY = 0
	kZ = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[1])))
	HF = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[92])))
	HG = m.Env.PyDict_SetItem(m, HE, HF, ek)
	a = m.M
	if !(kY <= HG) {
		f = 92
		g = ek
		h = kY
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < k0 {
		goto am
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = k1
	if k1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
am:
	k2 = 0
	e5 = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[93])))
	HI = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[94])))
	HJ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	HK = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[95])))
	cY = Fn10693(m, e5+841888, HH, k2, HI, HJ, HK)
	a = m.M
	if cY == 0 {
		c = e
		d = 94
		goto a
	}
	HL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	k3 = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[1])))
	HN = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[93])))
	HO = m.Env.PyDict_SetItem(m, HM, HN, cY)
	a = m.M
	if !(0 <= HO) {
		f = 94
		g = cY
		h = k2
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < k4 {
		goto an
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = k5
	if k5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
an:
	hJ = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	HQ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[96])))
	HR = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[97])))
	HS = m.Env.PyDict_SetItem(m, HP, HQ, HR)
	a = m.M
	if !(0 <= HS) {
		c = e
		d = 103
		goto a
	}
	hK = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1])))
	HU = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[98])))
	HV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[99])))
	HW = m.Env.PyDict_SetItem(m, HT, HU, HV)
	a = m.M
	if !(0 <= HW) {
		c = e
		d = 104
		goto a
	}
	k6 = 0
	e6 = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[100])))
	HY = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[94])))
	HZ = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	H0 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[101])))
	cZ = Fn10693(m, e6+841904, HX, k6, HY, HZ, H0)
	a = m.M
	if cZ == 0 {
		c = e
		d = 106
		goto a
	}
	H1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	k7 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	H3 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[100])))
	H4 = m.Env.PyDict_SetItem(m, H2, H3, cZ)
	a = m.M
	if !(0 <= H4) {
		f = 106
		g = cZ
		h = k6
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < k8 {
		goto ao
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = k9
	if k9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ao:
	gU = 0
	e7 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[102])))
	H6 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[94])))
	H7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	H8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[103])))
	aD = Fn10693(m, e7+841920, H5, gU, H6, H7, H8)
	a = m.M
	if aD == 0 {
		c = e
		d = 109
		goto a
	}
	H9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[104])))
	la = 0
	lb = m.Env.PyObject_CallObject(m, Ib, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+56)) = lb
	hL = 109
	if lb == la {
		f = hL
		g = aD
		h = gU
		goto b
	}
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[96])))
	lc = Fn10694(m, Id)
	a = m.M
	if lc == 0 {
		f = hL
		g = aD
		h = gU
		goto b
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	*(*int32)(unsafe.Add(a, uint32(Ie)+8)) = lc
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[98])))
	ld = Fn10694(m, Ig)
	a = m.M
	if ld == 0 {
		f = 110
		g = aD
		h = gU
		goto b
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	*(*int32)(unsafe.Add(a, uint32(Ih)+12)) = ld
	Ii = m.G2
	*(*int32)(unsafe.Add(a, uint32(aD)+72)) = Ii + 5973
	le = 0
	lf = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[1])))
	Ik = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[102])))
	Il = m.Env.PyDict_SetItem(m, Ij, Ik, aD)
	a = m.M
	if Il < le {
		aR = hL
		aS = aD
		aT = le
		goto j
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lg {
		goto ap
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lh
	if lh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	gV = 0
	e8 = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[105])))
	In = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[94])))
	Io = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	Ip = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[106])))
	aE = Fn10693(m, e8+841936, Im, gV, In, Io, Ip)
	a = m.M
	if aE != 0 {
		goto fm
	}
	c = e
	d = 113
	goto a
aq:
	v = gX
	w = aF
	x = a8
	y = am
	z = Dl
	goto d
ar:
	Dk = 0
	j = 148
	i = aF
	k = a8
	l = Dk
	n = am
	o = Dj
	p = Dk
	goto c
as:
	Di = 0
	j = 163
	i = au
	k = aU
	l = Di
	n = X
	o = Dh
	p = Di
	goto c
r:
	v = eR
	w = eS
	x = eT
	y = eU
	z = 0
	goto d
A:
	Dg = 0
	j = 178
	i = V
	k = an
	l = Dg
	n = q
	o = i7
	p = Dg
	goto c
B:
	Df = 0
	j = 182
	i = V
	k = an
	l = Df
	n = q
	o = i6
	p = Df
	goto c
C:
	De = 0
	j = 186
	i = V
	k = an
	l = De
	n = q
	o = i5
	p = De
	goto c
D:
	Dd = 0
	j = 197
	i = V
	k = an
	l = Dd
	n = q
	o = i4
	p = Dd
	goto c
at:
	j = 209
	i = V
	k = an
	l = 0
	n = q
	o = Db
	p = Dc
	goto c
E:
	Db = i3
	Dc = 0
	goto at
l:
	Da = 0
	bP = a3
	bQ = a4
	bR = Da
	bS = a5
	bT = a6
	bU = Da
	goto q
au:
	a3 = C9
	a4 = i2
	a5 = i2
	a6 = 0
	goto l
j:
	C8 = 0
	v = aR
	w = aS
	x = C8
	y = aT
	z = C8
	goto d
fm:
	Iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[104])))
	li = 0
	lj = m.Env.PyObject_CallObject(m, Is, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = lj
	hM = 113
	if lj == li {
		f = hM
		g = aE
		h = gV
		goto b
	}
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[96])))
	lk = Fn10694(m, Iu)
	a = m.M
	if lk == 0 {
		f = hM
		g = aE
		h = gV
		goto b
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	*(*int32)(unsafe.Add(a, uint32(Iv)+8)) = lk
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[98])))
	ll = Fn10694(m, Ix)
	a = m.M
	if ll == 0 {
		f = 114
		g = aE
		h = gV
		goto b
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	*(*int32)(unsafe.Add(a, uint32(Iy)+12)) = ll
	Iz = m.G2
	*(*int32)(unsafe.Add(a, uint32(aE)+72)) = Iz + 5974
	lm = 0
	ln = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[1])))
	IB = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[105])))
	IC = m.Env.PyDict_SetItem(m, IA, IB, aE)
	a = m.M
	if IC < lm {
		aR = hM
		aS = aE
		aT = lm
		goto j
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lo {
		goto av
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lp
	if lp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	gW = 0
	e9 = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[107])))
	IE = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[94])))
	IF = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	IG = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[108])))
	c0 = Fn10693(m, e9+841952, ID, gW, IE, IF, IG)
	a = m.M
	if c0 == 0 {
		c = e
		d = 120
		goto a
	}
	IH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	lq = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[1])))
	IJ = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[107])))
	IK = m.Env.PyDict_SetItem(m, II, IJ, c0)
	a = m.M
	if !(0 <= IK) {
		aR = 120
		aS = c0
		aT = gW
		goto j
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lr {
		goto aw
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = ls
	if ls != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aw:
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[109])))
	aF = Fn10697(m, IM)
	a = m.M
	if aF == 0 {
		c = e
		d = 144
		goto a
	}
	gX = 144
	a8 = Fn10698(m, aF)
	a = m.M
	if a8 == 0 {
		aR = gX
		aS = aF
		aT = gW
		goto j
	}
	hN = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[110])))
	IN = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[94])))
	IO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[111])))
	am = Fn10699(m, a8, aF, lt, lt, IN, IO)
	a = m.M
	if am == 0 {
		eR = gX
		eS = aF
		eT = a8
		eU = gW
		goto r
	}
	IP = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[109])))
	if aF == lu {
		goto fn
	}
	lv = 0
	IQ = m.G1
	IR = m.Env.PyDict_SetItemString(m, am, IQ+84701, lu)
	a = m.M
	if IR < lv {
		Dl = lv
		goto aq
	}
fn:
	IS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	IT = m.G11
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[4])))
	ly = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[112])))
	if IS != IT {
		goto fo
	}
	IU = m.Env.PyDict_SetItem(m, am, ly, lx)
	a = m.M
	lz = IU
fp:
	lA = 0
	if lA <= lz {
		goto fq
	}
	v = 146
	w = aF
	x = a8
	y = am
	z = lA
	goto d
fo:
	IV = m.Env.PyObject_SetItem(m, am, ly, lx)
	a = m.M
	lz = IV
	goto fp
fq:
	lB = 0
	fa = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[113])))
	IX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[94])))
	IY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	IZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[114])))
	bp = Fn10693(m, fa+841968, IW, lB, IX, IY, IZ)
	a = m.M
	if bp == 0 {
		Dj = lB
		goto ar
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	I1 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(bp)+64)) = hO
	lC = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < lC {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = lC + 1
fr:
	I2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	I3 = m.G11
	I4 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[116])))
	if I2 != I3 {
		goto fs
	}
	I5 = m.Env.PyDict_SetItem(m, am, lD, bp)
	a = m.M
	lE = I5
ft:
	if 0 <= lE {
		goto fu
	}
	Dj = bp
	goto ar
fs:
	I6 = m.Env.PyObject_SetItem(m, am, lD, bp)
	a = m.M
	lE = I6
	goto ft
fu:
	lF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lF {
		goto ax
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lG
	if lG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ax:
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[110])))
	c1 = Fn10700(m, a8, I8, aF, am)
	a = m.M
	if c1 == 0 {
		v = gX
		w = aF
		x = a8
		y = am
		z = 0
		goto d
	}
	I9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	lH = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	Jb = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[110])))
	Jc = m.Env.PyDict_SetItem(m, Ja, Jb, c1)
	a = m.M
	if Jc < 0 {
		Dl = c1
		goto aq
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lI {
		goto ay
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lJ
	if lJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ay:
	lK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lK {
		goto az
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lL
	if lL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	lM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lM {
		goto aA
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lN
	if lN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aA:
	lO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lO {
		goto aB
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lP
	if lP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aB:
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[117])))
	au = Fn10697(m, Je)
	a = m.M
	if au == 0 {
		c = e
		d = 159
		goto a
	}
	fb = 159
	hP = 0
	aU = Fn10698(m, au)
	a = m.M
	if aU == hP {
		cT = fb
		cU = au
		cV = hP
		goto n
	}
	hQ = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[118])))
	Jf = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[94])))
	Jg = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[119])))
	X = Fn10699(m, aU, au, lQ, lQ, Jf, Jg)
	a = m.M
	if X == 0 {
		gy = fb
		gz = au
		gA = aU
		gB = hP
		goto s
	}
	Jh = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[117])))
	if au == lR {
		goto fv
	}
	lS = 0
	Ji = m.G1
	Jj = m.Env.PyDict_SetItemString(m, X, Ji+84701, lR)
	a = m.M
	if Jj < lS {
		v = fb
		w = au
		x = aU
		y = X
		z = lS
		goto d
	}
fv:
	Jk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Jl = m.G11
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[4])))
	lV = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[112])))
	if Jk != Jl {
		goto fw
	}
	Jm = m.Env.PyDict_SetItem(m, X, lV, lU)
	a = m.M
	lW = Jm
fx:
	lX = 0
	if lX <= lW {
		goto fy
	}
	v = 161
	w = au
	x = aU
	y = X
	z = lX
	goto d
F:
	C7 = 0
	j = 215
	i = ap
	k = aM
	l = C7
	n = i1
	o = N
	p = C7
	goto c
G:
	C6 = 0
	j = 229
	i = ap
	k = aM
	l = C6
	n = i0
	o = N
	p = C6
	goto c
s:
	v = gy
	w = gz
	x = gA
	y = 0
	z = gB
	goto d
n:
	C5 = 0
	v = cT
	w = cU
	x = C5
	y = C5
	z = cV
	goto d
fw:
	Jn = m.Env.PyObject_SetItem(m, X, lV, lU)
	a = m.M
	lW = Jn
	goto fx
fy:
	hR = 0
	fc = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[120])))
	Jp = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[94])))
	Jq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	Jr = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[121])))
	bq = Fn10693(m, fc+841984, Jo, hR, Jp, Jq, Jr)
	a = m.M
	if bq == hR {
		Dh = hR
		goto as
	}
	Js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	Jt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = hS
	lY = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < lY {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = lY + 1
fz:
	Ju = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Jv = m.G11
	Jw = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[122])))
	if Ju != Jv {
		goto fA
	}
	Jx = m.Env.PyDict_SetItem(m, X, lZ, bq)
	a = m.M
	l1 = Jx
fB:
	if 0 <= l1 {
		goto fC
	}
	Dh = bq
	goto as
fA:
	Jy = m.Env.PyObject_SetItem(m, X, lZ, bq)
	a = m.M
	l1 = Jy
	goto fB
fC:
	l2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l2 {
		goto aC
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l3
	if l3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aC:
	Jz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[118])))
	c2 = Fn10700(m, aU, JA, au, X)
	a = m.M
	if c2 == 0 {
		eR = fb
		eS = au
		eT = aU
		eU = X
		goto r
	}
	JB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	l4 = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[1])))
	JD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[118])))
	JE = m.Env.PyDict_SetItem(m, JC, JD, c2)
	a = m.M
	if JE < 0 {
		v = fb
		w = au
		x = aU
		y = X
		z = c2
		goto d
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l5 {
		goto aD
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = l6
	if l6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aD:
	l7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < l7 {
		goto aE
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = l8
	if l8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	l9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < l9 {
		goto aF
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ma
	if ma != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aF:
	mb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mb {
		goto aG
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mc
	if mc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aG:
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[123])))
	V = Fn10697(m, JG)
	a = m.M
	if V == 0 {
		c = e
		d = 174
		goto a
	}
	fd = 174
	hT = 0
	an = Fn10698(m, V)
	a = m.M
	if an == hT {
		cT = fd
		cU = V
		cV = hT
		goto n
	}
	hU = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[124])))
	JH = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[94])))
	JI = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[125])))
	q = Fn10699(m, an, V, md, md, JH, JI)
	a = m.M
	if q == 0 {
		gy = fd
		gz = V
		gA = an
		gB = hT
		goto s
	}
	JJ = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[123])))
	if V == me {
		goto fD
	}
	mf = 0
	JK = m.G1
	JL = m.Env.PyDict_SetItemString(m, q, JK+84701, me)
	a = m.M
	if JL < mf {
		v = fd
		w = V
		x = an
		y = q
		z = mf
		goto d
	}
fD:
	JM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	JN = m.G11
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[4])))
	mi = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[112])))
	if JM != JN {
		goto fE
	}
	JO = m.Env.PyDict_SetItem(m, q, mi, mh)
	a = m.M
	mj = JO
fF:
	mk = 0
	if mk <= mj {
		goto fG
	}
	v = 176
	w = V
	x = an
	y = q
	z = mk
	goto d
fE:
	JP = m.Env.PyObject_SetItem(m, q, mi, mh)
	a = m.M
	mj = JP
	goto fF
fG:
	hV = 0
	fe = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[126])))
	JR = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[94])))
	JS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	JT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[127])))
	el = Fn10693(m, fe+842000, JQ, hV, JR, JS, JT)
	a = m.M
	if el == hV {
		i7 = hV
		goto A
	}
	JU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ml
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[128])))
	c3 = Fn10701(m, JW, b+52, -2147483647)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mm {
		goto aH
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = mn
	if mn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aH:
	if c3 == 0 {
		i7 = ml
		goto A
	}
	JX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	JY = m.G11
	JZ = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[129])))
	if JX != JY {
		goto fH
	}
	J0 = m.Env.PyDict_SetItem(m, q, mo, c3)
	a = m.M
	mp = J0
fI:
	if 0 <= mp {
		goto fJ
	}
	i7 = c3
	goto A
fH:
	J1 = m.Env.PyObject_SetItem(m, q, mo, c3)
	a = m.M
	mp = J1
	goto fI
fJ:
	mq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mq {
		goto aI
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mr
	if mr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aI:
	hW = 0
	ff = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[130])))
	J3 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[94])))
	J4 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	J5 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[131])))
	em = Fn10693(m, ff+842016, J2, hW, J3, J4, J5)
	a = m.M
	if em == hW {
		i6 = hW
		goto B
	}
	J6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ms
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[128])))
	c4 = Fn10701(m, J8, b+52, -2147483647)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mt {
		goto aJ
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mu
	if mu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aJ:
	if c4 == 0 {
		i6 = ms
		goto B
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Ka = m.G11
	Kb = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[132])))
	if J9 != Ka {
		goto fK
	}
	Kc = m.Env.PyDict_SetItem(m, q, mv, c4)
	a = m.M
	mw = Kc
fL:
	if 0 <= mw {
		goto fM
	}
	i6 = c4
	goto B
fK:
	Kd = m.Env.PyObject_SetItem(m, q, mv, c4)
	a = m.M
	mw = Kd
	goto fL
fM:
	mx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mx {
		goto aK
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = my
	if my != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aK:
	hX = 0
	fg = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[133])))
	Kf = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[94])))
	Kg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	Kh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[134])))
	en = Fn10693(m, fg+842032, Ke, hX, Kf, Kg, Kh)
	a = m.M
	if en == hX {
		i5 = hX
		goto C
	}
	Ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mz
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[128])))
	c5 = Fn10701(m, Kk, b+52, -2147483647)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < mA {
		goto aL
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = mB
	if mB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aL:
	if c5 == 0 {
		i5 = mz
		goto C
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Km = m.G11
	Kn = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[135])))
	if Kl != Km {
		goto fN
	}
	Ko = m.Env.PyDict_SetItem(m, q, mC, c5)
	a = m.M
	mD = Ko
fO:
	if 0 <= mD {
		goto fP
	}
	i5 = c5
	goto C
fN:
	Kp = m.Env.PyObject_SetItem(m, q, mC, c5)
	a = m.M
	mD = Kp
	goto fO
fP:
	mE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mE {
		goto aM
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mF
	if mF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aM:
	hY = 0
	fh = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[136])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[94])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	Kt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[137])))
	eo = Fn10693(m, fh+842048, Kq, hY, Kr, Ks, Kt)
	a = m.M
	if eo == hY {
		i4 = hY
		goto D
	}
	Ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mG
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[128])))
	c6 = Fn10701(m, Kw, b+52, -2147483647)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < mH {
		goto aN
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = mI
	if mI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aN:
	if c6 == 0 {
		i4 = mG
		goto D
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Ky = m.G11
	Kz = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[138])))
	if Kx != Ky {
		goto fQ
	}
	KA = m.Env.PyDict_SetItem(m, q, mJ, c6)
	a = m.M
	mK = KA
fR:
	if 0 <= mK {
		goto fS
	}
	i4 = c6
	goto D
fQ:
	KB = m.Env.PyObject_SetItem(m, q, mJ, c6)
	a = m.M
	mK = KB
	goto fR
fS:
	mL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mL {
		goto aO
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mM
	if mM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aO:
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[24])))
	bV = Fn10694(m, KD)
	a = m.M
	if bV == 0 {
		i3 = 0
		goto E
	}
	KE = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[139])))
	KF = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(KF)+72))
	if mO == 0 {
		goto fT
	}
	KG = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, bV, mN)
	a = m.M
	c7 = KG
fU:
	if c7 == 0 {
		i3 = bV
		goto E
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < mP {
		goto aP
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = mQ
	if mQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aP:
	c8 = Fn10702(m, c7)
	a = m.M
	if c8 != 0 {
		goto fV
	}
	Db = 0
	Dc = c7
	goto at
fT:
	KH = m.Env.PyObject_GetAttr(m, bV, mN)
	a = m.M
	c7 = KH
	goto fU
fV:
	mR = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mR {
		goto aQ
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mS
	if mS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aQ:
	KI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	KJ = m.G11
	KK = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[140])))
	if KI != KJ {
		goto fW
	}
	KL = m.Env.PyDict_SetItem(m, q, mT, c8)
	a = m.M
	mU = KL
fX:
	if mU < 0 {
		i3 = c8
		goto E
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mV {
		goto aR
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mW
	if mW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aR:
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[124])))
	c9 = Fn10700(m, an, KO, V, q)
	a = m.M
	if c9 == 0 {
		eR = fd
		eS = V
		eT = an
		eU = q
		goto r
	}
	KP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	mX = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	KR = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[124])))
	KS = m.Env.PyDict_SetItem(m, KQ, KR, c9)
	a = m.M
	if KS < 0 {
		v = fd
		w = V
		x = an
		y = q
		z = c9
		goto d
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mY {
		goto aS
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = mZ
	if mZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aS:
	m0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < m0 {
		goto aT
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = m1
	if m1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	m2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < m2 {
		goto aU
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = m3
	if m3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aU:
	m4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < m4 {
		goto aV
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = m5
	if m5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aV:
	KT = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[124])))
	da = Fn10694(m, KU)
	a = m.M
	if da != 0 {
		goto fY
	}
	c = e
	d = 212
	goto a
fW:
	KM = m.Env.PyObject_SetItem(m, q, mT, c8)
	a = m.M
	mU = KM
	goto fX
fY:
	m6 = 212
	hZ = 0
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[110])))
	ep = Fn10694(m, KW)
	a = m.M
	if ep == hZ {
		cT = m6
		cU = da
		cV = hZ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	ao = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ao == 0 {
		v = m6
		w = da
		x = ep
		y = 0
		z = hZ
		goto d
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < m7 {
		goto aW
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = m8
	if m8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aW:
	m9 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < m9 {
		goto aX
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = na
	if na != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aX:
	nb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nb {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = nb + 1
fZ:
	ap = Fn10697(m, ao)
	a = m.M
	if ap == 0 {
		C9 = 212
		i2 = ao
		goto au
	}
	nc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nc {
		goto aY
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nd
	if nd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aY:
	fi = 212
	aM = Fn10698(m, ap)
	a = m.M
	if aM == 0 {
		aR = fi
		aS = ap
		aT = ao
		goto j
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[141])))
	KX = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[94])))
	ng = 0
	N = Fn10699(m, aM, ap, nf, nf, KX, ng)
	a = m.M
	if N == ng {
		eR = fi
		eS = ap
		eT = aM
		eU = ao
		goto r
	}
	if ap == ao {
		goto f0
	}
	KY = m.G1
	KZ = m.Env.PyDict_SetItemString(m, N, KY+84701, ao)
	a = m.M
	if KZ < 0 {
		v = fi
		w = ap
		x = aM
		y = ao
		z = N
		goto d
	}
f0:
	nh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nh {
		goto aZ
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ni
	if ni != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aZ:
	K0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	K1 = m.G11
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[4])))
	nl = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[112])))
	if K0 != K1 {
		goto f1
	}
	K2 = m.Env.PyDict_SetItem(m, N, nl, nk)
	a = m.M
	nm = K2
f2:
	nn = 0
	if nn <= nm {
		goto f3
	}
	v = 213
	w = ap
	x = aM
	y = nn
	z = N
	goto d
f1:
	K3 = m.Env.PyObject_SetItem(m, N, nl, nk)
	a = m.M
	nm = K3
	goto f2
f3:
	h0 = 0
	fj = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[142])))
	K5 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[94])))
	K6 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	K7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[143])))
	eq = Fn10693(m, fj+842064, K4, h0, K5, K6, K7)
	a = m.M
	if eq == h0 {
		i1 = h0
		goto F
	}
	K8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eq
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[128])))
	db = Fn10701(m, La, b+52, -2147483647)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < np {
		goto a0
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = nq
	if nq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a0:
	if db == 0 {
		i1 = no
		goto F
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Lc = m.G11
	Ld = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[144])))
	if Lb != Lc {
		goto f4
	}
	Le = m.Env.PyDict_SetItem(m, N, nr, db)
	a = m.M
	ns = Le
f5:
	if 0 <= ns {
		goto f6
	}
	i1 = db
	goto F
f4:
	Lf = m.Env.PyObject_SetItem(m, N, nr, db)
	a = m.M
	ns = Lf
	goto f5
f6:
	nt = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nt {
		goto a1
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nu
	if nu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
a1:
	h1 = 0
	fk = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[145])))
	Lh = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[94])))
	Li = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	Lj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[146])))
	er = Fn10693(m, fk+842080, Lg, h1, Lh, Li, Lj)
	a = m.M
	if er == h1 {
		i0 = h1
		goto G
	}
	Lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[128])))
	dc = Fn10701(m, Lm, b+52, -2147483647)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < nw {
		goto a2
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = nx
	if nx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
a2:
	if dc == 0 {
		i0 = nv
		goto G
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Lo = m.G11
	Lp = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[147])))
	if Ln != Lo {
		goto f7
	}
	Lq = m.Env.PyDict_SetItem(m, N, ny, dc)
	a = m.M
	nz = Lq
f8:
	if 0 <= nz {
		goto f9
	}
	i0 = dc
	goto G
f7:
	Lr = m.Env.PyObject_SetItem(m, N, ny, dc)
	a = m.M
	nz = Lr
	goto f8
f9:
	nA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nA {
		goto a3
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nB
	if nB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a3:
	Ls = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[141])))
	dd = Fn10700(m, aM, Lt, ap, N)
	a = m.M
	if dd == 0 {
		gy = fi
		gz = ap
		gA = aM
		gB = N
		goto s
	}
	Lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	nC = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[1])))
	Lw = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[141])))
	Lx = m.Env.PyDict_SetItem(m, Lv, Lw, dd)
	a = m.M
	if Lx < 0 {
		v = fi
		w = ap
		x = aM
		y = dd
		z = N
		goto d
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nD {
		goto a4
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nE
	if nE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
a4:
	nF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nF {
		goto a5
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nG
	if nG != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a5:
	nH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nH {
		goto a6
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nI
	if nI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a6:
	nJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nJ {
		goto a7
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nK
	if nK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a7:
	Ly = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[124])))
	de = Fn10694(m, Lz)
	a = m.M
	if de == 0 {
		c = e
		d = 246
		goto a
	}
	nL = 246
	h2 = 0
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[118])))
	es = Fn10694(m, LB)
	a = m.M
	if es == h2 {
		aR = nL
		aS = de
		aT = h2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if Y == 0 {
		v = nL
		w = de
		x = es
		y = h2
		z = 0
		goto d
	}
	nM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nM {
		goto a8
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nN
	if nN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a8:
	nO = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nO {
		goto a9
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = nP
	if nP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a9:
	nQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nQ {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nQ + 1
ga:
	Z = Fn10697(m, Y)
	a = m.M
	if Z == 0 {
		a3 = 246
		a4 = Y
		a5 = 0
		a6 = Y
		goto l
	}
	nR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nR {
		goto ba
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nS
	if nS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	fl = 246
	aG = Fn10698(m, Z)
	a = m.M
	if aG == 0 {
		cT = fl
		cU = Z
		cV = Y
		goto n
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[148])))
	LC = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[94])))
	nV = 0
	L = Fn10699(m, aG, Z, nU, nU, LC, nV)
	a = m.M
	if L == nV {
		gy = fl
		gz = Z
		gA = aG
		gB = Y
		goto s
	}
	if Z == Y {
		goto gb
	}
	LD = m.G1
	LE = m.Env.PyDict_SetItemString(m, L, LD+84701, Y)
	a = m.M
	if LE < 0 {
		v = fl
		w = Z
		x = aG
		y = L
		z = Y
		goto d
	}
gb:
	nW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nW {
		goto bb
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nX
	if nX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bb:
	LF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LG = m.G11
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[4])))
	n0 = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[112])))
	if LF != LG {
		goto gc
	}
	LH = m.Env.PyDict_SetItem(m, L, n0, nZ)
	a = m.M
	n1 = LH
gd:
	n2 = 0
	if n2 <= n1 {
		goto ge
	}
	v = 247
	w = Z
	x = aG
	y = L
	z = n2
	goto d
gc:
	LI = m.Env.PyObject_SetItem(m, L, n0, nZ)
	a = m.M
	n1 = LI
	goto gd
ge:
	h3 = 0
	fm = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[149])))
	LK = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[94])))
	LL = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	LM = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[150])))
	et = Fn10693(m, fm+842096, LJ, h3, LK, LL, LM)
	a = m.M
	if et == h3 {
		iZ = h3
		goto bc
	}
	LN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n3
	LO = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[128])))
	df = Fn10701(m, LP, b+52, -2147483647)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < n4 {
		goto bd
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = n5
	if n5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bd:
	if df == 0 {
		iZ = n3
		goto bc
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LR = m.G11
	LS = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[144])))
	if LQ != LR {
		goto gf
	}
	LT = m.Env.PyDict_SetItem(m, L, n6, df)
	a = m.M
	n7 = LT
gg:
	if 0 <= n7 {
		goto gh
	}
	iZ = df
bc:
	C4 = 0
	j = 249
	i = Z
	k = aG
	l = C4
	n = L
	o = iZ
	p = C4
	goto c
gf:
	LU = m.Env.PyObject_SetItem(m, L, n6, df)
	a = m.M
	n7 = LU
	goto gg
gh:
	n8 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < n8 {
		goto be
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = n9
	if n9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
be:
	h4 = 0
	fn = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[151])))
	LW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[94])))
	LX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	LY = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[152])))
	eu = Fn10693(m, fn+842112, LV, h4, LW, LX, LY)
	a = m.M
	if eu == h4 {
		C2 = h4
		goto bf
	}
	LZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	L0 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[128])))
	dg = Fn10701(m, L3, b+52, -2147483647)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ob {
		goto bg
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = oc
	if oc != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bg:
	if dg == 0 {
		C2 = oa
		goto bf
	}
	L5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	L7 = m.G11
	Ma = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[147])))
	if L5 != L7 {
		goto gi
	}
	Mb = m.Env.PyDict_SetItem(m, L, od, dg)
	a = m.M
	oe = Mb
gj:
	if 0 <= oe {
		goto gk
	}
	of = 0
	j = 263
	i = Z
	k = aG
	l = of
	n = L
	o = dg
	p = of
	goto c
bf:
	C3 = 0
	j = 263
	i = Z
	k = aG
	l = C3
	n = L
	o = C2
	p = C3
	goto c
gi:
	Mc = m.Env.PyObject_SetItem(m, L, od, dg)
	a = m.M
	oe = Mc
	goto gj
gk:
	og = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < og {
		goto bh
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oh
	if oh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bh:
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[148])))
	dh = Fn10700(m, aG, Me, Z, L)
	a = m.M
	if dh == 0 {
		eR = fl
		eS = Z
		eT = aG
		eU = L
		goto r
	}
	Mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	oi = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	Mh = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[148])))
	Mi = m.Env.PyDict_SetItem(m, Mg, Mh, dh)
	a = m.M
	if Mi < 0 {
		F = fl
		G = Z
		H = aG
		I = L
		J = dh
		goto f
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oj {
		goto bi
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ok
	if ok != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bi:
	ol = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ol {
		goto bj
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = om
	if om != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bj:
	on = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < on {
		goto bk
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oo
	if oo != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bk:
	op = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < op {
		goto bl
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oq
	if oq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[153])))
	ev = Fn10694(m, Mk)
	a = m.M
	if ev != 0 {
		goto gl
	}
	c = e
	d = 280
	goto a
f:
	C1 = 0
	j = F
	i = G
	k = H
	l = C1
	n = I
	o = J
	p = C1
	goto c
gl:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	h6 = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ml
	Mm = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mm
	di = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[156])))
	if di == h5 {
		ow = ev
		goto gm
	}
	or = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < or {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = or + 1
gn:
	ew = m.Env.PyObject_Vectorcall(m, ev, b+52, int32(-2147483647), di)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < os {
		goto bm
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ot
	if ot != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bm:
	ou = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ou {
		goto bn
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ov
	if ov != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bn:
	if ew != 0 {
		goto gp
	}
	ow = 0
gm:
	ox = 0
	eV = 280
	eW = ox
	eX = ow
	eY = h5
	eZ = ox
	goto v
gp:
	oy = 0
	oz = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	Mo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[154])))
	Mp = m.Env.PyDict_SetItem(m, Mn, Mo, ew)
	a = m.M
	if !(oy <= Mp) {
		f = 280
		g = ew
		h = oy
		goto b
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oA {
		goto bo
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oB
	if oB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bo:
	oC = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	Mr = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[157])))
	Ms = m.G10
	Mt = m.Env.PyDict_SetItem(m, Mq, Mr, Ms)
	a = m.M
	if !(0 <= Mt) {
		c = e
		d = 281
		goto a
	}
	oD = 0
	h7 = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[4])))
	oE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[158])))
	Mv = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[94])))
	r = Fn10699(m, oD, Mu, oE, oE, Mv, oD)
	a = m.M
	if r == 0 {
		c = e
		d = 283
		goto a
	}
	h8 = 283
	oF = 0
	av = m.Env.PyList_New(m, oF)
	a = m.M
	if av == 0 {
		oG = 0
		F = h8
		G = r
		H = oG
		I = oG
		J = oF
		goto f
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Mx = m.G11
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[4])))
	oJ = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[112])))
	if Mw != Mx {
		goto gq
	}
	My = m.Env.PyDict_SetItem(m, r, oJ, oI)
	a = m.M
	oK = My
gr:
	oL = 0
	if oL <= oK {
		goto gs
	}
	v = 284
	w = r
	x = oL
	y = av
	z = 0
	goto d
gq:
	Mz = m.Env.PyObject_SetItem(m, r, oJ, oI)
	a = m.M
	oK = Mz
	goto gr
gs:
	oM = 0
	fo = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[159])))
	MB = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[94])))
	MC = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	MD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[160])))
	br = Fn10693(m, fo+842128, MA, oM, MB, MC, MD)
	a = m.M
	if br != 0 {
		goto gt
	}
	CY = 0
	CZ = oM
gu:
	C0 = 0
	j = 286
	i = r
	k = CY
	l = C0
	n = av
	o = CZ
	p = C0
	goto c
gt:
	ME = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	MF = m.Env.PyList_Append(m, av, br)
	a = m.M
	MG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	MH = m.G11
	MI = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[161])))
	if MG != MH {
		goto gv
	}
	MJ = m.Env.PyDict_SetItem(m, r, oN, br)
	a = m.M
	oO = MJ
gw:
	if 0 <= oO {
		goto gx
	}
	CY = 0
	CZ = br
	goto gu
gv:
	MK = m.Env.PyObject_SetItem(m, r, oN, br)
	a = m.M
	oO = MK
	goto gw
gx:
	oP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oP {
		goto bp
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oQ
	if oQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bp:
	oR = 0
	fp = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[162])))
	MM = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[94])))
	MN = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	MO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[163])))
	bs = Fn10693(m, fp+842144, ML, oR, MM, MN, MO)
	a = m.M
	if bs != 0 {
		goto gy
	}
	CV = 0
	CW = oR
gz:
	CX = 0
	j = 294
	i = r
	k = CV
	l = CX
	n = av
	o = CW
	p = CX
	goto c
gy:
	MP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	MQ = m.Env.PyList_Append(m, av, bs)
	a = m.M
	MR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	MS = m.G11
	MT = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[164])))
	if MR != MS {
		goto gA
	}
	MU = m.Env.PyDict_SetItem(m, r, oS, bs)
	a = m.M
	oT = MU
gB:
	if 0 <= oT {
		goto gC
	}
	CV = 0
	CW = bs
	goto gz
gA:
	MV = m.Env.PyObject_SetItem(m, r, oS, bs)
	a = m.M
	oT = MV
	goto gB
gC:
	oU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oU {
		goto bq
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oV
	if oV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bq:
	oW = 0
	fq = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[165])))
	MX = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[94])))
	MY = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[1])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[166])))
	bW = Fn10693(m, fq+842160, MW, oW, MX, MY, MZ)
	a = m.M
	if bW != 0 {
		goto gD
	}
	CS = 0
	CT = oW
gE:
	CU = 0
	j = 302
	i = r
	k = CS
	l = CU
	n = av
	o = CT
	p = CU
	goto c
gD:
	M0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	M1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	M2 = m.G11
	M3 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[167])))
	if M1 != M2 {
		goto gF
	}
	M4 = m.Env.PyDict_SetItem(m, r, oX, bW)
	a = m.M
	oY = M4
gG:
	if 0 <= oY {
		goto gH
	}
	CS = 0
	CT = bW
	goto gE
gF:
	M5 = m.Env.PyObject_SetItem(m, r, oX, bW)
	a = m.M
	oY = M5
	goto gG
gH:
	oZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oZ {
		goto br
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = o0
	if o0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
br:
	o1 = 0
	fr = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[168])))
	M7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[94])))
	M8 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	M9 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[169])))
	bX = Fn10693(m, fr+842176, M6, o1, M7, M8, M9)
	a = m.M
	if bX != 0 {
		goto gI
	}
	CP = 0
	CQ = o1
gJ:
	CR = 0
	j = 305
	i = r
	k = CP
	l = CR
	n = av
	o = CQ
	p = CR
	goto c
gI:
	Na = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	Nb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Nc = m.G11
	Nd = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[170])))
	if Nb != Nc {
		goto gK
	}
	Ne = m.Env.PyDict_SetItem(m, r, o2, bX)
	a = m.M
	o3 = Ne
gL:
	if 0 <= o3 {
		goto gM
	}
	CP = 0
	CQ = bX
	goto gJ
gK:
	Nf = m.Env.PyObject_SetItem(m, r, o2, bX)
	a = m.M
	o3 = Nf
	goto gL
gM:
	o4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < o4 {
		goto bs
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = o5
	if o5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bs:
	o6 = 0
	fs = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[171])))
	Nh = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[94])))
	Ni = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[172])))
	bt = Fn10693(m, fs+842192, Ng, o6, Nh, Ni, Nj)
	a = m.M
	if bt != 0 {
		goto gN
	}
	CM = 0
	CN = o6
gO:
	CO = 0
	j = 308
	i = r
	k = CM
	l = CO
	n = av
	o = CN
	p = CO
	goto c
gN:
	Nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	Nl = m.Env.PyList_Append(m, av, bt)
	a = m.M
	Nm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Nn = m.G11
	No = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[173])))
	if Nm != Nn {
		goto gP
	}
	Np = m.Env.PyDict_SetItem(m, r, o7, bt)
	a = m.M
	o8 = Np
gQ:
	if 0 <= o8 {
		goto gR
	}
	CM = 0
	CN = bt
	goto gO
gP:
	Nq = m.Env.PyObject_SetItem(m, r, o7, bt)
	a = m.M
	o8 = Nq
	goto gQ
gR:
	o9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < o9 {
		goto bt
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pa
	if pa != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bt:
	pb = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[4])))
	Ns = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[158])))
	Nt = m.G8
	bY = Fn10700(m, Nt, Ns, Nr, r)
	a = m.M
	if bY == 0 {
		aR = h8
		aS = r
		aT = av
		goto j
	}
	Nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	Fn10703(m, av, bY)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pc {
		goto bu
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pd
	if pd != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bu:
	pe = 0
	pf = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	Nw = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[158])))
	Nx = m.Env.PyDict_SetItem(m, Nv, Nw, bY)
	a = m.M
	if !(pe <= Nx) {
		F = h8
		G = r
		H = 0
		I = pe
		J = bY
		goto f
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pg {
		goto bv
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ph
	if ph != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bv:
	pi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pi {
		goto bw
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pj
	if pj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bw:
	Ny = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[158])))
	bZ = Fn10694(m, Nz)
	a = m.M
	if bZ == 0 {
		c = e
		d = 320
		goto a
	}
	h9 = 320
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[19])))
	ex = Fn10694(m, NB)
	a = m.M
	if ex == 0 {
		g8 = h9
		g9 = bZ
		goto u
	}
	NC = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[174])))
	ey = Fn10704(m, ex, ND, 0)
	a = m.M
	if ey == 0 {
		pk = 0
		F = h9
		G = bZ
		H = pk
		I = pk
		J = ex
		goto f
	}
	pl = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < pl {
		goto bx
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = pm
	if pm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aa == 0 {
		aR = h9
		aS = bZ
		aT = ey
		goto j
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pn {
		goto by
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = po
	if po != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
by:
	pp = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pp {
		goto bz
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = pq
	if pq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bz:
	pr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pr {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = pr + 1
gS:
	aw = Fn10697(m, aa)
	a = m.M
	if aw == 0 {
		ps = 0
		O = 320
		P = ps
		Q = aa
		R = aa
		S = ps
		goto i
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pt {
		goto bA
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pu
	if pu != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bA:
	ft = 320
	aV = Fn10698(m, aw)
	a = m.M
	if aV == 0 {
		cT = ft
		cU = aw
		cV = aa
		goto n
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[175])))
	NE = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[94])))
	px = 0
	ab = Fn10699(m, aV, aw, pw, pw, NE, px)
	a = m.M
	if ab == px {
		g4 = ft
		g5 = aw
		g6 = aV
		g7 = aa
		goto x
	}
	if aw == aa {
		goto gT
	}
	NF = m.G1
	NG = m.Env.PyDict_SetItemString(m, ab, NF+84701, aa)
	a = m.M
	if NG < 0 {
		F = ft
		G = aw
		H = ab
		I = aV
		J = aa
		goto f
	}
gT:
	py = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < py {
		goto bB
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pz
	if pz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bB:
	NH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	NI = m.G11
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[176])))
	pC = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[112])))
	if NH != NI {
		goto gU
	}
	NJ = m.Env.PyDict_SetItem(m, ab, pC, pB)
	a = m.M
	pD = NJ
gV:
	pE = 0
	if pE <= pD {
		goto gW
	}
	v = 321
	w = aw
	x = ab
	y = aV
	z = pE
	goto d
x:
	F = g4
	G = g5
	H = 0
	I = g6
	J = g7
	goto f
gU:
	NK = m.Env.PyObject_SetItem(m, ab, pC, pB)
	a = m.M
	pD = NK
	goto gV
gW:
	fu = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[177])))
	NM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[94])))
	NN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[1])))
	NO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[178])))
	b0 = Fn10693(m, fu+842208, NL, 0, NM, NN, NO)
	a = m.M
	if b0 != 0 {
		goto gX
	}
	CK = 0
gY:
	CL = 0
	j = 323
	i = aw
	k = ab
	l = CL
	n = aV
	o = CK
	p = CL
	goto c
gX:
	NP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	NQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	NR = m.G11
	NS = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[179])))
	if NQ != NR {
		goto gZ
	}
	NT = m.Env.PyDict_SetItem(m, ab, pF, b0)
	a = m.M
	pG = NT
g0:
	if 0 <= pG {
		goto g1
	}
	CK = b0
	goto gY
gZ:
	NU = m.Env.PyObject_SetItem(m, ab, pF, b0)
	a = m.M
	pG = NU
	goto g0
g1:
	pH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pH {
		goto bC
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pI
	if pI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bC:
	NV = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[175])))
	dj = Fn10700(m, aV, NW, aw, ab)
	a = m.M
	if dj == 0 {
		eR = ft
		eS = aw
		eT = ab
		eU = aV
		goto r
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	pJ = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[1])))
	NZ = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[175])))
	N0 = m.Env.PyDict_SetItem(m, NY, NZ, dj)
	a = m.M
	if !(0 <= N0) {
		F = ft
		G = aw
		H = ab
		I = aV
		J = dj
		goto f
	}
	pK = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < pK {
		goto bD
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = pL
	if pL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bD:
	pM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pM {
		goto bE
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = pN
	if pN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bE:
	pO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < pO {
		goto bF
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = pP
	if pP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bF:
	pQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < pQ {
		goto bG
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = pR
	if pR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bG:
	N1 = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[158])))
	b1 = Fn10694(m, N2)
	a = m.M
	if b1 == 0 {
		c = e
		d = 330
		goto a
	}
	ia = 330
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[19])))
	ez = Fn10694(m, N4)
	a = m.M
	if ez == 0 {
		g8 = ia
		g9 = b1
		goto u
	}
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[180])))
	pS = 0
	eA = Fn10704(m, ez, N6, pS)
	a = m.M
	if eA == pS {
		iW = ia
		iX = b1
		iY = ez
		goto H
	}
	pT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < pT {
		goto bH
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = pU
	if pU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	aq = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aq == 0 {
		f = ia
		g = b1
		h = eA
		goto b
	}
	pV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pV {
		goto bI
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pW
	if pW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bI:
	pX = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < pX {
		goto bJ
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = pY
	if pY != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bJ:
	pZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < pZ {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = pZ + 1
g2:
	ax = Fn10697(m, aq)
	a = m.M
	if ax != 0 {
		goto g3
	}
	C9 = 330
	i2 = aq
	goto au
H:
	CJ = 0
	F = iW
	G = iX
	H = CJ
	I = iY
	J = CJ
	goto f
g3:
	p0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p0 {
		goto bK
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p1
	if p1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bK:
	fv = 330
	aW = Fn10698(m, ax)
	a = m.M
	if aW == 0 {
		aR = fv
		aS = ax
		aT = aq
		goto j
	}
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[181])))
	N7 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[94])))
	ac = Fn10699(m, aW, ax, p3, p3, N7, 0)
	a = m.M
	if ac == 0 {
		F = fv
		G = ax
		H = aW
		I = aq
		J = 0
		goto f
	}
	if ax == aq {
		goto g4
	}
	N8 = m.G1
	N9 = m.Env.PyDict_SetItemString(m, ac, N8+84701, aq)
	a = m.M
	if N9 < 0 {
		F = fv
		G = ax
		H = aW
		I = aq
		J = ac
		goto f
	}
g4:
	p4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p4 {
		goto bL
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p5
	if p5 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bL:
	Oa = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Ob = m.G11
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[176])))
	p8 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[112])))
	if Oa != Ob {
		goto g5
	}
	Oc = m.Env.PyDict_SetItem(m, ac, p8, p7)
	a = m.M
	p9 = Oc
g6:
	qa = 0
	if qa <= p9 {
		goto g7
	}
	v = 332
	w = ax
	x = aW
	y = qa
	z = ac
	goto d
g5:
	Od = m.Env.PyObject_SetItem(m, ac, p8, p7)
	a = m.M
	p9 = Od
	goto g6
g7:
	ib = 0
	fw = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[182])))
	Of = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[94])))
	Og = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	Oh = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[183])))
	b2 = Fn10693(m, fw+842224, Oe, ib, Of, Og, Oh)
	a = m.M
	if b2 == ib {
		CH = ib
		goto g8
	}
	Oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	Oj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Ok = m.G11
	Ol = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[179])))
	if Oj != Ok {
		goto g9
	}
	Om = m.Env.PyDict_SetItem(m, ac, qb, b2)
	a = m.M
	qc = Om
ha:
	if 0 <= qc {
		goto hb
	}
	CH = b2
g8:
	CI = 0
	j = 334
	i = ax
	k = aW
	l = CI
	n = CH
	o = ac
	p = CI
	goto c
g9:
	On = m.Env.PyObject_SetItem(m, ac, qb, b2)
	a = m.M
	qc = On
	goto ha
hb:
	qd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qd {
		goto bM
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qe
	if qe != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bM:
	Oo = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[181])))
	dk = Fn10700(m, aW, Op, ax, ac)
	a = m.M
	if dk == 0 {
		gy = fv
		gz = ax
		gA = aW
		gB = ac
		goto s
	}
	Oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	qf = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[1])))
	Os = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[181])))
	Ot = m.Env.PyDict_SetItem(m, Or, Os, dk)
	a = m.M
	if Ot < 0 {
		F = fv
		G = ax
		H = aW
		I = dk
		J = ac
		goto f
	}
	qg = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qg {
		goto bN
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qh
	if qh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bN:
	qi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qi {
		goto bO
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qj
	if qj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bO:
	qk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qk {
		goto bP
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ql
	if ql != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bP:
	qm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qm {
		goto bQ
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qn
	if qn != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bQ:
	Ou = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[158])))
	b3 = Fn10694(m, Ov)
	a = m.M
	if b3 == 0 {
		c = e
		d = 337
		goto a
	}
	ic = 337
	Ow = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[19])))
	eB = Fn10694(m, Ox)
	a = m.M
	if eB == 0 {
		g8 = ic
		g9 = b3
		goto u
	}
	qo = 0
	Oy = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[184])))
	eC = Fn10704(m, eB, Oz, qo)
	a = m.M
	if eC == 0 {
		F = ic
		G = b3
		H = eB
		I = qo
		J = 0
		goto f
	}
	qp = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < qp {
		goto bR
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = qq
	if qq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ad == 0 {
		cT = ic
		cU = b3
		cV = eC
		goto n
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qr {
		goto bS
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qs
	if qs != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bS:
	qt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < qt {
		goto bT
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = qu
	if qu != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bT:
	qv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qv {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = qv + 1
hc:
	ay = Fn10697(m, ad)
	a = m.M
	if ay == 0 {
		a3 = 337
		a4 = ad
		a5 = 0
		a6 = ad
		goto l
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qw {
		goto bU
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qx
	if qx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bU:
	fx = 337
	aX = Fn10698(m, ay)
	a = m.M
	if aX == 0 {
		f = fx
		g = ay
		h = ad
		goto b
	}
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[185])))
	OA = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[94])))
	ae = Fn10699(m, aX, ay, qz, qz, OA, 0)
	a = m.M
	if ae == 0 {
		F = fx
		G = ay
		H = ad
		I = 0
		J = aX
		goto f
	}
	if ay == ad {
		goto hd
	}
	OB = m.G1
	OC = m.Env.PyDict_SetItemString(m, ae, OB+84701, ad)
	a = m.M
	if OC < 0 {
		F = fx
		G = ay
		H = ad
		I = ae
		J = aX
		goto f
	}
hd:
	qA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qA {
		goto bV
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qB
	if qB != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bV:
	OD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	OE = m.G11
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[176])))
	qE = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[112])))
	if OD != OE {
		goto he
	}
	OF = m.Env.PyDict_SetItem(m, ae, qE, qD)
	a = m.M
	qF = OF
hf:
	qG = 0
	if qG <= qF {
		goto hg
	}
	v = 339
	w = ay
	x = qG
	y = ae
	z = aX
	goto d
he:
	OG = m.Env.PyObject_SetItem(m, ae, qE, qD)
	a = m.M
	qF = OG
	goto hf
hg:
	fy = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[186])))
	OI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[94])))
	OJ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[1])))
	OK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[187])))
	b4 = Fn10693(m, fy+842240, OH, 0, OI, OJ, OK)
	a = m.M
	if b4 != 0 {
		goto hh
	}
	CF = 0
hi:
	CG = 0
	j = 341
	i = ay
	k = CF
	l = CG
	n = ae
	o = aX
	p = CG
	goto c
hh:
	OL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	OM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ON = m.G11
	OO = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[179])))
	if OM != ON {
		goto hj
	}
	OP = m.Env.PyDict_SetItem(m, ae, qH, b4)
	a = m.M
	qI = OP
hk:
	if 0 <= qI {
		goto hl
	}
	CF = b4
	goto hi
hj:
	OQ = m.Env.PyObject_SetItem(m, ae, qH, b4)
	a = m.M
	qI = OQ
	goto hk
hl:
	qJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < qJ {
		goto bW
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = qK
	if qK != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bW:
	OR = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[185])))
	dl = Fn10700(m, aX, OS, ay, ae)
	a = m.M
	if dl == 0 {
		v = fx
		w = ay
		x = 0
		y = ae
		z = aX
		goto d
	}
	OT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	qL = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[1])))
	OV = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[185])))
	OW = m.Env.PyDict_SetItem(m, OU, OV, dl)
	a = m.M
	if !(0 <= OW) {
		F = fx
		G = ay
		H = dl
		I = ae
		J = aX
		goto f
	}
	qM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qM {
		goto bX
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = qN
	if qN != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bX:
	qO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qO {
		goto bY
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qP
	if qP != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bY:
	qQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qQ {
		goto bZ
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qR
	if qR != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bZ:
	qS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qS {
		goto b0
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qT
	if qT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b0:
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[175])))
	b5 = Fn10694(m, OY)
	a = m.M
	if b5 == 0 {
		c = e
		d = 345
		goto a
	}
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[188])))
	qW = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[189])))
	OZ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(OZ)+76))
	if qX == 0 {
		goto hm
	}
	O0 = m.T0[qX].(func(*base.Module, int32, int32, int32) int32)(m, b5, qW, qV)
	a = m.M
	qY = O0
hn:
	id = 0
	if id <= qY {
		goto ho
	}
	f = 345
	g = b5
	h = id
	goto b
hm:
	O1 = m.Env.PyObject_SetAttr(m, b5, qW, qV)
	a = m.M
	qY = O1
	goto hn
ho:
	qZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < qZ {
		goto b1
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = q0
	if q0 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
b1:
	O2 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[175])))
	b6 = Fn10694(m, O3)
	a = m.M
	if b6 == 0 {
		c = e
		d = 352
		goto a
	}
	O4 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[190])))
	O5 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(O5)+72))
	if q2 == 0 {
		goto hp
	}
	O6 = m.T0[q2].(func(*base.Module, int32, int32) int32)(m, b6, q1)
	a = m.M
	bu = O6
hq:
	if bu != 0 {
		goto hr
	}
	f = 352
	g = b6
	h = id
	goto b
hp:
	O7 = m.Env.PyObject_GetAttr(m, b6, q1)
	a = m.M
	bu = O7
	goto hq
hr:
	q3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < q3 {
		goto b2
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = q4
	if q4 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b2:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[191])))
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[189])))
	O8 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(O8)+76))
	if q8 == 0 {
		goto hs
	}
	O9 = m.T0[q8].(func(*base.Module, int32, int32, int32) int32)(m, bu, q7, q6)
	a = m.M
	q9 = O9
ht:
	ie = 0
	if ie <= q9 {
		goto hu
	}
	A = 352
	B = 0
	C = bu
	D = ie
	goto g
hs:
	Pa = m.Env.PyObject_SetAttr(m, bu, q7, q6)
	a = m.M
	q9 = Pa
	goto ht
hu:
	ra = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ra {
		goto b3
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rb
	if rb != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b3:
	Pb = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[175])))
	b7 = Fn10694(m, Pc)
	a = m.M
	if b7 == 0 {
		c = e
		d = 354
		goto a
	}
	Pd = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[192])))
	Pe = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(Pe)+72))
	if rd == 0 {
		goto hv
	}
	Pf = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, b7, rc)
	a = m.M
	bv = Pf
hw:
	if bv != 0 {
		goto hx
	}
	A = 354
	B = 0
	C = b7
	D = ie
	goto g
hv:
	Pg = m.Env.PyObject_GetAttr(m, b7, rc)
	a = m.M
	bv = Pg
	goto hw
hx:
	re = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < re {
		goto b4
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = rf
	if rf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b4:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[193])))
	ri = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[189])))
	Ph = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(Ph)+76))
	if rj == 0 {
		goto hy
	}
	Pi = m.T0[rj].(func(*base.Module, int32, int32, int32) int32)(m, bv, ri, rh)
	a = m.M
	rk = Pi
hz:
	rl = 0
	if rl <= rk {
		goto hA
	}
	f = 354
	g = bv
	h = rl
	goto b
hy:
	Pj = m.Env.PyObject_SetAttr(m, bv, ri, rh)
	a = m.M
	rk = Pj
	goto hz
hA:
	rm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rm {
		goto b5
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rn
	if rn != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b5:
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[181])))
	b8 = Fn10694(m, Pl)
	a = m.M
	if b8 == 0 {
		c = e
		d = 360
		goto a
	}
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[194])))
	rq = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[189])))
	Pm = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(Pm)+76))
	if rr == 0 {
		goto hB
	}
	Pn = m.T0[rr].(func(*base.Module, int32, int32, int32) int32)(m, b8, rq, rp)
	a = m.M
	rs = Pn
hC:
	ig = 0
	if ig <= rs {
		goto hD
	}
	f = 360
	g = b8
	h = ig
	goto b
hB:
	Po = m.Env.PyObject_SetAttr(m, b8, rq, rp)
	a = m.M
	rs = Po
	goto hC
hD:
	rt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rt {
		goto b6
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ru
	if ru != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b6:
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[181])))
	b9 = Fn10694(m, Pq)
	a = m.M
	if b9 == 0 {
		c = e
		d = 367
		goto a
	}
	Pr = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[195])))
	Ps = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(Ps)+72))
	if rw == 0 {
		goto hE
	}
	Pt = m.T0[rw].(func(*base.Module, int32, int32) int32)(m, b9, rv)
	a = m.M
	bw = Pt
hF:
	if bw != 0 {
		goto hG
	}
	f = 367
	g = b9
	h = ig
	goto b
hE:
	Pu = m.Env.PyObject_GetAttr(m, b9, rv)
	a = m.M
	bw = Pu
	goto hF
hG:
	rx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < rx {
		goto b7
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ry
	if ry != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
b7:
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[196])))
	rB = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[189])))
	Pv = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(Pv)+76))
	if rC == 0 {
		goto hH
	}
	Pw = m.T0[rC].(func(*base.Module, int32, int32, int32) int32)(m, bw, rB, rA)
	a = m.M
	rD = Pw
hI:
	ih = 0
	if ih <= rD {
		goto hJ
	}
	A = 367
	B = 0
	C = bw
	D = ih
	goto g
hH:
	Px = m.Env.PyObject_SetAttr(m, bw, rB, rA)
	a = m.M
	rD = Px
	goto hI
hJ:
	rE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rE {
		goto b8
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rF
	if rF != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b8:
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[181])))
	ca = Fn10694(m, Pz)
	a = m.M
	if ca == 0 {
		c = e
		d = 369
		goto a
	}
	PA = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[197])))
	PB = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(PB)+72))
	if rH == 0 {
		goto hK
	}
	PC = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, ca, rG)
	a = m.M
	bx = PC
hL:
	if bx != 0 {
		goto hM
	}
	A = 369
	B = 0
	C = ca
	D = ih
	goto g
hK:
	PD = m.Env.PyObject_GetAttr(m, ca, rG)
	a = m.M
	bx = PD
	goto hL
hM:
	rI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < rI {
		goto b9
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = rJ
	if rJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
b9:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[198])))
	rM = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[189])))
	PE = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(PE)+76))
	if rN == 0 {
		goto hN
	}
	PF = m.T0[rN].(func(*base.Module, int32, int32, int32) int32)(m, bx, rM, rL)
	a = m.M
	rO = PF
hO:
	ii = 0
	if ii <= rO {
		goto hP
	}
	f = 369
	g = bx
	h = ii
	goto b
hN:
	PG = m.Env.PyObject_SetAttr(m, bx, rM, rL)
	a = m.M
	rO = PG
	goto hO
hP:
	rP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rP {
		goto ca
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rQ
	if rQ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ca:
	PH = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[181])))
	cb = Fn10694(m, PI)
	a = m.M
	if cb == 0 {
		c = e
		d = 373
		goto a
	}
	PJ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[199])))
	PK = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(PK)+72))
	if rS == 0 {
		goto hQ
	}
	PL = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, cb, rR)
	a = m.M
	by = PL
hR:
	if by != 0 {
		goto hS
	}
	f = 373
	g = cb
	h = ii
	goto b
hQ:
	PM = m.Env.PyObject_GetAttr(m, cb, rR)
	a = m.M
	by = PM
	goto hR
hS:
	rT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < rT {
		goto cb
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = rU
	if rU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cb:
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[200])))
	rX = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[189])))
	PN = *(*int32)(unsafe.Add(a, uint32(by)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(PN)+76))
	if rY == 0 {
		goto hT
	}
	PO = m.T0[rY].(func(*base.Module, int32, int32, int32) int32)(m, by, rX, rW)
	a = m.M
	rZ = PO
hU:
	ij = 0
	if ij <= rZ {
		goto hV
	}
	A = 373
	B = 0
	C = by
	D = ij
	goto g
hT:
	PP = m.Env.PyObject_SetAttr(m, by, rX, rW)
	a = m.M
	rZ = PP
	goto hU
hV:
	r0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < r0 {
		goto cc
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = r1
	if r1 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cc:
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[181])))
	cc = Fn10694(m, PR)
	a = m.M
	if cc == 0 {
		c = e
		d = 377
		goto a
	}
	PS = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[201])))
	PT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(PT)+72))
	if r3 == 0 {
		goto hW
	}
	PU = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, cc, r2)
	a = m.M
	bz = PU
hX:
	if bz != 0 {
		goto hY
	}
	A = 377
	B = 0
	C = cc
	D = ij
	goto g
hW:
	PV = m.Env.PyObject_GetAttr(m, cc, r2)
	a = m.M
	bz = PV
	goto hX
hY:
	r4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < r4 {
		goto cd
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = r5
	if r5 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cd:
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[202])))
	r8 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[189])))
	PW = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(PW)+76))
	if r9 == 0 {
		goto hZ
	}
	PX = m.T0[r9].(func(*base.Module, int32, int32, int32) int32)(m, bz, r8, r7)
	a = m.M
	sa = PX
h0:
	ik = 0
	if ik <= sa {
		goto h1
	}
	f = 377
	g = bz
	h = ik
	goto b
hZ:
	PY = m.Env.PyObject_SetAttr(m, bz, r8, r7)
	a = m.M
	sa = PY
	goto h0
h1:
	sb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sb {
		goto ce
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sc
	if sc != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ce:
	PZ = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[181])))
	cd = Fn10694(m, P0)
	a = m.M
	if cd == 0 {
		c = e
		d = 383
		goto a
	}
	P1 = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[192])))
	P2 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	se = *(*int32)(unsafe.Add(a, uint32(P2)+72))
	if se == 0 {
		goto h2
	}
	P3 = m.T0[se].(func(*base.Module, int32, int32) int32)(m, cd, sd)
	a = m.M
	bA = P3
h3:
	if bA != 0 {
		goto h4
	}
	f = 383
	g = cd
	h = ik
	goto b
h2:
	P4 = m.Env.PyObject_GetAttr(m, cd, sd)
	a = m.M
	bA = P4
	goto h3
h4:
	sf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sf {
		goto cf
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sg
	if sg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cf:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[203])))
	sj = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[189])))
	P5 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(P5)+76))
	if sk == 0 {
		goto h5
	}
	P6 = m.T0[sk].(func(*base.Module, int32, int32, int32) int32)(m, bA, sj, si)
	a = m.M
	sl = P6
h6:
	sm = 0
	if sm <= sl {
		goto h7
	}
	A = 383
	B = 0
	C = bA
	D = sm
	goto g
h5:
	P7 = m.Env.PyObject_SetAttr(m, bA, sj, si)
	a = m.M
	sl = P7
	goto h6
h7:
	sn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sn {
		goto cg
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = so
	if so != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cg:
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[185])))
	ce = Fn10694(m, P9)
	a = m.M
	if ce == 0 {
		c = e
		d = 388
		goto a
	}
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[204])))
	sr = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[189])))
	Qa = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(Qa)+76))
	if ss == 0 {
		goto h8
	}
	Qb = m.T0[ss].(func(*base.Module, int32, int32, int32) int32)(m, ce, sr, sq)
	a = m.M
	st = Qb
h9:
	il = 0
	if il <= st {
		goto ia
	}
	A = 388
	B = 0
	C = ce
	D = il
	goto g
h8:
	Qc = m.Env.PyObject_SetAttr(m, ce, sr, sq)
	a = m.M
	st = Qc
	goto h9
ia:
	su = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < su {
		goto ch
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = sv
	if sv != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ch:
	Qd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[181])))
	cf = Fn10694(m, Qe)
	a = m.M
	if cf == 0 {
		c = e
		d = 394
		goto a
	}
	Qf = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[195])))
	Qg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(Qg)+72))
	if sx == 0 {
		goto ib
	}
	Qh = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, cf, sw)
	a = m.M
	bB = Qh
ic:
	if bB != 0 {
		goto id
	}
	A = 394
	B = 0
	C = cf
	D = il
	goto g
ib:
	Qi = m.Env.PyObject_GetAttr(m, cf, sw)
	a = m.M
	bB = Qi
	goto ic
id:
	sy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sy {
		goto ci
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sz
	if sz != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ci:
	Qj = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[189])))
	Qk = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Qk)+72))
	if sB == 0 {
		goto ie
	}
	Ql = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, bB, sA)
	a = m.M
	bd = Ql
ig:
	if bd != 0 {
		goto ih
	}
	f = 394
	g = bB
	h = 0
	goto b
ie:
	Qm = m.Env.PyObject_GetAttr(m, bB, sA)
	a = m.M
	bd = Qm
	goto ig
ih:
	sC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sC {
		goto cj
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sD
	if sD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cj:
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[185])))
	cg = Fn10694(m, Qo)
	a = m.M
	if cg != 0 {
		goto ii
	}
	aJ = 394
	aK = bd
k:
	CE = 0
	A = aJ
	B = CE
	C = aK
	D = CE
	goto g
ii:
	Qp = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[195])))
	Qq = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(Qq)+72))
	if sF == 0 {
		goto ij
	}
	Qr = m.T0[sF].(func(*base.Module, int32, int32) int32)(m, cg, sE)
	a = m.M
	bC = Qr
ik:
	if bC != 0 {
		goto il
	}
	cT = 394
	cU = cg
	cV = bd
	goto n
ij:
	Qs = m.Env.PyObject_GetAttr(m, cg, sE)
	a = m.M
	bC = Qs
	goto ik
il:
	sG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sG {
		goto ck
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sH
	if sH != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ck:
	Qt = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[189])))
	Qu = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(Qu)+76))
	if sJ == 0 {
		goto im
	}
	Qv = m.T0[sJ].(func(*base.Module, int32, int32, int32) int32)(m, bC, sI, bd)
	a = m.M
	sK = Qv
in:
	sL = 0
	if sL <= sK {
		goto io
	}
	O = 394
	P = sL
	Q = bC
	R = bd
	S = 0
	goto i
im:
	Qw = m.Env.PyObject_SetAttr(m, bC, sI, bd)
	a = m.M
	sK = Qw
	goto in
io:
	sM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < sM {
		goto cl
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = sN
	if sN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cl:
	sO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sO {
		goto cm
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sP
	if sP != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cm:
	Qx = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[181])))
	ch = Fn10694(m, Qy)
	a = m.M
	if ch == 0 {
		c = e
		d = 395
		goto a
	}
	Qz = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[197])))
	QA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(QA)+72))
	if sR == 0 {
		goto ip
	}
	QB = m.T0[sR].(func(*base.Module, int32, int32) int32)(m, ch, sQ)
	a = m.M
	bD = QB
iq:
	if bD != 0 {
		goto ir
	}
	s = 395
	t = 0
	u = ch
e:
	CD = 0
	O = s
	P = t
	Q = u
	R = CD
	S = CD
	goto i
ip:
	QC = m.Env.PyObject_GetAttr(m, ch, sQ)
	a = m.M
	bD = QC
	goto iq
ir:
	sS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sS {
		goto cn
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = sT
	if sT != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cn:
	QD = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[189])))
	QE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	sV = *(*int32)(unsafe.Add(a, uint32(QE)+72))
	if sV == 0 {
		goto is
	}
	QF = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, bD, sU)
	a = m.M
	be = QF
it:
	if be != 0 {
		goto iu
	}
	aJ = 395
	aK = bD
	goto k
is:
	QG = m.Env.PyObject_GetAttr(m, bD, sU)
	a = m.M
	be = QG
	goto it
iu:
	sW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sW {
		goto co
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sX
	if sX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
co:
	sY = 395
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[185])))
	ci = Fn10694(m, QI)
	a = m.M
	if ci == 0 {
		gw = sY
		gx = be
		goto t
	}
	QJ = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[197])))
	QK = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	s0 = *(*int32)(unsafe.Add(a, uint32(QK)+72))
	if s0 == 0 {
		goto iv
	}
	QL = m.T0[s0].(func(*base.Module, int32, int32) int32)(m, ci, sZ)
	a = m.M
	bE = QL
iw:
	if bE != 0 {
		goto ix
	}
	s1 = 0
	O = sY
	P = s1
	Q = be
	R = ci
	S = s1
	goto i
t:
	s = gw
	t = 0
	u = gx
	goto e
iv:
	QM = m.Env.PyObject_GetAttr(m, ci, sZ)
	a = m.M
	bE = QM
	goto iw
ix:
	s2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < s2 {
		goto cp
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = s3
	if s3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cp:
	QN = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[189])))
	QO = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(QO)+76))
	if s5 == 0 {
		goto iy
	}
	QP = m.T0[s5].(func(*base.Module, int32, int32, int32) int32)(m, bE, s4, be)
	a = m.M
	s6 = QP
iz:
	s7 = 0
	if s7 <= s6 {
		goto iA
	}
	v = 395
	w = bE
	x = s7
	y = be
	z = 0
	goto d
iy:
	QQ = m.Env.PyObject_SetAttr(m, bE, s4, be)
	a = m.M
	s6 = QQ
	goto iz
iA:
	s8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < s8 {
		goto cq
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = s9
	if s9 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cq:
	ta = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ta {
		goto cr
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = tb
	if tb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cr:
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[181])))
	cj = Fn10694(m, QS)
	a = m.M
	if cj == 0 {
		c = e
		d = 396
		goto a
	}
	QT = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[199])))
	QU = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	td = *(*int32)(unsafe.Add(a, uint32(QU)+72))
	if td == 0 {
		goto iB
	}
	QV = m.T0[td].(func(*base.Module, int32, int32) int32)(m, cj, tc)
	a = m.M
	bF = QV
iC:
	if bF != 0 {
		goto iD
	}
	f = 396
	g = cj
	h = 0
	goto b
iB:
	QW = m.Env.PyObject_GetAttr(m, cj, tc)
	a = m.M
	bF = QW
	goto iC
iD:
	te = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < te {
		goto cs
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = tf
	if tf != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cs:
	QX = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[189])))
	QY = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	th = *(*int32)(unsafe.Add(a, uint32(QY)+72))
	if th == 0 {
		goto iE
	}
	QZ = m.T0[th].(func(*base.Module, int32, int32) int32)(m, bF, tg)
	a = m.M
	bf = QZ
iF:
	if bf != 0 {
		goto iG
	}
	s = 396
	t = 0
	u = bF
	goto e
iE:
	Q0 = m.Env.PyObject_GetAttr(m, bF, tg)
	a = m.M
	bf = Q0
	goto iF
iG:
	ti = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ti {
		goto ct
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tj
	if tj != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ct:
	im = 396
	Q1 = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[185])))
	ck = Fn10694(m, Q2)
	a = m.M
	if ck == 0 {
		in = 0
		F = im
		G = bf
		H = in
		I = in
		J = in
		goto f
	}
	Q3 = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[199])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(Q4)+72))
	if tl == 0 {
		goto iH
	}
	Q5 = m.T0[tl].(func(*base.Module, int32, int32) int32)(m, ck, tk)
	a = m.M
	bG = Q5
iI:
	if bG == 0 {
		iW = im
		iX = bf
		iY = ck
		goto H
	}
	tm = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < tm {
		goto cu
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = tn
	if tn != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cu:
	Q7 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[189])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	tp = *(*int32)(unsafe.Add(a, uint32(Q8)+76))
	if tp == 0 {
		goto iJ
	}
	Q9 = m.T0[tp].(func(*base.Module, int32, int32, int32) int32)(m, bG, to, bf)
	a = m.M
	tq = Q9
iK:
	tr = 0
	if tr <= tq {
		goto iL
	}
	F = im
	G = bf
	H = 0
	I = tr
	J = bG
	goto f
iH:
	Q6 = m.Env.PyObject_GetAttr(m, ck, tk)
	a = m.M
	bG = Q6
	goto iI
iJ:
	Ra = m.Env.PyObject_SetAttr(m, bG, to, bf)
	a = m.M
	tq = Ra
	goto iK
iL:
	ts = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ts {
		goto cv
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = tt
	if tt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cv:
	tu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < tu {
		goto cw
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = tv
	if tv != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cw:
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[185])))
	cl = Fn10694(m, Rc)
	a = m.M
	if cl == 0 {
		c = e
		d = 397
		goto a
	}
	Rd = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[205])))
	Re = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(Re)+72))
	if tx == 0 {
		goto iM
	}
	Rf = m.T0[tx].(func(*base.Module, int32, int32) int32)(m, cl, tw)
	a = m.M
	bH = Rf
iN:
	if bH != 0 {
		goto iO
	}
	aJ = 397
	aK = cl
	goto k
iM:
	Rg = m.Env.PyObject_GetAttr(m, cl, tw)
	a = m.M
	bH = Rg
	goto iN
iO:
	ty = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ty {
		goto cx
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = tz
	if tz != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cx:
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[206])))
	tC = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[189])))
	Rh = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Rh)+76))
	if tD == 0 {
		goto iP
	}
	Ri = m.T0[tD].(func(*base.Module, int32, int32, int32) int32)(m, bH, tC, tB)
	a = m.M
	tE = Ri
iQ:
	io = 0
	if io <= tE {
		goto iR
	}
	f = 397
	g = bH
	h = io
	goto b
iP:
	Rj = m.Env.PyObject_SetAttr(m, bH, tC, tB)
	a = m.M
	tE = Rj
	goto iQ
iR:
	tF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < tF {
		goto cy
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = tG
	if tG != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cy:
	Rk = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[181])))
	cm = Fn10694(m, Rl)
	a = m.M
	if cm == 0 {
		c = e
		d = 402
		goto a
	}
	Rm = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[201])))
	Rn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(Rn)+72))
	if tI == 0 {
		goto iS
	}
	Ro = m.T0[tI].(func(*base.Module, int32, int32) int32)(m, cm, tH)
	a = m.M
	bI = Ro
iT:
	if bI != 0 {
		goto iU
	}
	f = 402
	g = cm
	h = io
	goto b
iS:
	Rp = m.Env.PyObject_GetAttr(m, cm, tH)
	a = m.M
	bI = Rp
	goto iT
iU:
	tJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < tJ {
		goto cz
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = tK
	if tK != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cz:
	Rq = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[189])))
	Rr = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(Rr)+72))
	if tM == 0 {
		goto iV
	}
	Rs = m.T0[tM].(func(*base.Module, int32, int32) int32)(m, bI, tL)
	a = m.M
	bg = Rs
iW:
	if bg != 0 {
		goto iX
	}
	aJ = 402
	aK = bI
	goto k
iV:
	Rt = m.Env.PyObject_GetAttr(m, bI, tL)
	a = m.M
	bg = Rt
	goto iW
iX:
	tN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < tN {
		goto cA
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = tO
	if tO != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cA:
	ip = 402
	iq = 0
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[185])))
	cn = Fn10694(m, Rv)
	a = m.M
	if cn == iq {
		iW = ip
		iX = bg
		iY = iq
		goto H
	}
	Rw = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[201])))
	Rx = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(Rx)+72))
	if tQ == 0 {
		goto iY
	}
	Ry = m.T0[tQ].(func(*base.Module, int32, int32) int32)(m, cn, tP)
	a = m.M
	bJ = Ry
iZ:
	if bJ != 0 {
		goto i0
	}
	F = ip
	G = bg
	H = 0
	I = iq
	J = cn
	goto f
iY:
	Rz = m.Env.PyObject_GetAttr(m, cn, tP)
	a = m.M
	bJ = Rz
	goto iZ
i0:
	tR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tR {
		goto cB
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = tS
	if tS != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cB:
	RA = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[189])))
	RB = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(RB)+76))
	if tU == 0 {
		goto i1
	}
	RC = m.T0[tU].(func(*base.Module, int32, int32, int32) int32)(m, bJ, tT, bg)
	a = m.M
	tV = RC
i2:
	if 0 <= tV {
		goto i3
	}
	tW = 0
	F = ip
	G = bg
	H = tW
	I = bJ
	J = tW
	goto f
i1:
	RD = m.Env.PyObject_SetAttr(m, bJ, tT, bg)
	a = m.M
	tV = RD
	goto i2
i3:
	tX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < tX {
		goto cC
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = tY
	if tY != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cC:
	tZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < tZ {
		goto cD
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = t0
	if t0 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cD:
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[181])))
	co = Fn10694(m, RF)
	a = m.M
	if co == 0 {
		c = e
		d = 403
		goto a
	}
	RG = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[192])))
	RH = *(*int32)(unsafe.Add(a, uint32(co)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(RH)+72))
	if t2 == 0 {
		goto i4
	}
	RI = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, co, t1)
	a = m.M
	bK = RI
i5:
	if bK == 0 {
		CC = co
		goto cE
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < t3 {
		goto cF
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = t4
	if t4 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cF:
	RK = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[189])))
	RL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(RL)+72))
	if t6 == 0 {
		goto i6
	}
	RM = m.T0[t6].(func(*base.Module, int32, int32) int32)(m, bK, t5)
	a = m.M
	bh = RM
i7:
	if bh != 0 {
		goto i8
	}
	f = 403
	g = bK
	h = 0
	goto b
i4:
	RJ = m.Env.PyObject_GetAttr(m, co, t1)
	a = m.M
	bK = RJ
	goto i5
cE:
	s = 403
	t = 0
	u = CC
	goto e
i6:
	RN = m.Env.PyObject_GetAttr(m, bK, t5)
	a = m.M
	bh = RN
	goto i7
i8:
	t7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < t7 {
		goto cG
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = t8
	if t8 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cG:
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[185])))
	cp = Fn10694(m, RP)
	a = m.M
	if cp == 0 {
		CC = bh
		goto cE
	}
	RQ = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[192])))
	RR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(RR)+72))
	if ua == 0 {
		goto i9
	}
	RS = m.T0[ua].(func(*base.Module, int32, int32) int32)(m, cp, t9)
	a = m.M
	bL = RS
ja:
	if bL != 0 {
		goto jb
	}
	aR = 403
	aS = cp
	aT = bh
	goto j
i9:
	RT = m.Env.PyObject_GetAttr(m, cp, t9)
	a = m.M
	bL = RT
	goto ja
jb:
	ub = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ub {
		goto cH
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uc
	if uc != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cH:
	RU = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[189])))
	RV = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(RV)+76))
	if ue == 0 {
		goto jc
	}
	RW = m.T0[ue].(func(*base.Module, int32, int32, int32) int32)(m, bL, ud, bh)
	a = m.M
	uf = RW
jd:
	ug = 0
	if ug <= uf {
		goto je
	}
	O = 403
	P = ug
	Q = bh
	R = bL
	S = 0
	goto i
jc:
	RX = m.Env.PyObject_SetAttr(m, bL, ud, bh)
	a = m.M
	uf = RX
	goto jd
je:
	uh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < uh {
		goto cI
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ui
	if ui != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cI:
	uj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < uj {
		goto cJ
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = uk
	if uk != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cJ:
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[141])))
	eD = Fn10694(m, RZ)
	a = m.M
	if eD == 0 {
		c = e
		d = 409
		goto a
	}
	ir = 0
	ul = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	R1 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[207])))
	R2 = m.Env.PyDict_SetItem(m, R0, R1, eD)
	a = m.M
	if !(ir <= R2) {
		A = 409
		B = 0
		C = eD
		D = ir
		goto g
	}
	um = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < um {
		goto cK
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = un
	if un != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
cK:
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[175])))
	dm = Fn10694(m, R4)
	a = m.M
	if dm == 0 {
		c = e
		d = 412
		goto a
	}
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[110])))
	eE = Fn10694(m, R6)
	a = m.M
	if eE == 0 {
		A = 412
		B = 0
		C = dm
		D = ir
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	af = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if af == 0 {
		uo = 0
		O = 412
		P = uo
		Q = eE
		R = dm
		S = uo
		goto i
	}
	up = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < up {
		goto cL
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = uq
	if uq != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cL:
	ur = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ur {
		goto cM
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = us
	if us != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cM:
	ut = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ut {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ut + 1
jf:
	gY = 412
	az = Fn10697(m, af)
	a = m.M
	if az == 0 {
		uu = 0
		v = gY
		w = af
		x = uu
		y = af
		z = uu
		goto d
	}
	uv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < uv {
		goto cN
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = uw
	if uw != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cN:
	aY = Fn10698(m, az)
	a = m.M
	if aY == 0 {
		cT = gY
		cU = af
		cV = az
		goto n
	}
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[40])))
	R7 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[94])))
	uz = 0
	ag = Fn10699(m, aY, az, uy, uy, R7, uz)
	a = m.M
	if ag == uz {
		g4 = gY
		g5 = af
		g6 = aY
		g7 = az
		goto x
	}
	if az == af {
		goto jg
	}
	R8 = m.G1
	R9 = m.Env.PyDict_SetItemString(m, ag, R8+84701, af)
	a = m.M
	if R9 < 0 {
		F = gY
		G = af
		H = ag
		I = aY
		J = az
		goto f
	}
jg:
	uA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < uA {
		goto cO
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = uB
	if uB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cO:
	Sa = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Sb = m.G11
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[4])))
	uE = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[112])))
	if Sa != Sb {
		goto jh
	}
	Sc = m.Env.PyDict_SetItem(m, ag, uE, uD)
	a = m.M
	uF = Sc
ji:
	uG = 0
	if uG <= uF {
		goto jj
	}
	bP = 413
	bQ = ag
	bR = 0
	bS = aY
	bT = az
	bU = uG
	goto q
jh:
	Sd = m.Env.PyObject_SetItem(m, ag, uE, uD)
	a = m.M
	uF = Sd
	goto ji
jj:
	Se = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Sf = m.G11
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[208])))
	uJ = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[209])))
	if Se != Sf {
		goto jk
	}
	Sg = m.Env.PyDict_SetItem(m, ag, uJ, uI)
	a = m.M
	uK = Sg
jl:
	is = 0
	if is <= uK {
		goto jm
	}
	bP = 414
	bQ = ag
	bR = 0
	bS = aY
	bT = az
	bU = is
	goto q
jk:
	Sh = m.Env.PyObject_SetItem(m, ag, uJ, uI)
	a = m.M
	uK = Sh
	goto jl
jm:
	Si = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[40])))
	dn = Fn10700(m, aY, Sj, az, ag)
	a = m.M
	if dn == 0 {
		bP = 412
		bQ = ag
		bR = 0
		bS = aY
		bT = az
		bU = is
		goto q
	}
	Sk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	uL = 0
	uM = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[1])))
	Sm = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[40])))
	Sn = m.Env.PyDict_SetItem(m, Sl, Sm, dn)
	a = m.M
	if !(uL <= Sn) {
		j = 412
		i = dn
		k = ag
		l = 0
		n = aY
		o = az
		p = uL
		goto c
	}
	uN = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uN {
		goto cP
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = uO
	if uO != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cP:
	uP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < uP {
		goto cQ
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = uQ
	if uQ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cQ:
	uR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < uR {
		goto cR
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = uS
	if uS != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cR:
	uT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uT {
		goto cS
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uU
	if uU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cS:
	So = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[181])))
	do = Fn10694(m, Sp)
	a = m.M
	if do == 0 {
		c = e
		d = 416
		goto a
	}
	Sq = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[141])))
	eF = Fn10694(m, Sr)
	a = m.M
	if eF == 0 {
		aJ = 416
		aK = do
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	ah = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ah == 0 {
		uV = 0
		O = 416
		P = uV
		Q = eF
		R = do
		S = uV
		goto i
	}
	uW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < uW {
		goto cT
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = uX
	if uX != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cT:
	uY = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < uY {
		goto cU
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = uZ
	if uZ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
cU:
	u0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u0 {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = u0 + 1
jn:
	it = 416
	aH = Fn10697(m, ah)
	a = m.M
	if aH == 0 {
		a3 = it
		a4 = ah
		a5 = ah
		a6 = 0
		goto l
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u1 {
		goto cV
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = u2
	if u2 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cV:
	a9 = Fn10698(m, aH)
	a = m.M
	if a9 == 0 {
		a3 = it
		a4 = ah
		a5 = 0
		a6 = aH
		goto l
	}
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[42])))
	Ss = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[94])))
	u5 = 0
	aN = Fn10699(m, a9, aH, u4, u4, Ss, u5)
	a = m.M
	if aN == u5 {
		a3 = it
		a4 = ah
		a5 = a9
		a6 = aH
		goto l
	}
	if aH == ah {
		goto jo
	}
	u6 = 0
	St = m.G1
	Su = m.Env.PyDict_SetItemString(m, aN, St+84701, ah)
	a = m.M
	if !(u6 <= Su) {
		j = 416
		i = aN
		k = ah
		l = 0
		n = a9
		o = aH
		p = u6
		goto c
	}
jo:
	u7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u7 {
		goto cW
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = u8
	if u8 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cW:
	Sv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Sw = m.G11
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[4])))
	vb = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[112])))
	if Sv != Sw {
		goto jp
	}
	Sx = m.Env.PyDict_SetItem(m, aN, vb, va)
	a = m.M
	vc = Sx
jq:
	iu = 0
	if iu <= vc {
		goto jr
	}
	cO = 417
	cP = aN
	cQ = a9
	cR = aH
	cS = iu
o:
	CB = 0
	j = cO
	i = cP
	k = CB
	l = CB
	n = cQ
	o = cR
	p = cS
	goto c
jp:
	Sy = m.Env.PyObject_SetItem(m, aN, vb, va)
	a = m.M
	vc = Sy
	goto jq
jr:
	vd = 416
	Sz = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[42])))
	dp = Fn10700(m, a9, SA, aH, aN)
	a = m.M
	if dp == 0 {
		cO = vd
		cP = aN
		cQ = a9
		cR = aH
		cS = iu
		goto o
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	ve = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[1])))
	SD = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[42])))
	SE = m.Env.PyDict_SetItem(m, SC, SD, dp)
	a = m.M
	if !(0 <= SE) {
		F = vd
		G = aN
		H = dp
		I = a9
		J = aH
		goto f
	}
	vf = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < vf {
		goto cX
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = vg
	if vg != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cX:
	vh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < vh {
		goto cY
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = vi
	if vi != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cY:
	vj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < vj {
		goto cZ
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vk
	if vk != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cZ:
	vl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < vl {
		goto c0
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = vm
	if vm != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c0:
	SF = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[185])))
	dq = Fn10694(m, SG)
	a = m.M
	if dq == 0 {
		c = e
		d = 419
		goto a
	}
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[141])))
	eG = Fn10694(m, SI)
	a = m.M
	if eG == 0 {
		aJ = 419
		aK = dq
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	ar = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ar == 0 {
		vn = 0
		O = 419
		P = vn
		Q = eG
		R = dq
		S = vn
		goto i
	}
	vo = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < vo {
		goto c1
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = vp
	if vp != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
c1:
	vq = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < vq {
		goto c2
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = vr
	if vr != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
c2:
	vs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vs {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = vs + 1
js:
	gZ = 419
	aO = Fn10697(m, ar)
	a = m.M
	if aO == 0 {
		Cz = gZ
		iV = ar
		goto c3
	}
	vt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vt {
		goto c4
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vu
	if vu != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
c4:
	bi = Fn10698(m, aO)
	a = m.M
	if bi == 0 {
		Cv = gZ
		Cw = ar
		Cx = aO
		goto c5
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[41])))
	SJ = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[94])))
	vx = 0
	aZ = Fn10699(m, bi, aO, vw, vw, SJ, vx)
	a = m.M
	if aZ == vx {
		g4 = gZ
		g5 = ar
		g6 = bi
		g7 = aO
		goto x
	}
	if aO == ar {
		goto c6
	}
	SK = m.G1
	SL = m.Env.PyDict_SetItemString(m, aZ, SK+84701, ar)
	a = m.M
	if 0 <= SL {
		goto c6
	}
	F = gZ
	G = ar
	H = aZ
	I = bi
	J = aO
	goto f
c3:
	CA = 0
	v = Cz
	w = iV
	x = CA
	y = iV
	z = CA
	goto d
c5:
	Cy = 0
	v = Cv
	w = Cw
	x = Cy
	y = Cy
	z = Cx
	goto d
c6:
	vy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vy {
		goto c7
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vz
	if vz != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
c7:
	SM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	SN = m.G11
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[4])))
	vC = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[112])))
	if SM != SN {
		goto jt
	}
	SO = m.Env.PyDict_SetItem(m, aZ, vC, vB)
	a = m.M
	vD = SO
ju:
	vE = 0
	if vE <= vD {
		goto jv
	}
	Cu = 420
jw:
	bP = Cu
	bQ = aZ
	bR = 0
	bS = bi
	bT = aO
	bU = vE
	goto q
jt:
	SP = m.Env.PyObject_SetItem(m, aZ, vC, vB)
	a = m.M
	vD = SP
	goto ju
jv:
	SQ = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[41])))
	dr = Fn10700(m, bi, SR, aO, aZ)
	a = m.M
	if dr == 0 {
		Cu = 419
		goto jw
	}
	SS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	vF = 0
	vG = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[1])))
	SU = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[41])))
	SV = m.Env.PyDict_SetItem(m, ST, SU, dr)
	a = m.M
	if !(vF <= SV) {
		j = 419
		i = dr
		k = aZ
		l = 0
		n = bi
		o = aO
		p = vF
		goto c
	}
	vH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < vH {
		goto c8
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = vI
	if vI != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
c8:
	vJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < vJ {
		goto c9
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = vK
	if vK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c9:
	vL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < vL {
		goto da
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = vM
	if vM != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
da:
	vN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < vN {
		goto db
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = vO
	if vO != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
db:
	SW = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[175])))
	ds = Fn10694(m, SX)
	a = m.M
	if ds == 0 {
		c = e
		d = 423
		goto a
	}
	SY = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[118])))
	eH = Fn10694(m, SZ)
	a = m.M
	if eH == 0 {
		aJ = 423
		aK = ds
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ai == 0 {
		vP = 0
		O = 423
		P = vP
		Q = eH
		R = ds
		S = vP
		goto i
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < vQ {
		goto dc
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = vR
	if vR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dc:
	vS = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < vS {
		goto dd
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = vT
	if vT != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dd:
	vU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < vU {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = vU + 1
jx:
	iv = 423
	aA = Fn10697(m, ai)
	a = m.M
	if aA == 0 {
		a3 = iv
		a4 = ai
		a5 = ai
		a6 = 0
		goto l
	}
	vV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < vV {
		goto de
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = vW
	if vW != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
de:
	a0 = Fn10698(m, aA)
	a = m.M
	if a0 == 0 {
		a3 = iv
		a4 = ai
		a5 = 0
		a6 = aA
		goto l
	}
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[43])))
	S0 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[94])))
	aj = Fn10699(m, a0, aA, vY, vY, S0, 0)
	a = m.M
	if aj == 0 {
		a3 = iv
		a4 = ai
		a5 = a0
		a6 = aA
		goto l
	}
	if aA == ai {
		goto jy
	}
	vZ = 0
	S1 = m.G1
	S2 = m.Env.PyDict_SetItemString(m, aj, S1+84701, ai)
	a = m.M
	if !(vZ <= S2) {
		j = 423
		i = aj
		k = ai
		l = 0
		n = a0
		o = aA
		p = vZ
		goto c
	}
jy:
	v0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < v0 {
		goto df
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = v1
	if v1 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
df:
	S3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	S4 = m.G11
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[4])))
	v4 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[112])))
	if S3 != S4 {
		goto jz
	}
	S5 = m.Env.PyDict_SetItem(m, aj, v4, v3)
	a = m.M
	v5 = S5
jA:
	v6 = 0
	if v6 <= v5 {
		goto jB
	}
	cO = 424
	cP = aj
	cQ = a0
	cR = aA
	cS = v6
	goto o
jz:
	S6 = m.Env.PyObject_SetItem(m, aj, v4, v3)
	a = m.M
	v5 = S6
	goto jA
jB:
	S7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	S8 = m.G11
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[210])))
	v9 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[209])))
	if S7 != S8 {
		goto jC
	}
	S9 = m.Env.PyDict_SetItem(m, aj, v9, v8)
	a = m.M
	wa = S9
jD:
	iw = 0
	if iw <= wa {
		goto jE
	}
	cO = 425
	cP = aj
	cQ = a0
	cR = aA
	cS = iw
	goto o
jC:
	Ta = m.Env.PyObject_SetItem(m, aj, v9, v8)
	a = m.M
	wa = Ta
	goto jD
jE:
	wb = 423
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[43])))
	dt = Fn10700(m, a0, Tc, aA, aj)
	a = m.M
	if dt == 0 {
		cO = wb
		cP = aj
		cQ = a0
		cR = aA
		cS = iw
		goto o
	}
	Td = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	wc = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[1])))
	Tf = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[43])))
	Tg = m.Env.PyDict_SetItem(m, Te, Tf, dt)
	a = m.M
	if !(0 <= Tg) {
		F = wb
		G = aj
		H = dt
		I = a0
		J = aA
		goto f
	}
	wd = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < wd {
		goto dg
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = we
	if we != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
dg:
	wf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < wf {
		goto dh
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = wg
	if wg != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dh:
	wh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wh {
		goto di
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wi
	if wi != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
di:
	wj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < wj {
		goto dj
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = wk
	if wk != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dj:
	Th = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[181])))
	du = Fn10694(m, Ti)
	a = m.M
	if du == 0 {
		c = e
		d = 427
		goto a
	}
	Tj = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[148])))
	eI = Fn10694(m, Tk)
	a = m.M
	if eI == 0 {
		aJ = 427
		aK = du
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	as = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if as == 0 {
		wl = 0
		O = 427
		P = wl
		Q = eI
		R = du
		S = wl
		goto i
	}
	wm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < wm {
		goto dk
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = wn
	if wn != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dk:
	wo = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < wo {
		goto dl
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = wp
	if wp != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
dl:
	wq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < wq {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = wq + 1
jF:
	g0 = 427
	aP = Fn10697(m, as)
	a = m.M
	if aP == 0 {
		Cz = g0
		iV = as
		goto c3
	}
	wr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < wr {
		goto dm
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ws
	if ws != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dm:
	bj = Fn10698(m, aP)
	a = m.M
	if bj == 0 {
		Cv = g0
		Cw = as
		Cx = aP
		goto c5
	}
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[45])))
	Tl = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[94])))
	wv = 0
	a1 = Fn10699(m, bj, aP, wu, wu, Tl, wv)
	a = m.M
	if a1 == wv {
		g4 = g0
		g5 = as
		g6 = bj
		g7 = aP
		goto x
	}
	if aP == as {
		goto jG
	}
	Tm = m.G1
	Tn = m.Env.PyDict_SetItemString(m, a1, Tm+84701, as)
	a = m.M
	if !(0 <= Tn) {
		F = g0
		G = as
		H = a1
		I = bj
		J = aP
		goto f
	}
jG:
	ww = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ww {
		goto dn
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = wx
	if wx != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dn:
	To = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	Tp = m.G11
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[4])))
	wA = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[112])))
	if To != Tp {
		goto jH
	}
	Tq = m.Env.PyDict_SetItem(m, a1, wA, wz)
	a = m.M
	wB = Tq
jI:
	wC = 0
	if wC <= wB {
		goto jJ
	}
	Ct = 428
jK:
	bP = Ct
	bQ = a1
	bR = 0
	bS = bj
	bT = aP
	bU = wC
	goto q
jH:
	Tr = m.Env.PyObject_SetItem(m, a1, wA, wz)
	a = m.M
	wB = Tr
	goto jI
jJ:
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[45])))
	dv = Fn10700(m, bj, Tt, aP, a1)
	a = m.M
	if dv == 0 {
		Ct = 427
		goto jK
	}
	Tu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	wD = 0
	wE = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[1])))
	Tw = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[45])))
	Tx = m.Env.PyDict_SetItem(m, Tv, Tw, dv)
	a = m.M
	if !(wD <= Tx) {
		j = 427
		i = dv
		k = a1
		l = 0
		n = bj
		o = aP
		p = wD
		goto c
	}
	wF = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < wF {
		goto do
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = wG
	if wG != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
do:
	wH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < wH {
		goto dp
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = wI
	if wI != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dp:
	wJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < wJ {
		goto dq
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = wK
	if wK != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
dq:
	wL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < wL {
		goto dr
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = wM
	if wM != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dr:
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[185])))
	dw = Fn10694(m, Tz)
	a = m.M
	if dw == 0 {
		c = e
		d = 430
		goto a
	}
	TA = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[148])))
	eJ = Fn10694(m, TB)
	a = m.M
	if eJ == 0 {
		aJ = 430
		aK = dw
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ak == 0 {
		wN = 0
		O = 430
		P = wN
		Q = eJ
		R = dw
		S = wN
		goto i
	}
	wO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < wO {
		goto ds
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = wP
	if wP != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ds:
	wQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < wQ {
		goto dt
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = wR
	if wR != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
dt:
	wS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wS {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = wS + 1
jL:
	ix = 430
	aI = Fn10697(m, ak)
	a = m.M
	if aI == 0 {
		a3 = ix
		a4 = ak
		a5 = ak
		a6 = 0
		goto l
	}
	wT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wT {
		goto du
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wU
	if wU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
du:
	ba = Fn10698(m, aI)
	a = m.M
	if ba == 0 {
		a3 = ix
		a4 = ak
		a5 = 0
		a6 = aI
		goto l
	}
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[44])))
	TC = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[94])))
	aQ = Fn10699(m, ba, aI, wW, wW, TC, 0)
	a = m.M
	if aQ == 0 {
		a3 = ix
		a4 = ak
		a5 = ba
		a6 = aI
		goto l
	}
	if aI == ak {
		goto jM
	}
	wX = 0
	TD = m.G1
	TE = m.Env.PyDict_SetItemString(m, aQ, TD+84701, ak)
	a = m.M
	if !(wX <= TE) {
		j = 430
		i = aQ
		k = ak
		l = 0
		n = ba
		o = aI
		p = wX
		goto c
	}
jM:
	wY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wY {
		goto dv
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wZ
	if wZ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dv:
	TF = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	TG = m.G11
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[4])))
	w2 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[112])))
	if TF != TG {
		goto jN
	}
	TH = m.Env.PyDict_SetItem(m, aQ, w2, w1)
	a = m.M
	w3 = TH
jO:
	iy = 0
	if iy <= w3 {
		goto jP
	}
	cO = 431
	cP = aQ
	cQ = ba
	cR = aI
	cS = iy
	goto o
jN:
	TI = m.Env.PyObject_SetItem(m, aQ, w2, w1)
	a = m.M
	w3 = TI
	goto jO
jP:
	w4 = 430
	TJ = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[44])))
	dx = Fn10700(m, ba, TK, aI, aQ)
	a = m.M
	if dx == 0 {
		cO = w4
		cP = aQ
		cQ = ba
		cR = aI
		cS = iy
		goto o
	}
	TL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	w5 = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[1])))
	TN = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[44])))
	TO = m.Env.PyDict_SetItem(m, TM, TN, dx)
	a = m.M
	if !(0 <= TO) {
		F = w4
		G = aQ
		H = dx
		I = ba
		J = aI
		goto f
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < w6 {
		goto dw
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = w7
	if w7 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dw:
	w8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < w8 {
		goto dx
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w9
	if w9 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dx:
	xa = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < xa {
		goto dy
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = xb
	if xb != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dy:
	xc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < xc {
		goto dz
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = xd
	if xd != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dz:
	xe = 0
	fz = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[211])))
	TQ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[94])))
	TR = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	TS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[212])))
	dy = Fn10693(m, fz+842256, TP, xe, TQ, TR, TS)
	a = m.M
	if dy == 0 {
		c = e
		d = 434
		goto a
	}
	TT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	xf = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[1])))
	TV = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[211])))
	TW = m.Env.PyDict_SetItem(m, TU, TV, dy)
	a = m.M
	if !(0 <= TW) {
		A = 434
		B = 0
		C = dy
		D = xe
		goto g
	}
	xg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < xg {
		goto dA
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = xh
	if xh != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dA:
	TX = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[211])))
	fA = Fn10694(m, TY)
	a = m.M
	if fA == 0 {
		c = e
		d = 444
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	g1 = Fn10701(m, fA, b+52, -2147483648)
	a = m.M
	xi = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < xi {
		goto dB
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = xj
	if xj != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
dB:
	if g1 == 0 {
		c = e
		d = 444
		goto a
	}
	xk = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < xk {
		goto dC
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = xl
	if xl != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
dC:
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[211])))
	iz = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[0])))
	TZ = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	xo = *(*int32)(unsafe.Add(a, uint32(TZ)+76))
	if xo == 0 {
		goto jQ
	}
	T1 = m.T0[xo].(func(*base.Module, int32, int32, int32) int32)(m, iz, xn, 0)
	a = m.M
	xp = T1
jR:
	if 0 <= xp {
		goto jS
	}
	c = e
	d = 445
	goto a
jQ:
	T2 = m.Env.PyObject_SetAttr(m, iz, xn, int32(0))
	a = m.M
	xp = T2
	goto jR
jS:
	fB = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[27])))
	T4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[94])))
	T5 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	T6 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[213])))
	bk = Fn10693(m, fB+842272, T3, 0, T4, T5, T6)
	a = m.M
	if bk == 0 {
		c = e
		d = 447
		goto a
	}
	T7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	T8 = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[214])))
	xq = 0
	xr = m.Env.PyObject_CallObject(m, T9, xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+56)) = xr
	if xr == xq {
		goto I
	}
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[157])))
	xs = Fn10694(m, Ub)
	a = m.M
	if xs == 0 {
		goto I
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	*(*int32)(unsafe.Add(a, uint32(Uc)+8)) = xs
	Ud = m.G2
	*(*int32)(unsafe.Add(a, uint32(bk)+72)) = Ud + 5975
	xt = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[1])))
	Uf = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[27])))
	Ug = m.Env.PyDict_SetItem(m, Ue, Uf, bk)
	a = m.M
	if Ug < 0 {
		goto I
	}
	xu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < xu {
		goto dD
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = xv
	if xv != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dD:
	fC = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[215])))
	Ui = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[94])))
	Uj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	Uk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[216])))
	cq = Fn10693(m, fC+842288, Uh, 0, Ui, Uj, Uk)
	a = m.M
	if cq != 0 {
		goto jT
	}
	c = e
	d = 484
	goto a
I:
	aJ = 447
	aK = bk
	goto k
jT:
	Ul = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	Um = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = iA
	xw = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < xw {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = xw + 1
jU:
	xx = 0
	xy = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[1])))
	Uo = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[215])))
	Up = m.Env.PyDict_SetItem(m, Un, Uo, cq)
	a = m.M
	if !(xx <= Up) {
		A = 484
		B = 0
		C = cq
		D = xx
		goto g
	}
	xz = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < xz {
		goto dE
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = xA
	if xA != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dE:
	fD = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[218])))
	Ur = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[94])))
	Us = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	Ut = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[219])))
	cr = Fn10693(m, fD+842304, Uq, 0, Ur, Us, Ut)
	a = m.M
	if cr == 0 {
		c = e
		d = 492
		goto a
	}
	Uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	Uv = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(cr)+64)) = iB
	xB = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < xB {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = xB + 1
jV:
	xC = 0
	xD = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[1])))
	Ux = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[218])))
	Uy = m.Env.PyDict_SetItem(m, Uw, Ux, cr)
	a = m.M
	if !(xC <= Uy) {
		A = 492
		B = 0
		C = cr
		D = xC
		goto g
	}
	xE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < xE {
		goto dF
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = xF
	if xF != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dF:
	fE = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[221])))
	UA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[94])))
	UB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[1])))
	UC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[222])))
	cs = Fn10693(m, fE+842320, Uz, 0, UA, UB, UC)
	a = m.M
	if cs == 0 {
		c = e
		d = 501
		goto a
	}
	UD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	UE = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(cs)+64)) = iC
	xG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < xG {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = xG + 1
jW:
	xH = 0
	xI = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[1])))
	UG = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[221])))
	UH = m.Env.PyDict_SetItem(m, UF, UG, cs)
	a = m.M
	if !(xH <= UH) {
		A = 501
		B = 0
		C = cs
		D = xH
		goto g
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < xJ {
		goto dG
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = xK
	if xK != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
dG:
	xL = 0
	fF = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[224])))
	UJ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[94])))
	UK = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	UL = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[225])))
	dz = Fn10693(m, fF+842336, UI, xL, UJ, UK, UL)
	a = m.M
	if dz == 0 {
		c = e
		d = 509
		goto a
	}
	UM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	xM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[1])))
	UO = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[224])))
	UP = m.Env.PyDict_SetItem(m, UN, UO, dz)
	a = m.M
	if !(0 <= UP) {
		A = 509
		B = 0
		C = dz
		D = xL
		goto g
	}
	xN = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < xN {
		goto dH
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = xO
	if xO != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dH:
	xP = 0
	fG = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[226])))
	UR = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[94])))
	US = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	UT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[227])))
	dA = Fn10693(m, fG+842352, UQ, xP, UR, US, UT)
	a = m.M
	if dA == 0 {
		c = e
		d = 527
		goto a
	}
	UU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	xQ = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	UW = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[226])))
	UX = m.Env.PyDict_SetItem(m, UV, UW, dA)
	a = m.M
	if !(0 <= UX) {
		A = 527
		B = 0
		C = dA
		D = xP
		goto g
	}
	xR = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < xR {
		goto dI
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = xS
	if xS != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dI:
	xT = 0
	fH = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[228])))
	UZ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[94])))
	U0 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	U1 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[229])))
	dB = Fn10693(m, fH+842368, UY, xT, UZ, U0, U1)
	a = m.M
	if dB == 0 {
		c = e
		d = 546
		goto a
	}
	U2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	xU = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[1])))
	U4 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[228])))
	U5 = m.Env.PyDict_SetItem(m, U3, U4, dB)
	a = m.M
	if !(0 <= U5) {
		A = 546
		B = 0
		C = dB
		D = xT
		goto g
	}
	xV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < xV {
		goto dJ
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = xW
	if xW != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
dJ:
	U6 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[21])))
	ct = Fn10694(m, U7)
	a = m.M
	if ct == 0 {
		c = e
		d = 557
		goto a
	}
	U8 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[230])))
	U9 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	xY = *(*int32)(unsafe.Add(a, uint32(U9)+72))
	if xY == 0 {
		goto jX
	}
	Va = m.T0[xY].(func(*base.Module, int32, int32) int32)(m, ct, xX)
	a = m.M
	dC = Va
jY:
	if dC != 0 {
		goto jZ
	}
	ha = 557
	hb = 0
	hc = ct
	goto fl
jX:
	Vb = m.Env.PyObject_GetAttr(m, ct, xX)
	a = m.M
	dC = Vb
	goto jY
jZ:
	xZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < xZ {
		goto dK
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = x0
	if x0 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
dK:
	Vc = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Vc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Vd = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[231])))
	if dD != 0 {
		goto j0
	}
	x6 = dC
j1:
	e0 = 557
	e1 = x6
	goto w
j2:
	x7 = 557
	fI = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[31])))
	x8 = 0
	Vf = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[94])))
	Vg = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	Vh = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[232])))
	bb = Fn10693(m, fI+842384, Ve, x8, Vf, Vg, Vh)
	a = m.M
	if bb == x8 {
		gw = x7
		gx = cu
		goto t
	}
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	iD = 0
	Vj = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[214])))
	x9 = m.Env.PyObject_CallObject(m, Vk, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = x9
	if x9 != 0 {
		goto j3
	}
	O = x7
	P = bb
	Q = cu
	R = 0
	S = iD
	goto i
j0:
	x1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < x1 {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = x1 + 1
j4:
	cu = m.Env.PyObject_Vectorcall(m, dC, b+52, int32(-2147483648), dD)
	a = m.M
	x2 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < x2 {
		goto dL
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = x3
	if x3 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
dL:
	x4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < x4 {
		goto dM
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = x5
	if x5 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
dM:
	if cu != 0 {
		goto j2
	}
	x6 = 0
	goto j1
j3:
	Vl = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[157])))
	ya = Fn10694(m, Vm)
	a = m.M
	if ya == 0 {
		O = 558
		P = bb
		Q = cu
		R = 0
		S = iD
		goto i
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	*(*int32)(unsafe.Add(a, uint32(Vn)+8)) = ya
	Vo = m.G2
	*(*int32)(unsafe.Add(a, uint32(bb)+72)) = Vo + 5976
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eK = Fn10701(m, cu, b+52, -2147483647)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < yb {
		goto dN
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = yc
	if yc != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dN:
	yd = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < yd {
		goto dO
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ye
	if ye != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
dO:
	if eK == 0 {
		c = e
		d = 557
		goto a
	}
	yf = 0
	yg = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[1])))
	Vq = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[31])))
	Vr = m.Env.PyDict_SetItem(m, Vp, Vq, eK)
	a = m.M
	if !(yf <= Vr) {
		A = 557
		B = 0
		C = eK
		D = yf
		goto g
	}
	yh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < yh {
		goto dP
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = yi
	if yi != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
dP:
	fJ = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[233])))
	Vt = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[94])))
	Vu = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Vv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[234])))
	cv = Fn10693(m, fJ+842400, Vs, 0, Vt, Vu, Vv)
	a = m.M
	if cv == 0 {
		c = e
		d = 593
		goto a
	}
	Vw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	Vx = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(cv)+64)) = iE
	yj = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < yj {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = yj + 1
j5:
	yk = 0
	yl = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[1])))
	Vz = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[233])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, cv)
	a = m.M
	if !(yk <= VA) {
		A = 593
		B = 0
		C = cv
		D = yk
		goto g
	}
	ym = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ym {
		goto dQ
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = yn
	if yn != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
dQ:
	fK = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[28])))
	VC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[94])))
	VD = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	VE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[235])))
	bl = Fn10693(m, fK+842416, VB, 0, VC, VD, VE)
	a = m.M
	if bl == 0 {
		c = e
		d = 627
		goto a
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	VG = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[214])))
	yo = 0
	yp = m.Env.PyObject_CallObject(m, VH, yo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+56)) = yp
	if yp == yo {
		goto J
	}
	VI = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[154])))
	yq = Fn10694(m, VJ)
	a = m.M
	if yq == 0 {
		goto J
	}
	VK = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	*(*int32)(unsafe.Add(a, uint32(VK)+8)) = yq
	VL = m.G2
	*(*int32)(unsafe.Add(a, uint32(bl)+72)) = VL + 5977
	yr = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[1])))
	VN = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[28])))
	VO = m.Env.PyDict_SetItem(m, VM, VN, bl)
	a = m.M
	if VO < 0 {
		goto J
	}
	ys = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ys {
		goto dR
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = yt
	if yt != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
dR:
	fL = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[32])))
	VQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[94])))
	VR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	VS = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[236])))
	bm = Fn10693(m, fL+842432, VP, 0, VQ, VR, VS)
	a = m.M
	if bm != 0 {
		goto j6
	}
	c = e
	d = 656
	goto a
J:
	aJ = 627
	aK = bl
	goto k
j6:
	VT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	VU = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[214])))
	yu = 0
	yv = m.Env.PyObject_CallObject(m, VV, yu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+56)) = yv
	if yv == yu {
		goto K
	}
	VW = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[154])))
	yw = Fn10694(m, VX)
	a = m.M
	if yw == 0 {
		goto K
	}
	VY = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	*(*int32)(unsafe.Add(a, uint32(VY)+8)) = yw
	VZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(bm)+72)) = VZ + 5978
	yx = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[1])))
	V1 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[32])))
	V2 = m.Env.PyDict_SetItem(m, V0, V1, bm)
	a = m.M
	if V2 < 0 {
		goto K
	}
	yy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < yy {
		goto dS
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = yz
	if yz != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dS:
	yA = 0
	fM = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[237])))
	V4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[94])))
	V5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	V6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[238])))
	dE = Fn10693(m, fM+842448, V3, yA, V4, V5, V6)
	a = m.M
	if dE != 0 {
		goto j7
	}
	c = e
	d = 683
	goto a
K:
	aJ = 656
	aK = bm
	goto k
j7:
	V7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	yB = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[1])))
	V9 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[237])))
	Wa = m.Env.PyDict_SetItem(m, V8, V9, dE)
	a = m.M
	if !(0 <= Wa) {
		A = 683
		B = 0
		C = dE
		D = yA
		goto g
	}
	yC = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < yC {
		goto dT
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = yD
	if yD != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dT:
	fN = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[29])))
	Wc = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[94])))
	Wd = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	We = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[239])))
	cw = Fn10693(m, fN+842464, Wb, 0, Wc, Wd, We)
	a = m.M
	if cw == 0 {
		c = e
		d = 697
		goto a
	}
	Wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	Wg = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cw)+64)) = iF
	yE = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < yE {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(iF))) = yE + 1
j8:
	yF = 0
	yG = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[1])))
	Wi = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[29])))
	Wj = m.Env.PyDict_SetItem(m, Wh, Wi, cw)
	a = m.M
	if !(yF <= Wj) {
		A = 697
		B = 0
		C = cw
		D = yF
		goto g
	}
	yH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < yH {
		goto dU
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = yI
	if yI != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dU:
	fO = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[30])))
	Wl = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[94])))
	Wm = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	Wn = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[241])))
	bn = Fn10693(m, fO+842480, Wk, 0, Wl, Wm, Wn)
	a = m.M
	if bn == 0 {
		c = e
		d = 769
		goto a
	}
	Wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[214])))
	yJ = 0
	yK = m.Env.PyObject_CallObject(m, Wq, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = yK
	if yK == yJ {
		goto L
	}
	Wr = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[157])))
	yL = Fn10694(m, Ws)
	a = m.M
	if yL == 0 {
		goto L
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	*(*int32)(unsafe.Add(a, uint32(Wt)+8)) = yL
	Wu = m.G2
	*(*int32)(unsafe.Add(a, uint32(bn)+72)) = Wu + 5979
	yM = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[1])))
	Ww = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[30])))
	Wx = m.Env.PyDict_SetItem(m, Wv, Ww, bn)
	a = m.M
	if Wx < 0 {
		goto L
	}
	yN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < yN {
		goto dV
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = yO
	if yO != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dV:
	iG = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
	Wz = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[242])))
	WA = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[243])))
	WB = m.Env.PyDict_SetItem(m, Wy, Wz, WA)
	a = m.M
	if 0 <= WB {
		goto j9
	}
	c = e
	d = 788
	goto a
L:
	aJ = 769
	aK = bn
	goto k
j9:
	yP = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[1])))
	WD = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[244])))
	WE = m.G5
	WF = m.Env.PyDict_SetItem(m, WC, WD, WE)
	a = m.M
	if !(0 <= WF) {
		c = e
		d = 789
		goto a
	}
	yQ = 0
	fP = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[245])))
	WH = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[94])))
	WI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	WJ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[246])))
	dF = Fn10693(m, fP+842496, WG, yQ, WH, WI, WJ)
	a = m.M
	if dF == 0 {
		c = e
		d = 791
		goto a
	}
	WK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	yR = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[1])))
	WM = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[245])))
	WN = m.Env.PyDict_SetItem(m, WL, WM, dF)
	a = m.M
	if !(0 <= WN) {
		A = 791
		B = 0
		C = dF
		D = yQ
		goto g
	}
	yS = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < yS {
		goto dW
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = yT
	if yT != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dW:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		c = e
		d = 795
		goto a
	}
	yU = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[247])))
	WP = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[248])))
	WQ = m.Env.PyDict_SetItem(m, bM, WO, WP)
	a = m.M
	if WQ < 0 {
		goto M
	}
	yV = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[249])))
	WS = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[250])))
	WT = m.Env.PyDict_SetItem(m, bM, WR, WS)
	a = m.M
	if WT < 0 {
		goto M
	}
	fQ = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[251])))
	yW = 0
	WV = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[94])))
	WW = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	WX = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[252])))
	cx = Fn10693(m, fQ+842512, WU, yW, WV, WW, WX)
	a = m.M
	if cx == yW {
		goto M
	}
	WY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = bM
	fR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fR {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fR + 1
	if fR == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fR
	if fR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
N:
	yX = 0
	yY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[1])))
	W0 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[251])))
	W1 = m.Env.PyDict_SetItem(m, WZ, W0, cx)
	a = m.M
	if yX <= W1 {
		goto ka
	}
	s = 795
	t = yX
	u = cx
	goto e
M:
	aJ = 795
	aK = bM
	goto k
ka:
	yZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < yZ {
		goto dX
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = y0
	if y0 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dX:
	W2 = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[23])))
	cy = Fn10694(m, W3)
	a = m.M
	if cy == 0 {
		c = e
		d = 824
		goto a
	}
	W4 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[253])))
	W5 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(W5)+72))
	if y2 == 0 {
		goto kb
	}
	W6 = m.T0[y2].(func(*base.Module, int32, int32) int32)(m, cy, y1)
	a = m.M
	eL = W6
kc:
	if eL != 0 {
		goto kd
	}
	gJ = 824
	gK = cy
	goto W
kb:
	W7 = m.Env.PyObject_GetAttr(m, cy, y1)
	a = m.M
	eL = W7
	goto kc
kd:
	y3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < y3 {
		goto dY
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = y4
	if y4 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W9
	eM = Fn10701(m, eL, b+52, -2147483647)
	a = m.M
	y5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < y5 {
		goto dZ
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = y6
	if y6 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
dZ:
	if eM == 0 {
		c = e
		d = 824
		goto a
	}
	y7 = 0
	y8 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[1])))
	Xb = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[255])))
	Xc = m.Env.PyDict_SetItem(m, Xa, Xb, eM)
	a = m.M
	if !(y7 <= Xc) {
		s = 824
		t = y7
		u = eM
		goto e
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < y9 {
		goto d0
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = za
	if za != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
d0:
	zb = 0
	fS = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[256])))
	Xe = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[94])))
	Xf = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	Xg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[257])))
	dG = Fn10693(m, fS+842528, Xd, zb, Xe, Xf, Xg)
	a = m.M
	if dG == 0 {
		c = e
		d = 826
		goto a
	}
	Xh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	zc = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[1])))
	Xj = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[256])))
	Xk = m.Env.PyDict_SetItem(m, Xi, Xj, dG)
	a = m.M
	if !(0 <= Xk) {
		s = 826
		t = zb
		u = dG
		goto e
	}
	zd = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < zd {
		goto d1
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ze
	if ze != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
d1:
	fT = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[38])))
	Xm = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[94])))
	Xn = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	Xo = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[258])))
	cz = Fn10693(m, fT+842544, Xl, 0, Xm, Xn, Xo)
	a = m.M
	if cz == 0 {
		c = e
		d = 836
		goto a
	}
	Xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	Xq = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(cz)+64)) = iH
	zf = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < zf {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = zf + 1
ke:
	zg = 0
	zh = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[1])))
	Xs = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[38])))
	Xt = m.Env.PyDict_SetItem(m, Xr, Xs, cz)
	a = m.M
	if !(zg <= Xt) {
		s = 836
		t = zg
		u = cz
		goto e
	}
	zi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < zi {
		goto d2
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = zj
	if zj != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
d2:
	fU = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[34])))
	Xv = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[94])))
	Xw = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	Xx = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[260])))
	cA = Fn10693(m, fU+842560, Xu, 0, Xv, Xw, Xx)
	a = m.M
	if cA == 0 {
		c = e
		d = 859
		goto a
	}
	Xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	Xz = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(cA)+64)) = iI
	zk = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < zk {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = zk + 1
kf:
	zl = 0
	zm = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[1])))
	XB = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[34])))
	XC = m.Env.PyDict_SetItem(m, XA, XB, cA)
	a = m.M
	if !(zl <= XC) {
		s = 859
		t = zl
		u = cA
		goto e
	}
	zn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < zn {
		goto d3
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = zo
	if zo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
d3:
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		c = e
		d = 902
		goto a
	}
	zp = 902
	zq = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[262])))
	XE = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[9])))
	XF = m.Env.PyDict_SetItem(m, bN, XD, XE)
	a = m.M
	if XF < 0 {
		gw = zp
		gx = bN
		goto t
	}
	fV = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[263])))
	zr = 0
	XH = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[94])))
	XI = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	XJ = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[264])))
	bO = Fn10693(m, fV+842576, XG, zr, XH, XI, XJ)
	a = m.M
	if bO == zr {
		gw = zp
		gx = bN
		goto t
	}
	XK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	XL = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = iJ
	zs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < zs {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = zs + 1
kg:
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = bN
	fW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fW {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fW + 1
	if fW == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fW
	if fW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
O:
	zt = 0
	zu = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[1])))
	XN = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[263])))
	XO = m.Env.PyDict_SetItem(m, XM, XN, bO)
	a = m.M
	if !(zt <= XO) {
		aR = 902
		aS = bO
		aT = zt
		goto j
	}
	zv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < zv {
		goto d4
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = zw
	if zw != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
d4:
	fX = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[39])))
	XQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[94])))
	XR = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	XS = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[265])))
	cB = Fn10693(m, fX+842592, XP, 0, XQ, XR, XS)
	a = m.M
	if cB == 0 {
		c = e
		d = 983
		goto a
	}
	XT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	XU = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(cB)+64)) = iK
	zx = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < zx {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = zx + 1
kh:
	zy = 0
	zz = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[1])))
	XW = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[39])))
	XX = m.Env.PyDict_SetItem(m, XV, XW, cB)
	a = m.M
	if !(zy <= XX) {
		aR = 983
		aS = cB
		aT = zy
		goto j
	}
	zA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < zA {
		goto d5
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = zB
	if zB != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
d5:
	iL = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[1])))
	XZ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[266])))
	X0 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[267])))
	X1 = m.Env.PyDict_SetItem(m, XY, XZ, X0)
	a = m.M
	if !(0 <= X1) {
		c = e
		d = 992
		goto a
	}
	X2 = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[266])))
	fY = Fn10694(m, X3)
	a = m.M
	if fY == 0 {
		c = e
		d = 996
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fY
	X4 = m.G35
	eN = Fn10701(m, X4, b+52, -2147483647)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < zC {
		goto d6
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = zD
	if zD != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
d6:
	if eN == 0 {
		c = e
		d = 996
		goto a
	}
	fZ = 0
	zE = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[1])))
	X6 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[268])))
	X7 = m.Env.PyDict_SetItem(m, X5, X6, eN)
	a = m.M
	if !(fZ <= X7) {
		g2 = 0
		j = 996
		i = eN
		k = g2
		l = g2
		n = g2
		o = g2
		p = fZ
		goto c
	}
	zF = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < zF {
		goto d7
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = zG
	if zG != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
d7:
	X8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X8
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		c = 1
		d = 999
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zH {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = zH + 1
ki:
	g3 = 999
	W = Fn10697(m, al)
	a = m.M
	if W == 0 {
		iM = 0
		j = g3
		i = al
		k = iM
		l = iM
		n = iM
		o = al
		p = fZ
		goto c
	}
	zI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zI {
		goto d8
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zJ
	if zJ != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d8:
	at = Fn10698(m, W)
	a = m.M
	if at == 0 {
		iN = 0
		j = g3
		i = al
		k = iN
		l = iN
		n = W
		o = iN
		p = fZ
		goto c
	}
	iO = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[269])))
	X9 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[94])))
	Ya = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[270])))
	K = Fn10699(m, at, W, zK, zK, X9, Ya)
	a = m.M
	if K == 0 {
		cO = g3
		cP = al
		cQ = W
		cR = at
		cS = fZ
		goto o
	}
	if W == al {
		goto kj
	}
	Yb = m.G1
	Yc = m.Env.PyDict_SetItemString(m, K, Yb+84701, al)
	a = m.M
	if !(0 <= Yc) {
		zL = 0
		j = g3
		i = al
		k = zL
		l = K
		n = W
		o = at
		p = zL
		goto c
	}
kj:
	zM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zM {
		goto d9
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zN
	if zN != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d9:
	zO = 0
	f0 = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[271])))
	Ye = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[94])))
	Yf = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	Yg = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[272])))
	cC = Fn10693(m, f0+842608, Yd, zO, Ye, Yf, Yg)
	a = m.M
	if cC == 0 {
		O = 1007
		P = K
		Q = W
		R = at
		S = zO
		goto i
	}
	Yh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	Yi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Yj = m.G11
	Yk = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[273])))
	if Yi != Yj {
		goto kk
	}
	Yl = m.Env.PyDict_SetItem(m, K, zP, cC)
	a = m.M
	zQ = Yl
kl:
	zR = 0
	if zR <= zQ {
		goto km
	}
	j = 1007
	i = cC
	k = 0
	l = K
	n = W
	o = at
	p = zR
	goto c
kk:
	Ym = m.Env.PyObject_SetItem(m, K, zP, cC)
	a = m.M
	zQ = Ym
	goto kl
km:
	zS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < zS {
		goto ea
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = zT
	if zT != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ea:
	zU = 0
	f1 = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[274])))
	Yo = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[94])))
	Yp = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	Yq = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[275])))
	cD = Fn10693(m, f1+842624, Yn, zU, Yo, Yp, Yq)
	a = m.M
	if cD == 0 {
		O = 1011
		P = K
		Q = W
		R = at
		S = zU
		goto i
	}
	Yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	Ys = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Yt = m.G11
	Yu = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[276])))
	if Ys != Yt {
		goto kn
	}
	Yv = m.Env.PyDict_SetItem(m, K, zV, cD)
	a = m.M
	zW = Yv
ko:
	zX = 0
	if zX <= zW {
		goto kp
	}
	j = 1011
	i = cD
	k = 0
	l = K
	n = W
	o = at
	p = zX
	goto c
kn:
	Yw = m.Env.PyObject_SetItem(m, K, zV, cD)
	a = m.M
	zW = Yw
	goto ko
kp:
	zY = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < zY {
		goto eb
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = zZ
	if zZ != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
eb:
	z0 = 0
	f2 = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[277])))
	Yy = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[94])))
	Yz = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	YA = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[278])))
	cE = Fn10693(m, f2+842640, Yx, z0, Yy, Yz, YA)
	a = m.M
	if cE == 0 {
		O = 1014
		P = K
		Q = W
		R = at
		S = z0
		goto i
	}
	YB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	YC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	YD = m.G11
	YE = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[279])))
	if YC != YD {
		goto kq
	}
	YF = m.Env.PyDict_SetItem(m, K, z1, cE)
	a = m.M
	z2 = YF
kr:
	z3 = 0
	if z3 <= z2 {
		goto ks
	}
	j = 1014
	i = cE
	k = 0
	l = K
	n = W
	o = at
	p = z3
	goto c
kq:
	YG = m.Env.PyObject_SetItem(m, K, z1, cE)
	a = m.M
	z2 = YG
	goto kr
ks:
	z4 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < z4 {
		goto ec
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = z5
	if z5 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ec:
	YH = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[269])))
	dH = Fn10700(m, at, YI, W, K)
	a = m.M
	if dH == 0 {
		O = 999
		P = K
		Q = W
		R = at
		S = 0
		goto i
	}
	YJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	z6 = 0
	z7 = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[1])))
	YL = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[269])))
	YM = m.Env.PyDict_SetItem(m, YK, YL, dH)
	a = m.M
	if !(z6 <= YM) {
		j = 999
		i = dH
		k = 0
		l = K
		n = W
		o = at
		p = z6
		goto c
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < z8 {
		goto ed
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = z9
	if z9 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ed:
	Aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Aa {
		goto ee
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Ab
	if Ab != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ee:
	Ac = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Ac {
		goto ef
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ad
	if Ad != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ef:
	Ae = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Ae {
		goto eg
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Af
	if Af != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
eg:
	f3 = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[35])))
	YO = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[94])))
	YP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	YQ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[280])))
	cF = Fn10693(m, f3+842656, YN, 0, YO, YP, YQ)
	a = m.M
	if cF == 0 {
		c = 1
		d = 1020
		goto a
	}
	YR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	YS = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(cF)+64)) = iP
	Ag = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Ag {
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = Ag + 1
kt:
	Ah = 0
	Ai = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[1])))
	YU = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[35])))
	YV = m.Env.PyDict_SetItem(m, YT, YU, cF)
	a = m.M
	if !(Ah <= YV) {
		s = 1020
		t = Ah
		u = cF
		goto e
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Aj {
		goto eh
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = Ak
	if Ak != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
eh:
	f4 = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[36])))
	YX = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[94])))
	YY = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	YZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[282])))
	cG = Fn10693(m, f4+842672, YW, 0, YX, YY, YZ)
	a = m.M
	if cG == 0 {
		c = 1
		d = 1074
		goto a
	}
	Y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	Y1 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = iQ
	Al = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < Al {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = Al + 1
ku:
	Am = 0
	An = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[1])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[36])))
	Y4 = m.Env.PyDict_SetItem(m, Y2, Y3, cG)
	a = m.M
	if !(Am <= Y4) {
		s = 1074
		t = Am
		u = cG
		goto e
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < Ao {
		goto ei
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = Ap
	if Ap != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ei:
	Y5 = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[21])))
	cH = Fn10694(m, Y6)
	a = m.M
	if cH == 0 {
		goto ej
	}
	Y7 = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[230])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(Y8)+72))
	if Ar == 0 {
		goto kv
	}
	Y9 = m.T0[Ar].(func(*base.Module, int32, int32) int32)(m, cH, Aq)
	a = m.M
	dI = Y9
kw:
	if dI != 0 {
		goto kx
	}
	gJ = 1092
	gK = cH
	goto W
ej:
	c = 1
	d = 1092
	goto a
kv:
	Za = m.Env.PyObject_GetAttr(m, cH, Aq)
	a = m.M
	dI = Za
	goto kw
kx:
	As = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < As {
		goto ek
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = At
	if At != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ek:
	Au = 0
	f5 = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[284])))
	Zc = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[94])))
	Zd = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	Ze = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[285])))
	eO = Fn10693(m, f5+842688, Zb, Au, Zc, Zd, Ze)
	a = m.M
	if eO == 0 {
		aR = 1092
		aS = dI
		aT = Au
		goto j
	}
	Zf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eP = Fn10701(m, dI, b+52, -2147483647)
	a = m.M
	Av = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Av {
		goto el
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Aw
	if Aw != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
el:
	Ax = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Ax {
		goto em
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Ay
	if Ay != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
em:
	if eP == 0 {
		goto ej
	}
	Az = 0
	AA = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[1])))
	Zh = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[284])))
	Zi = m.Env.PyDict_SetItem(m, Zg, Zh, eP)
	a = m.M
	if !(Az <= Zi) {
		s = 1092
		t = Az
		u = eP
		goto e
	}
	AB = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < AB {
		goto en
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = AC
	if AC != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
en:
	f6 = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[37])))
	Zk = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[94])))
	Zl = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	Zm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[286])))
	cI = Fn10693(m, f6+842704, Zj, 0, Zk, Zl, Zm)
	a = m.M
	if cI == 0 {
		c = 1
		d = 1096
		goto a
	}
	Zn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	Zo = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = iR
	AD = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < AD {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = AD + 1
ky:
	AE = 0
	AF = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[1])))
	Zq = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[37])))
	Zr = m.Env.PyDict_SetItem(m, Zp, Zq, cI)
	a = m.M
	if !(AE <= Zr) {
		s = 1096
		t = AE
		u = cI
		goto e
	}
	AG = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AG {
		goto eo
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = AH
	if AH != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eo:
	iS = 0
	f7 = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[33])))
	Zt = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[94])))
	Zu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	Zv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[288])))
	a2 = Fn10693(m, f7+842720, Zs, iS, Zt, Zu, Zv)
	a = m.M
	if a2 == 0 {
		c = 1
		d = 1123
		goto a
	}
	Zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[214])))
	AI = 0
	AJ = m.Env.PyObject_CallObject(m, Zy, AI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = AJ
	AK = 1123
	if AJ == AI {
		s = AK
		t = iS
		u = a2
		goto e
	}
	Zz = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[36])))
	AL = Fn10694(m, ZA)
	a = m.M
	if AL == 0 {
		s = 1124
		t = iS
		u = a2
		goto e
	}
	ZB = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(ZB)+8)) = AL
	ZC = m.G2
	*(*int32)(unsafe.Add(a, uint32(a2)+72)) = ZC + 5980
	AM = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[1])))
	ZE = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[33])))
	ZF = m.Env.PyDict_SetItem(m, ZD, ZE, a2)
	a = m.M
	if ZF < 0 {
		gw = AK
		gx = a2
		goto t
	}
	AN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < AN {
		goto ep
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = AO
	if AO != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ep:
	AP = 0
	f8 = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[289])))
	ZH = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[94])))
	ZI = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[290])))
	dJ = Fn10693(m, f8+842736, ZG, AP, ZH, ZI, ZJ)
	a = m.M
	if dJ == 0 {
		c = 1
		d = 1203
		goto a
	}
	ZK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	AQ = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[1])))
	ZM = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[289])))
	ZN = m.Env.PyDict_SetItem(m, ZL, ZM, dJ)
	a = m.M
	if !(0 <= ZN) {
		s = 1203
		t = AP
		u = dJ
		goto e
	}
	AR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < AR {
		goto eq
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = AS
	if AS != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
eq:
	AT = 0
	f9 = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[291])))
	ZP = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[94])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	ZR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[292])))
	dK = Fn10693(m, f9+842752, ZO, AT, ZP, ZQ, ZR)
	a = m.M
	if dK == 0 {
		c = 1
		d = 1209
		goto a
	}
	ZS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	AU = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[1])))
	ZU = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[291])))
	ZV = m.Env.PyDict_SetItem(m, ZT, ZU, dK)
	a = m.M
	if !(0 <= ZV) {
		s = 1209
		t = AT
		u = dK
		goto e
	}
	AV = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < AV {
		goto er
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = AW
	if AW != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
er:
	AX = 0
	ga = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[293])))
	ZX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[94])))
	ZY = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[1])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[294])))
	dL = Fn10693(m, ga+842768, ZW, AX, ZX, ZY, ZZ)
	a = m.M
	if dL == 0 {
		c = 1
		d = 1223
		goto a
	}
	Z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	AY = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[1])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[293])))
	Z3 = m.Env.PyDict_SetItem(m, Z1, Z2, dL)
	a = m.M
	if !(0 <= Z3) {
		s = 1223
		t = AX
		u = dL
		goto e
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < AZ {
		goto es
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = A0
	if A0 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
es:
	A1 = 0
	gb = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[295])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[94])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[296])))
	dM = Fn10693(m, gb+842784, Z4, A1, Z5, Z6, Z7)
	a = m.M
	if dM == 0 {
		c = 1
		d = 1236
		goto a
	}
	Z8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	A2 = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[1])))
	aaa = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[295])))
	aab = m.Env.PyDict_SetItem(m, Z9, aaa, dM)
	a = m.M
	if !(0 <= aab) {
		s = 1236
		t = A1
		u = dM
		goto e
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < A3 {
		goto et
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = A4
	if A4 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
et:
	A5 = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[1])))
	aad = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[297])))
	aae = m.G5
	aaf = m.Env.PyDict_SetItem(m, aac, aad, aae)
	a = m.M
	if !(0 <= aaf) {
		c = 1
		d = 1243
		goto a
	}
	gc = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[298])))
	aah = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[94])))
	aai = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[1])))
	aaj = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[299])))
	dN = Fn10693(m, gc+842800, aag, 0, aah, aai, aaj)
	a = m.M
	if dN == 0 {
		c = 1
		d = 1244
		goto a
	}
	aak = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	A6 = 0
	A7 = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[1])))
	aam = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[298])))
	aan = m.Env.PyDict_SetItem(m, aal, aam, dN)
	a = m.M
	if !(A6 <= aan) {
		s = 1244
		t = A6
		u = dN
		goto e
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < A8 {
		goto eu
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = A9
	if A9 != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
eu:
	Ba = 0
	gd = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[300])))
	aap = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[94])))
	aaq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	aar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[301])))
	dO = Fn10693(m, gd+842816, aao, Ba, aap, aaq, aar)
	a = m.M
	if dO == 0 {
		c = 1
		d = 1257
		goto a
	}
	aas = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	Bb = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[1])))
	aau = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[300])))
	aav = m.Env.PyDict_SetItem(m, aat, aau, dO)
	a = m.M
	if !(0 <= aav) {
		s = 1257
		t = Ba
		u = dO
		goto e
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Bc {
		goto ev
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Bd
	if Bd != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ev:
	Be = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[1])))
	aax = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[302])))
	aay = m.G5
	aaz = m.Env.PyDict_SetItem(m, aaw, aax, aay)
	a = m.M
	if !(0 <= aaz) {
		c = 1
		d = 1264
		goto a
	}
	ge = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[303])))
	aaB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[94])))
	aaC = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	aaD = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[304])))
	dP = Fn10693(m, ge+842832, aaA, 0, aaB, aaC, aaD)
	a = m.M
	if dP == 0 {
		c = 1
		d = 1265
		goto a
	}
	aaE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	Bf = 0
	Bg = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[1])))
	aaG = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[303])))
	aaH = m.Env.PyDict_SetItem(m, aaF, aaG, dP)
	a = m.M
	if !(Bf <= aaH) {
		s = 1265
		t = Bf
		u = dP
		goto e
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Bh {
		goto ew
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Bi
	if Bi != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ew:
	Bj = 0
	gf = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[305])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[94])))
	aaK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	aaL = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[306])))
	dQ = Fn10693(m, gf+842848, aaI, Bj, aaJ, aaK, aaL)
	a = m.M
	if dQ == 0 {
		c = 1
		d = 1280
		goto a
	}
	aaM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	Bk = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[1])))
	aaO = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[305])))
	aaP = m.Env.PyDict_SetItem(m, aaN, aaO, dQ)
	a = m.M
	if !(0 <= aaP) {
		s = 1280
		t = Bj
		u = dQ
		goto e
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Bl {
		goto ex
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Bm
	if Bm != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ex:
	Bn = 0
	gg = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[307])))
	aaR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[94])))
	aaS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	aaT = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[308])))
	dR = Fn10693(m, gg+842864, aaQ, Bn, aaR, aaS, aaT)
	a = m.M
	if dR == 0 {
		c = 1
		d = 1287
		goto a
	}
	aaU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	Bo = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[1])))
	aaW = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[307])))
	aaX = m.Env.PyDict_SetItem(m, aaV, aaW, dR)
	a = m.M
	if !(0 <= aaX) {
		s = 1287
		t = Bn
		u = dR
		goto e
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Bp {
		goto ey
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Bq
	if Bq != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ey:
	Br = 0
	gh = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[309])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[94])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[310])))
	dS = Fn10693(m, gh+842880, aaY, Br, aaZ, aa0, aa1)
	a = m.M
	if dS == 0 {
		c = 1
		d = 1293
		goto a
	}
	aa2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	Bs = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[1])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[309])))
	aa5 = m.Env.PyDict_SetItem(m, aa3, aa4, dS)
	a = m.M
	if !(0 <= aa5) {
		s = 1293
		t = Br
		u = dS
		goto e
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Bt {
		goto ez
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Bu
	if Bu != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ez:
	Bv = 0
	gi = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[311])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[94])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[1])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[312])))
	dT = Fn10693(m, gi+842896, aa6, Bv, aa7, aa8, aa9)
	a = m.M
	if dT == 0 {
		c = 1
		d = 1300
		goto a
	}
	aba = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	Bw = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[1])))
	abc = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[311])))
	abd = m.Env.PyDict_SetItem(m, abb, abc, dT)
	a = m.M
	if !(0 <= abd) {
		s = 1300
		t = Bv
		u = dT
		goto e
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Bx {
		goto eA
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = By
	if By != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
eA:
	Bz = 0
	gj = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[313])))
	abf = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[94])))
	abg = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	abh = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[314])))
	dU = Fn10693(m, gj+842912, abe, Bz, abf, abg, abh)
	a = m.M
	if dU == 0 {
		c = 1
		d = 1306
		goto a
	}
	abi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	BA = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[1])))
	abk = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[313])))
	abl = m.Env.PyDict_SetItem(m, abj, abk, dU)
	a = m.M
	if !(0 <= abl) {
		s = 1306
		t = Bz
		u = dU
		goto e
	}
	BB = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < BB {
		goto eB
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = BC
	if BC != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
eB:
	BD = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[1])))
	abn = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[315])))
	abo = m.G5
	abp = m.Env.PyDict_SetItem(m, abm, abn, abo)
	a = m.M
	if !(0 <= abp) {
		c = 1
		d = 1314
		goto a
	}
	gk = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[316])))
	abr = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[94])))
	abs = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	abt = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[317])))
	dV = Fn10693(m, gk+842928, abq, 0, abr, abs, abt)
	a = m.M
	if dV == 0 {
		c = 1
		d = 1315
		goto a
	}
	abu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	BE = 0
	BF = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[1])))
	abw = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[316])))
	abx = m.Env.PyDict_SetItem(m, abv, abw, dV)
	a = m.M
	if !(BE <= abx) {
		s = 1315
		t = BE
		u = dV
		goto e
	}
	BG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < BG {
		goto eC
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = BH
	if BH != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
eC:
	gl = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[318])))
	abz = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[94])))
	abA = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	abB = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[319])))
	cJ = Fn10693(m, gl+842944, aby, 0, abz, abA, abB)
	a = m.M
	if cJ == 0 {
		c = 1
		d = 1329
		goto a
	}
	abC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	abD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(cJ)+64)) = iT
	BI = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < BI {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = BI + 1
kz:
	BJ = 0
	BK = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[1])))
	abF = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[318])))
	abG = m.Env.PyDict_SetItem(m, abE, abF, cJ)
	a = m.M
	if !(BJ <= abG) {
		s = 1329
		t = BJ
		u = cJ
		goto e
	}
	BL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < BL {
		goto eD
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = BM
	if BM != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eD:
	gm = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[321])))
	abI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[94])))
	abJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	abK = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[322])))
	cK = Fn10693(m, gm+842960, abH, 0, abI, abJ, abK)
	a = m.M
	if cK == 0 {
		c = 1
		d = 1336
		goto a
	}
	abL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	abM = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(cK)+64)) = iU
	BN = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < BN {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = BN + 1
kA:
	BO = 0
	BP = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[1])))
	abO = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[321])))
	abP = m.Env.PyDict_SetItem(m, abN, abO, cK)
	a = m.M
	if !(BO <= abP) {
		s = 1336
		t = BO
		u = cK
		goto e
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < BQ {
		goto eE
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = BR
	if BR != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eE:
	BS = 0
	gn = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[323])))
	abR = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[94])))
	abS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	abT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[324])))
	dW = Fn10693(m, gn+842976, abQ, BS, abR, abS, abT)
	a = m.M
	if dW == 0 {
		c = 1
		d = 1353
		goto a
	}
	abU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	BT = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[1])))
	abW = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[323])))
	abX = m.Env.PyDict_SetItem(m, abV, abW, dW)
	a = m.M
	if !(0 <= abX) {
		s = 1353
		t = BS
		u = dW
		goto e
	}
	BU = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < BU {
		goto eF
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = BV
	if BV != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
eF:
	BW = 0
	gp = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[325])))
	abZ = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[94])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[326])))
	dX = Fn10693(m, gp+842992, abY, BW, abZ, ab0, ab1)
	a = m.M
	if dX == 0 {
		c = 1
		d = 1360
		goto a
	}
	ab2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	BX = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[1])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[325])))
	ab5 = m.Env.PyDict_SetItem(m, ab3, ab4, dX)
	a = m.M
	if 0 <= ab5 {
		goto kB
	}
	cL = 1360
	cM = dX
	cN = BW
p:
	Cs = 0
	O = cL
	P = Cs
	Q = cM
	R = Cs
	S = cN
	goto i
kB:
	BY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < BY {
		goto eG
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = BZ
	if BZ != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
eG:
	B0 = 0
	gq = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[327])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[94])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[328])))
	dY = Fn10693(m, gq+843008, ab6, B0, ab7, ab8, ab9)
	a = m.M
	if dY == 0 {
		c = 1
		d = 1368
		goto a
	}
	aca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	B1 = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[1])))
	acc = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[327])))
	acd = m.Env.PyDict_SetItem(m, acb, acc, dY)
	a = m.M
	if !(0 <= acd) {
		cL = 1368
		cM = dY
		cN = B0
		goto p
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < B2 {
		goto eH
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = B3
	if B3 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
eH:
	B4 = 0
	gr = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[329])))
	acf = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[94])))
	acg = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[1])))
	ach = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[330])))
	dZ = Fn10693(m, gr+843024, ace, B4, acf, acg, ach)
	a = m.M
	if dZ == 0 {
		c = 1
		d = 1375
		goto a
	}
	aci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	B5 = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[1])))
	ack = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[329])))
	acl = m.Env.PyDict_SetItem(m, acj, ack, dZ)
	a = m.M
	if !(0 <= acl) {
		cL = 1375
		cM = dZ
		cN = B4
		goto p
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < B6 {
		goto eI
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = B7
	if B7 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
eI:
	B8 = 0
	gs = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[331])))
	acn = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[94])))
	aco = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	acp = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[332])))
	d0 = Fn10693(m, gs+843040, acm, B8, acn, aco, acp)
	a = m.M
	if d0 == 0 {
		c = 1
		d = 1383
		goto a
	}
	acq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	B9 = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[1])))
	acs = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[331])))
	act = m.Env.PyDict_SetItem(m, acr, acs, d0)
	a = m.M
	if !(0 <= act) {
		cL = 1383
		cM = d0
		cN = B8
		goto p
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Ca {
		goto eJ
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Cb
	if Cb != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
eJ:
	Cc = 0
	gt = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[333])))
	acv = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[94])))
	acw = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[1])))
	acx = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[334])))
	d1 = Fn10693(m, gt+843056, acu, Cc, acv, acw, acx)
	a = m.M
	if d1 == 0 {
		c = 1
		d = 1390
		goto a
	}
	acy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	Cd = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[1])))
	acA = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[333])))
	acB = m.Env.PyDict_SetItem(m, acz, acA, d1)
	a = m.M
	if !(0 <= acB) {
		cL = 1390
		cM = d1
		cN = Cc
		goto p
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Ce {
		goto eK
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Cf
	if Cf != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
eK:
	Cg = 0
	gu = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[335])))
	acD = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[94])))
	acE = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	acF = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[336])))
	d2 = Fn10693(m, gu+843072, acC, Cg, acD, acE, acF)
	a = m.M
	if d2 == 0 {
		c = 1
		d = 1397
		goto a
	}
	acG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	Ch = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[1])))
	acI = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[335])))
	acJ = m.Env.PyDict_SetItem(m, acH, acI, d2)
	a = m.M
	if !(0 <= acJ) {
		cL = 1397
		cM = d2
		cN = Cg
		goto p
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Ci {
		goto eL
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Cj
	if Cj != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
eL:
	Ck = 0
	gv = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[337])))
	acL = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[94])))
	acM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	acN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[338])))
	d3 = Fn10693(m, gv+843088, acK, Ck, acL, acM, acN)
	a = m.M
	if d3 == 0 {
		c = 1
		d = 1404
		goto a
	}
	acO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	Cl = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[1])))
	acQ = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[337])))
	acR = m.Env.PyDict_SetItem(m, acP, acQ, d3)
	a = m.M
	if !(0 <= acR) {
		cL = 1404
		cM = d3
		cN = Ck
		goto p
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Cm {
		goto eM
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Cn
	if Cn != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
eM:
	eQ = m.Env.PyDict_New(m)
	a = m.M
	if eQ == 0 {
		goto h
	}
	Co = 0
	Cp = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[1])))
	acT = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[339])))
	acU = m.Env.PyDict_SetItem(m, acS, acT, eQ)
	a = m.M
	if !(Co <= acU) {
		cL = 1
		cM = eQ
		cN = Co
		goto p
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Cq {
		goto m
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = Cr
	if Cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	goto m
eR:
	ac2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac2 != 0 {
		goto m
	}
	ac3 = m.G1
	ac4 = m.G3
	ac5 = *(*int32)(unsafe.Add(a, uint32(ac4)))
	m.Env.PyErr_SetString(m, ac5, ac3+53348)
	a = m.M
	goto m
eT:
	DH = 0
	goto eU
}
func Fn12004(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, pl, b, gf, ca, gg, pm, gh, gi, bo, pn, po, gj, gk, gl, gm int32
	var gn, gp, i, gq, bp, pp, pq, j, dv, dw, dx, r, pr, dy, gr, ps int32
	var pt, p, gs, pu, gt, pv, bq, gu, pw, gv, px, py, pz, cb, gw, gx int32
	var dz, gy, gz, d, A, gA, pA, gB, pB, pC, br, gC, pD, gD, pE, pF int32
	var pG, cc, gE, gF, dA, gG, gH, e, E, gI, pH, gJ, pI, gK, pJ, pK int32
	var dB, dC, aJ, dD, gL, gM, pL, pM, pN, gN, dE, pO, pP, pQ, pR, pS int32
	var gO, gP, dF, pT, gQ, pU, pV, gR, pW, pX, pY, pZ, gS, gT, dG, gU int32
	var gV, dH, gW, gX, dI, gY, gZ, g0, p0, g1, p1, g2, p2, p3, dJ, dK int32
	var aK, dL, g3, g4, p4, p5, p6, g5, g6, p7, p8, p9, qa, g7, dM, qb int32
	var qc, qd, qe, qf, qg, qh, qi, g8, dN, g9, ha, dO, hb, hc, dP, hd int32
	var he, hf, qj, hg, qk, hh, ql, qm, dQ, dR, aL, dS, hi, hj, qn, qo int32
	var qp, hk, hl, qq, qr, qs, qt, hm, dT, qu, qv, qw, qx, qy, qz, qA int32
	var qB, hn, dU, ho, hp, dV, hq, hr, dW, hs, ht, hu, qC, hv, qD, hw int32
	var qE, qF, dX, dY, bs, dZ, hx, hy, qG, qH, qI, hz, d0, qJ, qK, qL int32
	var qM, qN, qO, qP, qQ, hA, d1, hB, hC, d2, hD, hE, d3, hF, hG, hH int32
	var qR, hI, cd, qS, qT, qU, bt, hJ, qV, hK, qW, qX, qY, qZ, d4, hL int32
	var hM, ce, hN, hO, hP, hQ, q0, hR, q1, q2, hS, q3, q4, c, d5, d6 int32
	var hT, hU, hV, q5, hW, q6, hX, q7, q8, h, G, hY, q9, hZ, ra, h0 int32
	var rb, rc, av, h1, h2, rd, re, cf, rf, h3, rg, rh, n, cg, d7, ri int32
	var rj, bu, H, rk, rl, d8, d9, h4, h5, ea, eb, ec, h6, h7, ch, ci int32
	var rm, h8, rn, U, h9, ro, rp, rq, ia, ib, ed, ic, id, ee, ie, rr int32
	var rs, s, ef, rt, ru, rv, bv, rw, rx, eg, bw, ig, ih, eh, ei, ej int32
	var ii, ij, cj, bx, ck, ik, ry, rz, ek, il, im, in, io, el, ip, iq int32
	var ir, cl, V, is, rA, it, em, rB, rC, rD, rE, I, aM, rF, rG, iu int32
	var rH, rI, rJ, aN, J, iv, iw, ix, iy, iz, rK, rL, rM, rN, rO, en int32
	var iA, iB, rP, rQ, rR, rS, eo, rT, rU, rV, cm, rW, rX, rY, rZ, r0 int32
	var by, iC, iD, iE, iF, r1, r2, r3, r4, ep, iG, iH, r5, cn, r6, r7 int32
	var r8, r9, sa, iI, sb, sc, sd, iJ, iK, se, iL, sf, sg, aw, iM, iN int32
	var sh, si, co, sj, iO, sk, sl, q, cp, eq, sm, sn, bz, K, so, sp int32
	var er, es, iP, iQ, et, eu, ev, iR, iS, cq, cr, sq, iT, sr, W, iU int32
	var ss, st, su, iV, iW, ew, iX, iY, ex, iZ, sv, sw, t, ey, sx, sy int32
	var sz, bA, sA, sB, ez, bB, i0, i1, eA, eB, eC, i2, i3, cs, bC, ct int32
	var i4, sC, sD, eD, i5, i6, i7, i8, eE, i9, ja, jb, cu, ax, jc, sE int32
	var jd, cv, sF, sG, sH, sI, cw, je, jf, bD, sJ, sK, sL, sM, sN, bE int32
	var jg, jh, ji, sO, bF, sP, sQ, jj, sR, sS, sT, aO, L, jk, jl, jm int32
	var jn, jo, sU, sV, sW, sX, sY, eF, jp, jq, sZ, s0, s1, s2, eG, s3 int32
	var s4, s5, jr, js, jt, eH, ju, jv, s6, jw, s7, s8, ay, jx, jy, s9 int32
	var ta, cx, tb, jz, tc, td, B, cy, X, jA, te, tf, jB, jC, eI, jD int32
	var tg, jE, eJ, jF, jG, bG, th, ti, tj, tk, eK, jH, jI, tl, tm, tn int32
	var eL, jJ, eM, jK, eN, jL, u, eO, jM, jN, eP, to, eQ, eR, jO, jP int32
	var jQ, jR, eS, tp, jS, jT, tq, tr, ts, jU, tt, tu, jV, jW, jX, jY int32
	var jZ, j0, j1, bH, az, cz, cA, tv, tw, bI, j2, tx, ty, eT, eU, j3 int32
	var j4, eV, eW, eX, j5, j6, cB, cC, tz, j7, tA, Y, j8, tB, tC, tD int32
	var j9, ka, eY, kb, kc, eZ, kd, tE, tF, v, e0, tG, tH, tI, bJ, tJ int32
	var tK, e1, bK, ke, kf, e2, e3, e4, kg, kh, cD, bL, cE, ki, tL, tM int32
	var e5, kj, kk, kl, km, e6, kn, ko, kp, cF, aP, kq, tN, kr, tO, tP int32
	var e7, tQ, tR, cG, ks, kt, bM, tS, tT, tU, tV, tW, bN, ku, kv, kw int32
	var aQ, tX, tY, kx, tZ, t0, t1, aR, N, ky, kz, kA, kB, kC, t2, t3 int32
	var t4, t5, t6, e8, kD, kE, t7, t8, t9, ua, e9, ub, uc, ud, fa, kF int32
	var kG, kH, kI, kJ, kK, kL, fb, kM, kN, ue, kO, uf, ug, aA, kP, kQ int32
	var O, uh, ui, uj, uk, ul, kR, kS, um, cH, un, uo, up, uq, ur, us int32
	var cI, ut, uu, uv, uw, ux, kT, bO, uy, uz, bP, kU, uA, kV, uB, kW int32
	var uC, uD, aB, fc, kX, kY, uE, kZ, uF, bQ, k0, uG, k1, uH, uI, uJ int32
	var uK, k2, k3, fd, k4, k5, cJ, k6, k7, bR, uL, uM, Z, fe, uN, k8 int32
	var uO, k9, uP, uQ, ff, la, lb, fg, uR, uS, fh, fi, lc, ld, fj, fk int32
	var fl, le, lf, cK, cL, uT, uU, uV, uW, uX, uY, fm, lg, lh, fn, cM int32
	var li, lj, uZ, lk, u0, ll, u1, u2, aC, fo, lm, u3, u4, u5, fp, u6 int32
	var u7, u8, u9, va, vb, vc, cN, fq, ln, lo, fr, P, vd, lp, ve, lq int32
	var vf, vg, o, lr, ls, lt, bS, vh, vi, vj, vk, fs, ft, vl, vm, bT int32
	var bU, vn, vo, fu, fv, lu, lv, fw, fx, fy, lw, lx, cO, cP, vp, vq int32
	var vr, vs, vt, vu, ly, fz, lz, lA, lB, lC, vv, vw, w, cQ, vx, vy int32
	var vz, Q, vA, vB, fA, cR, lD, lE, lF, lG, bV, lH, lI, lJ, vC, vD int32
	var vE, lK, lL, lM, cS, fB, lN, lO, cT, lP, vF, vG, lQ, lR, lS, fC int32
	var lT, lU, fD, cU, vH, lV, fE, cV, lW, bW, aS, aD, aa, vI, vJ, lX int32
	var vK, fF, lY, fG, lZ, fH, l1, cW, fI, l2, vL, vM, vN, l3, l4, l5 int32
	var bX, vO, vP, vQ, vR, vS, bY, l6, l7, l8, l9, ma, R, mb, bZ, vT int32
	var vU, b0, vV, mc, vW, md, vX, vY, S, fJ, me, mf, mg, vZ, mh, v0 int32
	var v1, mi, v2, v3, mj, mk, C, v4, v5, v6, v7, ml, mm, mn, v8, v9 int32
	var b1, fK, wa, mo, wb, mp, wc, wd, fL, fM, mq, mr, aE, ms, we, wf int32
	var ab, wg, mt, wh, mu, wi, wj, D, mv, mw, mx, wk, wl, my, mz, fN int32
	var mA, mB, mC, wm, fO, wn, wo, wp, fP, mD, mE, fQ, mF, mG, mH, mI int32
	var mJ, mK, F, mL, fR, wq, wr, mM, ws, wt, b2, wu, mN, wv, mO, ww int32
	var wx, fS, fT, mP, mQ, b3, wy, wz, mR, fU, mS, mT, wA, wB, b4, wC int32
	var mU, wD, mV, wE, wF, fV, fW, mW, mX, fX, wG, wH, mY, fY, mZ, m0 int32
	var fZ, m1, m2, f0, m3, m4, wI, f1, m5, wJ, wK, cX, m6, m7, aT, wL int32
	var b5, m8, m9, na, nb, cY, nc, nd, cZ, c0, c1, c2, ac, ad, aF, aG int32
	var aH, wM, aU, wN, wO, wP, ne, f2, wQ, wR, f3, T, nf, ng, f4, nh int32
	var ni, nj, wS, wT, wU, wV, wW, f5, nk, nl, wX, wY, wZ, f6, w0, w1 int32
	var w2, nm, nn, no, np, c3, w3, w4, w5, w6, w7, nq, nr, ns, nt, nu int32
	var c4, c5, nv, c6, aV, nw, nx, ny, nz, nA, nB, k, l, nC, nD, nE int32
	var nF, nG, nH, nI, aW, aX, aY, aZ, a0, nJ, nK, nL, nM, nN, nO, f7 int32
	var nP, b6, nQ, f8, w8, c7, nR, w9, xa, f9, xb, ga, c8, nS, xc, xd int32
	var nT, xe, xf, xg, xh, xi, xj, xk, xl, xm, nU, gb, nV, nW, c9, nX int32
	var nY, nZ, da, n0, xn, xo, xp, xq, db, n1, n2, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, n3, n4, n5, b7, b8, n6, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, gc, oq, or int32
	var os, x, y, z, ot, ou, ov, ow, gd, ox, oy, oz, oA, oB, oC, oD int32
	var oE, f, g, oF, oG, oH, aI, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, dr, oI, oJ, ds, oK, oL, dt, oM, oN, du int32
	var oO, oP, oQ, ge, ba, bb, bc, b9, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj int32
	var pk int32
	_, _, _, _, _, _ = pn, sd, tk, tn, ts, xh
	au = 0
	pl = m.G0
	b = pl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	gf = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[340])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[341])))
	if gg < 1 {
		goto aa
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if pm != 12 {
		goto aa
	}
	gh = m.G1
	gi = gg + -1
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[341]))) = gi
	bo = *(*int32)(unsafe.Add(a, uint32(gh+975684+gi<<2)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bo))) = 0
	pn = m.Env.PyObject_Init(m, bo, ca)
	a = m.M
	m.Env.PyObject_GC_Track(m, bo)
	a = m.M
	i = bo
cj:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gq {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gq + 1
ck:
	bp = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[343])))
	j = Fn11622(m, pq, bp, bp, bp, bp)
	a = m.M
	if j != 0 {
		goto cl
	}
	dv = i
	dw = bp
	dx = 2370
ab:
	r = 0
	dc = r
	dd = r
	de = r
	df = dv
	dg = dw
	dh = dx
	di = r
	dj = r
	dk = r
	dl = r
	dm = r
	dn = r
	do = r
	dp = r
	dq = r
p:
	ae = dc
	af = dd
	ag = de
	ah = df
	ai = dg
	aj = dh
	ak = di
	al = dj
	am = dk
	an = dl
	ao = dm
	ap = dn
	aq = do
	ar = dp
	as = dq
	at = l0
d:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dr == 0 {
		goto q
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oI {
		goto q
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oJ
	if oJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
q:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ds == 0 {
		goto r
	}
	oK = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oK {
		goto r
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oL
	if oL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
r:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dt == 0 {
		goto s
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < oM {
		goto s
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oN
	if oN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
s:
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if du == 0 {
		goto t
	}
	oO = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < oO {
		goto t
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = oP
	if oP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
t:
	oQ = m.G1
	Fn11626(m, oQ+41154, aj, oQ+2932)
	a = m.M
	ge = 0
	ba = ae
	bb = af
	bc = ag
	b9 = ah
	bd = ai
	be = ak
	bf = al
	bg = am
	bh = an
	bi = ao
	bj = ap
	bk = aq
	bl = ar
	bm = as
	bn = at
ac:
	if ba == 0 {
		goto u
	}
	oR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oR {
		goto u
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = oS
	if oS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	if bm == 0 {
		goto v
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oT {
		goto v
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oU
	if oU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
v:
	if bb == 0 {
		goto w
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oV {
		goto w
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oW
	if oW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
w:
	if bl == 0 {
		goto x
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oX {
		goto x
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oY
	if oY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if bk == 0 {
		goto y
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oZ {
		goto y
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o0
	if o0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	if bj == 0 {
		goto z
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < o1 {
		goto z
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = o2
	if o2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < o3 {
		goto A
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = o4
	if o4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bh == 0 {
		goto B
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < o5 {
		goto B
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = o6
	if o6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bg == 0 {
		goto C
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < o7 {
		goto C
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = o8
	if o8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	if bf == 0 {
		goto D
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < o9 {
		goto D
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pa
	if pa != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
D:
	if be == 0 {
		goto E
	}
	pb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pb {
		goto E
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pc
	if pc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	if bc == 0 {
		goto F
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pd {
		goto F
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pe
	if pe != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
F:
	if bd == 0 {
		goto G
	}
	pf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pf {
		goto G
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pg
	if pg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
G:
	if bn == 0 {
		goto H
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ph {
		goto H
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pi
	if pi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
H:
	pj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ad:
	m.G0 = b + 128
	return ge
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	pr = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[344])))
	gr = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gr {
		p = dy
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gr + 1
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[344])))
	p = pt
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gs {
		gt = j
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gs + 1
	pu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gt = pu
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gt
	pv = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	if bq == 0 {
		goto co
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gu {
		gv = bq
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gu + 1
	pw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gv = pw
cp:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[346])))
	pz = m.Env.PyObject_VectorcallMethod(m, py, b+80, int32(-2147483647), gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pz
	cb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cb == 0 {
		goto I
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gw {
		goto I
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gx
	if gx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gy = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gy {
		goto ae
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = gz
	if gz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d != 0 {
		goto cq
	}
co:
	A = 0
	dc = j
	dd = A
	de = A
	df = i
	dg = A
	dh = 2373
	di = A
	dj = A
	dk = A
	dl = A
	dm = A
	dn = A
	do = A
	dp = A
	dq = p
	goto p
aa:
	po = *(*int32)(unsafe.Add(a, uint32(ca)+152))
	gj = m.T0[po].(func(*base.Module, int32, int32) int32)(m, ca, 0)
	a = m.M
	if gj != 0 {
		i = gj
		goto cj
	}
	gk = 0
	gl = 2369
	gm = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < gn {
		dv = gm
		dw = gk
		dx = gl
		goto ab
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = gn + 1
	dv = gp
	dw = gk
	dx = gl
	goto ab
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		gB = d
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
	pA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gB = pA
cr:
	pB = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gB
	pC = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	if br == 0 {
		goto cs
	}
	gC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gC {
		gD = br
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gC + 1
	pD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gD = pD
ct:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[348])))
	pG = m.Env.PyObject_VectorcallMethod(m, pF, b+80, int32(-2147483647), gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pG
	cc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cc == 0 {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gE {
		goto J
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gF
	if gF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < gG {
		goto af
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = gH
	if gH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e != 0 {
		goto cu
	}
cs:
	E = 0
	dc = j
	dd = d
	de = E
	df = i
	dg = E
	dh = 2374
	di = E
	dj = E
	dk = E
	dl = E
	dm = E
	dn = E
	do = E
	dp = E
	dq = p
	goto p
cu:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gI
	pH = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[349])))
	pI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if gK == gI {
		goto cv
	}
	pJ = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, gJ)
	a = m.M
	dB = pJ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	dC = 0
	aJ = 2375
	if dB == dC {
		f = dC
		g = aJ
		goto a
	}
	dD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dD
	if dD == 0 {
		f = dC
		g = aJ
		goto a
	}
	gL = 0
	gM = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[350])))
	pM = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[351])))
	pN = m.Env.PyDict_SetItem(m, dD, pL, pM)
	a = m.M
	if pN < gL {
		f = gL
		g = aJ
		goto a
	}
	gN = m.G1
	dE = 0
	pO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[352])))
	pQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[353])))
	pR = m.Env.PyDict_SetItem(m, pO, pP, pQ)
	a = m.M
	if pR < dE {
		f = dE
		g = aJ
		goto a
	}
	pS = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[354])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	pT = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(pT)+64))
	if gQ == 0 {
		goto cx
	}
	pU = m.G1
	pV = m.Env.Py_EnterRecursiveCall(m, pU+11065)
	a = m.M
	if pV != 0 {
		goto K
	}
	gR = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, dF, gO, gP)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gR == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gR
cz:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gU {
		goto ag
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = gV
	if gV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gW = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gW {
		goto ah
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = gX
	if gX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gY {
		goto ai
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = gZ
	if gZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ai:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
	p0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[349])))
	p1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if g2 == g0 {
		goto cA
	}
	p2 = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, e, g1)
	a = m.M
	dJ = p2
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dJ
	dK = 0
	aK = 2377
	if dJ == dK {
		f = dK
		g = aK
		goto a
	}
	dL = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dL
	if dL == 0 {
		f = dK
		g = aK
		goto a
	}
	g3 = 0
	g4 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[355])))
	p5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[356])))
	p6 = m.Env.PyDict_SetItem(m, dL, p4, p5)
	a = m.M
	if p6 < g3 {
		f = g3
		g = aK
		goto a
	}
	g5 = m.G1
	g6 = 0
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	p8 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[350])))
	p9 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[357])))
	qa = m.Env.PyDict_SetItem(m, p7, p8, p9)
	a = m.M
	if qa < g6 {
		f = g6
		g = aK
		goto a
	}
	g7 = m.G1
	dM = 0
	qb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qc = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[352])))
	qd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[358])))
	qe = m.Env.PyDict_SetItem(m, qb, qc, qd)
	a = m.M
	if qe < dM {
		f = dM
		g = aK
		goto a
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qh = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[359])))
	qi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g8 = Fn11677(m, qg, qh, qi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g8
	if g8 == 0 {
		f = dM
		g = aK
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g9 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < g9 {
		goto aj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ha
	if ha != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hb = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hb {
		goto ak
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hc
	if hc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hd = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hd {
		goto al
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = he
	if he != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
al:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hf
	qj = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[349])))
	qk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if hh == hf {
		goto cC
	}
	ql = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, e, hg)
	a = m.M
	dQ = ql
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = 0
	aL = 2380
	if dQ == dR {
		f = dR
		g = aL
		goto a
	}
	dS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dS
	if dS == 0 {
		f = dR
		g = aL
		goto a
	}
	hi = 0
	hj = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[355])))
	qo = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[360])))
	qp = m.Env.PyDict_SetItem(m, dS, qn, qo)
	a = m.M
	if qp < hi {
		f = hi
		g = aL
		goto a
	}
	hk = m.G1
	hl = 0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[350])))
	qs = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[361])))
	qt = m.Env.PyDict_SetItem(m, qq, qr, qs)
	a = m.M
	if qt < hl {
		f = hl
		g = aL
		goto a
	}
	hm = m.G1
	dT = 0
	qu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qv = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[352])))
	qw = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[362])))
	qx = m.Env.PyDict_SetItem(m, qu, qv, qw)
	a = m.M
	if qx < dT {
		f = dT
		g = aL
		goto a
	}
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	qA = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[363])))
	qB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hn = Fn11677(m, qz, qA, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hn
	if hn == 0 {
		f = dT
		g = aL
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ho = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ho {
		goto am
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = hp
	if hp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hq = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < hq {
		goto an
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = hr
	if hr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < hs {
		goto ao
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ht
	if ht != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ao:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hu
	qC = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[349])))
	qD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if hw == hu {
		goto cE
	}
	qE = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, e, hv)
	a = m.M
	dX = qE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	dY = 0
	bs = 2383
	if dX == dY {
		f = dY
		g = bs
		goto a
	}
	dZ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dZ
	if dZ == 0 {
		f = dY
		g = bs
		goto a
	}
	hx = 0
	hy = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[350])))
	qH = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[351])))
	qI = m.Env.PyDict_SetItem(m, dZ, qG, qH)
	a = m.M
	if qI < hx {
		f = hx
		g = bs
		goto a
	}
	hz = m.G1
	d0 = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[352])))
	qL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[364])))
	qM = m.Env.PyDict_SetItem(m, qJ, qK, qL)
	a = m.M
	if qM < d0 {
		f = d0
		g = bs
		goto a
	}
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qP = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[365])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hA = Fn11677(m, qO, qP, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hA
	if hA == 0 {
		f = d0
		g = bs
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hB {
		goto ap
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = hC
	if hC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hD = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hD {
		goto aq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = hE
	if hE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hF = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < hF {
		goto ar
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = hG
	if hG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hH {
		hI = d
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hH + 1
	qR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hI = qR
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hI
	cd = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qU
	bt = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	if bt == 0 {
		goto cH
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hJ {
		hK = bt
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hJ + 1
	qV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hK = qV
cI:
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[349])))
	qY = m.Env.PyObject_VectorcallMethod(m, qX, b+80, int32(-2147483646), hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hL = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hL {
		goto as
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = hM
	if hM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto cJ
	}
cH:
	d5 = 0
	d6 = 2385
at:
	oF = 0
	oG = d5
	oH = d6
cK:
	aI = 0
	dc = j
	dd = d
	de = oF
	df = i
	dg = oG
	dh = oH
	di = aI
	dj = aI
	dk = aI
	dl = aI
	dm = aI
	dn = aI
	do = aI
	dp = e
	dq = p
	goto p
cv:
	pK = m.Env.PyObject_GetAttr(m, e, gJ)
	a = m.M
	dB = pK
	goto cw
a:
	oF = f
	oG = 0
	oH = g
	goto cK
cL:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hT {
		goto au
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hU
	if hU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hV
	q5 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[370])))
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if hX == hV {
		goto cM
	}
	q7 = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, c, hW)
	a = m.M
	h = q7
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	if h != 0 {
		goto cO
	}
	G = 0
	ae = j
	af = d
	ag = G
	ah = i
	ai = G
	aj = 2389
	ak = G
	al = G
	am = G
	an = G
	ao = G
	ap = G
	aq = G
	ar = e
	as = p
	at = c
	goto d
cx:
	gT = m.Env.PyObject_Call(m, dF, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gT
	if gT == 0 {
		f = dE
		g = aJ
		goto a
	}
	goto cz
K:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gS
	d5 = gS
	d6 = aJ
	goto at
cy:
	pW = m.Env.PyErr_Occurred(m)
	a = m.M
	if pW != 0 {
		goto K
	}
	pX = m.G1
	pY = m.G19
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	m.Env.PyErr_SetString(m, pZ, pX+43629)
	a = m.M
	goto K
cA:
	p3 = m.Env.PyObject_GetAttr(m, e, g1)
	a = m.M
	dJ = p3
	goto cB
cC:
	qm = m.Env.PyObject_GetAttr(m, e, hg)
	a = m.M
	dQ = qm
	goto cD
cE:
	qF = m.Env.PyObject_GetAttr(m, e, hv)
	a = m.M
	dX = qF
	goto cF
cJ:
	hN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hN {
		goto av
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hO
	if hO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
av:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		hR = d
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hQ + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hR = q0
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hR
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[371])))
	hS = 0
	q3 = m.Env.PyObject_VectorcallMethod(m, q2, b+80, int32(-2147483646), hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hS
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c != 0 {
		goto cL
	}
	d5 = hP
	d6 = 2387
	goto at
cM:
	q8 = m.Env.PyObject_GetAttr(m, c, hW)
	a = m.M
	h = q8
	goto cN
cO:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hY
	q9 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[372])))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ra)+72))
	if h0 == hY {
		goto cQ
	}
	rb = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, hZ)
	a = m.M
	av = rb
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	if av != 0 {
		goto cS
	}
	k = 0
	l = 2391
b:
	nC = 0
	nD = k
	nE = l
cT:
	nF = nC
	nG = nD
	nH = nE
	nI = 0
cU:
	aW = nF
	aX = nG
	aY = nH
	aZ = nI
	a0 = 0
g:
	nJ = aW
	nK = aX
	nL = aY
	nM = aZ
	nN = a0
	nO = 0
cV:
	f7 = 0
	ae = j
	af = d
	ag = nJ
	ah = i
	ai = nK
	aj = nL
	ak = nM
	al = nN
	am = nO
	an = f7
	ao = f7
	ap = f7
	aq = h
	ar = e
	as = p
	at = c
	goto d
cQ:
	rc = m.Env.PyObject_GetAttr(m, c, hZ)
	a = m.M
	av = rc
	goto cR
aw:
	oE = 0
	ae = j
	af = d
	ag = ox
	ah = i
	ai = oy
	aj = oz
	ak = oA
	al = oB
	am = oC
	an = oE
	ao = oE
	ap = oD
	aq = h
	ar = e
	as = p
	at = c
	goto d
ax:
	gd = 0
	ox = ot
	oy = ou
	oz = ov
	oA = gd
	oB = gd
	oC = gd
	oD = ow
	goto aw
c:
	ot = 0
	ou = x
	ov = y
	ow = z
	goto ax
ay:
	ot = oq
	ou = 0
	ov = or
	ow = os
	goto ax
az:
	gc = 0
	ae = j
	af = d
	ag = ok
	ah = i
	ai = ol
	aj = om
	ak = on
	al = gc
	am = gc
	an = gc
	ao = oo
	ap = op
	aq = h
	ar = e
	as = p
	at = c
	goto d
aA:
	oj = 0
	ok = oj
	ol = of
	om = og
	on = oj
	oo = oh
	op = oi
	goto az
aB:
	of = 0
	og = oc
	oh = od
	oi = oe
	goto aA
aC:
	ob = 0
	ae = j
	af = d
	ag = n7
	ah = i
	ai = n8
	aj = n9
	ak = oa
	al = ob
	am = ob
	an = I
	ao = V
	ap = n
	aq = h
	ar = e
	as = p
	at = c
	goto d
h:
	n6 = 0
	n7 = n6
	n8 = b7
	n9 = b8
	oa = n6
	goto aC
i:
	n3 = m.G5
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < n4 {
		ge = n3
		ba = j
		bb = d
		bc = a2
		b9 = i
		bd = a3
		be = a4
		bf = a5
		bg = a6
		bh = a7
		bi = a8
		bj = a9
		bk = h
		bl = e
		bm = p
		bn = c
		goto ac
	}
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n5))) = n4 + 1
	ge = n5
	ba = j
	bb = d
	bc = a2
	b9 = i
	bd = a3
	be = a4
	bf = a5
	bg = a6
	bh = a7
	bi = a8
	bj = a9
	bk = h
	bl = e
	bm = p
	bn = c
	goto ac
aD:
	if nQ == 0 {
		goto aE
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f8
	w8 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[373])))
	nR = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nR {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = nR + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[374])))
	f9 = 0
	xb = m.Env.PyObject_VectorcallMethod(m, xa, b+80, int32(-2147483646), f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = xb
	Fn11604(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	ga = 2396
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c8 == f9 {
		b7 = f8
		b8 = ga
		goto h
	}
	nS = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	xc = m.G27
	if nS == xc {
		goto aF
	}
	xd = m.G5
	if c8 == xd {
		goto aF
	}
	nT = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(nS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nT + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xe
	xf = m.G12
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = m.Env.PyErr_Format(m, xg, nT+21685, b+64)
	a = m.M
	b7 = f8
	b8 = ga
	goto h
aG:
	b6 = 0
	a2 = b6
	a3 = nP
	a4 = b6
	a5 = b6
	a6 = b6
	a7 = b6
	a8 = ax
	a9 = q
	goto i
cS:
	h1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	rd = m.G5
	re = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if av == rd {
		goto cX
	}
	rf = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[372])))
	if cf == 0 {
		goto cY
	}
	rg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, h3)
	a = m.M
	n = rg
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	cg = 0
	if n != 0 {
		goto c0
	}
	k = cg
	l = 2392
	goto b
cX:
	se = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[375])))
	if cf == 0 {
		goto c1
	}
	sf = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, iL)
	a = m.M
	aw = sf
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if aw != 0 {
		goto c3
	}
	k = 0
	l = 2399
	goto b
cY:
	rh = m.Env.PyObject_GetAttr(m, c, h3)
	a = m.M
	n = rh
	goto cZ
c0:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[376])))
	bu = Fn11624(m, rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	H = 2393
	if bu == d7 {
		x = cg
		y = H
		z = n
		goto c
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	rl = m.G21
	if rk == rl {
		goto c4
	}
	ch = b + 80 | 4
	ci = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	rm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	h8 = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rn
	U = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	if U == 0 {
		x = cg
		y = H
		z = n
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h9 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = h9 + 1
c5:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+120))
	rp = m.Env.PyObject_Vectorcall(m, ro, ch, ci, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = rp
	rq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ia {
		goto aI
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ib
	if ib != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ic = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ic {
		goto aJ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = id
	if id != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aJ:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	ie = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ie == ee {
		x = cg
		y = H
		z = n
		goto c
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[379])))
	s = Fn11823(m, ie, rs)
	a = m.M
	if s == 0 {
		oq = ee
		or = H
		os = n
		goto ay
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ef
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(b)+124))
	rv = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[380])))
	bv = Fn11823(m, ru, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	if bv == ef {
		goto aK
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	rx = m.G21
	if rw == rx {
		goto c6
	}
	cj = b + 84
	bx = ef
	ck = -2147483648
M:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	ry = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rz = Fn11635(m, ry, cj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rz
	Fn11604(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ik
	ek = *(*int32)(unsafe.Add(a, uint32(b)+116))
	il = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < il {
		goto aL
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = im
	if im != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
aL:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = in
	io = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if io == in {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = io
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ip = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ip {
		goto aM
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = iq
	if iq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aM:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ir
	cl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, cl, b+108, b+104, b+100)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < is {
		it = V
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = is + 1
	rA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	it = rA
c7:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = it
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[381])))
	rD = m.Env.PyObject_VectorcallMethod(m, rC, b+80, int32(-2147483647), em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = em
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I != 0 {
		goto c8
	}
	aM = 0
	Fn11604(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	rF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	rG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, rG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	Fn11604(m, aM)
	a = m.M
	iu = m.G1
	Fn11626(m, iu+41154, 2394, iu+2932)
	a = m.M
	Fn11627(m, cl, b+116, b+124, b+120)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rJ
	aN = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	if aN == aM {
		goto N
	}
	J = Fn11677(m, s, aN, 0)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iv {
		goto aN
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iw
	if iw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	ix = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ix {
		goto aO
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iy
	if iy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aO:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iz
	if J == iz {
		goto N
	}
	rK = m.G9
	if J == rK {
		goto aP
	}
	rL = m.G10
	if J == rL {
		goto aP
	}
	rM = m.G5
	if J != rM {
		goto c9
	}
aP:
	rN = m.G9
	en = base.B2i32(J == rN)
da:
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iA {
		goto aQ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iB
	if iB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if en < 0 {
		goto N
	}
	if en != 0 {
		goto db
	}
	rP = m.Env.PyThreadState_Get(m)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	rS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11667(m, rP, rQ, rR, rS)
	a = m.M
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
N:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11628(m, cl, rT, rU, rV)
	a = m.M
	oc = H
	od = V
	oe = n
	goto aB
c4:
	d8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < h4 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = h4 + 1
dc:
	h5 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < h5 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = h5 + 1
dd:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	eb = 3
	ec = b + 80
	h6 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < h6 {
		ch = ec
		ci = eb
		goto L
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = h7
	if h7 != 0 {
		ch = ec
		ci = eb
		goto L
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	ch = ec
	ci = eb
	goto L
de:
	iJ = 0
	iK = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if iJ <= iK {
		nQ = iK
		goto aD
	}
	b7 = iJ
	b8 = 2395
	goto h
db:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, r5)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, r6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11628(m, cl, r8, r9, sa)
	a = m.M
	iI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iI + 60005
	sb = m.G38
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = m.Env.PyErr_Format(m, sc, iI+7505, b+48)
	a = m.M
	of = cn
	og = 2395
	oh = V
	oi = n
	goto aA
aK:
	ep = 0
	iG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iG {
		x = ep
		y = H
		z = n
		goto c
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iH
	if iH != 0 {
		x = ep
		y = H
		z = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	x = ep
	y = H
	z = n
	goto c
c6:
	eg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ig {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ig + 1
df:
	ih = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ih {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = ih + 1
dg:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
	ei = 1
	ej = b + 80
	ii = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ii {
		cj = ej
		bx = bw
		ck = ei
		goto M
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ij
	if ij != 0 {
		cj = ej
		bx = bw
		ck = ei
		goto M
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	cj = ej
	bx = bw
	ck = ei
	goto M
c8:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	rW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11604(m, rW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	rX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11604(m, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	rY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11604(m, rY)
	a = m.M
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[382])))
	by = Fn11677(m, s, r0, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	iC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iC {
		goto aR
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iD
	if iD != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	if by != 0 {
		goto dh
	}
	b7 = 0
	b8 = H
	goto h
c9:
	rO = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	en = rO
	goto da
dh:
	iE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iE {
		goto aS
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iF
	if iF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	r1 = m.G9
	if I == r1 {
		goto aT
	}
	r2 = m.G10
	if I == r2 {
		goto aT
	}
	r3 = m.G5
	if I != r3 {
		goto de
	}
aT:
	r4 = m.G9
	nQ = base.B2i32(I == r4)
	goto aD
c1:
	sg = m.Env.PyObject_GetAttr(m, c, iL)
	a = m.M
	aw = sg
	goto c2
c3:
	iM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iM {
		goto aU
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iN
	if iN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	sh = m.G5
	si = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if aw == sh {
		goto di
	}
	sj = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[375])))
	if co == 0 {
		goto dj
	}
	sk = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, iO)
	a = m.M
	q = sk
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	cp = 0
	if q != 0 {
		goto dl
	}
	k = cp
	l = 2400
	goto b
aV:
	nB = 0
	nF = nB
	nG = nB
	nH = nz
	nI = nA
	goto cU
aW:
	ny = 0
	ox = nw
	oy = nx
	oz = j2
	oA = ny
	oB = ny
	oC = cA
	oD = cz
	goto aw
e:
	nw = 0
	nx = aV
	goto aW
aX:
	c6 = 0
	a2 = c6
	a3 = nv
	a4 = c6
	a5 = c6
	a6 = cA
	a7 = c6
	a8 = aP
	a9 = cz
	goto i
aY:
	if kT == 0 {
		goto aZ
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[383])))
	bP = Fn11624(m, uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	kU = 2412
	if bP == bO {
		k = bO
		l = kU
		goto b
	}
	uA = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[384])))
	uB = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if kW == 0 {
		goto dm
	}
	uC = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, bP, kV)
	a = m.M
	aB = uC
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if aB == 0 {
		k = bO
		l = kU
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kX = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kX {
		goto a0
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = kY
	if kY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
a0:
	uE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uE
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	kZ = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uF
	bQ = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	if bQ == 0 {
		goto do
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k0 {
		k1 = bQ
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k0 + 1
	uG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k1 = uG
dp:
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[387])))
	uJ = m.Env.PyObject_Vectorcall(m, uI, b+84, int32(-2147483647), k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k2 {
		goto a1
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k3
	if k3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k4 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < k4 {
		goto a2
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = k5
	if k5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cJ != 0 {
		goto dq
	}
do:
	k = bO
	l = 2411
	goto b
dr:
	us = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, us)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	ut = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	uu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	uv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11628(m, cF, uv, uw, ux)
	a = m.M
	nv = cI
	goto aX
ds:
	um = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, um)
	a = m.M
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	un = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH
	uo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	up = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11628(m, cu, up, uq, ur)
	a = m.M
	nP = cH
	goto aG
di:
	s6 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[388])))
	if co == 0 {
		goto dt
	}
	s7 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, jw)
	a = m.M
	ay = s7
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	if ay != 0 {
		goto dv
	}
	k = 0
	l = 2404
	goto b
dj:
	sl = m.Env.PyObject_GetAttr(m, c, iO)
	a = m.M
	q = sl
	goto dk
dl:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eq
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[376])))
	bz = Fn11624(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	K = 2401
	if bz == eq {
		x = cp
		y = K
		z = q
		goto c
	}
	so = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	sp = m.G21
	if so == sp {
		goto dw
	}
	cq = b + 80 | 4
	cr = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	sq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	iT = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sr
	W = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		x = cp
		y = K
		z = q
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iU {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = iU + 1
dx:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+124))
	st = m.Env.PyObject_Vectorcall(m, ss, cq, cr, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = st
	su = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, su)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iV {
		goto a3
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iW
	if iW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iX = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iX {
		goto a4
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = iY
	if iY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
a4:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ex
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if iZ == ex {
		x = cp
		y = K
		z = q
		goto c
	}
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[379])))
	t = Fn11823(m, iZ, sw)
	a = m.M
	if t == 0 {
		oq = ex
		or = K
		os = q
		goto ay
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ey
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sz = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[380])))
	bA = Fn11823(m, sy, sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	if bA == ey {
		goto a5
	}
	sA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	sB = m.G21
	if sA == sB {
		goto dy
	}
	cs = b + 84
	bC = ey
	ct = -2147483648
P:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	sC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sD = Fn11635(m, sC, cs, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = sD
	Fn11604(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	eD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i5 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < i5 {
		goto a6
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = i6
	if i6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
a6:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if i8 == i7 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i8
	eE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i9 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < i9 {
		goto a7
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = ja
	if ja != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
a7:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jb
	cu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, cu, b+100, b+104, b+108)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jc {
		jd = ax
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = jc + 1
	sE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jd = sE
dz:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jd
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[389])))
	sH = m.Env.PyObject_VectorcallMethod(m, sG, b+80, int32(-2147483647), cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, sI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cw == cv {
		goto dA
	}
	je = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < je {
		goto a8
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jf
	if jf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a8:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11604(m, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	sK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11604(m, sK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	sL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11604(m, sL)
	a = m.M
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[382])))
	bE = Fn11677(m, t, sN, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	jg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jg {
		goto a9
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jh
	if jh != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a9:
	if bE != 0 {
		goto dB
	}
	ji = 0
	ok = ji
	ol = ji
	om = K
	on = bD
	oo = ax
	op = q
	goto az
dw:
	er = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = er
	es = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iP {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iP + 1
dC:
	iQ = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < iQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = iQ + 1
dD:
	et = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = es
	eu = 3
	ev = b + 80
	iR = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iR {
		cq = ev
		cr = eu
		goto O
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = iS
	if iS != 0 {
		cq = ev
		cr = eu
		goto O
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	cq = ev
	cr = eu
	goto O
a5:
	eH = 0
	ju = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ju {
		x = eH
		y = K
		z = q
		goto c
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jv
	if jv != 0 {
		x = eH
		y = K
		z = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = eH
	y = K
	z = q
	goto c
dy:
	ez = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < i0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = i0 + 1
dE:
	i1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i1 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i1 + 1
dF:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	eB = 1
	eC = b + 80
	i2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i2 {
		cs = eC
		bC = bB
		ct = eB
		goto P
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = i3
	if i3 != 0 {
		cs = eC
		bC = bB
		ct = eB
		goto P
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	cs = eC
	bC = bB
	ct = eB
	goto P
dB:
	jr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jr {
		goto ba
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = js
	if js != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ba:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jt
	nP = jt
	goto aG
dA:
	sO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, sO)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	sP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, sP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, sQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	Fn11604(m, bF)
	a = m.M
	jj = m.G1
	Fn11626(m, jj+41154, 2402, jj+2932)
	a = m.M
	Fn11627(m, cu, b+116, b+120, b+124)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sT
	aO = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	if aO == bF {
		goto Q
	}
	L = Fn11677(m, t, aO, 0)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jk {
		goto bb
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jl
	if jl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	jm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jm {
		goto bc
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jn
	if jn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bc:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jo
	if L == jo {
		goto Q
	}
	sU = m.G9
	if L == sU {
		goto bd
	}
	sV = m.G10
	if L == sV {
		goto bd
	}
	sW = m.G5
	if L != sW {
		goto dG
	}
bd:
	sX = m.G9
	eF = base.B2i32(L == sX)
dH:
	jp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jp {
		goto be
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jq
	if jq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	if eF < 0 {
		goto Q
	}
	if eF != 0 {
		goto ds
	}
	sZ = m.Env.PyThreadState_Get(m)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11667(m, sZ, s0, s1, s2)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eG
Q:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11628(m, cu, s3, s4, s5)
	a = m.M
	oc = K
	od = ax
	oe = q
	goto aB
dG:
	sY = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	eF = sY
	goto dH
dt:
	s8 = m.Env.PyObject_GetAttr(m, c, jw)
	a = m.M
	ay = s8
	goto du
dv:
	jx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jx {
		goto bf
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jy
	if jy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	s9 = m.G5
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if ay == s9 {
		goto dI
	}
	tb = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[388])))
	if cx == 0 {
		goto dJ
	}
	tc = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, jz)
	a = m.M
	B = tc
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	cy = 0
	X = 2405
	if B == cy {
		k = cy
		l = X
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	te = m.G31
	if jA == te {
		goto dL
	}
	tf = m.G32
	if jA != tf {
		goto dM
	}
	jB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jB != 2 {
		bG = jB
		goto bg
	}
	jC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jD {
		jE = jC
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jD + 1
	tg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	jE = tg
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < jF {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jF + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eJ
bh:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jL = *(*int32)(unsafe.Add(a, uint32(eN)))
	if jL <= 1073741823 {
		goto dP
	}
	bH = b + 124
j:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = az
	cz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	cA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[376])))
	bI = Fn11624(m, tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	j2 = 2406
	if bI == az {
		aV = az
		goto e
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ty = m.G21
	if tx == ty {
		goto dQ
	}
	cB = b + 80 | 4
	cC = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	tz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tz
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	j7 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = tA
	Y = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if Y == 0 {
		aV = az
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < j8 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = j8 + 1
dR:
	tB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tC = m.Env.PyObject_Vectorcall(m, tB, cB, cC, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, tD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < j9 {
		goto bi
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ka
	if ka != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kb = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kb {
		goto bj
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = kc
	if kc != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bj:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	kd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if kd == eZ {
		aV = az
		goto e
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[379])))
	v = Fn11823(m, kd, tF)
	a = m.M
	if v != 0 {
		goto dS
	}
	nw = eZ
	nx = 0
	goto aW
dI:
	ue = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[390])))
	if cx == 0 {
		goto dT
	}
	uf = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, kO)
	a = m.M
	aA = uf
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	if aA != 0 {
		goto dV
	}
	k = 0
	l = 2409
	goto b
dJ:
	td = m.Env.PyObject_GetAttr(m, c, jz)
	a = m.M
	B = td
	goto dK
bk:
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
	bH = j1
	goto j
dP:
	jY = jL + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = jY
	jZ = b + 124
	if jY != 0 {
		bH = jZ
		goto j
	}
	j0 = eN
	j1 = jZ
	goto bk
dM:
	u = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	if u == 0 {
		k = cy
		l = X
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jM {
		goto bl
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jN
	if jN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bl:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eP
	to = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(to)+112))
	eR = m.T0[eQ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eR
	if eR == eP {
		jP = eP
		goto dW
	}
	jO = m.T0[eQ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jO
	if jO != 0 {
		goto dX
	}
	jP = 1
dW:
	jQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jQ {
		goto bm
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jR
	if jR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	tp = Fn11788(m)
	a = m.M
	if tp != 0 {
		k = eS
		l = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jP
	jS = m.G1
	if eR != 0 {
		goto dY
	}
	jT = 21920
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jS + jT
	tq = m.G22
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_Format(m, tr, jS+45284, b+32)
	a = m.M
	k = eS
	l = X
	goto b
d0:
	eL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	jJ = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jJ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jJ + 1
d1:
	eM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	jK = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < jK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = jK + 1
	goto bh
bg:
	if bG < 3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	th = m.G1
	ti = m.G22
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_Format(m, tj, th+104371, b)
	a = m.M
	k = cy
	l = X
	goto b
dL:
	jG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jG == 2 {
		goto d0
	}
	bG = jG
	goto bg
d2:
	eK = 0
	if bG < eK {
		k = eK
		l = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	jH = m.G1
	if bG == 1 {
		goto d3
	}
	jI = 21920
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jH + jI
	tl = m.G22
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = m.Env.PyErr_Format(m, tm, jH+45284, b+16)
	a = m.M
	k = eK
	l = X
	goto b
d3:
	jI = 104833
	goto d4
dX:
	jU = 0
	tt = m.T0[eQ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	tu = Fn11787(m, tt, 2)
	a = m.M
	if tu < jU {
		nz = X
		nA = jU
		goto aV
	}
	jV = *(*int32)(unsafe.Add(a, uint32(u)))
	if jV <= 1073741823 {
		goto d5
	}
	bH = b + 112
	goto j
dY:
	jT = 104833
	goto dZ
d5:
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jW
	jX = b + 112
	if jW == 0 {
		j0 = u
		j1 = jX
		goto bk
	}
	bH = jX
	goto j
dQ:
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < j3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = j3 + 1
d6:
	j4 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < j4 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = j4 + 1
d7:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	eW = 3
	eX = b + 80
	j5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < j5 {
		cB = eX
		cC = eW
		goto R
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = j6
	if j6 != 0 {
		cB = eX
		cC = eW
		goto R
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	cB = eX
	cC = eW
	goto R
dS:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	tI = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[380])))
	bJ = Fn11823(m, tH, tI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	if bJ == e0 {
		goto bn
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tK = m.G21
	if tJ == tK {
		goto d8
	}
	cD = b + 84
	bL = e0
	cE = -2147483648
S:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	tL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tM = Fn11635(m, tL, cD, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tM
	Fn11604(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ki
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kj = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kj {
		goto bo
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = kk
	if kk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bo:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if km == kl {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = km
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kn {
		goto bp
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = ko
	if ko != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bp:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kp
	cF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, cF, b+108, b+104, b+100)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kq {
		kr = aP
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = kq + 1
	tN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kr = tN
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kr
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[391])))
	e7 = 0
	tQ = m.Env.PyObject_VectorcallMethod(m, tP, b+80, int32(-2147483646), e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, tR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e7
	cG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cG == e7 {
		goto ea
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ks {
		goto bq
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kt
	if kt != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bq:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	tS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11604(m, tS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	tT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11604(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	tU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11604(m, tU)
	a = m.M
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[382])))
	bN = Fn11677(m, v, tW, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	ku = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ku {
		goto br
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kv
	if kv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
br:
	if bN != 0 {
		goto eb
	}
	kw = 0
	kF = kw
	kG = kw
	kH = bM
ec:
	kI = 0
	ae = j
	af = d
	ag = kF
	ah = i
	ai = kG
	aj = j2
	ak = kH
	al = kI
	am = cA
	an = kI
	ao = aP
	ap = cz
	aq = h
	ar = e
	as = p
	at = c
	goto d
bn:
	fb = 0
	kM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kM {
		aV = fb
		goto e
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kN
	if kN != 0 {
		aV = fb
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aV = fb
	goto e
d8:
	e1 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ke {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ke + 1
ed:
	kf = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kf {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kf + 1
ee:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	e3 = 1
	e4 = b + 80
	kg = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kg {
		cD = e4
		bL = bK
		cE = e3
		goto S
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = kh
	if kh != 0 {
		cD = e4
		bL = bK
		cE = e3
		goto S
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	cD = e4
	bL = bK
	cE = e3
	goto S
eb:
	kJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kJ {
		goto bs
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kK
	if kK != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bs:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kL
	nv = kL
	goto aX
ea:
	aQ = 0
	Fn11604(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	tX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, tX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	tY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, tY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	Fn11604(m, aQ)
	a = m.M
	kx = m.G1
	Fn11626(m, kx+41154, 2407, kx+2932)
	a = m.M
	Fn11627(m, cF, b+116, b+124, b+120)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tZ
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t1
	aR = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	if aR == aQ {
		goto T
	}
	N = Fn11677(m, v, aR, 0)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ky {
		goto bt
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kz
	if kz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bt:
	kA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kA {
		goto bu
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kB
	if kB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bu:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kC
	if N == kC {
		goto T
	}
	t2 = m.G9
	if N == t2 {
		goto bv
	}
	t3 = m.G10
	if N == t3 {
		goto bv
	}
	t4 = m.G5
	if N != t4 {
		goto ef
	}
bv:
	t5 = m.G9
	e8 = base.B2i32(N == t5)
eg:
	kD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kD {
		goto bw
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kE
	if kE != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bw:
	if e8 < 0 {
		goto T
	}
	if e8 != 0 {
		goto dr
	}
	t7 = m.Env.PyThreadState_Get(m)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ua = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11667(m, t7, t8, t9, ua)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e9
T:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11628(m, cF, ub, uc, ud)
	a = m.M
	fa = 0
	kF = fa
	kG = fa
	kH = fa
	goto ec
ef:
	t6 = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	e8 = t6
	goto eg
dT:
	ug = m.Env.PyObject_GetAttr(m, c, kO)
	a = m.M
	aA = ug
	goto dU
dV:
	kP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kP {
		goto bx
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kQ
	if kQ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bx:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	uh = m.G5
	if aA == uh {
		a2 = O
		a3 = O
		a4 = O
		a5 = O
		a6 = O
		a7 = O
		a8 = O
		a9 = O
		goto i
	}
	ui = m.G9
	if h == ui {
		goto by
	}
	uj = m.G10
	if h == uj {
		goto by
	}
	uk = m.G5
	if h != uk {
		goto eh
	}
by:
	ul = m.G9
	kT = base.B2i32(h == ul)
	goto aY
eh:
	kR = 0
	kS = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if kR <= kS {
		kT = kS
		goto aY
	}
	k = kR
	l = 2410
	goto b
k:
	nC = c4
	nD = 0
	nE = c5
	goto cT
aZ:
	uZ = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[390])))
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if ll == 0 {
		goto ei
	}
	u1 = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, c, lk)
	a = m.M
	aC = u1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	fo = 0
	lm = 2415
	if aC == fo {
		c4 = fo
		c5 = lm
		goto k
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	u4 = m.G32
	u5 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[392])))
	if u3 != u4 {
		goto ek
	}
	u6 = Fn12005(m, aC, fp)
	a = m.M
	cN = u6
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cN
	if cN == 0 {
		c4 = fo
		c5 = lm
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ln = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ln {
		goto bA
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = lo
	if lo != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bA:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fr
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fr
	vd = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[390])))
	ve = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(ve)+72))
	if lq == fr {
		goto el
	}
	vf = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, c, lp)
	a = m.M
	o = vf
em:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	lr = 0
	if o != 0 {
		goto en
	}
	ls = 0
	aW = ls
	aX = lr
	aY = 2416
	aZ = ls
	a0 = P
	goto g
dm:
	uD = m.Env.PyObject_GetAttr(m, bP, kV)
	a = m.M
	aB = uD
	goto dn
dq:
	k6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k6 {
		goto bB
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k7
	if k7 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bB:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[383])))
	Z = Fn11624(m, uM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	fe = 2413
	if Z == bR {
		c4 = bR
		c5 = fe
		goto k
	}
	uN = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[393])))
	uO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if k9 == 0 {
		goto eo
	}
	uP = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, Z, k8)
	a = m.M
	ff = uP
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ff
	if ff == 0 {
		c4 = bR
		c5 = fe
		goto k
	}
	la = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < la {
		goto bC
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lb
	if lb != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uR = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	uS = m.G21
	if uR == uS {
		goto eq
	}
	cK = b + 84
	cL = -2147483647
U:
	uT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uT
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uX = Fn11635(m, uW, cK, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, uY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lg {
		goto bD
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lh
	if lh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
bD:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fn
	cM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cM == fn {
		nz = fe
		nA = fn
		goto aV
	}
	li = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < li {
		goto bE
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lj
	if lj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto aZ
eo:
	uQ = m.Env.PyObject_GetAttr(m, Z, k8)
	a = m.M
	ff = uQ
	goto ep
eq:
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lc {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = lc + 1
er:
	ld = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ld {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = ld + 1
es:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fi
	fk = 2
	fl = b + 80
	le = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < le {
		cK = fl
		cL = fk
		goto U
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = lf
	if lf != 0 {
		cK = fl
		cL = fk
		goto U
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	cK = fl
	cL = fk
	goto U
ei:
	u2 = m.Env.PyObject_GetAttr(m, c, lk)
	a = m.M
	aC = u2
	goto ej
ek:
	u7 = m.G5
	if fp == u7 {
		u8 = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		u9 = Fn12006(m, aC, u8)
		a = m.M
		cN = u9
		goto bz
	}
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	vc = m.Env.PyObject_VectorcallMethod(m, vb, b+80, int32(-2147483646), int32(0))
	a = m.M
	cN = vc
	goto bz
el:
	vg = m.Env.PyObject_GetAttr(m, c, lp)
	a = m.M
	o = vg
	goto em
en:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lt
	bS = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[396])))
	vi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[397])))
	vj = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[398])))
	vk = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[399])))
	fs = Fn11636(m, bS+861896, lt, vh, i, vi, vj, vk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fs
	if fs == 0 {
		aW = 0
		aX = lr
		aY = 2418
		aZ = o
		a0 = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = fs
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ft
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[376])))
	bT = Fn11624(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = 2429
	if bT == 0 {
		aW = ft
		aX = 0
		aY = bU
		aZ = o
		a0 = P
		goto g
	}
	vn = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	vo = m.G21
	if vn == vo {
		goto et
	}
	cO = b + 84
	cP = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	vp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vp
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vr
	vs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vt = Fn11635(m, vs, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = vt
	vu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, vu)
	a = m.M
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ly
	fz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lz = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lz {
		goto bF
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = lA
	if lA != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bF:
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if lC == lB {
		goto bG
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[379])))
	w = Fn11823(m, lC, vw)
	a = m.M
	if w == 0 {
		goto bG
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	vz = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[380])))
	Q = Fn11823(m, vy, vz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	if Q == cQ {
		goto bH
	}
	vA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vB = m.G21
	if vA == vB {
		goto eu
	}
	bV = Q
	lH = -2147483648
	lI = b + 84
ev:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lJ
	vC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vC
	vD = Fn11635(m, bV, lI, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = vD
	vE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, vE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lK {
		goto bI
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lL
	if lL != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bI:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lM
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cS == lM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lN {
		goto bJ
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = lO
	if lO != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, cT, b+100, b+104, b+108)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	vF = m.G32
	if lP == vF {
		goto ew
	}
	vG = m.G31
	if lP != vG {
		goto ex
	}
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	lQ = 0
	lR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lR {
		fE = lQ
		cV = lQ
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lR + 1
	lS = 0
	fE = lS
	cV = lS
bK:
	lW = 0
	bW = lW
	aS = lW
	aD = fE
ey:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cV != 0 {
		goto ez
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	vJ = m.G32
	lX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if vI != vJ {
		goto eA
	}
	if lX <= aD {
		goto l
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(vK+aD<<2)))
	lY = *(*int32)(unsafe.Add(a, uint32(fF)))
	if lY < 1073741824 {
		fH = fF
		l1 = lY
		goto bL
	}
	cW = fF
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	R = cW
	mb = aD + 1
eB:
	Fn11604(m, bW)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[401])))
	b0 = Fn11624(m, vU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	if b0 == bZ {
		goto W
	}
	vV = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[402])))
	vW = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	md = *(*int32)(unsafe.Add(a, uint32(vW)+72))
	if md == 0 {
		goto eC
	}
	vX = m.T0[md].(func(*base.Module, int32, int32) int32)(m, b0, mc)
	a = m.M
	S = vX
eD:
	if S == 0 {
		goto W
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	me = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < me {
		goto bN
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mf
	if mf != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	mg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mg {
		mh = S
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mg + 1
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mh = vZ
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mh
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[403])))
	mi = 0
	v2 = m.Env.PyObject_VectorcallMethod(m, v1, b+80, int32(-2147483646), mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v2
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, v3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mj {
		goto bO
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mk
	if mk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bO:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		goto W
	}
	Fn11604(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v4 = m.G9
	if C == v4 {
		goto bP
	}
	v5 = m.G10
	if C == v5 {
		goto bP
	}
	v6 = m.G5
	if C != v6 {
		goto eF
	}
bP:
	v7 = m.G9
	mn = base.B2i32(C == v7)
eG:
	if mn == 0 {
		goto eH
	}
	F = C
eI:
	mL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mL {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = mL + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	fR = 0
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[404])))
	mM = Fn11858(m, F, wr)
	a = m.M
	if mM < fR {
		goto X
	}
	if mM != 0 {
		goto bQ
	}
	ws = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[401])))
	b2 = Fn11624(m, wt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	if b2 == 0 {
		goto X
	}
	wu = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[405])))
	wv = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(wv)+72))
	if mO == 0 {
		goto eK
	}
	ww = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, b2, mN)
	a = m.M
	fS = ww
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fS
	if fS == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mP = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < mP {
		goto bR
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = mQ
	if mQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bR:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	wy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	wz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mR = Fn11801(m, wy, wz)
	a = m.M
	if mR < b3 {
		cY = b3
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mS = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < mS {
		goto bS
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = mT
	if mT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if mR != 0 {
		goto bQ
	}
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[401])))
	b4 = Fn11624(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	if b4 == 0 {
		cY = b3
		goto m
	}
	wC = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[406])))
	wD = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(wD)+72))
	if mV == 0 {
		goto eM
	}
	wE = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, b4, mU)
	a = m.M
	fV = wE
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fV
	if fV == 0 {
		cY = b3
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mW = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < mW {
		goto bT
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = mX
	if mX != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
bT:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fX
	wG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	wH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mY = Fn11801(m, wG, wH)
	a = m.M
	if mY < fX {
		cY = fX
		goto m
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < mZ {
		goto bU
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = m0
	if m0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < m1 {
		goto bV
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = m2
	if m2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if mY != 0 {
		goto bW
	}
	aT = F
Y:
	wL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = Fn12007(m, wL, cS, R, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	if b5 != 0 {
		goto eO
	}
	ac = R
	ad = aT
	aF = fR
	aG = 2436
	aH = 0
f:
	wM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, wM)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	Fn11604(m, aH)
	a = m.M
	Fn11604(m, aF)
	a = m.M
	Fn11604(m, aU)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	wO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	wP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11604(m, wP)
	a = m.M
	ne = m.G1
	Fn11626(m, ne+41154, aG, ne+2932)
	a = m.M
	Fn11627(m, cT, b+112, b+124, b+120)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f2
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wQ
	wR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wR
	f3 = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f3
	if f3 == aU {
		goto Z
	}
	T = Fn11677(m, w, f3, 0)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nf {
		goto bX
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ng
	if ng != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bX:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nh = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < nh {
		goto bY
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ni
	if ni != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bY:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nj
	if T == nj {
		goto Z
	}
	wS = m.G9
	if T == wS {
		goto bZ
	}
	wT = m.G10
	if T == wT {
		goto bZ
	}
	wU = m.G5
	if T != wU {
		goto eP
	}
bZ:
	wV = m.G9
	f5 = base.B2i32(T == wV)
eQ:
	nk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nk {
		goto b0
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nl
	if nl != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b0:
	if f5 < 0 {
		goto Z
	}
	if f5 != 0 {
		goto eR
	}
	wX = m.Env.PyThreadState_Get(m)
	a = m.M
	wY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11667(m, wX, f2, wY, wZ)
	a = m.M
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f6
Z:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11628(m, cT, w0, w1, w2)
	a = m.M
	nm = ac
	nn = ad
	no = aU
eS:
	np = 0
	ae = j
	af = d
	ag = nm
	ah = i
	ai = nn
	aj = bU
	ak = o
	al = P
	am = no
	an = np
	ao = cS
	ap = np
	aq = h
	ar = e
	as = p
	at = c
	goto d
et:
	fu = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < lu {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = lu + 1
eT:
	lv = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lv {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = lv + 1
eU:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	fx = 3
	fy = b + 80
	lw = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lw {
		cO = fy
		cP = fx
		goto V
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = lx
	if lx != 0 {
		cO = fy
		cP = fx
		goto V
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	cO = fy
	cP = fx
	goto V
bG:
	nu = 0
	nJ = nu
	nK = nu
	nL = bU
	nM = o
	nN = P
	nO = ly
	goto cV
b1:
	nt = 0
	a2 = nq
	a3 = nr
	a4 = o
	a5 = P
	a6 = ns
	a7 = nt
	a8 = cS
	a9 = nt
	goto i
eR:
	Fn11604(m, f2)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, w3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11604(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11628(m, cT, w5, w6, w7)
	a = m.M
	nq = ac
	nr = ad
	ns = c3
	goto b1
W:
	ac = R
	ad = aS
	aF = 0
	aG = 2431
	aH = bZ
	goto f
n:
	ac = R
	ad = C
	aF = c0
	aG = c1
	aH = c2
	goto f
o:
	c0 = 0
	c1 = fK
	c2 = cZ
	goto n
b2:
	ac = R
	ad = F
	aF = nc
	aG = 2434
	aH = nd
	goto f
X:
	nc = fR
	nd = 0
	goto b2
m:
	nc = 0
	nd = cY
	goto b2
bH:
	na = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < na {
		goto b3
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nb
	if nb != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aW = 0
	aX = cQ
	aY = bU
	aZ = o
	a0 = P
	goto g
eu:
	fA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lD {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = lD + 1
eV:
	lE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lE {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = lE + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	lF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lF {
		goto b4
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lG
	if lG != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b4:
	bV = cR
	lH = 1
	lI = b + 80
	goto ev
ex:
	fC = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fC
	lT = 0
	lU = 2430
	if fC == 0 {
		fD = 0
		ac = fD
		ad = fD
		aF = lT
		aG = lU
		aH = fD
		goto f
	}
	cU = 0
	vH = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(vH)+112))
	if lV == cU {
		ac = cU
		ad = cU
		aF = lT
		aG = lU
		aH = cU
		goto f
	}
	fE = -1
	cV = lV
	goto bK
l:
	l4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < l4 {
		goto b5
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = l5
	if l5 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b5:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	vO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11604(m, vO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	vP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11604(m, vP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11604(m, vQ)
	a = m.M
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[382])))
	bY = Fn11677(m, w, vS, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	l6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < l6 {
		goto b6
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = l7
	if l7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b6:
	if bY == 0 {
		nm = bW
		nn = aS
		no = bX
		goto eS
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < l8 {
		goto b7
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = l9
	if l9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b7:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ma
	nq = bW
	nr = aS
	ns = ma
	goto b1
ez:
	fI = m.T0[cV].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fI
	if fI != 0 {
		R = fI
		mb = aD
		goto eB
	}
	l2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l2 == 0 {
		goto l
	}
	vL = m.G23
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = Fn11666(m, l2, vM)
	a = m.M
	if vN != 0 {
		goto eX
	}
	l3 = 0
	ac = bW
	ad = aS
	aF = l3
	aG = 2430
	aH = l3
	goto f
bL:
	*(*int32)(unsafe.Add(a, uint32(fH))) = l1 + 1
	cW = fH
	goto bM
eA:
	if lX <= aD {
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa+aD<<2+16)))
	lZ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < lZ {
		cW = fG
		goto bM
	}
	fH = fG
	l1 = lZ
	goto bL
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
eC:
	vY = m.Env.PyObject_GetAttr(m, b0, mc)
	a = m.M
	S = vY
	goto eD
eF:
	ml = 0
	mm = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if ml <= mm {
		mn = mm
		goto eG
	}
	c0 = ml
	c1 = 2432
	c2 = 0
	goto n
eH:
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[401])))
	b1 = Fn11624(m, v9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	fK = 2433
	if b1 == 0 {
		cZ = bZ
		goto o
	}
	wa = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[402])))
	wb = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(wb)+72))
	if mp == 0 {
		goto eY
	}
	wc = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, b1, mo)
	a = m.M
	fL = wc
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fL
	if fL == 0 {
		cZ = bZ
		goto o
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mq = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mq {
		goto b8
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = mr
	if mr != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ms = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ms {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ms + 1
e0:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[401])))
	ab = Fn11624(m, wf)
	a = m.M
	if ab == 0 {
		cZ = aE
		goto o
	}
	wg = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[402])))
	wh = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(wh)+72))
	if mu == 0 {
		goto e1
	}
	wi = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, ab, mt)
	a = m.M
	D = wi
e2:
	if D == 0 {
		c0 = ab
		c1 = fK
		c2 = aE
		goto n
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mv {
		goto b9
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mw
	if mw != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b9:
	mx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mx {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = mx + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	my = m.Env.PyObject_VectorcallMethod(m, wl, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mz {
		fO = my
		goto e4
	}
	fN = mz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fN
	if fN != 0 {
		mB = fN
		goto e5
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mA {
		goto ca
	}
	mB = mA
e5:
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mC
	if mC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ca:
	wm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fO = wm
e4:
	if fO == 0 {
		cZ = aE
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[403])))
	wp = m.Env.PyObject_VectorcallMethod(m, wo, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = wp
	Fn11604(m, aE)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mD = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mD {
		goto cb
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = mE
	if mE != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mF = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mF {
		goto cc
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mG
	if mG != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cc:
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if mI != 0 {
		goto e6
	}
	c0 = mH
	c1 = fK
	c2 = 0
	goto n
eY:
	wd = m.Env.PyObject_GetAttr(m, b1, mo)
	a = m.M
	fL = wd
	goto eZ
e1:
	wj = m.Env.PyObject_GetAttr(m, ab, mt)
	a = m.M
	D = wj
	goto e2
e6:
	mJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mJ {
		goto cd
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mK
	if mK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	F = mI
	goto eI
bW:
	wI = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[404])))
	m5 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < m5 {
		cX = f1
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = m5 + 1
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[404])))
	cX = wK
e7:
	m6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < m6 {
		aT = cX
		goto Y
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = m7
	if m7 != 0 {
		aT = cX
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aT = cX
	goto Y
bQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m3 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < m3 {
		goto ce
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = m4
	if m4 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto bW
eK:
	wx = m.Env.PyObject_GetAttr(m, b2, mN)
	a = m.M
	fS = wx
	goto eL
eM:
	wF = m.Env.PyObject_GetAttr(m, b4, mU)
	a = m.M
	fV = wF
	goto eN
eO:
	m8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < m8 {
		goto cf
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = m9
	if m9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bW = R
	aS = aT
	aD = mb
	goto ey
b3:
	aW = 0
	aX = cQ
	aY = bU
	aZ = o
	a0 = P
	goto g
eP:
	wW = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	f5 = wW
	goto eQ
aE:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da
	n0 = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xn
	xo = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[387])))
	xp = Fn11635(m, xo, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = xp
	xq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11604(m, xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	db = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if db != 0 {
		goto e8
	}
	b7 = da
	b8 = 2397
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	xi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xi
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[387])))
	xl = Fn11635(m, xk, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11604(m, xm)
	a = m.M
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nU
	gb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nV = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nV {
		goto cg
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = nW
	if nW != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c9 == 0 {
		nX = 0
		n7 = nX
		n8 = nX
		n9 = ga
		oa = nU
		goto aC
	}
	nY = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nY {
		goto ch
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = nZ
	if nZ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto aE
e8:
	n1 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < n1 {
		goto ci
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = n2
	if n2 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ci:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = a1
	a3 = a1
	a4 = a1
	a5 = a1
	a6 = a1
	a7 = I
	a8 = V
	a9 = n
	goto i
}
