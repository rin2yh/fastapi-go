//go:build !arm64 && !amd64

package p7

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p6"
	"unsafe"
)

func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, JE, b, c, JF, JG, pO, JH, JI, JJ, bh, h2, pP, JK, JL, JM int32
	var pQ, JN, JO, JP, b9, JQ, JR, JS, JT, dY, pR, h3, pS, pT, h4, pU int32
	var JU, h5, JV, ca, pV, pW, JW, JX, JY, h6, h7, JZ, pX, pY, pZ, J0 int32
	var p0, p1, p2, p3, J1, J2, J3, p4, J4, h8, h9, ia, ib, p5, ic, id int32
	var ie, ig, dZ, J5, J6, J7, ih, d0, J8, J9, p6, p7, p8, p9, qa, qb int32
	var qc, Ka, Kb, Kc, Kd, ii, ij, ik, il, im, in, Ke, cb, io, Kf, Kg int32
	var qd, Kh, Ki, ip, iq, qe, Kj, ir, Kk, qf, qg, qh, qi, d1, Kl, Km int32
	var is, it, qj, qk, iu, iv, iw, ql, qm, d2, d3, qn, Kn, Ko, bD, d4 int32
	var qo, qp, ix, qq, qr, qs, qt, qu, qv, qw, iy, qx, qy, qz, qA, Kp int32
	var iz, Kq, cc, qB, d5, qC, qD, qE, Kr, Ks, Kt, iA, d6, Ku, qF, Kv int32
	var qG, Kw, Kx, iB, iC, qH, qI, iD, Ky, iE, qJ, Kz, KA, KB, iF, qK int32
	var iG, qL, KC, KD, iH, qM, iI, qN, KE, KF, qO, qP, qQ, KG, iJ, KH int32
	var cd, qR, qS, KI, KJ, KK, iK, d7, KL, qT, KM, qU, KN, KO, iL, iM int32
	var iN, qV, qW, iO, KP, KQ, iP, iQ, qX, qY, iR, iS, iT, qZ, q0, d8 int32
	var d9, KR, KS, KT, KU, ce, q1, KV, q2, KW, iU, ea, q3, q4, iV, q5 int32
	var q6, iW, q7, q8, iX, q9, ra, iY, rb, rc, rd, aW, KX, iZ, bi, KY int32
	var re, i0, rf, i1, rg, KZ, eb, ec, ed, rh, ri, K0, i2, K1, cf, rj int32
	var rk, K2, K3, K4, i3, ee, K5, rl, K6, rm, K7, K8, i4, rn, i5, ro int32
	var rp, i6, K9, La, i7, i8, rq, rr, i9, ja, jb, rs, rt, ef, eg, ru int32
	var Lb, Lc, rv, eh, rw, rx, jc, ry, rz, rA, jd, Ld, Le, cg, je, Lf int32
	var rB, Lg, rC, Lh, Li, jf, jg, rD, rE, jh, Lj, Lk, ji, jj, rF, rG int32
	var jk, jl, jm, rH, rI, ei, ej, rJ, Ll, Lm, rK, Ln, jn, rL, rM, rN int32
	var aX, Lo, aY, Lp, Lq, Lr, Ls, Lt, Lu, Lv, rO, jo, Lw, jp, Lx, Ly int32
	var ch, rP, Lz, LA, jq, jr, rQ, rR, js, jt, ju, rS, rT, ek, el, rU int32
	var LB, LC, LD, LE, jv, rV, rW, rX, rY, LF, jw, LG, LH, ci, jx, LI int32
	var rZ, LJ, r0, LK, LL, jy, jz, r1, r2, jA, LM, LN, jB, jC, r3, r4 int32
	var jD, jE, jF, r5, r6, em, en, LO, LP, LQ, LR, LS, jG, r7, r8, r9 int32
	var eo, sa, sb, jH, LT, LU, cj, jI, LV, sc, LW, sd, LX, LY, jJ, jK int32
	var se, sf, jL, LZ, L0, jM, jN, sg, sh, jO, jP, jQ, si, sj, ep, eq int32
	var Ma, Mb, Mc, Md, Me, jR, sk, sl, sm, er, sn, so, jS, jT, Mf, Mg int32
	var aZ, Mh, Mi, jU, ck, sp, sq, jV, jW, sr, ss, bj, es, et, st, Mj int32
	var Mk, Ml, su, sv, cl, sw, Mm, sx, Mn, Mo, Mp, sy, Mq, Mr, jX, sz int32
	var sA, sB, eu, sC, sD, ev, Ms, Mt, Mu, cm, Mv, Mw, Mx, My, sE, sF int32
	var jY, sG, Mz, jZ, j0, MA, MB, cn, sH, MC, MD, j1, co, sI, sJ, j2 int32
	var j3, j4, sK, sL, cp, ew, ex, sM, ME, MF, j5, sN, sO, sP, ey, sQ int32
	var MG, cq, sR, sS, MH, sT, MI, MJ, bE, sU, MK, ML, MM, aK, MN, MO int32
	var j6, ez, sV, sW, sX, sY, cr, sZ, s0, s1, MP, MQ, MR, s2, s3, s4 int32
	var s5, s6, j7, s7, s8, j8, MS, MT, j9, ka, eA, s9, q, kb, ta, tb int32
	var bF, MU, kc, bk, MV, tc, kd, td, ke, te, MW, r, s, t, cs, MX int32
	var MY, MZ, M0, tf, tg, th, bl, M1, M2, ti, M3, tj, M4, M5, M6, M7 int32
	var ag, kf, eB, tk, M8, M9, tl, tm, kg, tn, Na, to, kh, tp, tq, ct int32
	var eC, Nb, Nc, Nd, Ne, tr, ts, tt, Nf, Ng, Nh, ki, tu, kj, tv, tw int32
	var kk, cu, kl, tx, ty, km, tz, tA, tB, Ni, kn, ko, Nj, cv, tC, kp int32
	var tD, tE, kq, tF, Nk, tG, tH, Nl, Nm, Nn, No, Np, Nq, kr, tI, tJ int32
	var tK, tL, tM, tN, tO, tP, cw, cx, tQ, eD, Nr, tR, tS, eE, tT, tU int32
	var tV, Ns, tW, ks, Nt, tX, Nu, Nv, bm, tY, tZ, Nw, t0, t1, Nx, kt int32
	var Ny, eF, t2, t3, Nz, NA, NB, t4, t5, eG, t6, NC, t7, ND, NE, NF int32
	var t8, t9, eH, ua, ub, NG, cy, uc, ud, ue, uf, ug, NH, ku, NI, cz int32
	var uh, ui, NJ, NK, NL, uj, kv, bG, kw, uk, ul, eI, NM, um, NN, un int32
	var NO, NP, kx, eJ, ky, uo, up, uq, ur, NQ, kz, NR, eK, us, ut, NS int32
	var NT, NU, uu, uv, kA, NV, NW, NX, kB, uw, NY, NZ, ux, uy, uz, N0 int32
	var kC, uA, N1, N2, uB, N3, kD, uC, uD, N4, eL, uE, N5, kE, N6, eM int32
	var uF, uG, N7, N8, N9, uH, uI, uJ, Oa, kF, Ob, cA, uK, uL, Oc, Od int32
	var Oe, uM, kG, eN, Of, uN, Og, uO, Oh, Oi, kH, eO, kI, uP, uQ, uR int32
	var uS, Oj, kJ, Ok, cB, uT, uU, Ol, Om, On, uV, kK, eP, Oo, uW, Op int32
	var uX, Oq, Or, kL, kM, uY, uZ, kN, Os, Ot, kO, kP, u0, u1, kQ, kR int32
	var kS, u2, u3, eQ, eR, Ou, Ov, Ow, Ox, Oy, cC, u4, Oz, u5, OA, OB int32
	var eS, u6, u7, kT, u8, u9, kU, va, vb, kV, vc, vd, kW, ve, vf, vg int32
	var vh, vi, kX, vj, vk, vl, vm, kY, J, K, L, N, eT, vn, vo, cD int32
	var OC, kZ, a0, OD, vp, cE, vq, eU, vr, OE, vs, k0, vt, vu, vv, OF int32
	var k1, OG, eV, vw, vx, OH, OI, OJ, vy, vz, vA, OK, k2, OL, eW, vB int32
	var vC, OM, ON, OO, vD, vE, OP, vF, k3, OQ, vG, OR, OS, k4, k5, OT int32
	var OU, k6, k7, vH, vI, k8, k9, la, vJ, vK, eX, eY, OV, OW, OX, OY int32
	var OZ, eZ, vL, vM, lb, vN, vO, lc, vP, vQ, vR, ld, vS, vT, vU, le int32
	var vV, O0, lf, O1, e0, vW, vX, O2, O3, O4, vY, vZ, v0, O5, lg, O6 int32
	var e1, v1, v2, O7, O8, O9, v3, v4, v5, Pa, lh, Pb, cF, v6, v7, Pc int32
	var Pd, Pe, v8, bn, Pf, v9, li, Pg, wa, Ph, Pi, bo, wb, lj, Pj, Pk int32
	var lk, ll, wc, wd, lm, ln, lo, we, wf, e2, e3, Pl, Pm, Pn, e4, wg int32
	var wh, wi, wj, wk, wl, wm, lp, wn, wo, wp, Po, lq, Pp, Pq, lr, ls int32
	var wq, wr, lt, lu, lv, ws, wt, e5, e6, Pr, Ps, Pt, Pu, e7, wu, wv int32
	var lw, ww, wx, lx, wy, wz, wA, ly, wB, Pv, lz, Pw, cG, wC, wD, Px int32
	var Py, Pz, wE, lA, e8, PA, PB, lB, lC, wF, wG, lD, lE, lF, wH, wI int32
	var e9, fa, PC, PD, PE, PF, PG, fb, wJ, wK, lG, lH, wL, wM, wN, lI int32
	var wO, PH, PI, aL, wP, PJ, PK, PL, cH, PM, PN, lJ, lK, wQ, wR, lL int32
	var lM, lN, wS, wT, fc, fd, wU, PO, PP, PQ, PR, lO, wV, wW, wX, fe int32
	var wY, wZ, lP, w0, w1, ff, w2, PS, w3, w4, PT, PU, lQ, PV, PW, w5 int32
	var w6, lR, w7, w8, PX, PY, PZ, P0, P1, lS, cI, bH, cJ, cK, cL, bI int32
	var w9, xa, xb, xc, fg, xd, xe, xf, fh, xg, xh, xi, P2, xj, P3, xk int32
	var P4, fi, fj, fk, fl, bJ, P5, aA, P6, P7, P8, P9, Qa, xl, Qb, Qc int32
	var Qd, lT, aB, xm, xn, lU, xo, xp, xq, Qe, Qf, Qg, Qh, Qi, lV, xr int32
	var xs, xt, Qj, Qk, Ql, Qm, lW, Qn, Qo, Qp, Qq, Qr, xu, Qs, Qt, Qu int32
	var Qv, bp, lX, xv, xw, xx, xy, xz, xA, xB, xC, Qw, lY, Qx, Qy, Qz int32
	var QA, QB, F, G, H, I, xD, xE, QC, QD, QE, fm, QF, QG, xF, fn int32
	var QH, QI, xG, lZ, xH, xI, QJ, QK, QL, QM, xJ, cM, QN, QO, QP, l3 int32
	var xK, QQ, l4, QR, cN, xL, xM, QS, QT, QU, xN, l5, fo, QV, xO, QW int32
	var xP, QX, QY, l6, l7, l8, xQ, xR, l9, xS, QZ, Q0, cO, Q1, Q2, Q3 int32
	var Q4, cP, Q5, Q6, xT, xU, Q7, Q8, Q9, Ra, Rb, fp, ma, xV, xW, xX int32
	var Rc, Rd, Re, Rf, Rg, xY, Rh, Ri, xZ, mb, x0, x1, Rj, mc, x2, Rk int32
	var md, Rl, cQ, x3, x4, Rm, Rn, Ro, x5, me, fq, Rp, x6, Rq, x7, Rr int32
	var Rs, mf, x8, mg, x9, ya, yb, yc, Rt, mh, Ru, cR, yd, ye, Rv, Rw int32
	var Rx, yf, mi, fr, Ry, yg, Rz, yh, RA, RB, mj, mk, yi, yj, yk, ml int32
	var RC, mm, yl, RD, RE, RF, fs, ym, RG, mn, yn, RH, RI, yo, yp, yq int32
	var yr, RJ, mo, RK, cS, ys, yt, RL, RM, RN, mp, ft, RO, yu, RP, yv int32
	var RQ, RR, bq, mq, yw, yx, mr, RS, RT, ms, mt, yy, yz, mu, mv, mw int32
	var yA, yB, fu, fv, RU, RV, RW, cT, yC, RX, yD, RY, RZ, fw, yE, yF int32
	var mx, yG, yH, yI, yJ, my, yK, yL, mz, yM, yN, yO, mA, yP, R0, mB int32
	var yQ, yR, mC, yS, yT, yU, mD, yV, yW, R1, mE, cU, mF, mG, mH, yX int32
	var yY, yZ, fx, y0, y1, y2, fy, y3, y4, fz, y5, R2, y6, R3, R4, R5 int32
	var y7, y8, fA, y9, za, R6, cV, zb, R7, R8, R9, fB, zc, zd, ze, zf int32
	var zg, Sa, Sb, zh, mI, zi, zj, mJ, Sc, Sd, mK, mL, zk, zl, mM, mN int32
	var mO, zm, zn, fC, fD, Se, Sf, Sg, Sh, Si, mP, zo, zp, zq, mQ, zr int32
	var zs, zt, zu, fE, mR, zv, zw, v, w, x, y, z, A, fF, zx, zy int32
	var Z, aa, ab, ac, ad, ae, zz, fG, zA, zB, zC, zD, zE, fH, zF, zG int32
	var zH, fI, zI, zJ, zK, fJ, zL, zM, zN, fK, zO, zP, zQ, fL, zR, zS int32
	var fM, cW, mS, zT, fN, zU, zV, Sj, mT, Sk, fO, zW, zX, Sl, Sm, Sn int32
	var zY, zZ, z0, So, mU, Sp, cX, z1, z2, Sq, Sr, Ss, z3, aM, St, Su int32
	var mV, mW, z4, z5, z6, z7, cY, z8, z9, Aa, Sv, Sw, fP, Ab, Ac, Ad int32
	var Ae, ah, mX, aC, W, Sx, Sy, Sz, cZ, mY, mZ, Af, Ag, m0, m1, Ah int32
	var m2, SA, m3, Ai, SB, Aj, m4, Ak, m5, m6, Al, Am, m7, An, SC, ai int32
	var fQ, SD, SE, c0, Ao, Ap, m8, Aq, Ar, As, bK, fR, fS, SF, SG, fT int32
	var At, Au, Av, Aw, Ax, Ay, m9, Az, AA, bL, fU, fV, SH, SI, fW, AB int32
	var AC, AD, AE, fX, fY, fZ, f0, AF, AG, AH, SJ, a1, aD, SK, AI, SL int32
	var SM, SN, SO, SP, AJ, na, AK, nb, nc, AL, AM, nd, AN, SQ, c1, AO int32
	var SR, ne, AP, nf, AQ, SS, AR, c2, AS, AT, ST, SU, SV, f1, AU, AV int32
	var ng, nh, SW, SX, a2, SY, SZ, f2, ni, AW, AX, AY, AZ, nj, c3, A0 int32
	var A1, S0, S1, S2, A2, A3, A4, A5, S3, nk, A6, A7, f3, c4, br, S4 int32
	var S5, S6, nl, A8, A9, f4, S7, S8, S9, Ta, Tb, Tc, c5, c6, c7, c8 int32
	var c9, Ba, Bb, Bc, Bd, aq, aE, Be, f5, Td, f6, f7, Bf, Bg, Bh, Bi int32
	var da, Bj, Bk, f8, f9, ga, gb, Bl, Te, nm, Tf, gc, Bm, Bn, Tg, Th int32
	var Ti, Bo, Bp, Tj, Bq, nn, Tk, Br, Tl, Tm, no, Bs, np, Tn, To, bM int32
	var nq, Bt, Bu, nr, ns, nt, Bv, Bw, a3, gd, ge, Tp, Tq, Tr, Ts, Bx int32
	var By, nu, Bz, BA, nv, BB, BC, BD, nw, BE, BF, BG, BH, gf, Tt, Tu int32
	var BI, BJ, nx, Tv, Tw, BK, Tx, Ty, bN, Tz, BL, ny, TA, BM, TB, TC int32
	var nz, nA, TD, TE, bO, nB, BN, BO, nC, nD, nE, BP, BQ, db, gg, gh int32
	var TF, TG, TH, BR, BS, nF, BT, BU, BV, nG, BW, BX, TI, nH, TJ, TK int32
	var nI, nJ, BY, BZ, nK, nL, nM, B0, B1, gi, gj, TL, TM, TN, TO, TP int32
	var nN, B2, B3, nO, B4, B5, nP, B6, gk, TQ, TR, dc, B7, TS, TT, nQ int32
	var nR, B8, B9, nS, nT, nU, Ca, Cb, gl, gm, nV, TU, TV, TW, TX, nW int32
	var Cc, Cd, Ce, Cf, nX, nY, dd, TY, TZ, T1, T2, Cg, Ch, Ci, gn, T3 int32
	var nZ, de, Cj, n0, Ck, Cl, n1, T4, T5, Cm, n2, Cn, Co, n3, T6, T7 int32
	var n4, Cp, T8, Cq, n5, Cr, Cs, n6, Ct, Cu, gp, Cv, T9, Cw, bs, Ua int32
	var Ub, Uc, Ud, a4, aN, Cx, Ue, Uf, Cy, Cz, n7, CA, Ug, CB, n8, CC int32
	var CD, df, Uh, Ui, Uj, Uk, n9, CE, CF, Ul, Um, Un, oa, CG, ob, CH int32
	var oc, CI, CJ, od, CK, CL, oe, CM, Uo, of, og, Up, CN, CO, oh, CP int32
	var CQ, oi, Uq, CR, CS, Ur, Us, Ut, CT, Uu, Uv, Uw, oj, CU, CV, CW int32
	var CX, CY, CZ, C0, dg, C1, Ux, Uy, ok, Uz, C2, C3, gq, C4, UA, C5 int32
	var gr, UB, UC, UD, UE, gs, C6, C7, gt, C8, UF, C9, UG, ol, UH, UI int32
	var UJ, UK, gu, Da, Db, Dc, UL, UM, UN, dh, UO, UP, di, dj, UQ, UR int32
	var om, on, Dd, De, oo, op, oq, Df, Dg, gv, gw, US, UT, UU, dk, Dh int32
	var UV, Di, UW, UX, UY, or, Dj, Dk, os, Dl, Dm, Dn, Do, UZ, U0, bt int32
	var Dp, U1, U2, U3, dl, U4, U5, ot, ou, Dq, Dr, ov, ow, ox, Ds, Dt int32
	var gx, gy, Du, U6, U7, U8, U9, oy, Dv, Dw, Dx, gz, Dy, Dz, oz, oA int32
	var DA, DB, oB, DC, gA, a5, a6, a7, a8, dm, gB, oC, dn, Va, Vb, gC int32
	var DD, gD, DE, DF, gE, DG, Vc, DH, oD, Vd, Ve, DI, gF, DJ, DK, Vf int32
	var oE, DL, DM, oF, DN, DO, oG, DP, DQ, Vg, Vh, Vi, Vj, gG, DR, DS int32
	var DT, DU, do, Vk, Vl, Vm, Vn, Vo, dp, oH, DV, DW, DX, gH, gI, gJ int32
	var gK, Vp, aF, Vq, Vr, Vs, Vt, Vu, DY, DZ, Vv, Vw, Vx, oI, gL, aG int32
	var D0, D1, oJ, D2, D3, D4, Vy, Vz, VA, VB, VC, oK, D5, D6, D7, VD int32
	var VE, VF, VG, oL, VH, VI, VJ, D8, D9, Ea, Eb, Ec, VK, oM, VL, VM int32
	var VN, VO, VP, aj, ak, al, am, Ed, Ee, VQ, oN, VR, gM, Ef, Eg, VS int32
	var VT, VU, Eh, Ei, dq, VV, VW, VX, VY, Ej, Ek, El, VZ, V0, gN, Em int32
	var oO, V1, V2, oP, oQ, En, Eo, oR, oS, oT, Ep, Eq, gO, gP, V3, V4 int32
	var V5, bu, Er, V6, V7, gQ, Es, Et, oU, Eu, Ev, Ew, Ex, oV, Ey, Ez int32
	var EA, oW, V8, EB, EC, bv, V9, ED, EE, oX, bP, Wa, EF, EG, EH, bw int32
	var EI, EJ, EK, gR, Wb, oY, EL, Wc, oZ, dr, EM, EN, o0, o1, o2, EO int32
	var EP, a9, gS, gT, EQ, Wd, We, ER, ES, o3, ET, EU, EV, gU, EW, EX int32
	var o4, EY, EZ, o5, Wf, Wg, E0, Wh, Wi, ds, Wj, Wk, o6, E1, o7, E2 int32
	var E3, Wl, Wm, Wn, Wo, Wp, Wq, Wr, Ws, P, X, e, R, an, bQ, S int32
	var T, U, bR, dt, Wt, Wu, o8, o9, E4, E5, pa, pb, pc, E6, E7, gV int32
	var gW, Wv, Ww, Wx, Wy, gX, E8, E9, Fa, Fb, pd, Fc, Fd, Fe, pe, Ff int32
	var Fg, Fh, pf, pg, Wz, WA, Fi, Fj, Fk, WB, ph, WC, du, Fl, Fm, WD int32
	var WE, WF, pi, WG, WH, Fn, Fo, WI, WJ, Fp, gY, WK, WL, pj, pk, Fq int32
	var Fr, pl, pm, pn, Fs, Ft, gZ, g0, Fu, WM, WN, WO, g1, Fv, Fw, po int32
	var Fx, Fy, Fz, g2, WP, pp, pq, FA, WQ, WR, ba, FB, WS, bx, WT, WU int32
	var FC, g3, FD, WV, WW, WX, WY, FE, g4, FF, FG, pr, FH, FI, FJ, g5 int32
	var WZ, g6, g7, FK, FL, FM, FN, FO, FP, FQ, W0, FR, W1, FS, W2, W3 int32
	var W4, FT, W5, W6, W7, W8, by, ps, FU, FV, pt, FW, FX, W9, FY, FZ int32
	var g8, F0, F1, F2, F3, F4, F5, F6, pu, F7, Xa, F8, Xb, F9, Xc, Xd int32
	var Xe, Ga, Xf, Xg, Xh, Xi, bz, Gb, Gc, Gd, Ge, Gf, Gg, Xj, g9, Gh int32
	var Gi, dv, dw, bS, dx, Gj, Gk, ha, dy, hb, dz, o, aH, dA, dB, dC int32
	var dD, bb, bA, bT, hc, Gl, Gm, Gn, hd, Go, Gp, Gq, Gr, Gs, he, Gt int32
	var Gu, Gv, hf, Gw, Gx, Gy, hg, Gz, GA, GB, hh, GC, GD, GE, hi, GF int32
	var GG, hj, GH, aO, Xk, GI, GJ, pv, GK, dE, GL, pw, GM, bU, bV, px int32
	var Xl, Xm, GN, GO, Xn, Xo, dF, hk, Xp, Xq, py, pz, GP, GQ, pA, pB int32
	var pC, GR, GS, hl, hm, GT, Xr, Xs, Xt, Xu, pD, GU, GV, GW, Xv, pE int32
	var pF, GX, Xw, Xx, hn, GY, Xy, Xz, XA, pG, GZ, G2, G3, ho, G6, G7 int32
	var G8, Ha, Hb, Hc, bW, hp, hq, XB, XC, hr, Hd, He, Hf, Hg, Hh, Hi int32
	var Hj, dG, XD, Hk, XE, XF, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu int32
	var Hv, Hw, ar, Y, u, as, at, au, av, aw, bB, hs, Hx, Hy, Hz, ht int32
	var HA, HB, HC, hu, HD, HE, HF, hv, HG, HH, HI, hw, HJ, HK, HL, hx int32
	var HM, HN, HO, hy, HP, HQ, HR, HS, XG, XH, XI, bX, bY, XJ, HT, XK int32
	var XL, XM, HU, XN, XO, XP, XQ, ax, HV, HW, HX, HY, XR, XS, XT, XU int32
	var XV, pH, HZ, H0, XW, XX, XY, XZ, pI, H1, hz, X0, hA, hB, H2, H3 int32
	var H4, H5, dH, hC, H6, H7, X1, pJ, X2, X3, X4, X5, X6, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, bZ, b0, aP, g, i, n, d, f, j, h int32
	var k, l, p, hD, H8, H9, Ia, hE, Ib, Ic, Id, Ie, If, hF, Ig, Ih int32
	var Ii, hG, Ij, Ik, Il, hH, Im, In, Io, hI, Ip, Iq, Ir, hJ, Is, It int32
	var Iu, Iv, X7, X8, X9, b1, Ya, Iw, Yb, Yc, Yd, Ix, Ye, Yf, Yg, Yh int32
	var pK, Iy, Iz, IA, IB, dR, IC, ID, IE, Yi, IF, Yj, IG, Yk, Yl, bc int32
	var aQ, aI, O, b2, dS, b3, bd, be, Ym, Yn, Yo, Yp, Yq, pL, IH, II int32
	var IJ, Yr, Ys, Yt, Yu, pM, aR, aJ, aS, b4, aT, aU, IK, hK, IL, IM int32
	var IN, IO, hL, IP, IQ, hM, IR, IS, IT, hN, IU, IV, IW, hO, IX, IY int32
	var IZ, I0, hP, I1, I2, I3, I4, I5, I6, ao, b5, ay, dT, az, Yv, I7 int32
	var Yw, I8, Yx, Yy, Yz, I9, YA, YB, YC, YD, bC, Ja, Jb, Jc, Jd, Je int32
	var Jf, YE, hQ, Jg, Jh, dU, dV, b6, Ji, Jj, dW, b7, Jk, Jl, YF, af int32
	var C, D, B, E, hR, Jm, Jn, aV, bf, V, bg, hS, Jo, Jp, hT, Jq int32
	var Jr, hU, Js, Jt, hV, Ju, Jv, hW, Jw, Jx, hX, Jy, Jz, YG, JA, b8 int32
	var dX, ap, YH, JB, JC int32
	var hY, JD, hZ, pN, h0, h1 int64
	_, _, _, _, _, _, _, _, _, _, _ = Ne, Nh, Nn, QE, QL, SG, SI, Uk, Un, Ut, XC
	Q = 0
	JE = m.G0
	b = JE - 240
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	JF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch JF {
	case 0:
		goto fS
	case 1:
		goto fT
	case 2:
		goto fU
	case 3:
		goto fV
	case 4:
		goto fW
	case 5:
		goto fX
	case 6:
		goto fY
	case 7:
		goto fZ
	case 8:
		goto f0
	case 9:
		goto f1
	case 10:
		goto f2
	default:
		JB = b
		JC = Q
	}
f3:
	m.G0 = JB + 240
	return JC
e:
	YH = *(*int32)(unsafe.Add(a, uint32(ap)+236))
	JB = ap
	JC = YH
	goto f3
o:
	*(*int32)(unsafe.Add(a, uint32(b8)+56)) = -1
	Fn8363(m, b8)
	a = m.M
	ap = dX
	goto e
i:
	hS = *(*int32)(unsafe.Add(a, uint32(V)+228))
	if hS == 0 {
		goto J
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < Jo {
		goto J
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = Jp
	if Jp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
J:
	hT = *(*int32)(unsafe.Add(a, uint32(V)+224))
	if hT == 0 {
		goto K
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Jq {
		goto K
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = Jr
	if Jr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
K:
	hU = *(*int32)(unsafe.Add(a, uint32(V)+220))
	if hU == 0 {
		goto L
	}
	Js = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Js {
		goto L
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = Jt
	if Jt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
L:
	hV = *(*int32)(unsafe.Add(a, uint32(V)+216))
	if hV == 0 {
		goto M
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Ju {
		goto M
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Jv
	if Jv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
M:
	hW = *(*int32)(unsafe.Add(a, uint32(V)+212))
	if hW == 0 {
		goto N
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Jw {
		goto N
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Jx
	if Jx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
N:
	hX = *(*int32)(unsafe.Add(a, uint32(V)+208))
	if hX == 0 {
		goto O
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Jy {
		goto O
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Jz
	if Jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
O:
	YG = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	if YG == 0 {
		b8 = aV
		dX = V
		goto o
	}
	JA = m.G1
	Fn8476(m)
	a = m.M
	Fn8352(m, JA+92153, bg, JA+1148)
	a = m.M
	b8 = aV
	dX = V
	goto o
c:
	hR = *(*int32)(unsafe.Add(a, uint32(B)+232))
	if hR == 0 {
		aV = C
		bf = D
		V = B
		bg = E
		goto i
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Jm {
		aV = C
		bf = D
		V = B
		bg = E
		goto i
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Jn
	if Jn != 0 {
		aV = C
		bf = D
		V = B
		bg = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	aV = C
	bf = D
	V = B
	bg = E
	goto i
d:
	Fn8459(m, l1, ed, eb, ec)
	a = m.M
	C = l0
	D = l1
	B = b
	E = af
	goto c
u:
	Jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7)+236)) = Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)))
	if 1073741823 < Jl {
		b8 = dW
		dX = b7
		goto o
	}
	YF = m.G5
	*(*int32)(unsafe.Add(a, uint32(YF))) = Jl + 1
	b8 = dW
	dX = b7
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(b6)+208)) = 0
	Ji = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Ji {
		dW = dU
		b7 = b6
		goto u
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Jj
	if Jj != 0 {
		dW = dU
		b7 = b6
		goto u
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	dW = dU
	b7 = b6
	goto u
p:
	if az == 0 {
		dW = ao
		b7 = ay
		goto u
	}
	Yv = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[0])))
	Yw = *(*int32)(unsafe.Add(a, uint32(az)+4))
	I8 = *(*int32)(unsafe.Add(a, uint32(Yw)+64))
	if I8 != 0 {
		goto f4
	}
	Yx = m.Env.PyObject_Call(m, az, I7, int32(0))
	a = m.M
	bC = Yx
cd:
	Ja = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ja {
		goto ce
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Jb
	if Jb != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ce:
	Jc = 117
	if bC == 0 {
		C = ao
		D = b5
		B = ay
		E = Jc
		goto c
	}
	Jd = Fn8456(m, ao, bC, ay+236)
	a = m.M
	Je = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Je {
		goto cf
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Jf
	if Jf != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cf:
	if Jd == 1 {
		goto f5
	}
	if Jd != 0 {
		C = ao
		D = b5
		B = ay
		E = Jc
		goto c
	}
	YE = *(*int32)(unsafe.Add(a, uint32(ay)+236))
	dU = ao
	dV = YE
	b6 = ay
	goto P
f6:
	hM = *(*int32)(unsafe.Add(a, uint32(O)+232))
	if hM == 0 {
		goto Q
	}
	IR = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < IR {
		goto Q
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = IS
	if IS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
Q:
	IT = 0
	*(*int32)(unsafe.Add(a, uint32(O)+232)) = IT
	hN = *(*int32)(unsafe.Add(a, uint32(O)+224))
	if hN == IT {
		goto R
	}
	IU = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < IU {
		goto R
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = IV
	if IV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
R:
	IW = 0
	*(*int32)(unsafe.Add(a, uint32(O)+224)) = IW
	hO = *(*int32)(unsafe.Add(a, uint32(O)+208))
	if hO == IW {
		goto S
	}
	IX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < IX {
		goto S
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = IY
	if IY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
S:
	IZ = 0
	*(*int32)(unsafe.Add(a, uint32(O)+208)) = IZ
	I0 = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	hP = *(*int32)(unsafe.Add(a, uint32(I0)))
	*(*int32)(unsafe.Add(a, uint32(I0))) = dS
	if hP == IZ {
		goto T
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < I1 {
		goto T
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = I2
	if I2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
T:
	if bd == 0 {
		goto U
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < I3 {
		goto U
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = I4
	if I4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
U:
	if be == 0 {
		ao = bc
		b5 = aQ
		ay = O
		dT = b2
		az = b3
		goto p
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < I5 {
		ao = bc
		b5 = aQ
		ay = O
		dT = b2
		az = b3
		goto p
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = I6
	if I6 != 0 {
		ao = bc
		b5 = aQ
		ay = O
		dT = b2
		az = b3
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ao = bc
	b5 = aQ
	ay = O
	dT = b2
	az = b3
	goto p
l:
	IK = *(*int32)(unsafe.Add(a, uint32(aJ)+92))
	hK = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IK))) = b4
	if hK == 0 {
		goto V
	}
	IL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < IL {
		goto V
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = IM
	if IM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
V:
	if aT == 0 {
		goto W
	}
	IN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < IN {
		goto W
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = IO
	if IO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
W:
	hL = 117
	if aU == 0 {
		C = aR
		D = aJ
		B = aS
		E = hL
		goto c
	}
	IP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < IP {
		C = aR
		D = aJ
		B = aS
		E = hL
		goto c
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = IQ
	if IQ != 0 {
		C = aR
		D = aJ
		B = aS
		E = hL
		goto c
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	C = aR
	D = aJ
	B = aS
	E = hL
	goto c
X:
	Ym = m.G31
	if aI == Ym {
		goto cg
	}
	Yn = m.G30
	if aI == Yn {
		goto cg
	}
	Yo = m.G5
	if aI != Yo {
		goto f7
	}
cg:
	Yp = m.G31
	pL = base.B2i32(aI == Yp)
f8:
	IH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < IH {
		goto ch
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = II
	if II != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ch:
	IJ = 0
	*(*int32)(unsafe.Add(a, uint32(O)+196)) = IJ
	if pL < IJ {
		aR = bc
		aJ = aQ
		aS = O
		b4 = dS
		aT = bd
		aU = be
		goto l
	}
	if pL != 0 {
		goto f6
	}
	Yr = m.Env.PyThreadState_Get(m)
	a = m.M
	Ys = *(*int32)(unsafe.Add(a, uint32(O)+232))
	Yt = *(*int32)(unsafe.Add(a, uint32(O)+224))
	Yu = *(*int32)(unsafe.Add(a, uint32(O)+208))
	Fn8380(m, Yr, Ys, Yt, Yu)
	a = m.M
	pM = 0
	*(*int32)(unsafe.Add(a, uint32(O)+224)) = pM
	*(*int32)(unsafe.Add(a, uint32(O)+232)) = pM
	*(*int32)(unsafe.Add(a, uint32(O)+208)) = pM
	aR = bc
	aJ = aQ
	aS = O
	b4 = dS
	aT = bd
	aU = be
	goto l
a:
	hD = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if hD == 0 {
		goto Y
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < H8 {
		goto Y
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = H9
	if H9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
Y:
	Ia = 0
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = Ia
	hE = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if hE == Ia {
		goto Z
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Ib {
		goto Z
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Ic
	if Ic != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
Z:
	Id = 0
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = Id
	if n == Id {
		goto aa
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Ie {
		goto aa
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = If
	if If != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if hF == 0 {
		goto ab
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Ig {
		goto ab
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Ih
	if Ih != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ab:
	Ii = 0
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = Ii
	hG = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if hG == Ii {
		goto ac
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Ij {
		goto ac
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Ik
	if Ik != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ac:
	Il = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = Il
	hH = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if hH == Il {
		goto ad
	}
	Im = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Im {
		goto ad
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = In
	if In != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ad:
	Io = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = Io
	hI = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if hI == Io {
		goto ae
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Ip {
		goto ae
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Iq
	if Iq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
ae:
	Ir = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = Ir
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if hJ == Ir {
		goto af
	}
	Is = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Is {
		goto af
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = It
	if It != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
af:
	Iu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Iu
	Iv = m.G1
	Fn8352(m, Iv+92054, p, Iv+1148)
	a = m.M
	Fn8458(m, i, d+232, d+224, d+208)
	a = m.M
	X7 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = X7
	X8 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = X8
	X9 = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = X9
	b1 = m.Env.PyTuple_FromArray(m, d+144, int32(3))
	a = m.M
	if b1 == Iu {
		aR = g
		aJ = i
		aS = d
		b4 = j
		aT = k
		aU = l
		goto l
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Iw = *(*int32)(unsafe.Add(a, uint32(Ya)+64))
	if Iw != 0 {
		goto f9
	}
	Yb = m.Env.PyObject_Call(m, h, b1, int32(0))
	a = m.M
	pK = Yb
ci:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = pK
	Iy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Iy {
		goto cj
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Iz
	if Iz != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
cj:
	IA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < IA {
		goto ck
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = IB
	if IB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ck:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if dR == 0 {
		aR = g
		aJ = i
		aS = d
		b4 = j
		aT = k
		aU = l
		goto l
	}
	IC = Fn8456(m, g, dR, d+236)
	a = m.M
	ID = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ID {
		goto cl
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = IE
	if IE != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	if IC == 1 {
		goto ga
	}
	if IC != 0 {
		aR = g
		aJ = i
		aS = d
		b4 = j
		aT = k
		aU = l
		goto l
	}
	Yi = *(*int32)(unsafe.Add(a, uint32(d)+236))
	IF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = IF
	bc = g
	aQ = i
	aI = Yi
	O = d
	b2 = f
	dS = j
	b3 = IF
	bd = k
	be = l
	goto X
h:
	g = l0
	i = l1
	n = 0
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = aP
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bZ
	aP = b0
	goto h
cm:
	g = l0
	i = l1
	n = 0
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 124
	goto a
q:
	g = dI
	i = dJ
	n = dK
	d = dL
	f = dM
	j = dN
	h = dO
	k = dP
	l = dQ
	p = 183
	goto a
v:
	dI = l0
	dJ = l1
	dK = 0
	dL = b
	dM = c
	dN = aj
	dO = ak
	dP = al
	dQ = am
	goto q
j:
	hs = *(*int32)(unsafe.Add(a, uint32(u)+232))
	if hs == 0 {
		goto ag
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Hx {
		goto ag
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Hy
	if Hy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
ag:
	Hz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+232)) = Hz
	ht = *(*int32)(unsafe.Add(a, uint32(u)+208))
	if ht == Hz {
		goto ah
	}
	HA = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < HA {
		goto ah
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = HB
	if HB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
ah:
	HC = 0
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = HC
	hu = *(*int32)(unsafe.Add(a, uint32(u)+228))
	if hu == HC {
		goto ai
	}
	HD = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < HD {
		goto ai
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = HE
	if HE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
ai:
	HF = 0
	*(*int32)(unsafe.Add(a, uint32(u)+228)) = HF
	hv = *(*int32)(unsafe.Add(a, uint32(u)+224))
	if hv == HF {
		goto aj
	}
	HG = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < HG {
		goto aj
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = HH
	if HH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
aj:
	HI = 0
	*(*int32)(unsafe.Add(a, uint32(u)+224)) = HI
	hw = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if hw == HI {
		goto ak
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < HJ {
		goto ak
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = HK
	if HK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ak:
	HL = 0
	*(*int32)(unsafe.Add(a, uint32(u)+220)) = HL
	hx = *(*int32)(unsafe.Add(a, uint32(u)+216))
	if hx == HL {
		goto al
	}
	HM = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < HM {
		goto al
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = HN
	if HN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
al:
	HO = 0
	*(*int32)(unsafe.Add(a, uint32(u)+216)) = HO
	hy = *(*int32)(unsafe.Add(a, uint32(u)+212))
	if hy == HO {
		goto am
	}
	HP = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < HP {
		goto am
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = HQ
	if HQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
am:
	HR = 0
	*(*int32)(unsafe.Add(a, uint32(u)+212)) = HR
	HS = m.G1
	Fn8352(m, HS+92054, bB, HS+1148)
	a = m.M
	Fn8458(m, Y, u+208, u+224, u+232)
	a = m.M
	XG = *(*int32)(unsafe.Add(a, uint32(u)+208))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = XG
	XH = *(*int32)(unsafe.Add(a, uint32(u)+224))
	*(*int32)(unsafe.Add(a, uint32(u)+148)) = XH
	XI = *(*int32)(unsafe.Add(a, uint32(u)+232))
	*(*int32)(unsafe.Add(a, uint32(u)+152)) = XI
	bX = m.Env.PyTuple_FromArray(m, u+144, int32(3))
	a = m.M
	if bX == HR {
		goto an
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)+196))
	XJ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	HT = *(*int32)(unsafe.Add(a, uint32(XJ)+64))
	if HT != 0 {
		goto gb
	}
	XK = m.Env.PyObject_Call(m, bY, bX, int32(0))
	a = m.M
	ax = XK
cn:
	HV = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < HV {
		goto co
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = HW
	if HW != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = 0
	HX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < HX {
		goto cp
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = HY
	if HY != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cp:
	if ax == 0 {
		goto an
	}
	XR = m.G31
	if ax == XR {
		goto cq
	}
	XS = m.G30
	if ax == XS {
		goto cq
	}
	XT = m.G5
	if ax != XT {
		goto gc
	}
cq:
	XU = m.G31
	pH = base.B2i32(ax == XU)
gd:
	HZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < HZ {
		goto cr
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = H0
	if H0 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cr:
	if pH < 0 {
		goto an
	}
	if pH != 0 {
		goto ge
	}
	XW = m.Env.PyThreadState_Get(m)
	a = m.M
	XX = *(*int32)(unsafe.Add(a, uint32(u)+208))
	XY = *(*int32)(unsafe.Add(a, uint32(u)+224))
	XZ = *(*int32)(unsafe.Add(a, uint32(u)+232))
	Fn8380(m, XW, XX, XY, XZ)
	a = m.M
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(u)+224)) = pI
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = pI
	*(*int32)(unsafe.Add(a, uint32(u)+232)) = pI
an:
	H1 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	hz = *(*int32)(unsafe.Add(a, uint32(H1)))
	X0 = *(*int32)(unsafe.Add(a, uint32(u)+204))
	*(*int32)(unsafe.Add(a, uint32(H1))) = X0
	hA = *(*int32)(unsafe.Add(a, uint32(u)+172))
	hB = *(*int32)(unsafe.Add(a, uint32(u)+192))
	if hz == 0 {
		goto ao
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < H2 {
		goto ao
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = H3
	if H3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
ao:
	if hB == 0 {
		goto ap
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < H4 {
		goto ap
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = H5
	if H5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ap:
	dH = 0
	hC = 183
	if hA == dH {
		g = ar
		i = Y
		n = dH
		d = u
		f = as
		j = at
		h = au
		k = av
		l = aw
		p = hC
		goto a
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < H6 {
		g = ar
		i = Y
		n = dH
		d = u
		f = as
		j = at
		h = au
		k = av
		l = aw
		p = hC
		goto a
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = H7
	if H7 != 0 {
		g = ar
		i = Y
		n = dH
		d = u
		f = as
		j = at
		h = au
		k = av
		l = aw
		p = hC
		goto a
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	g = ar
	i = Y
	n = dH
	d = u
	f = as
	j = at
	h = au
	k = av
	l = aw
	p = hC
	goto a
cs:
	*(*int32)(unsafe.Add(a, uint32(Hp))) = 0
	ar = Hn
	Y = Ho
	u = Hq
	as = Hr
	at = Hs
	au = Ht
	av = Hu
	aw = Hv
	bB = Hw
	goto j
r:
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+200)) = bT
	hc = *(*int32)(unsafe.Add(a, uint32(o)+232))
	if hc == bT {
		goto aq
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Gl {
		goto aq
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = Gm
	if Gm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
aq:
	Gn = 0
	*(*int32)(unsafe.Add(a, uint32(o)+232)) = Gn
	hd = *(*int32)(unsafe.Add(a, uint32(o)+208))
	if hd == Gn {
		goto ar
	}
	Go = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Go {
		goto ar
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = Gp
	if Gp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ar:
	Gq = 0
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = Gq
	if bb == Gq {
		goto as
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Gr {
		goto as
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Gs
	if Gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
as:
	he = *(*int32)(unsafe.Add(a, uint32(o)+228))
	if he == 0 {
		goto at
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Gt {
		goto at
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Gu
	if Gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
at:
	Gv = 0
	*(*int32)(unsafe.Add(a, uint32(o)+228)) = Gv
	hf = *(*int32)(unsafe.Add(a, uint32(o)+224))
	if hf == Gv {
		goto au
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Gw {
		goto au
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Gx
	if Gx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
au:
	Gy = 0
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = Gy
	hg = *(*int32)(unsafe.Add(a, uint32(o)+220))
	if hg == Gy {
		goto av
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < Gz {
		goto av
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = GA
	if GA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
av:
	GB = 0
	*(*int32)(unsafe.Add(a, uint32(o)+220)) = GB
	hh = *(*int32)(unsafe.Add(a, uint32(o)+216))
	if hh == GB {
		goto aw
	}
	GC = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < GC {
		goto aw
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = GD
	if GD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aw:
	GE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+216)) = GE
	hi = *(*int32)(unsafe.Add(a, uint32(o)+212))
	if hi == GE {
		goto ax
	}
	GF = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < GF {
		goto ax
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = GG
	if GG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
ax:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(o)+212)) = hj
	GH = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(GH)))
	*(*int32)(unsafe.Add(a, uint32(GH))) = hj
	if aO == hj {
		goto gf
	}
	Xk = m.G5
	if aO != Xk {
		goto gg
	}
gf:
	if aO == 0 {
		goto ay
	}
	GI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < GI {
		goto ay
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = GJ
	if GJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	GM = 0
	bU = GM
	bV = GM
	px = hj
gh:
	Fn8458(m, bA, o+176, o+188, o+184)
	a = m.M
	Xl = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	Xm = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	GN = m.Env.PySequence_Contains(m, Xl, Xm)
	a = m.M
	if 0 <= GN {
		goto gi
	}
	dG = 187
w:
	Fn8459(m, bA, bV, px, bU)
	a = m.M
	XD = *(*int32)(unsafe.Add(a, uint32(o)+176))
	Fn8336(m, XD)
	a = m.M
	Hk = 0
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = Hk
	XE = *(*int32)(unsafe.Add(a, uint32(o)+188))
	Fn8336(m, XE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = Hk
	XF = *(*int32)(unsafe.Add(a, uint32(o)+184))
	Fn8336(m, XF)
	a = m.M
	Hl = dG
gj:
	Hm = 0
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = Hm
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = Hm
	Hn = dz
	Ho = bA
	Hp = o + 200
	Hq = o
	Hr = aH
	Hs = dA
	Ht = dB
	Hu = dC
	Hv = dD
	Hw = Hl
	goto cs
ct:
	dz = l0
	o = b
	aH = c
	dA = aj
	dB = ak
	dC = al
	dD = am
	bb = 0
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(dy)+236)) = hb
	b8 = ha
	dX = dy
	goto o
az:
	*(*int32)(unsafe.Add(a, uint32(bS)+208)) = 0
	Gj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Gj {
		ha = dv
		dy = bS
		hb = dx
		goto x
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Gk
	if Gk != 0 {
		ha = dv
		dy = bS
		hb = dx
		goto x
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	ha = dv
	dy = bS
	hb = dx
	goto x
cu:
	FJ = *(*int32)(unsafe.Add(a, uint32(X)+92))
	g5 = *(*int32)(unsafe.Add(a, uint32(FJ)))
	WZ = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(FJ))) = WZ
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if g5 == 0 {
		goto aA
	}
	FK = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < FK {
		goto aA
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = FL
	if FL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
aA:
	if g7 == 0 {
		goto aB
	}
	FM = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < FM {
		goto aB
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = FN
	if FN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
aB:
	if g6 == 0 {
		goto aC
	}
	FO = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < FO {
		goto aC
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = FP
	if FP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
aC:
	FQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = FQ
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = pf
	if bQ == FQ {
		FY = pf
		goto gk
	}
	W0 = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[0])))
	W1 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	FS = *(*int32)(unsafe.Add(a, uint32(W1)+64))
	if FS != 0 {
		goto gl
	}
	W2 = m.Env.PyObject_Call(m, bQ, FR, int32(0))
	a = m.M
	by = W2
cv:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = by
	ps = *(*int32)(unsafe.Add(a, uint32(e)+196))
	FU = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < FU {
		goto cw
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = FV
	if FV != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
cw:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = pt
	if by == pt {
		dI = P
		dJ = X
		dK = pt
		dL = e
		dM = R
		dN = an
		dO = S
		dP = T
		dQ = U
		goto q
	}
	FW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < FW {
		goto cx
	}
	FX = FW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = FX
	if FX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 0
	W9 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	FY = W9
gk:
	FZ = *(*int32)(unsafe.Add(a, uint32(X)+92))
	g8 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = an
	F0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = F0
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = FY
	if g8 == F0 {
		goto aD
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < F1 {
		goto aD
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = F2
	if F2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
aD:
	if T == 0 {
		goto aE
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < F3 {
		goto aE
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = F4
	if F4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	if U == 0 {
		goto aF
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < F5 {
		goto aF
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = F6
	if F6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aF:
	pu = *(*int32)(unsafe.Add(a, uint32(e)+236))
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = F7
	if S == F7 {
		ha = P
		dy = e
		hb = pu
		goto x
	}
	Xa = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[0])))
	Xb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	F9 = *(*int32)(unsafe.Add(a, uint32(Xb)+64))
	if F9 != 0 {
		goto gm
	}
	Xc = m.Env.PyObject_Call(m, S, F8, int32(0))
	a = m.M
	bz = Xc
cy:
	Gb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Gb {
		goto cz
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Gc
	if Gc != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cz:
	Gd = 117
	if bz == 0 {
		C = P
		D = X
		B = e
		E = Gd
		goto c
	}
	Ge = Fn8456(m, P, bz, e+236)
	a = m.M
	Gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Gf {
		goto cA
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Gg
	if Gg != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cA:
	if Ge == 1 {
		goto gn
	}
	if Ge != 0 {
		C = P
		D = X
		B = e
		E = Gd
		goto c
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(e)+236))
	dv = P
	dw = Xj
	bS = e
	dx = pu
	goto az
cB:
	WK = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	WL = m.G43
	if WK == WL {
		goto gp
	}
	gZ = e + 148
	g0 = -2147483648
aG:
	Fu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = Fu
	WM = *(*int32)(unsafe.Add(a, uint32(e)+232))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = WM
	WN = *(*int32)(unsafe.Add(a, uint32(e)+208))
	WO = Fn8349(m, WN, gZ, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = WO
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+232))
	if g1 == Fu {
		goto aH
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Fv {
		goto aH
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Fw
	if Fw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = 0
	po = *(*int32)(unsafe.Add(a, uint32(e)+208))
	Fx = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < Fx {
		goto cC
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = Fy
	if Fy != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
cC:
	Fz = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = Fz
	g2 = 188
	WP = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if WP == Fz {
		ar = P
		Y = X
		u = e
		as = R
		at = an
		au = S
		av = T
		aw = U
		bB = g2
		goto j
	}
	pp = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = pp
	if pp == 0 {
		ar = P
		Y = X
		u = e
		as = R
		at = an
		au = S
		av = T
		aw = U
		bB = g2
		goto j
	}
	pq = *(*int32)(unsafe.Add(a, uint32(R)+68))
	FA = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < FA {
		ba = pp
		FB = pq
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(pq))) = FA + 1
	WQ = *(*int32)(unsafe.Add(a, uint32(R)+68))
	WR = *(*int32)(unsafe.Add(a, uint32(e)+208))
	ba = WR
	FB = WQ
gq:
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = FB
	WS = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = WS
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(R)+36))
	WT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	WU = m.G20
	if WT != WU {
		goto gr
	}
	FC = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if FC <= g3 {
		goto cD
	}
	if g3 <= FC>>1 {
		goto cD
	}
	FD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < FD {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = FD + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = g3 + 1
	WV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(WV+g3<<2))) = ba
y:
	pr = *(*int32)(unsafe.Add(a, uint32(e)+208))
	FH = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < FH {
		goto cE
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = FI
	if FI != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 0
	goto cu
z:
	Fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Fp
	dI = l0
	dJ = l1
	dK = Fp
	dL = b
	dM = c
	dN = aj
	dO = ak
	dP = al
	dQ = am
	goto q
gt:
	WI = m.G4
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)))
	m.Env.PyErr_SetObject(m, WJ, EC)
	a = m.M
	goto z
aI:
	Fn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Fn {
		goto z
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Fo
	if Fo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto z
gu:
	WG = m.G4
	WH = *(*int32)(unsafe.Add(a, uint32(WG)))
	m.Env.PyErr_SetObject(m, WH, EH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	goto aI
aJ:
	Wt = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	Wu = m.G43
	if Wt == Wu {
		goto gv
	}
	gV = e + 148
	gW = -2147483646
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = bR
	Wv = *(*int32)(unsafe.Add(a, uint32(e)+220))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = Wv
	Ww = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = Ww
	Wx = *(*int32)(unsafe.Add(a, uint32(e)+208))
	Wy = Fn8349(m, Wx, gV, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = Wy
	gX = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if gX == 0 {
		goto aL
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < E8 {
		goto aL
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = E9
	if E9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	Fa = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Fa {
		goto cF
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Fb
	if Fb != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cF:
	pd = *(*int32)(unsafe.Add(a, uint32(e)+224))
	Fc = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < Fc {
		goto cG
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = Fd
	if Fd != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
cG:
	Fe = 0
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = Fe
	pe = *(*int32)(unsafe.Add(a, uint32(e)+208))
	Ff = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Ff {
		goto cH
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Fg
	if Fg != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
cH:
	Fh = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = Fh
	pf = *(*int32)(unsafe.Add(a, uint32(e)+232))
	if pf == Fh {
		dz = P
		o = e
		aH = R
		dA = an
		dB = S
		dC = T
		dD = U
		bb = Fe
		goto r
	}
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = pg
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = pg
	Wz = *(*int32)(unsafe.Add(a, uint32(R)+88))
	WA = *(*int32)(unsafe.Add(a, uint32(R)+68))
	Fi = m.Env.PySequence_Contains(m, Wz, WA)
	a = m.M
	if pg <= Fi {
		goto gw
	}
	ar = P
	Y = X
	u = e
	as = R
	at = an
	au = S
	av = T
	aw = U
	bB = 187
	goto j
A:
	Ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Ed
	Ee = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[1])))
	oN = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[2])))
	VR = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	gM = m.Env.X_PyDict_GetItem_KnownHash(m, VQ, oN, VR)
	a = m.M
	if gM == Ed {
		goto gx
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Ef {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = Ef + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gM
gz:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	VV = m.G31
	if dq == VV {
		goto cI
	}
	VW = m.G30
	if dq == VW {
		goto cI
	}
	VX = m.G5
	if dq != VX {
		goto gA
	}
cI:
	VY = m.G31
	El = base.B2i32(dq == VY)
gB:
	VZ = m.G31
	V0 = m.G30
	if El != 0 {
		goto gC
	}
	gN = VZ
gD:
	Em = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Em {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = Em + 1
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gN
	oO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	V1 = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	V2 = m.G43
	if V1 == V2 {
		goto gF
	}
	gO = b + 148
	gP = -2147483648
aM:
	V3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V3
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V4
	V5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[3])))
	if bu == 0 {
		goto v
	}
	Er = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Er {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = Er + 1
gG:
	V6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	V7 = m.Env.PyObject_Vectorcall(m, V6, gO, gP, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V7
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gQ == 0 {
		goto aN
	}
	Es = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Es {
		goto aN
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Et
	if Et != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Eu = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < Eu {
		goto cJ
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = Ev
	if Ev != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Ew {
		goto cK
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Ex
	if Ex != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cK:
	oV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ey = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < Ey {
		goto cL
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(oV))) = Ez
	if Ez != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, oV)
	a = m.M
cL:
	EA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = EA
	oW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if oW == EA {
		goto v
	}
	V8 = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(oW)+4))
	EC = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[4])))
	bv = m.Env.X_PyType_Lookup(m, EB, EC)
	a = m.M
	if bv == 0 {
		goto gt
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ED = *(*int32)(unsafe.Add(a, uint32(V9)+136))
	if ED != 0 {
		goto gH
	}
	EE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < EE {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = EE + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bv
	bP = bv
gJ:
	Wa = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+4))
	EH = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[5])))
	bw = m.Env.X_PyType_Lookup(m, EG, EH)
	a = m.M
	if bw == 0 {
		goto gu
	}
	EI = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+136))
	if EJ != 0 {
		goto gK
	}
	EK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < EK {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = EK + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bw
	oY = bw
	EL = EI
gM:
	Wc = m.G43
	if EL == Wc {
		goto gN
	}
	a9 = 0
	gS = b + 148
	gT = -2147483648
aO:
	EQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = EQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	Wd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	We = Fn8349(m, Wd, gS, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = We
	if a9 == EQ {
		goto aP
	}
	ER = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ER {
		goto aP
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ES
	if ES != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aP:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ET = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < ET {
		goto cM
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = EU
	if EU != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
cM:
	EV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = EV
	gU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if gU == EV {
		goto aI
	}
	EW = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < EW {
		goto cN
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = EX
	if EX != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	EY = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < EY {
		goto cO
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = EZ
	if EZ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
cO:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o5
	Fn8465(m, l1, b+192, b+204, b+172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o5
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[6])))
	E0 = Fn8347(m, Wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = E0
	if E0 == o5 {
		goto ct
	}
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[7])))
	ds = Fn8347(m, Wi)
	a = m.M
	if ds == 0 {
		goto ct
	}
	Wj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Wk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	o6 = Fn8468(m, Wj, Wk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = o6
	if o6 == 0 {
		dz = l0
		o = b
		aH = c
		dA = aj
		dB = ak
		dC = al
		dD = am
		bb = ds
		goto r
	}
	E1 = Fn8456(m, l0, o6, b+236)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	E2 = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < E2 {
		goto cP
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = E3
	if E3 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if E1 == 1 {
		goto gO
	}
	if E1 != 0 {
		dz = l0
		o = b
		aH = c
		dA = aj
		dB = ak
		dC = al
		dD = am
		bb = ds
		goto r
	}
	Wl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Wl
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	Wm = *(*int32)(unsafe.Add(a, uint32(b)+208))
	P = l0
	X = l1
	e = b
	R = c
	an = aj
	bQ = bP
	S = ak
	T = al
	U = am
	bR = ds
	dt = Wm
	goto aJ
gP:
	VK = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8336(m, VK)
	a = m.M
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oM
	VL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, VL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oM
	VM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, VM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oM
	VN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	VO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	VP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8459(m, l1, VN, VO, VP)
	a = m.M
	aj = gH
	ak = gI
	al = gJ
	am = gK
	goto A
cQ:
	Ea = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Ea {
		goto cR
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Eb
	if Eb != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cR:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ec
	g = l0
	i = l1
	n = Ec
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = dj
	goto a
gQ:
	D8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < D8 {
		goto cS
	}
	D9 = D8 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = D9
	if D9 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	aj = a5
	ak = a6
	al = a7
	am = a8
	goto A
aQ:
	Vp = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8336(m, Vp)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aF
	Vq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, Vq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	Fn8336(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aF
	Vr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, Vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aF
	Vs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8336(m, Vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aF
	Vt = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, Vt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	Vu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, Vu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aF
	DY = m.G1
	DZ = 144
	Fn8352(m, DY+92054, DZ, DY+1148)
	a = m.M
	Fn8458(m, l1, b+220, b+212, b+208)
	a = m.M
	Vv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Vv
	Vw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Vw
	Vx = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Vx
	oI = m.Env.PyTuple_FromArray(m, b+DZ, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oI
	if oI == aF {
		goto aR
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aG = Fn8387(m, gL, oI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG
	D0 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < D0 {
		goto cT
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = D1
	if D1 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	D2 = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < D2 {
		goto cU
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = D3
	if D3 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
cU:
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D4
	if aG == D4 {
		goto aR
	}
	Vy = m.G31
	if aG == Vy {
		goto cV
	}
	Vz = m.G30
	if aG == Vz {
		goto cV
	}
	VA = m.G5
	if aG != VA {
		goto gR
	}
cV:
	VB = m.G31
	oK = base.B2i32(aG == VB)
gS:
	D5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < D5 {
		goto cW
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = D6
	if D6 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cW:
	D7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D7
	if oK < D7 {
		goto aR
	}
	if oK != 0 {
		goto gP
	}
	VD = m.Env.PyThreadState_Get(m)
	a = m.M
	VE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	VF = *(*int32)(unsafe.Add(a, uint32(b)+212))
	VG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8380(m, VD, VE, VF, VG)
	a = m.M
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oL
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oL
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oL
aR:
	VH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	VI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	VJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8459(m, l1, VH, VI, VJ)
	a = m.M
	g = l0
	i = l1
	n = aF
	d = b
	f = c
	j = gH
	h = gI
	k = gJ
	l = gK
	p = 142
	goto a
aS:
	gB = gA
	oC = gA << 2
gT:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Va = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if Va <= gB {
		goto gU
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(Vb+oC)))
	DD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < DD {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = DD + 1
gV:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gC
	if gD == 0 {
		goto aT
	}
	DE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < DE {
		goto aT
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = DF
	if DF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gE
	DG = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < DG {
		DH = gE
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = DG + 1
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	DH = Vc
gW:
	oD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oD
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = DH
	Vd = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[8])))
	DI = m.Env.PyObject_VectorcallMethod(m, Ve, b+144, int32(-2147483647), oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = DI
	gF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if gF == oD {
		oE = DI
		goto gX
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < DJ {
		goto cX
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = DK
	if DK != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
cX:
	Vf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	oE = Vf
gX:
	DL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = DL
	if oE == DL {
		gH = a5
		gI = a6
		gJ = a7
		gK = a8
		goto aQ
	}
	DM = Fn8456(m, l0, oE, b+236)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+212))
	DN = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < DN {
		goto cY
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = DO
	if DO != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if DM == 1 {
		goto gY
	}
	if DM != 0 {
		gH = a5
		gI = a6
		gJ = a7
		gK = a8
		goto aQ
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+236))
	DP = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < DP {
		goto cZ
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = DQ
	if DQ != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	gB = gB + 1
	oC = oC + 4
	goto gT
c0:
	Bl = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[1])))
	nm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[9])))
	Tf = *(*int32)(unsafe.Add(a, uint32(nm)+12))
	gc = m.Env.X_PyDict_GetItem_KnownHash(m, Te, nm, Tf)
	a = m.M
	if gc == 0 {
		goto gZ
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < Bm {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = Bm + 1
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gc
g1:
	Tj = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[10])))
	nn = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Tk = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	Br = *(*int32)(unsafe.Add(a, uint32(Tk)+72))
	if Br == 0 {
		goto g2
	}
	Tl = m.T0[Br].(func(*base.Module, int32, int32) int32)(m, nn, Bq)
	a = m.M
	no = Tl
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = no
	Bs = 124
	if no == 0 {
		aP = Bs
		goto h
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Tn = *(*int32)(unsafe.Add(a, uint32(np)+4))
	To = m.G43
	if Tn == To {
		goto g4
	}
	a3 = 0
	gd = -2147483646
	ge = bF
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Tp
	Tq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Tq
	Tr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Ts = Fn8349(m, Tr, ge, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Ts
	if a3 == 0 {
		goto aV
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Bx {
		goto aV
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = By
	if By != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	nu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Bz = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < Bz {
		goto c1
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = BA
	if BA != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	nv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	BB = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < BB {
		goto c2
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = BC
	if BC != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
c2:
	BD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = BD
	nw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	BE = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < BE {
		goto c3
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = BF
	if BF != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
c3:
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = BG
	BH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if BH == BG {
		g = l0
		i = l1
		n = BD
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = Bs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = BH
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gf
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[11])))
	BI = Fn8347(m, Tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = BI
	BJ = 125
	if BI == gf {
		g = l0
		i = l1
		n = gf
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = BJ
		goto a
	}
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nx
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[6])))
	BK = Fn8347(m, Tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = BK
	if BK != 0 {
		goto g5
	}
	g = l0
	i = l1
	n = nx
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 126
	goto a
B:
	g = l0
	i = l1
	n = 0
	d = b
	f = c
	j = f8
	h = f9
	k = ga
	l = gb
	p = 151
	goto a
g:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = zz
	fG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if fG == zz {
		goto aW
	}
	zA = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < zA {
		goto aW
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = zB
	if zB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
aW:
	zC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = zC
	if ad == zC {
		goto aX
	}
	zD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zD {
		goto aX
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zE
	if zE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fH == 0 {
		goto aY
	}
	zF = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < zF {
		goto aY
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = zG
	if zG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aY:
	zH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = zH
	fI = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fI == zH {
		goto aZ
	}
	zI = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < zI {
		goto aZ
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = zJ
	if zJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
aZ:
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zK
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if fJ == zK {
		goto a0
	}
	zL = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < zL {
		goto a0
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = zM
	if zM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
a0:
	zN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zN
	fK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fK == zN {
		goto a1
	}
	zO = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < zO {
		goto a1
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = zP
	if zP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
a1:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = zQ
	fL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if fL == zQ {
		goto a2
	}
	zR = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < zR {
		goto a2
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = zS
	if zS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
a2:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fM
	if fM == cW {
		goto a3
	}
	mS = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mS
	zT = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < zT {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(mS))) = zT + 1
g6:
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fN
	if fN == 0 {
		goto a3
	}
	zU = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < zU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = zU + 1
a3:
	zV = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[1])))
	mT = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[12])))
	Sk = *(*int32)(unsafe.Add(a, uint32(mT)+12))
	fO = m.Env.X_PyDict_GetItem_KnownHash(m, Sj, mT, Sk)
	a = m.M
	if fO == 0 {
		goto g7
	}
	zW = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < zW {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = zW + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fO
g9:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = zZ
	z0 = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[1])))
	mU = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[13])))
	Sp = *(*int32)(unsafe.Add(a, uint32(mU)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, So, mU, Sp)
	a = m.M
	if cX == zZ {
		goto ha
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < z1 {
		aM = cX
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = z1 + 1
	aM = cX
c4:
	St = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Su = m.G43
	if St == Su {
		goto hb
	}
	cY = aM
	z8 = b + 148
	z9 = -2147483648
hc:
	Aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Aa
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Sv
	Sw = Fn8349(m, cY, z8, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Sw
	fP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fP == Aa {
		goto a4
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < Ab {
		goto a4
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = Ac
	if Ac != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Ad = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Ad {
		goto c5
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Ae
	if Ae != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
c5:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ah != 0 {
		goto hd
	}
	aq = l1
	aE = 173
n:
	Be = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	f5 = *(*int32)(unsafe.Add(a, uint32(Be)))
	Td = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Td
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if f5 == 0 {
		goto a5
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < Bf {
		goto a5
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = Bg
	if Bg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
a5:
	if f7 == 0 {
		goto a6
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Bh {
		goto a6
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Bi
	if Bi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
a6:
	da = 0
	if f6 == da {
		g = l0
		i = aq
		n = da
		d = b
		f = c
		j = Z
		h = aa
		k = ab
		l = ac
		p = aE
		goto a
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < Bj {
		g = l0
		i = aq
		n = da
		d = b
		f = c
		j = Z
		h = aa
		k = ab
		l = ac
		p = aE
		goto a
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = Bk
	if Bk != 0 {
		g = l0
		i = aq
		n = da
		d = b
		f = c
		j = Z
		h = aa
		k = ab
		l = ac
		p = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	g = l0
	i = aq
	n = da
	d = b
	f = c
	j = Z
	h = aa
	k = ab
	l = ac
	p = aE
	goto a
b:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fF == 0 {
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		goto g
	}
	zx = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < zx {
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		goto g
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = zy
	if zy != 0 {
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	Z = v
	aa = w
	ab = x
	ac = y
	ad = z
	ae = A
	goto g
c6:
	v = J
	w = K
	x = L
	y = N
	z = 0
	A = 155
	goto b
a7:
	Z = J
	aa = K
	ab = L
	ac = N
	ad = 0
	ae = 156
	goto g
a8:
	v = J
	w = K
	x = L
	y = N
	z = 0
	A = 157
	goto b
c7:
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[14])))
	zh = m.Env.PyUnicode_Concat(m, Sb, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = zh
	if zh != 0 {
		goto he
	}
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = 164
	goto b
c8:
	Z = F
	aa = G
	ab = H
	ac = I
	ad = 0
	ae = 170
	goto g
hf:
	ze = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ze {
		goto c9
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = zf
	if zf != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aj = mE
	ak = mF
	al = mG
	am = mH
	goto A
hg:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = F
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R7
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = R8
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = R9
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fB == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	zc = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < zc {
		goto a9
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = zd
	if zd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ap = b
	goto e
da:
	if cU == 0 {
		goto ba
	}
	yX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < yX {
		goto ba
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = yY
	if yY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ba:
	yZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = yZ
	fx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fx == yZ {
		goto bb
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < y0 {
		goto bb
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = y1
	if y1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bb:
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y2
	fy = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fy == y2 {
		goto bc
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < y3 {
		goto bc
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = y4
	if y4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bc:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	y5 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < y5 {
		y6 = fz
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = y5 + 1
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	y6 = R2
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y6
	R3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R3
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[15])))
	y7 = 0
	y8 = m.Env.PyObject_VectorcallMethod(m, R5, b+144, int32(-2147483646), y7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = y8
	fA = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fA == y7 {
		cV = y8
		goto hi
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < y9 {
		goto db
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = za
	if za != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
db:
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cV = R6
hi:
	zb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zb
	if cV != 0 {
		goto hf
	}
	g = l0
	i = l1
	n = zb
	d = b
	f = c
	j = mE
	h = mF
	k = mG
	l = mH
	p = 181
	goto a
bd:
	xD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if xD != 0 {
		goto hj
	}
	xE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = xE + 82179
	QC = m.G27
	QD = *(*int32)(unsafe.Add(a, uint32(QC)))
	QE = m.Env.PyErr_Format(m, QD, xE+11168, b)
	a = m.M
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = 162
	goto b
hk:
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8336(m, Qw)
	a = m.M
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lY
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, Qx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lY
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, Qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lY
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	QB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8459(m, l1, Qz, QA, QB)
	a = m.M
	F = fi
	G = fj
	H = fk
	I = fl
	goto bd
dc:
	xA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < xA {
		goto dd
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = xB
	if xB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dd:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xC
	v = J
	w = K
	x = L
	y = N
	z = xC
	A = lI
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	lX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	xv = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < xv {
		goto de
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = xw
	if xw != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
de:
	xx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xx
	if bp != 0 {
		goto hl
	}
	v = cI
	w = cJ
	x = cK
	y = cL
	z = xx
	A = 159
	goto b
hm:
	Qq = m.G1
	Qr = m.Env.Py_EnterRecursiveCall(m, Qq+19374)
	a = m.M
	if Qr != 0 {
		goto df
	}
	xu = m.T0[xk].(func(*base.Module, int32, int32, int32) int32)(m, bI, xj, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if xu != 0 {
		bp = xu
		goto be
	}
	Qs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qs != 0 {
		goto df
	}
	Qt = m.G1
	Qu = m.G12
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)))
	m.Env.PyErr_SetString(m, Qv, Qt+55649)
	a = m.M
df:
	bp = 0
	goto be
bf:
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8336(m, P5)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aA
	P6 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, P6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn8336(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aA
	P7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, P7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aA
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8336(m, P8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aA
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, P9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, Qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aA
	xl = m.G1
	Fn8352(m, xl+92054, 160, xl+1148)
	a = m.M
	Fn8458(m, l1, b+220, b+224, b+216)
	a = m.M
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Qb
	Qc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Qc
	Qd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Qd
	lT = m.Env.PyTuple_FromArray(m, b+144, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lT
	if lT == aA {
		goto bg
	}
	aB = Fn8387(m, bJ, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	xm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < xm {
		goto dg
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = xn
	if xn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	xo = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < xo {
		goto dh
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = xp
	if xp != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
dh:
	xq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = xq
	if aB == xq {
		goto bg
	}
	Qe = m.G31
	if aB == Qe {
		goto di
	}
	Qf = m.G30
	if aB == Qf {
		goto di
	}
	Qg = m.G5
	if aB != Qg {
		goto hn
	}
di:
	Qh = m.G31
	lV = base.B2i32(aB == Qh)
ho:
	xr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < xr {
		goto dj
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = xs
	if xs != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dj:
	xt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = xt
	if lV < xt {
		goto bg
	}
	if lV != 0 {
		goto hk
	}
	Qj = m.Env.PyThreadState_Get(m)
	a = m.M
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ql = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Qm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8380(m, Qj, Qk, Ql, Qm)
	a = m.M
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lW
bg:
	Qn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Qp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8459(m, l1, Qn, Qo, Qp)
	a = m.M
	v = fi
	w = fj
	x = fk
	y = fl
	z = aA
	A = 159
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lS
	w9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w9
	if bH == w9 {
		goto bi
	}
	xa = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < xa {
		goto bi
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = xb
	if xb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bi:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = xc
	fg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fg == xc {
		goto bj
	}
	xd = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < xd {
		goto bj
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = xe
	if xe != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
bj:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xf
	fh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fh == xf {
		goto bk
	}
	xg = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < xg {
		goto bk
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = xh
	if xh != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bk:
	xi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = xi
	if bI == xi {
		F = cI
		G = cJ
		H = cK
		I = cL
		goto bd
	}
	P2 = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[0])))
	P3 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	xk = *(*int32)(unsafe.Add(a, uint32(P3)+64))
	if xk != 0 {
		goto hm
	}
	P4 = m.Env.PyObject_Call(m, bI, xj, int32(0))
	a = m.M
	bp = P4
	goto be
bl:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = kY
	if eT == 0 {
		goto bm
	}
	vn = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < vn {
		goto bm
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = vo
	if vo != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bm:
	cD = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	OC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	kZ = OC
hp:
	a0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if a0 == 0 {
		goto hq
	}
	OD = m.G5
	if a0 != OD {
		goto hr
	}
hq:
	vp = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	if vp != 0 {
		kZ = vp
		goto hp
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	vs = cE
	k0 = cE
	vt = cE
hs:
	vu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vu
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k0
	vv = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[1])))
	k1 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[6])))
	OG = *(*int32)(unsafe.Add(a, uint32(k1)+12))
	eV = m.Env.X_PyDict_GetItem_KnownHash(m, OF, k1, OG)
	a = m.M
	if eV == vu {
		goto ht
	}
	vw = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < vw {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = vw + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eV
hv:
	vA = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[1])))
	k2 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[9])))
	OL = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	eW = m.Env.X_PyDict_GetItem_KnownHash(m, OK, k2, OL)
	a = m.M
	if eW == 0 {
		goto hw
	}
	vB = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < vB {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = vB + 1
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eW
hy:
	OP = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[10])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	OQ = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(OQ)+72))
	if vG == 0 {
		goto hz
	}
	OR = m.T0[vG].(func(*base.Module, int32, int32) int32)(m, k3, vF)
	a = m.M
	k4 = OR
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k4
	if k4 != 0 {
		goto hB
	}
	Z = J
	aa = K
	ab = L
	ac = N
	ad = 0
	ae = 155
	goto g
dk:
	NM = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[16])))
	NN = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	un = *(*int32)(unsafe.Add(a, uint32(NN)+72))
	if un == 0 {
		goto hC
	}
	NO = m.T0[un].(func(*base.Module, int32, int32) int32)(m, eI, um)
	a = m.M
	kx = NO
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kx
	eJ = 150
	if kx == 0 {
		aP = eJ
		goto h
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+208))
	uo = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < uo {
		goto dl
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = up
	if up != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
dl:
	uq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uq
	ur = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	kz = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[17])))
	NR = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	eK = m.Env.X_PyDict_GetItem_KnownHash(m, NQ, kz, NR)
	a = m.M
	if eK == uq {
		goto hE
	}
	us = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < us {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = us + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eK
hG:
	kA = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kA
	if kA == 0 {
		aP = eJ
		goto h
	}
	NV = *(*int32)(unsafe.Add(a, uint32(kA)+12))
	NW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(NV))) = NW
	NX = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[18])))
	uw = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < uw {
		ux = kB
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(kB))) = uw + 1
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[18])))
	ux = NZ
hH:
	uy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+12))
	*(*int32)(unsafe.Add(a, uint32(uz)+4)) = ux
	N0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[19])))
	uA = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < uA {
		kD = uz
		uC = kC
		uD = uy
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = uA + 1
	N1 = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[19])))
	uB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	N3 = *(*int32)(unsafe.Add(a, uint32(uB)+12))
	kD = N3
	uC = N2
	uD = uB
hI:
	*(*int32)(unsafe.Add(a, uint32(kD)+8)) = uC
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(kD)+12)) = N4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = uD
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eL
	uE = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[1])))
	kE = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[20])))
	N6 = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	eM = m.Env.X_PyDict_GetItem_KnownHash(m, N5, kE, N6)
	a = m.M
	if eM == eL {
		goto hJ
	}
	uF = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < uF {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = uF + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eM
hL:
	uJ = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[1])))
	kF = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[21])))
	Ob = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, Oa, kF, Ob)
	a = m.M
	if cA == 0 {
		goto hM
	}
	uK = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uK {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = uK + 1
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cA
	eN = cA
hO:
	Of = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[22])))
	Og = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(Og)+72))
	if uO == 0 {
		goto hP
	}
	Oh = m.T0[uO].(func(*base.Module, int32, int32) int32)(m, eN, uN)
	a = m.M
	kH = Oh
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = kH
	eO = 152
	if kH == 0 {
		aP = eO
		goto h
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	uP = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < uP {
		goto dm
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = uQ
	if uQ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dm:
	uR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = uR
	uS = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	kJ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[21])))
	Ok = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, Oj, kJ, Ok)
	a = m.M
	if cB == uR {
		goto hR
	}
	uT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < uT {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = uT + 1
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cB
	eP = cB
hT:
	Oo = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[22])))
	Op = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(Op)+72))
	if uX == 0 {
		goto hU
	}
	Oq = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, eP, uW)
	a = m.M
	kL = Oq
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kL
	if kL == 0 {
		aP = eO
		goto h
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	uY = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < uY {
		goto dn
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = uZ
	if uZ != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Os = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	Ot = m.G43
	if Os != Ot {
		eQ = -2147483647
		eR = b + 144 | 4
		goto bn
	}
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(kN)+8))
	u0 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < u0 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = u0 + 1
hW:
	u1 = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < u1 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = u1 + 1
hX:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kP
	kR = 2
	kS = b + 144
	u2 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < u2 {
		eQ = kR
		eR = kS
		goto bn
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = u3
	if u3 != 0 {
		eQ = kR
		eR = kS
		goto bn
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
	eQ = kR
	eR = kS
bn:
	Ou = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Ou
	Ov = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ov
	Ow = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Ow
	Ox = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Ox
	Oy = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cC
	if cC == 0 {
		f8 = r
		f9 = q
		ga = s
		gb = t
		goto B
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < u4 {
		u5 = cC
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = u4 + 1
	Oz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	u5 = Oz
hY:
	OA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	OB = m.Env.PyObject_Vectorcall(m, OA, eR, eQ, u5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = OB
	eS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if eS == 0 {
		goto bo
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < u6 {
		goto bo
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = u7
	if u7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	u8 = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < u8 {
		goto do
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = u9
	if u9 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	va = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < va {
		goto dp
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = vb
	if vb != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	vc = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < vc {
		goto dq
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = vd
	if vd != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ve = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < ve {
		goto dr
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = vf
	if vf != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
dr:
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vg
	vh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if vh == vg {
		f8 = r
		f9 = q
		ga = s
		gb = t
		goto B
	}
	vi = Fn8456(m, l0, vh, b+236)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vj = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < vj {
		goto ds
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = vk
	if vk != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
ds:
	vl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vl
	if vi == 1 {
		goto hZ
	}
	if vi == 0 {
		goto h0
	}
	g = l0
	i = l1
	n = vl
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 151
	goto a
C:
	kw = 117
	uk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < uk {
		C = l0
		D = l1
		B = b
		E = kw
		goto c
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ul
	if ul != 0 {
		C = l0
		D = l1
		B = b
		E = kw
		goto c
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	C = l0
	D = l1
	B = b
	E = kw
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ta = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < ta {
		goto dt
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = tb
	if tb != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
dt:
	bF = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	MU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	kc = MU
h1:
	bk = *(*int32)(unsafe.Add(a, uint32(kc)))
	if bk == 0 {
		goto h2
	}
	MV = m.G5
	if bk != MV {
		goto h3
	}
h2:
	tc = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	if tc != 0 {
		kc = tc
		goto h1
	}
	kd = 0
	r = kd
	s = kd
	t = kd
du:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	MX = m.G31
	if cs == MX {
		goto dv
	}
	MY = m.G30
	if cs == MY {
		goto dv
	}
	MZ = m.G5
	if cs != MZ {
		goto h4
	}
dv:
	M0 = m.G31
	th = base.B2i32(cs == M0)
h5:
	if th == 0 {
		goto h6
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	M1 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	M2 = m.G20
	if M1 != M2 {
		goto h7
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	M3 = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if ti <= M3>>1 {
		goto h8
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = tj
	M4 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	M5 = *(*int32)(unsafe.Add(a, uint32(M4+tj<<2)))
	ag = M5
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
	kf = 122
	eB = 0
	if ag == eB {
		bZ = eB
		b0 = kf
		goto m
	}
	tk = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	M8 = m.G21
	if tk == M8 {
		goto h9
	}
	M9 = m.G20
	if tk != M9 {
		goto ia
	}
	tl = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if tl != 2 {
		ct = tl
		goto dx
	}
	tm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(tm)))
	tn = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < tn {
		to = tm
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = tn + 1
	Na = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	to = Na
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(to)+4))
	tp = *(*int32)(unsafe.Add(a, uint32(kh)))
	if tp <= 1073741823 {
		tw = tp
		kk = kh
		goto dy
	}
	cu = kh
dz:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	tx = *(*int32)(unsafe.Add(a, uint32(kl)))
	if tx <= 1073741823 {
		goto ic
	}
	cw = b + 212
	cx = cu
E:
	tQ = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = tQ
	eD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Nr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Nr
	if eD == tQ {
		goto bp
	}
	tR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < tR {
		goto bp
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = tS
	if tS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bp:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = tT
	if eE == tT {
		goto bq
	}
	tU = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < tU {
		goto bq
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = tV
	if tV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bq:
	Ns = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[24])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Nt = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(Nt)+72))
	if tX == 0 {
		goto id
	}
	Nu = m.T0[tX].(func(*base.Module, int32, int32) int32)(m, ks, tW)
	a = m.M
	bm = Nu
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	if bm != 0 {
		goto ig
	}
	bZ = eB
	b0 = 123
	goto m
dA:
	if 1073741823 < ka {
		q = eA
		goto D
	}
	s9 = ka + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = s9
	if s9 != 0 {
		q = eA
		goto D
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
	q = eA
	goto D
dB:
	Ku = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[25])))
	Kv = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(Kv)+72))
	if qG == 0 {
		goto ih
	}
	Kw = m.T0[qG].(func(*base.Module, int32, int32) int32)(m, d6, qF)
	a = m.M
	iB = Kw
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iB
	if iB != 0 {
		goto ij
	}
	C = l0
	D = l1
	B = b
	E = 104
	goto c
ik:
	qE = m.Env.PyErr_Occurred(m)
	a = m.M
	if qE == 0 {
		goto dC
	}
	Kr = m.G11
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	Kt = m.Env.PyErr_GivenExceptionMatches(m, qE, Ks)
	a = m.M
	if Kt != 0 {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aV = l0
	bf = l1
	V = b
	bg = 104
	goto i
im:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d5 == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	qC = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qC {
		goto br
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qD
	if qD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ap = b
	goto e
dD:
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = qz
	qA = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	iz = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[26])))
	Kq = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, Kp, iz, Kq)
	a = m.M
	if cc == qz {
		goto ik
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < qB {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = qB + 1
in:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
	d6 = cc
	goto dB
dE:
	Kl = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	Km = m.G43
	if Kl == Km {
		goto io
	}
	d2 = b + 148
	d3 = -2147483648
bs:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qn
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Kn
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bD = Fn8349(m, Ko, d2, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if d4 == qn {
		goto bt
	}
	qo = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < qo {
		goto bt
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = qp
	if qp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(b)+224))
	qq = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < qq {
		goto dF
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = qr
	if qr != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
dF:
	qs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = qs
	qt = 103
	if bD == qs {
		C = l0
		D = l1
		B = b
		E = qt
		goto c
	}
	qu = Fn8456(m, l0, bD, b+236)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qv {
		goto dG
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qw
	if qw != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	if qu == 1 {
		goto im
	}
	if qu != 0 {
		C = l0
		D = l1
		B = b
		E = qt
		goto c
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	qx = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < qx {
		goto dH
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = qy
	if qy != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	goto dD
f2:
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 0
	qh = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	if l2 != 0 {
		goto ip
	}
	C = l0
	D = l1
	B = b
	E = 117
	goto c
f1:
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 0
	if l2 != 0 {
		goto iq
	}
	C = l0
	D = l1
	B = b
	E = 117
	goto c
f0:
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Ki = *(*int32)(unsafe.Add(a, uint32(c)+92))
	h1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = h1
	ip = *(*int32)(unsafe.Add(a, uint32(c)+104))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h1
	qe = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Kj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Kk = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Ki
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Kh
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Kj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Kk
	if l2 == 0 {
		aR = l0
		aJ = l1
		aS = b
		b4 = iq
		aT = ip
		aU = ir
		goto l
	}
	qf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qf {
		bc = l0
		aQ = l1
		aI = l2
		O = b
		b2 = c
		dS = iq
		b3 = qe
		bd = ip
		be = ir
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qf + 1
	bc = l0
	aQ = l1
	aI = l2
	O = b
	b2 = c
	dS = iq
	b3 = qe
	bd = ip
	be = ir
	goto X
fZ:
	Kc = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	h0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = h0
	ii = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h0
	ik = *(*int32)(unsafe.Add(a, uint32(c)+108))
	il = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h0
	im = *(*int32)(unsafe.Add(a, uint32(c)+120))
	in = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Kd
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Kc
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = il
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ke
	io = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = io
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Kg
	if l2 == cb {
		dz = l0
		o = b
		aH = c
		dA = ij
		dB = ik
		dC = ii
		dD = im
		bb = in
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l2
	qd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qd {
		P = l0
		X = l1
		e = b
		R = c
		an = ij
		bQ = io
		S = ik
		T = ii
		U = im
		bR = in
		dt = il
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qd + 1
	P = l0
	X = l1
	e = b
	R = c
	an = ij
	bQ = io
	S = ik
	T = ii
	U = im
	bR = in
	dt = il
	goto aJ
fY:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	pN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = pN
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	qc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = pN
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = pN
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Kb
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ka
	if l2 != 0 {
		mE = p8
		cU = qc
		mF = p9
		mG = p7
		mH = qb
		goto da
	}
	v = p8
	w = p9
	x = p7
	y = qb
	z = qa
	A = 172
	goto b
fX:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+96))
	id = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = hZ
	ie = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = hZ
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	J5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = hZ
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	J7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = J5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = J7
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J6
	ih = *(*int32)(unsafe.Add(a, uint32(c)+124))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ih
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J9
	if l2 == d0 {
		fi = id
		fj = ig
		fk = ic
		fl = ie
		bJ = dZ
		goto bf
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p6 {
		lS = l2
		cI = id
		bH = ih
		cJ = ig
		cK = ic
		cL = ie
		bI = dZ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p6 + 1
	lS = l2
	cI = id
	bH = ih
	cJ = ig
	cK = ic
	cL = ie
	bI = dZ
	goto bh
fW:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	JD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = JD
	ia = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = JD
	if l2 == 0 {
		f8 = h9
		f9 = ib
		ga = h8
		gb = ia
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l2
	p5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p5 {
		kY = l2
		J = h9
		K = ib
		L = h8
		N = ia
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p5 + 1
	kY = l2
	J = h9
	K = ib
	L = h8
	N = ia
	goto bl
fV:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = hY
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = hY
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = hY
	J1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	J2 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = J0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = J1
	J3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J3
	if l2 == p4 {
		gH = pZ
		gI = p0
		gJ = p1
		gK = p2
		goto aQ
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gA = J4
	a5 = pZ
	a6 = p0
	a7 = p1
	a8 = p2
	dm = p3
	goto aS
fU:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	JZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = JZ
	if l2 == 0 {
		bG = h7
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l2
	pX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pX {
		q = h7
		goto D
	}
	pY = pX + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pY
	j9 = l2
	ka = pY
	eA = h7
	goto dA
fT:
	if l2 != 0 {
		goto dD
	}
	C = l0
	D = l1
	B = b
	E = 103
	goto c
fS:
	JG = m.G5
	if l2 == JG {
		goto ir
	}
	pO = 45
	if l2 == 0 {
		C = l0
		D = l1
		B = b
		E = pO
		goto c
	}
	JH = m.G1
	JI = m.G10
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	m.Env.PyErr_SetString(m, JJ, JH+78268)
	a = m.M
	C = l0
	D = l1
	B = b
	E = pO
	goto c
ir:
	bh = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bh
	if bh == 0 {
		aV = l0
		bf = l1
		V = b
		bg = 70
		goto i
	}
	h2 = 70
	pP = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[27])))
	JL = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[28])))
	JM = m.Env.PyDict_SetItem(m, bh, JK, JL)
	a = m.M
	if JM < 0 {
		C = l0
		D = l1
		B = b
		E = h2
		goto c
	}
	pQ = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[29])))
	JO = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[30])))
	JP = m.Env.PyDict_SetItem(m, bh, JN, JO)
	a = m.M
	if JP < 0 {
		C = l0
		D = l1
		B = b
		E = h2
		goto c
	}
	b9 = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31])))
	JR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[32])))
	JS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	JT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[33])))
	dY = Fn8350(m, b9+798208, 8, JQ, c, JR, JS, JT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dY
	if dY == 0 {
		C = l0
		D = l1
		B = b
		E = h2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = bh
	pR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = pR + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	pS = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < pS {
		goto bu
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = pT
	if pT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dY
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h4
	pU = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1])))
	h5 = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[34])))
	JV = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, JU, h5, JV)
	a = m.M
	if ca == h4 {
		goto is
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < pV {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = pV + 1
it:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
	d1 = ca
	goto dE
is:
	pW = m.Env.PyErr_Occurred(m)
	a = m.M
	if pW == 0 {
		goto dI
	}
	JW = m.G11
	JX = *(*int32)(unsafe.Add(a, uint32(JW)))
	JY = m.Env.PyErr_GivenExceptionMatches(m, pW, JX)
	a = m.M
	if JY != 0 {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	C = l0
	D = l1
	B = b
	E = 103
	goto c
dI:
	h6 = Fn8355(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = h6
	if h6 != 0 {
		d1 = h6
		goto dE
	}
	C = l0
	D = l1
	B = b
	E = 103
	goto c
iu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dI
iq:
	qg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qg {
		dU = l0
		dV = l2
		b6 = b
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qg + 1
	dU = l0
	dV = l2
	b6 = b
	goto P
ip:
	qi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qi {
		dv = l0
		dw = l2
		bS = b
		dx = qh
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qi + 1
	dv = l0
	dw = l2
	bS = b
	dx = qh
	goto az
io:
	is = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < qj {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = qj + 1
iv:
	qk = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < qk {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = qk + 1
iw:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = it
	iv = 1
	iw = b + 144
	ql = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < ql {
		d2 = iw
		d3 = iv
		goto bs
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = qm
	if qm != 0 {
		d2 = iw
		d3 = iv
		goto bs
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
	d2 = iw
	d3 = iv
	goto bs
dC:
	iA = Fn8355(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iA
	if iA != 0 {
		d6 = iA
		goto dB
	}
	aV = l0
	bf = l1
	V = b
	bg = 104
	goto i
il:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dC
ih:
	Kx = m.Env.PyObject_GetAttr(m, d6, qF)
	a = m.M
	iB = Kx
	goto ii
ij:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	qH = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < qH {
		goto dJ
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = qI
	if qI != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	iD = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iD
	if iD == 0 {
		aV = l0
		bf = l1
		V = b
		bg = 104
		goto i
	}
	Ky = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[35])))
	qJ = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < qJ {
		iF = iD
		qK = iE
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = qJ + 1
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[35])))
	KB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	iF = KB
	qK = KA
ix:
	*(*int32)(unsafe.Add(a, uint32(iF)+16)) = qK
	iG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qL = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < qL {
		iH = iF
		qM = iG
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = qL + 1
	KC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	KD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	iH = KD
	qM = KC
iy:
	*(*int32)(unsafe.Add(a, uint32(iH)+20)) = qM
	iI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qN = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < qN {
		qO = iH
		qP = iI
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = qN + 1
	KE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	qO = KF
	qP = KE
iz:
	*(*int32)(unsafe.Add(a, uint32(qO)+24)) = qP
	qQ = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[1])))
	iJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[26])))
	KH = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, KG, iJ, KH)
	a = m.M
	if cd == 0 {
		goto iA
	}
	qR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qR {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = qR + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cd
	d7 = cd
iC:
	KL = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[36])))
	KM = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(KM)+72))
	if qU == 0 {
		goto iD
	}
	KN = m.T0[qU].(func(*base.Module, int32, int32) int32)(m, d7, qT)
	a = m.M
	iL = KN
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iL
	iM = 104
	if iL == 0 {
		C = l0
		D = l1
		B = b
		E = iM
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	qV = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < qV {
		goto dK
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = qW
	if qW != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	iO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	KP = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	KQ = m.G43
	if KP == KQ {
		goto iF
	}
	d8 = b + 148
	d9 = -2147483647
bv:
	KR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = KR
	KS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = KS
	KT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = KT
	KU = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ce
	if ce == 0 {
		C = l0
		D = l1
		B = b
		E = iM
		goto c
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < q1 {
		q2 = ce
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = q1 + 1
	KV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	q2 = KV
iG:
	KW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	iU = m.Env.PyObject_Vectorcall(m, KW, d8, d9, q2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iU
	ea = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ea == 0 {
		goto bw
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < q3 {
		goto bw
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = q4
	if q4 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(b)+232))
	q5 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < q5 {
		goto dL
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = q6
	if q6 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	q7 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < q7 {
		goto dM
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = q8
	if q8 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	q9 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < q9 {
		goto dN
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = ra
	if ra != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	rb = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < rb {
		goto dO
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = rc
	if rc != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
dO:
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = rd
	if iU == rd {
		C = l0
		D = l1
		B = b
		E = iM
		goto c
	}
	aW = b + 148
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	KX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	iZ = KX
iH:
	bi = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if bi == 0 {
		goto iI
	}
	KY = m.G5
	if bi != KY {
		goto iJ
	}
iI:
	re = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if re != 0 {
		iZ = re
		goto iH
	}
	i0 = 0
	eb = i0
	ec = i0
	ed = i0
iK:
	rh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = rh
	ri = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[1])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[38])))
	K1 = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, K0, i2, K1)
	a = m.M
	if cf == rh {
		goto iL
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < rj {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = rj + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cf
	ee = cf
iN:
	K5 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[39])))
	K6 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(K6)+72))
	if rm == 0 {
		goto iO
	}
	K7 = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, ee, rl)
	a = m.M
	i4 = K7
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i4
	rn = 108
	if i4 == 0 {
		aX = rn
		goto k
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ro = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ro {
		goto dP
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = rp
	if rp != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	K9 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	La = m.G43
	if K9 != La {
		ef = -2147483648
		eg = aW
		goto bx
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < rq {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = rq + 1
iQ:
	rr = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < rr {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = rr + 1
iR:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i8
	ja = 1
	jb = b + 144
	rs = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < rs {
		ef = ja
		eg = jb
		goto bx
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = rt
	if rt != 0 {
		ef = ja
		eg = jb
		goto bx
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	ef = ja
	eg = jb
bx:
	ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ru
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Lb
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	rv = Fn8349(m, Lc, eg, ef)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if eh == ru {
		goto by
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rw {
		goto by
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rx
	if rx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ry = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < ry {
		goto dQ
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = rz
	if rz != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
dQ:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rA
	if rv == rA {
		aX = rn
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = rv
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jd
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[40])))
	cg = Fn8347(m, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cg
	je = 109
	if cg == jd {
		aX = je
		goto k
	}
	Lf = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[39])))
	Lg = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(Lg)+72))
	if rC == 0 {
		goto iS
	}
	Lh = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, cg, rB)
	a = m.M
	jf = Lh
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jf
	if jf == 0 {
		aX = je
		goto k
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	rD = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < rD {
		goto dR
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = rE
	if rE != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Lj = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	Lk = m.G43
	if Lj != Lk {
		ei = -2147483648
		ej = aW
		goto bz
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < rF {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = rF + 1
iU:
	rG = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < rG {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = rG + 1
iV:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jj
	jl = 1
	jm = b + 144
	rH = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < rH {
		ei = jl
		ej = jm
		goto bz
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = rI
	if rI != 0 {
		ei = jl
		ej = jm
		goto bz
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
	ei = jl
	ej = jm
bz:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rJ
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	rK = Fn8349(m, Lm, ej, ei)
	a = m.M
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rJ
	jn = *(*int32)(unsafe.Add(a, uint32(b)+216))
	rL = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < rL {
		goto dS
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = rM
	if rM != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
dS:
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = rN
	if rK == rN {
		aX = je
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rK
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	Fn8336(m, ed)
	a = m.M
	Fn8336(m, eb)
	a = m.M
	Fn8336(m, ec)
	a = m.M
iW:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Mv = m.G31
	if cm == Mv {
		goto dT
	}
	Mw = m.G30
	if cm == Mw {
		goto dT
	}
	Mx = m.G5
	if cm != Mx {
		goto iX
	}
dT:
	My = m.G31
	sF = base.B2i32(cm == My)
iY:
	if sF == 0 {
		goto iZ
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	sG = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < sG {
		jZ = jY
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = sG + 1
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jZ = Mz
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jZ
	sT = jZ
i1:
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[41])))
	bE = Fn8460(m, sT, MJ)
	a = m.M
	if bE != 0 {
		goto i2
	}
	C = l0
	D = l1
	B = b
	E = 117
	goto c
iA:
	qS = m.Env.PyErr_Occurred(m)
	a = m.M
	if qS == 0 {
		goto dU
	}
	KI = m.G11
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	KK = m.Env.PyErr_GivenExceptionMatches(m, qS, KJ)
	a = m.M
	if KK != 0 {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	C = l0
	D = l1
	B = b
	E = 104
	goto c
dU:
	iK = Fn8355(m, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iK
	if iK != 0 {
		d7 = iK
		goto iC
	}
	C = l0
	D = l1
	B = b
	E = 104
	goto c
i3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dU
iD:
	KO = m.Env.PyObject_GetAttr(m, d7, qT)
	a = m.M
	iL = KO
	goto iE
iF:
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	qX = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < qX {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = qX + 1
i4:
	qY = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < qY {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = qY + 1
i5:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iQ
	iS = 2
	iT = b + 144
	qZ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < qZ {
		d8 = iT
		d9 = iS
		goto bv
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = q0
	if q0 != 0 {
		d8 = iT
		d9 = iS
		goto bv
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	d8 = iT
	d9 = iS
	goto bv
iJ:
	rf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rf {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = rf + 1
i6:
	i1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < rg {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = rg + 1
i7:
	KZ = m.Env.PyException_GetTraceback(m, bi)
	a = m.M
	eb = bi
	ec = KZ
	ed = i1
	goto iK
k:
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8336(m, Lo)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aY
	Fn8336(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aY
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aY
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8336(m, Lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aY
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, Lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, Ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	Lt = m.G48
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)))
	Lv = Fn8457(m, l1, Lu)
	a = m.M
	if Lv == aY {
		af = aX
		goto d
	}
	rO = m.G1
	Fn8352(m, rO+92054, aX, rO+1148)
	a = m.M
	Fn8458(m, l1, b+228, b+216, b+212)
	a = m.M
	jo = m.Env.PySet_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jo
	if jo != 0 {
		goto i8
	}
	af = 111
	goto d
iL:
	rk = m.Env.PyErr_Occurred(m)
	a = m.M
	if rk == 0 {
		goto dV
	}
	K2 = m.G11
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)))
	K4 = m.Env.PyErr_GivenExceptionMatches(m, rk, K3)
	a = m.M
	if K4 != 0 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	aX = 108
	goto k
dV:
	i3 = Fn8355(m, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = i3
	if i3 == 0 {
		aX = 108
		goto k
	}
	ee = i3
	goto iN
i9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dV
iO:
	K8 = m.Env.PyObject_GetAttr(m, ee, rl)
	a = m.M
	i4 = K8
	goto iP
iS:
	Li = m.Env.PyObject_GetAttr(m, cg, rB)
	a = m.M
	jf = Li
	goto iT
i8:
	Lw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jo
	Fn8336(m, Lw)
	a = m.M
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jp
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[42])))
	ch = Fn8347(m, Ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ch
	rP = 112
	if ch == jp {
		af = rP
		goto d
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	LA = m.G43
	if Lz != LA {
		ek = -2147483648
		el = aW
		goto bA
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	rQ = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < rQ {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = rQ + 1
ja:
	rR = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < rR {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = rR + 1
jb:
	js = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jr
	jt = 1
	ju = b + 144
	rS = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < rS {
		ek = jt
		el = ju
		goto bA
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = rT
	if rT != 0 {
		ek = jt
		el = ju
		goto bA
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	ek = jt
	el = ju
bA:
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rU
	LB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = LB
	LC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	LD = Fn8349(m, LC, el, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = LD
	LE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8336(m, LE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = rU
	jv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	rV = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < rV {
		goto dW
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = rW
	if rW != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
dW:
	rX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if rY == rX {
		af = rP
		goto d
	}
	LF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rY
	Fn8336(m, LF)
	a = m.M
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jw
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[38])))
	ci = Fn8347(m, LH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ci
	jx = 113
	if ci == jw {
		af = jx
		goto d
	}
	LI = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[43])))
	LJ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(LJ)+72))
	if r0 == 0 {
		goto jc
	}
	LK = m.T0[r0].(func(*base.Module, int32, int32) int32)(m, ci, rZ)
	a = m.M
	jy = LK
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jy
	if jy == 0 {
		af = jx
		goto d
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	r1 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < r1 {
		goto dX
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = r2
	if r2 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	LM = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	LN = m.G43
	if LM != LN {
		em = -2147483647
		en = aW
		goto bB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(jA)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < r3 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = r3 + 1
je:
	r4 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < r4 {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = r4 + 1
jf:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jC
	jE = 2
	jF = b + 144
	r5 = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < r5 {
		em = jE
		en = jF
		goto bB
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = r6
	if r6 != 0 {
		em = jE
		en = jF
		goto bB
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
	em = jE
	en = jF
bB:
	LO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = LO
	LP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	LR = Fn8349(m, LQ, en, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = LR
	LS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, LS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	r7 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < r7 {
		goto dY
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = r8
	if r8 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dY:
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r9
	eo = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if eo == r9 {
		af = jx
		goto d
	}
	sa = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sa {
		goto dZ
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sb
	if sb != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dZ:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jH
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[40])))
	cj = Fn8347(m, LU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cj
	jI = 114
	if cj == jH {
		af = jI
		goto d
	}
	LV = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[43])))
	LW = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(LW)+72))
	if sd == 0 {
		goto jg
	}
	LX = m.T0[sd].(func(*base.Module, int32, int32) int32)(m, cj, sc)
	a = m.M
	jJ = LX
jh:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jJ
	if jJ == 0 {
		af = jI
		goto d
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	se = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < se {
		goto d0
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = sf
	if sf != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	LZ = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	L0 = m.G43
	if LZ != L0 {
		ep = -2147483647
		eq = aW
		goto bC
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(jL)+8))
	sg = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < sg {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = sg + 1
ji:
	sh = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < sh {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = sh + 1
jj:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jN
	jP = 2
	jQ = b + 144
	si = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < si {
		ep = jP
		eq = jQ
		goto bC
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = sj
	if sj != 0 {
		ep = jP
		eq = jQ
		goto bC
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	ep = jP
	eq = jQ
bC:
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Ma
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Mb
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Md = Fn8349(m, Mc, eq, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, Me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	sk = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < sk {
		goto d1
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = sl
	if sl != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
d1:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = sm
	er = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if er == sm {
		af = jI
		goto d
	}
	sn = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < sn {
		goto d2
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = so
	if so != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
d2:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jS
	jT = 115
	Mf = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[44])))
	aZ = Fn8347(m, Mg)
	a = m.M
	if aZ == jS {
		af = jT
		goto d
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Mi = m.G43
	if Mh == Mi {
		goto jk
	}
	bj = aZ
	es = -2147483648
	et = aW
bD:
	st = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = st
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Mj
	Mk = Fn8349(m, bj, et, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Mk
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, Ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = st
	su = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < su {
		goto d3
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = sv
	if sv != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
d3:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cl == 0 {
		af = jT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cl
	sw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sw {
		sx = cl
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = sw + 1
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+232))
	sx = Mm
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sx
	Mn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Mn
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[45])))
	sy = 0
	Mq = m.Env.PyObject_VectorcallMethod(m, Mp, b+144, int32(-2147483646), sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Mq
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8336(m, Mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = sy
	jX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	sz = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < sz {
		goto d4
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = sA
	if sA != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
d4:
	sB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sB
	eu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if eu == sB {
		af = jT
		goto d
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < sC {
		goto d5
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sD
	if sD != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
d5:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ev
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn8336(m, Ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ev
	Mt = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, Mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	Mu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, Mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ev
	Fn8459(m, l1, ed, eb, ec)
	a = m.M
	goto iW
jc:
	LL = m.Env.PyObject_GetAttr(m, ci, rZ)
	a = m.M
	jy = LL
	goto jd
jg:
	LY = m.Env.PyObject_GetAttr(m, cj, sc)
	a = m.M
	jJ = LY
	goto jh
jk:
	jU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jU
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < sp {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = sp + 1
jm:
	sq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sq {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = sq + 1
jn:
	jV = 1
	jW = b + 144
	sr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < sr {
		bj = ck
		es = jV
		et = jW
		goto bD
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ss
	if ss != 0 {
		bj = ck
		es = jV
		et = jW
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	bj = ck
	es = jV
	et = jW
	goto bD
iX:
	sE = m.Env.PyObject_IsTrue(m, cm)
	a = m.M
	if 0 <= sE {
		sF = sE
		goto iY
	}
	C = l0
	D = l1
	B = b
	E = 117
	goto c
iZ:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = j0
	MA = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[46])))
	cn = Fn8347(m, MB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cn
	sH = 117
	if cn == j0 {
		C = l0
		D = l1
		B = b
		E = sH
		goto c
	}
	MC = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	MD = m.G43
	if MC != MD {
		cp = j0
		ew = -2147483648
		ex = aW
		goto bE
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sI {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = sI + 1
jo:
	sJ = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < sJ {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = sJ + 1
jp:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j1
	j3 = 1
	j4 = b + 144
	sK = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < sK {
		cp = co
		ew = j3
		ex = j4
		goto bE
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = sL
	if sL != 0 {
		cp = co
		ew = j3
		ex = j4
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	cp = co
	ew = j3
	ex = j4
bE:
	sM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	ME = *(*int32)(unsafe.Add(a, uint32(b)+220))
	MF = Fn8349(m, ME, ex, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = MF
	Fn8336(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = sM
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sN = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < sN {
		goto d6
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = sO
	if sO != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
d6:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sP
	ey = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ey == sP {
		C = l0
		D = l1
		B = b
		E = sH
		goto c
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sQ {
		cq = ey
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = sQ + 1
	MG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cq = MG
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	sR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sR {
		goto d7
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = sS
	if sS != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	MH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sT = MH
	goto i1
i2:
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sU
	MK = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(b)+212))
	MM = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[47])))
	aK = Fn8460(m, ML, MM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aK
	if aK == sU {
		bG = bE
		goto C
	}
	MN = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	MO = m.G43
	if MN == MO {
		goto jr
	}
	cr = aK
	sZ = -2147483648
	s0 = aW
js:
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s1
	MP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = MP
	MQ = Fn8349(m, cr, s0, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = MQ
	MR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8336(m, MR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < s2 {
		goto d8
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = s3
	if s3 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
d8:
	s4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if s5 == s4 {
		bG = bE
		goto C
	}
	s6 = Fn8456(m, l0, s5, b+236)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	s7 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < s7 {
		goto d9
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = s8
	if s8 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if s6 == 1 {
		goto jt
	}
	if s6 != 0 {
		bG = bE
		goto C
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	MS = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = j8
	ka = MS
	eA = bE
	goto dA
jr:
	j6 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j6
	ez = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < sV {
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = sV + 1
ju:
	sW = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < sW {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = sW + 1
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ez
	sX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < sX {
		goto ea
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = sY
	if sY != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ea:
	cr = ez
	sZ = 1
	s0 = b + 144
	goto js
jt:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bE
	MT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = MT
	Fn8373(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ap = b
	goto e
h3:
	td = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < td {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = td + 1
jw:
	ke = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	te = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < te {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(ke))) = te + 1
jx:
	MW = m.Env.PyException_GetTraceback(m, bk)
	a = m.M
	r = bk
	s = ke
	t = MW
	goto du
h6:
	uf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = uf
	ug = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[1])))
	ku = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[48])))
	NI = *(*int32)(unsafe.Add(a, uint32(ku)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, NH, ku, NI)
	a = m.M
	if cz == uf {
		goto jy
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < uh {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = uh + 1
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz
	eI = cz
	goto dk
h4:
	tf = 0
	tg = m.Env.PyObject_IsTrue(m, cs)
	a = m.M
	if tf <= tg {
		th = tg
		goto h5
	}
	bZ = tf
	b0 = 121
	goto m
h7:
	M7 = Fn8462(m, bl)
	a = m.M
	ag = M7
	goto dw
h8:
	M6 = Fn8461(m, bl)
	a = m.M
	ag = M6
	goto dw
eb:
	m.Env.X_Py_Dealloc(m, tP)
	a = m.M
	cw = tN
	cx = tO
	goto E
ic:
	tL = tx + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = tL
	tM = b + 212
	if tL != 0 {
		cw = tM
		cx = cu
		goto E
	}
	tN = tM
	tO = cu
	tP = kl
	goto eb
ia:
	ty = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ty
	if ty == 0 {
		bZ = eB
		b0 = kf
		goto m
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+212))
	tz = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < tz {
		goto ec
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = tA
	if tA != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	tB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ni = *(*int32)(unsafe.Add(a, uint32(tB)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(Ni)+112))
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, tB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ko
	if ko != 0 {
		goto jA
	}
	tC = 0
jB:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	kp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	tD = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < tD {
		goto ed
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = tE
	if tE != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
ed:
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kq
	tF = 122
	Nk = Fn8463(m)
	a = m.M
	if Nk != 0 {
		g = l0
		i = l1
		n = kq
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = tF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = tC
	tG = m.G1
	if ko != 0 {
		goto jC
	}
	tH = 30434
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = tG + tH
	Nl = m.G25
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)))
	Nn = m.Env.PyErr_Format(m, Nm, tG+59554, b+128)
	a = m.M
	g = l0
	i = l1
	n = kq
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = tF
	goto a
dy:
	*(*int32)(unsafe.Add(a, uint32(kk))) = tw + 1
	cu = kk
	goto dz
jE:
	ki = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ki
	tu = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < tu {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = tu + 1
jF:
	kj = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	tv = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741824 <= tv {
		cu = kj
		goto dz
	}
	tw = tv
	kk = kj
	goto dy
dx:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eC
	if ct < 3 {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	Nb = m.G1
	Nc = m.G25
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)))
	Ne = m.Env.PyErr_Format(m, Nd, Nb+123429, b+96)
	a = m.M
	g = l0
	i = l1
	n = eC
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 122
	goto a
h9:
	tq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if tq == 2 {
		goto jE
	}
	ct = tq
	goto dx
jG:
	tr = 122
	if ct < 0 {
		g = l0
		i = l1
		n = eC
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = tr
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	ts = m.G1
	if ct != 0 {
		goto jH
	}
	tt = 30434
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ts + tt
	Nf = m.G25
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)))
	Nh = m.Env.PyErr_Format(m, Ng, ts+59554, b+112)
	a = m.M
	g = l0
	i = l1
	n = eC
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = tr
	goto a
jH:
	tt = 123923
	goto jI
jJ:
	No = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Np = m.T0[kn].(func(*base.Module, int32) int32)(m, No)
	a = m.M
	Nq = Fn8464(m, Np)
	a = m.M
	if 0 <= Nq {
		goto jK
	}
	bZ = cv
	b0 = kf
	goto m
jA:
	Nj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cv = m.T0[kn].(func(*base.Module, int32) int32)(m, Nj)
	a = m.M
	if cv != 0 {
		goto jJ
	}
	tC = 1
	goto jB
jC:
	tH = 123923
	goto jD
jK:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+220))
	tI = *(*int32)(unsafe.Add(a, uint32(kr)))
	if !(tI <= 1073741823) {
		cw = b + 220
		cx = cv
		goto E
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = tJ
	tK = b + 220
	if tJ == 0 {
		tN = tK
		tO = cv
		tP = kr
		goto eb
	}
	cw = tK
	cx = cv
	goto E
id:
	Nv = m.Env.PyObject_GetAttr(m, ks, tW)
	a = m.M
	bm = Nv
	goto ie
ig:
	tY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tY {
		goto ee
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tZ
	if tZ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	Nw = m.G5
	if bm != Nw {
		goto jL
	}
	t0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = t0
	t1 = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[1])))
	kt = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[6])))
	Ny = *(*int32)(unsafe.Add(a, uint32(kt)+12))
	eF = m.Env.X_PyDict_GetItem_KnownHash(m, Nx, kt, Ny)
	a = m.M
	if eF == t0 {
		goto jM
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < t2 {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = t2 + 1
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eF
	goto c0
jL:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eG
	t6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < t6 {
		t7 = eG
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = t6 + 1
	NC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	t7 = NC
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t7
	ND = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ND
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[49])))
	t8 = 0
	t9 = m.Env.PyObject_VectorcallMethod(m, NF, b+144, int32(-2147483646), t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t9
	eH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if eH == t8 {
		cy = t9
		goto jP
	}
	ua = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ua {
		goto ef
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = ub
	if ub != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ef:
	NG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cy = NG
jP:
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = uc
	if cy != 0 {
		goto jQ
	}
	bZ = uc
	b0 = 148
	goto m
jM:
	t3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t3 == 0 {
		goto eg
	}
	Nz = m.G11
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	NB = m.Env.PyErr_GivenExceptionMatches(m, t3, NA)
	a = m.M
	if NB != 0 {
		goto jR
	}
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t4
	g = l0
	i = l1
	n = t4
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 124
	goto a
eg:
	t5 = Fn8355(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t5
	if t5 != 0 {
		goto c0
	}
	goto cm
jR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eg
jQ:
	ud = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ud {
		goto eh
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ue
	if ue != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	goto du
jy:
	ui = m.Env.PyErr_Occurred(m)
	a = m.M
	if ui == 0 {
		goto ei
	}
	NJ = m.G11
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	NL = m.Env.PyErr_GivenExceptionMatches(m, ui, NK)
	a = m.M
	if NL != 0 {
		goto jS
	}
	uj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uj
	g = l0
	i = l1
	n = uj
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 150
	goto a
ei:
	kv = Fn8355(m, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kv
	if kv != 0 {
		eI = kv
		goto dk
	}
	g = l0
	i = l1
	n = 0
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 150
	goto a
jS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ei
hC:
	NP = m.Env.PyObject_GetAttr(m, eI, um)
	a = m.M
	kx = NP
	goto hD
hE:
	ut = m.Env.PyErr_Occurred(m)
	a = m.M
	if ut == 0 {
		goto ej
	}
	NS = m.G11
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	NU = m.Env.PyErr_GivenExceptionMatches(m, ut, NT)
	a = m.M
	if NU != 0 {
		goto jT
	}
	uu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uu
	g = l0
	i = l1
	n = uu
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = eJ
	goto a
ej:
	uv = Fn8355(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uv
	if uv == 0 {
		aP = eJ
		goto h
	}
	goto hG
jT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ej
hJ:
	uG = m.Env.PyErr_Occurred(m)
	a = m.M
	if uG == 0 {
		goto ek
	}
	N7 = m.G11
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)))
	N9 = m.Env.PyErr_GivenExceptionMatches(m, uG, N8)
	a = m.M
	if N9 != 0 {
		goto jU
	}
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = uH
	g = l0
	i = l1
	n = uH
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 151
	goto a
ek:
	uI = Fn8355(m, kE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = uI
	if uI == 0 {
		f8 = r
		f9 = q
		ga = s
		gb = t
		goto B
	}
	goto hL
jU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ek
hM:
	uL = m.Env.PyErr_Occurred(m)
	a = m.M
	if uL == 0 {
		goto el
	}
	Oc = m.G11
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)))
	Oe = m.Env.PyErr_GivenExceptionMatches(m, uL, Od)
	a = m.M
	if Oe != 0 {
		goto jV
	}
	uM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = uM
	g = l0
	i = l1
	n = uM
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 152
	goto a
el:
	kG = Fn8355(m, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kG
	if kG != 0 {
		eN = kG
		goto hO
	}
	g = l0
	i = l1
	n = 0
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 152
	goto a
jV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto el
hP:
	Oi = m.Env.PyObject_GetAttr(m, eN, uN)
	a = m.M
	kH = Oi
	goto hQ
hR:
	uU = m.Env.PyErr_Occurred(m)
	a = m.M
	if uU == 0 {
		goto em
	}
	Ol = m.G11
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	On = m.Env.PyErr_GivenExceptionMatches(m, uU, Om)
	a = m.M
	if On != 0 {
		goto jW
	}
	uV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = uV
	g = l0
	i = l1
	n = uV
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = eO
	goto a
em:
	kK = Fn8355(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kK
	if kK == 0 {
		aP = eO
		goto h
	}
	eP = kK
	goto hT
jW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto em
hU:
	Or = m.Env.PyObject_GetAttr(m, eP, uW)
	a = m.M
	kL = Or
	goto hV
h0:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vm
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	kY = vm
	J = r
	K = q
	L = s
	N = t
	goto bl
hZ:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = r
	Fn8373(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ap = b
	goto e
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a0
	vq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vq {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = vq + 1
jX:
	eU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	vr = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < vr {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = vr + 1
jY:
	OE = m.Env.PyException_GetTraceback(m, a0)
	a = m.M
	vs = a0
	k0 = OE
	vt = eU
	goto hs
ht:
	vx = m.Env.PyErr_Occurred(m)
	a = m.M
	if vx == 0 {
		goto en
	}
	OH = m.G11
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	OJ = m.Env.PyErr_GivenExceptionMatches(m, vx, OI)
	a = m.M
	if OJ != 0 {
		goto jZ
	}
	vy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = vy
	v = J
	w = K
	x = L
	y = N
	z = vy
	A = 155
	goto b
en:
	vz = Fn8355(m, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = vz
	if vz == 0 {
		goto c6
	}
	goto hv
jZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto en
hw:
	vC = m.Env.PyErr_Occurred(m)
	a = m.M
	if vC == 0 {
		goto eo
	}
	OM = m.G11
	ON = *(*int32)(unsafe.Add(a, uint32(OM)))
	OO = m.Env.PyErr_GivenExceptionMatches(m, vC, ON)
	a = m.M
	if OO != 0 {
		goto j0
	}
	vD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = vD
	v = J
	w = K
	x = L
	y = N
	z = vD
	A = 155
	goto b
eo:
	vE = Fn8355(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = vE
	if vE == 0 {
		goto c6
	}
	goto hy
j0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eo
hz:
	OS = m.Env.PyObject_GetAttr(m, k3, vF)
	a = m.M
	k4 = OS
	goto hA
hB:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	OT = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	OU = m.G43
	if OT != OU {
		eX = -2147483646
		eY = cD
		goto bF
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(k5)+8))
	vH = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < vH {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = vH + 1
j1:
	vI = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < vI {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(k7))) = vI + 1
j2:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k7
	k9 = 3
	la = b + 144
	vJ = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < vJ {
		eX = k9
		eY = la
		goto bF
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = vK
	if vK != 0 {
		eX = k9
		eY = la
		goto bF
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
	eX = k9
	eY = la
bF:
	OV = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = OV
	OW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = OW
	OX = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = OX
	OY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	OZ = Fn8349(m, OY, eY, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = OZ
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if eZ == 0 {
		goto bG
	}
	vL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < vL {
		goto bG
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = vM
	if vM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lb = *(*int32)(unsafe.Add(a, uint32(b)+224))
	vN = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < vN {
		goto ep
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = vO
	if vO != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	vP = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < vP {
		goto eq
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = vQ
	if vQ != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
eq:
	vR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = vR
	ld = *(*int32)(unsafe.Add(a, uint32(b)+216))
	vS = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < vS {
		goto er
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = vT
	if vT != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	vU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if vU == 0 {
		v = J
		w = K
		x = L
		y = N
		z = vR
		A = 155
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = vU
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = le
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = le
	vV = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	lf = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[11])))
	O1 = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	e0 = m.Env.X_PyDict_GetItem_KnownHash(m, O0, lf, O1)
	a = m.M
	if e0 == le {
		goto j3
	}
	vW = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < vW {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = vW + 1
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e0
j5:
	vZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vZ
	v0 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[1])))
	lg = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[6])))
	O6 = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, O5, lg, O6)
	a = m.M
	if e1 == vZ {
		goto j6
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < v1 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = v1 + 1
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
j8:
	v5 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[1])))
	lh = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[50])))
	Pb = *(*int32)(unsafe.Add(a, uint32(lh)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, Pa, lh, Pb)
	a = m.M
	if cF == 0 {
		goto j9
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < v6 {
		bn = cF
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = v6 + 1
	bn = cF
es:
	Pf = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[51])))
	li = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Pg = *(*int32)(unsafe.Add(a, uint32(li)+4))
	wa = *(*int32)(unsafe.Add(a, uint32(Pg)+72))
	if wa == 0 {
		goto ka
	}
	Ph = m.T0[wa].(func(*base.Module, int32, int32) int32)(m, li, v9)
	a = m.M
	bo = Ph
kb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bo
	wb = 157
	if bo == 0 {
		v = J
		w = K
		x = L
		y = N
		z = bn
		A = wb
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Pj = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	Pk = m.G43
	if Pj != Pk {
		e2 = -2147483646
		e3 = cD
		goto bH
	}
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	wc = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < wc {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(lk))) = wc + 1
kc:
	wd = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < wd {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = wd + 1
kd:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ll
	ln = 3
	lo = b + 144
	we = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < we {
		e2 = ln
		e3 = lo
		goto bH
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = wf
	if wf != 0 {
		e2 = ln
		e3 = lo
		goto bH
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
	e2 = ln
	e3 = lo
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Pn = Fn8349(m, Pm, e3, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Pn
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if e4 == 0 {
		goto bI
	}
	wg = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < wg {
		goto bI
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = wh
	if wh != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	wi = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < wi {
		goto et
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = wj
	if wj != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
et:
	wk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < wk {
		goto eu
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = wl
	if wl != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eu:
	wm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = wm
	lp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	wn = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < wn {
		goto ev
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = wo
	if wo != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
ev:
	wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wp
	Po = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if Po == wp {
		v = J
		w = K
		x = L
		y = N
		z = wm
		A = wb
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Pp = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	Pq = m.G43
	if Pp != Pq {
		e5 = -2147483647
		e6 = cD
		goto bJ
	}
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(lq)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < wq {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = wq + 1
ke:
	wr = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < wr {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = wr + 1
kf:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ls
	lu = 2
	lv = b + 144
	ws = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < ws {
		e5 = lu
		e6 = lv
		goto bJ
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = wt
	if wt != 0 {
		e5 = lu
		e6 = lv
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	e5 = lu
	e6 = lv
bJ:
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Pr
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Ps
	Pt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Pu = Fn8349(m, Pt, e6, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Pu
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if e7 == 0 {
		goto bK
	}
	wu = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < wu {
		goto bK
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = wv
	if wv != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ww = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < ww {
		goto ew
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = wx
	if wx != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	wy = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < wy {
		goto ex
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = wz
	if wz != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
ex:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if wA == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = wA
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ly
	wB = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	lz = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[52])))
	Pw = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, Pv, lz, Pw)
	a = m.M
	if cG == ly {
		goto kg
	}
	wC = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < wC {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = wC + 1
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cG
	e8 = cG
ki:
	PA = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	PB = m.G43
	if PA != PB {
		e9 = -2147483647
		fa = cD
		goto bL
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	wF = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < wF {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(lB))) = wF + 1
kj:
	wG = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < wG {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = wG + 1
kk:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lC
	lE = 2
	lF = b + 144
	wH = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < wH {
		e9 = lE
		fa = lF
		goto bL
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = wI
	if wI != 0 {
		e9 = lE
		fa = lF
		goto bL
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
	e9 = lE
	fa = lF
bL:
	PC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = PC
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = PE
	PF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	PG = Fn8349(m, PF, fa, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = PG
	fb = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fb == 0 {
		goto bM
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < wJ {
		goto bM
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = wK
	if wK != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bM:
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(b)+224))
	wL = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < wL {
		goto ey
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = wM
	if wM != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
ey:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = wN
	lI = 159
	wO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if wO == wN {
		v = J
		w = K
		x = L
		y = N
		z = lG
		A = lI
		goto b
	}
	PH = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[4])))
	aL = Fn8460(m, wO, PI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	if aL == 0 {
		v = J
		w = K
		x = L
		y = N
		z = lG
		A = lI
		goto b
	}
	wP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = wP
	PJ = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(b)+220))
	PL = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[5])))
	cH = Fn8460(m, PK, PL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cH
	if cH == wP {
		goto dc
	}
	PM = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	PN = m.G43
	if PM == PN {
		goto kl
	}
	fc = -2147483648
	fd = cD
bN:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wU
	PO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = PO
	PP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	PQ = Fn8349(m, PP, fd, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = PQ
	PR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8336(m, PR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = wU
	lO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	wV = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < wV {
		goto ez
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = wW
	if wW != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
ez:
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = wX
	fe = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fe == wX {
		goto dc
	}
	wY = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < wY {
		goto eA
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = wZ
	if wZ != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	w0 = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < w0 {
		goto eB
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = w1
	if w1 != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Fn8465(m, l1, b+188, b+184, b+180)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ff
	w2 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < w2 {
		w3 = ff
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = w2 + 1
	PS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	w3 = PS
km:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w3
	w4 = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = PT
	PU = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[55])))
	lQ = 0
	PV = m.Env.PyObject_VectorcallMethod(m, PU, b+144, int32(-2147483646), lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = PV
	PW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, PW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lQ
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if w5 == lQ {
		fi = J
		fj = K
		fk = L
		fl = N
		bJ = aL
		goto bf
	}
	w6 = Fn8456(m, l0, w5, b+236)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	w7 = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < w7 {
		goto eC
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = w8
	if w8 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if w6 == 1 {
		goto kn
	}
	if w6 != 0 {
		fi = J
		fj = K
		fk = L
		fl = N
		bJ = aL
		goto bf
	}
	PX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	PY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lS = PX
	cI = J
	bH = PY
	cJ = K
	cK = L
	cL = N
	bI = aL
	goto bh
j3:
	vX = m.Env.PyErr_Occurred(m)
	a = m.M
	if vX == 0 {
		goto ko
	}
	O2 = m.G11
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	O4 = m.Env.PyErr_GivenExceptionMatches(m, vX, O3)
	a = m.M
	if O4 == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ko:
	vY = Fn8355(m, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = vY
	if vY == 0 {
		goto a7
	}
	goto j5
j6:
	v2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v2 == 0 {
		goto eD
	}
	O7 = m.G11
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	O9 = m.Env.PyErr_GivenExceptionMatches(m, v2, O8)
	a = m.M
	if O9 != 0 {
		goto kp
	}
	v3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v3
	v = J
	w = K
	x = L
	y = N
	z = v3
	A = 157
	goto b
eD:
	v4 = Fn8355(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v4
	if v4 == 0 {
		goto a8
	}
	goto j8
kp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eD
j9:
	v7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v7 == 0 {
		goto kq
	}
	Pc = m.G11
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)))
	Pe = m.Env.PyErr_GivenExceptionMatches(m, v7, Pd)
	a = m.M
	if Pe == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kq:
	v8 = Fn8355(m, lh)
	a = m.M
	if v8 == 0 {
		goto a8
	}
	bn = v8
	goto es
ka:
	Pi = m.Env.PyObject_GetAttr(m, li, v9)
	a = m.M
	bo = Pi
	goto kb
kg:
	wD = m.Env.PyErr_Occurred(m)
	a = m.M
	if wD == 0 {
		goto eE
	}
	Px = m.G11
	Py = *(*int32)(unsafe.Add(a, uint32(Px)))
	Pz = m.Env.PyErr_GivenExceptionMatches(m, wD, Py)
	a = m.M
	if Pz != 0 {
		goto kr
	}
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = wE
	v = J
	w = K
	x = L
	y = N
	z = wE
	A = 159
	goto b
eE:
	lA = Fn8355(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lA
	if lA != 0 {
		e8 = lA
		goto ki
	}
	v = J
	w = K
	x = L
	y = N
	z = 0
	A = 159
	goto b
kr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eE
kl:
	lJ = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	wQ = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < wQ {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = wQ + 1
ks:
	wR = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < wR {
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = wR + 1
kt:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lK
	lM = 1
	lN = b + 144
	wS = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < wS {
		fc = lM
		fd = lN
		goto bN
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = wT
	if wT != 0 {
		fc = lM
		fd = lN
		goto bN
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
	fc = lM
	fd = lN
	goto bN
kn:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = vs
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = vt
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = J
	PZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = PZ
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = P0
	P1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = P1
	Fn8373(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ap = b
	goto e
hn:
	Qi = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	lV = Qi
	goto ho
hl:
	xy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xy {
		goto eF
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xz
	if xz != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	F = cI
	G = cJ
	H = cK
	I = cL
	goto bd
hj:
	fm = 0
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[56])))
	xF = Fn8466(m, xD, QG)
	a = m.M
	if !(fm <= xF) {
		v = F
		w = G
		x = H
		y = I
		z = fm
		A = 162
		goto b
	}
	if xF == 0 {
		goto ku
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fn
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[12])))
	xG = Fn8347(m, QI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xG
	lZ = 163
	if xG == fn {
		v = F
		w = G
		x = H
		y = I
		z = fn
		A = lZ
		goto b
	}
	xH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if xH != 0 {
		goto kv
	}
	xI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = xI + 82179
	QJ = m.G27
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)))
	QL = m.Env.PyErr_Format(m, QK, xI+11168, b+32)
	a = m.M
	v = F
	w = G
	x = H
	y = I
	z = fn
	A = 164
	goto b
ku:
	xK = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[1])))
	l4 = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[48])))
	QR = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, QQ, l4, QR)
	a = m.M
	if cN == 0 {
		goto kw
	}
	xL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xL {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = xL + 1
kx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cN
	fo = cN
ky:
	QV = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[57])))
	QW = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(QW)+72))
	if xP == 0 {
		goto kz
	}
	QX = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, fo, xO)
	a = m.M
	l6 = QX
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l6
	l7 = 167
	if l6 == 0 {
		v = F
		w = G
		x = H
		y = I
		z = fm
		A = l7
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	xQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < xQ {
		goto eG
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = xR
	if xR != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	xS = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	QZ = m.G9
	Q0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[58])))
	if xS == QZ {
		goto kB
	}
	Q1 = m.G28
	if xS != Q1 {
		goto kC
	}
kB:
	Q2 = m.Env.PyDict_GetItemRef(m, l9, cO, b+144)
	a = m.M
	if Q2 != 0 {
		goto s
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q3)+87)))
	if Q4&4 == 0 {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	cP = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if cP == 0 {
		goto s
	}
	Q5 = m.G54
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)))
	m.Env.PyErr_SetObject(m, Q6, cP)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < xT {
		goto s
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = xU
	if xU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	Q7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fp = Q7
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fp
	if fp != 0 {
		goto kE
	}
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = l7
	goto b
kv:
	QM = m.G1
	xJ = 0
	cM = m.Env.PyObject_Repr(m, xH)
	a = m.M
	if cM == 0 {
		Z = F
		aa = G
		ab = H
		ac = I
		ad = xJ
		ae = 164
		goto g
	}
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[59])))
	QO = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	QP = m.G17
	if QO == QP {
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = cM
		zg = cM
		goto c7
	}
	l3 = Fn8467(m, cM, QN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l3
	if l3 != 0 {
		zg = l3
		goto c7
	}
	Z = F
	aa = G
	ab = H
	ac = I
	ad = xJ
	ae = 164
	goto g
kw:
	xM = m.Env.PyErr_Occurred(m)
	a = m.M
	if xM == 0 {
		goto eI
	}
	QS = m.G11
	QT = *(*int32)(unsafe.Add(a, uint32(QS)))
	QU = m.Env.PyErr_GivenExceptionMatches(m, xM, QT)
	a = m.M
	if QU != 0 {
		goto kF
	}
	xN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = xN
	v = F
	w = G
	x = H
	y = I
	z = xN
	A = 167
	goto b
eI:
	l5 = Fn8355(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l5
	if l5 != 0 {
		fo = l5
		goto ky
	}
	v = F
	w = G
	x = H
	y = I
	z = fm
	A = 167
	goto b
kF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eI
kz:
	QY = m.Env.PyObject_GetAttr(m, fo, xO)
	a = m.M
	l6 = QY
	goto kA
kC:
	Rb = m.Env.PyObject_GetItem(m, l9, cO)
	a = m.M
	fp = Rb
	goto eH
s:
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fp = Ra
	goto eH
kD:
	Q8 = m.G54
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)))
	m.Env.PyErr_SetObject(m, Q9, cO)
	a = m.M
	goto s
kE:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+220))
	xV = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < xV {
		goto eJ
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = xW
	if xW != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
eJ:
	xX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xX
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Re = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[60])))
	Rf = m.Env.PyObject_GetOptionalAttr(m, Rd, Re, b+144)
	a = m.M
	if Rf != 0 {
		goto kG
	}
	Rg = m.G5
	xY = *(*int32)(unsafe.Add(a, uint32(Rg)))
	if 1073741823 < xY {
		goto kH
	}
	Rh = m.G5
	*(*int32)(unsafe.Add(a, uint32(Rh))) = xY + 1
kH:
	Ri = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ri
kI:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	x0 = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < x0 {
		goto eK
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = x1
	if x1 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
eK:
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Rj
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mc
	x2 = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[1])))
	md = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[26])))
	Rl = *(*int32)(unsafe.Add(a, uint32(md)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, Rk, md, Rl)
	a = m.M
	if cQ == mc {
		goto kJ
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < x3 {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = x3 + 1
kK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cQ
	fq = cQ
kL:
	Rp = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[25])))
	Rq = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(Rq)+72))
	if x7 == 0 {
		goto kM
	}
	Rr = m.T0[x7].(func(*base.Module, int32, int32) int32)(m, fq, x6)
	a = m.M
	mf = Rr
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = mf
	x8 = 168
	if mf != 0 {
		goto kO
	}
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = x8
	goto b
kG:
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xZ
	if xZ == 0 {
		v = F
		w = G
		x = H
		y = I
		z = xX
		A = l7
		goto b
	}
	goto kI
kJ:
	x4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x4 == 0 {
		goto eL
	}
	Rm = m.G11
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	Ro = m.Env.PyErr_GivenExceptionMatches(m, x4, Rn)
	a = m.M
	if Ro != 0 {
		goto kP
	}
	x5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x5
	v = F
	w = G
	x = H
	y = I
	z = x5
	A = 168
	goto b
eL:
	me = Fn8355(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = me
	if me != 0 {
		fq = me
		goto kL
	}
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = 168
	goto b
kP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eL
kM:
	Rs = m.Env.PyObject_GetAttr(m, fq, x6)
	a = m.M
	mf = Rs
	goto kN
kO:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+208))
	x9 = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < x9 {
		goto eM
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = ya
	if ya != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
eM:
	yb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = yb
	yc = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[1])))
	mh = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[48])))
	Ru = *(*int32)(unsafe.Add(a, uint32(mh)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, Rt, mh, Ru)
	a = m.M
	if cR == yb {
		goto kQ
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yd {
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = yd + 1
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cR
	fr = cR
kS:
	Ry = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[61])))
	Rz = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	yh = *(*int32)(unsafe.Add(a, uint32(Rz)+72))
	if yh == 0 {
		goto kT
	}
	RA = m.T0[yh].(func(*base.Module, int32, int32) int32)(m, fr, yg)
	a = m.M
	mj = RA
kU:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mj
	if mj != 0 {
		goto kV
	}
	Z = F
	aa = G
	ab = H
	ac = I
	ad = 0
	ae = 169
	goto g
kQ:
	ye = m.Env.PyErr_Occurred(m)
	a = m.M
	if ye == 0 {
		goto eN
	}
	Rv = m.G11
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)))
	Rx = m.Env.PyErr_GivenExceptionMatches(m, ye, Rw)
	a = m.M
	if Rx != 0 {
		goto kW
	}
	yf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = yf
	v = F
	w = G
	x = H
	y = I
	z = yf
	A = 169
	goto b
eN:
	mi = Fn8355(m, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mi
	if mi != 0 {
		fr = mi
		goto kS
	}
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = 169
	goto b
kW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eN
kT:
	RB = m.Env.PyObject_GetAttr(m, fr, yg)
	a = m.M
	mj = RB
	goto kU
kV:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+208))
	yi = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < yi {
		goto eO
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = yj
	if yj != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
eO:
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = yk
	ml = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ml
	if ml == 0 {
		v = F
		w = G
		x = H
		y = I
		z = yk
		A = 169
		goto b
	}
	RC = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[62])))
	yl = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < yl {
		fs = ml
		ym = mm
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = yl + 1
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[62])))
	RF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fs = RF
	ym = RE
kX:
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = ym
	RG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(fs)+20)) = RG
	mn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	yn = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < yn {
		yo = fs
		yp = mn
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(mn))) = yn + 1
	RH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	RI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	yo = RI
	yp = RH
kY:
	*(*int32)(unsafe.Add(a, uint32(yo)+24)) = yp
	yq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = yq
	yr = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[1])))
	mo = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[26])))
	RK = *(*int32)(unsafe.Add(a, uint32(mo)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, RJ, mo, RK)
	a = m.M
	if cS == yq {
		goto kZ
	}
	ys = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ys {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ys + 1
k0:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cS
	ft = cS
k1:
	RO = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[36])))
	RP = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(RP)+72))
	if yv == 0 {
		goto k2
	}
	RQ = m.T0[yv].(func(*base.Module, int32, int32) int32)(m, ft, yu)
	a = m.M
	bq = RQ
k3:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bq
	if bq != 0 {
		goto k4
	}
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = 170
	goto b
kZ:
	yt = m.Env.PyErr_Occurred(m)
	a = m.M
	if yt == 0 {
		goto k5
	}
	RL = m.G11
	RM = *(*int32)(unsafe.Add(a, uint32(RL)))
	RN = m.Env.PyErr_GivenExceptionMatches(m, yt, RM)
	a = m.M
	if RN == 0 {
		goto c8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
k5:
	mp = Fn8355(m, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mp
	if mp == 0 {
		goto c8
	}
	ft = mp
	goto k1
k2:
	RR = m.Env.PyObject_GetAttr(m, ft, yu)
	a = m.M
	bq = RR
	goto k3
k4:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	yw = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < yw {
		goto eP
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = yx
	if yx != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	mr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	RS = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	RT = m.G43
	if RS == RT {
		goto k6
	}
	fu = b + 148
	fv = -2147483647
bO:
	RU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = RU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	RV = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = RV
	RW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cT
	if cT == 0 {
		goto k7
	}
	yC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < yC {
		yD = cT
		goto k8
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = yC + 1
	RX = *(*int32)(unsafe.Add(a, uint32(b)+232))
	yD = RX
k8:
	RY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	RZ = m.Env.PyObject_Vectorcall(m, RY, fu, fv, yD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = RZ
	fw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if fw == 0 {
		goto bP
	}
	yE = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < yE {
		goto bP
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = yF
	if yF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(b)+208))
	yG = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < yG {
		goto eQ
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = yH
	if yH != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	yI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < yI {
		goto eR
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = yJ
	if yJ != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(b)+232))
	yK = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < yK {
		goto eS
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = yL
	if yL != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	mz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	yM = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < yM {
		goto eT
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = yN
	if yN != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
eT:
	yO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = yO
	mA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if mA != 0 {
		goto k9
	}
k7:
	v = F
	w = G
	x = H
	y = I
	z = 0
	A = x8
	goto b
k6:
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	yy = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < yy {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = yy + 1
la:
	yz = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < yz {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = yz + 1
lb:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = mt
	mv = 2
	mw = b + 144
	yA = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < yA {
		fu = mw
		fv = mv
		goto bO
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = yB
	if yB != 0 {
		fu = mw
		fv = mv
		goto bO
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
	fu = mw
	fv = mv
	goto bO
k9:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mA
	yP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = yP
	R0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mB = Fn8468(m, R0, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mB
	yQ = 172
	if mB == yP {
		v = F
		w = G
		x = H
		y = I
		z = yO
		A = yQ
		goto b
	}
	yR = Fn8456(m, l0, mB, b+236)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	yS = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < yS {
		goto eU
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = yT
	if yT != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
eU:
	yU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = yU
	if yR == 1 {
		goto hg
	}
	if yR != 0 {
		v = F
		w = G
		x = H
		y = I
		z = yU
		A = yQ
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	yV = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < yV {
		goto eV
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = yW
	if yW != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	R1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mE = F
	cU = R1
	mF = G
	mG = H
	mH = I
	goto da
he:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	zi = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < zi {
		goto eW
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = zj
	if zj != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Sc = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	Sd = m.G43
	if Sc == Sd {
		goto lc
	}
	fC = b + 148
	fD = -2147483647
bQ:
	Se = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Se
	Sf = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Sf
	Sg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Sh = Fn8349(m, Sg, fC, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Sh
	Si = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn8336(m, Si)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(b)+208))
	zo = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < zo {
		goto eX
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = zp
	if zp != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
eX:
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = zq
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zr = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < zr {
		goto eY
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = zs
	if zs != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
eY:
	zt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if zu == zt {
		v = F
		w = G
		x = H
		y = I
		z = zq
		A = lZ
		goto b
	}
	fE = 0
	Fn8385(m, zu, fE, fE, fE)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(b)+216))
	zv = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < zv {
		goto eZ
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = zw
	if zw != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	v = F
	w = G
	x = H
	y = I
	z = fE
	A = lZ
	goto b
lc:
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(mJ)+8))
	zk = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < zk {
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(mK))) = zk + 1
ld:
	zl = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < zl {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(mL))) = zl + 1
le:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mL
	mN = 2
	mO = b + 144
	zm = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < zm {
		fC = mO
		fD = mN
		goto bQ
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = zn
	if zn != 0 {
		fC = mO
		fD = mN
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
	fC = mO
	fD = mN
	goto bQ
e0:
	*(*int32)(unsafe.Add(a, uint32(Bc))) = 0
	aq = Bb
	aE = Bd
	goto n
g7:
	zX = m.Env.PyErr_Occurred(m)
	a = m.M
	if zX == 0 {
		goto e1
	}
	Sl = m.G11
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)))
	Sn = m.Env.PyErr_GivenExceptionMatches(m, zX, Sm)
	a = m.M
	if Sn != 0 {
		goto lf
	}
	Bb = l1
	Bc = b + 228
	Bd = 173
	goto e0
e1:
	zY = Fn8355(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = zY
	if zY != 0 {
		goto g9
	}
	aq = l1
	aE = 173
	goto n
lf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e1
ha:
	z2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z2 == 0 {
		goto e2
	}
	Sq = m.G11
	Sr = *(*int32)(unsafe.Add(a, uint32(Sq)))
	Ss = m.Env.PyErr_GivenExceptionMatches(m, z2, Sr)
	a = m.M
	if Ss != 0 {
		goto lg
	}
	aq = l1
	aE = 173
	goto n
e2:
	z3 = Fn8355(m, mU)
	a = m.M
	if z3 != 0 {
		aM = z3
		goto c4
	}
	aq = l1
	aE = 173
	goto n
lg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e2
hb:
	mV = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	z4 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < z4 {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = z4 + 1
lh:
	z5 = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < z5 {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = z5 + 1
li:
	z6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < z6 {
		goto e3
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = z7
	if z7 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
e3:
	cY = mW
	z8 = b + 144
	z9 = 1
	goto hc
hd:
	mX = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	W = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if W == ah {
		c0 = mX
		goto F
	}
	if W == aC {
		c0 = mX
		goto F
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+84))
	if -1 < Sy {
		goto e4
	}
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if Sz&64 == 0 {
		goto e4
	}
	if aC == 0 {
		goto lj
	}
	cZ = 1
	if W == aC {
		ai = cZ
		goto f
	}
	if W == ah {
		ai = cZ
		goto f
	}
	mY = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if mY != 0 {
		goto lk
	}
	mZ = W
ll:
	if mZ == 0 {
		goto lm
	}
	Af = *(*int32)(unsafe.Add(a, uint32(mZ)+128))
	if Af != aC {
		mZ = Af
		goto ll
	}
	ai = cZ
f:
	fQ = ai
bR:
	c0 = base.B2i32(fQ == 0)
F:
	Ao = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ao {
		goto e5
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Ap
	if Ap != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Aq = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Aq {
		goto e6
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Ar
	if Ar != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
e6:
	As = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = As
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fS == As {
		goto e7
	}
	SF = *(*int32)(unsafe.Add(a, uint32(fS)+20))
	if SF == bK {
		goto e7
	}
	SG = m.Env.PyException_SetTraceback(m, fS, bK)
	a = m.M
e7:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = fS
	if fT == 0 {
		goto bS
	}
	At = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < At {
		goto bS
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Au
	if Au != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bS:
	if fR == 0 {
		goto bT
	}
	Av = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Av {
		goto bT
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Aw
	if Aw != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bT:
	if bK == 0 {
		goto bU
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Ax {
		goto bU
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = Ay
	if Ay != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bU:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = m9
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m9
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = m9
	if c0 != 0 {
		goto ln
	}
	Az = m.G1
	Fn8352(m, Az+92054, ae, Az+1148)
	a = m.M
	Fn8458(m, l1, b+232, b+224, b+220)
	a = m.M
	AA = m.Env.PyThreadState_Get(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fV == 0 {
		goto e8
	}
	SH = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	if SH == bL {
		goto e8
	}
	SI = m.Env.PyException_SetTraceback(m, fV, bL)
	a = m.M
e8:
	fW = *(*int32)(unsafe.Add(a, uint32(AA)+88))
	*(*int32)(unsafe.Add(a, uint32(AA)+88)) = fV
	if fW == 0 {
		goto bV
	}
	AB = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < AB {
		goto bV
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = AC
	if AC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
bV:
	if fU == 0 {
		goto bW
	}
	AD = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < AD {
		goto bW
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = AE
	if AE != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bW:
	fX = 174
	fY = b + 220
	fZ = b + 224
	f0 = b + 232
	if bL == 0 {
		c5 = l1
		c6 = fY
		c7 = fZ
		c8 = fX
		c9 = f0
		goto G
	}
	AF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < AF {
		c5 = l1
		c6 = fY
		c7 = fZ
		c8 = fX
		c9 = f0
		goto G
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = AG
	if AG != 0 {
		c5 = l1
		c6 = fY
		c7 = fZ
		c8 = fX
		c9 = f0
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	c5 = l1
	c6 = fY
	c7 = fZ
	c8 = fX
	c9 = f0
G:
	Ba = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = Ba
	*(*int32)(unsafe.Add(a, uint32(c9))) = Ba
	Bb = c5
	Bc = c6
	Bd = c8
	goto e0
e4:
	SD = m.Env.PyErr_GivenExceptionMatches(m, W, aC)
	a = m.M
	if SD != 0 {
		c0 = mX
		goto F
	}
	SE = m.Env.PyErr_GivenExceptionMatches(m, W, ah)
	a = m.M
	c0 = base.B2i32(SE == 0)
	goto F
lj:
	Aj = 1
	if W == ah {
		ai = Aj
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if m4 == 0 {
		goto lo
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	if 1 <= Ak {
		goto lp
	}
	fQ = 0
	goto bR
lm:
	SA = m.G14
	if aC == SA {
		ai = cZ
		goto f
	}
	m3 = W
lq:
	if m3 == 0 {
		goto lr
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(m3)+128))
	if Ai != ah {
		m3 = Ai
		goto lq
	}
	ai = cZ
	goto f
lk:
	Ag = *(*int32)(unsafe.Add(a, uint32(mY)+8))
	if !(1 <= Ag) {
		fQ = 0
		goto bR
	}
	m0 = mY + 16
	m1 = Ag + -1
ls:
	Ah = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = base.B2i32(Ah == aC) | base.B2i32(Ah == ah)
	if m2 != 0 {
		ai = m2
		goto f
	}
	if m1 != 0 {
		m0 = m0 + 4
		m1 = m1 + -1
		goto ls
	}
	ai = m2
	goto f
lr:
	SB = m.G14
	fQ = base.B2i32(ah == SB)
	goto bR
lo:
	m7 = W
lt:
	if m7 == 0 {
		goto lu
	}
	An = *(*int32)(unsafe.Add(a, uint32(m7)+128))
	if An != ah {
		m7 = An
		goto lt
	}
	ai = Aj
	goto f
lp:
	m5 = m4 + 16
	m6 = Ak + -1
lv:
	Al = *(*int32)(unsafe.Add(a, uint32(m5)))
	Am = base.B2i32(Al == ah)
	if Al == ah {
		ai = Am
		goto f
	}
	if m6 != 0 {
		m5 = m5 + 4
		m6 = m6 + -1
		goto lv
	}
	ai = Am
	goto f
lu:
	SC = m.G14
	ai = base.B2i32(ah == SC)
	goto f
ln:
	AH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	SJ = m.G70
	if AH == 0 {
		aq = l1
		aE = ae
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(AH)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(SJ)))
	if a1 == aD {
		goto lw
	}
	SK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	AI = *(*int32)(unsafe.Add(a, uint32(SK)+84))
	if AI&67108864 == 0 {
		goto lx
	}
	SL = Fn8469(m, a1, aD)
	a = m.M
	ne = SL
e9:
	if ne == 0 {
		aq = l1
		aE = ae
		goto n
	}
lw:
	AP = m.G1
	Fn8352(m, AP+92054, ae, AP+1148)
	a = m.M
	Fn8458(m, l1, b+220, b+224, b+232)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(b)+224))
	AQ = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < AQ {
		AR = nf
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(nf))) = AQ + 1
	SS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	AR = SS
ly:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = AR
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c2
	AS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < AS {
		goto lz
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = AS + 1
lz:
	AT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = AT
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c2
	ST = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[63])))
	SV = m.Env.PyObject_VectorcallMethod(m, SU, b+144, int32(-2147483647), AT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = SV
	Fn8336(m, c2)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if f1 != 0 {
		goto lA
	}
	f3 = 176
bX:
	c4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = br
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, S4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = br
	Fn8336(m, br)
	a = m.M
	Fn8336(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, S5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = br
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, S6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	Fn8470(m, c4, b+188, b+176, b+172)
	a = m.M
	Fn8458(m, c4, b+200, b+180, b+184)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A8 = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < A8 {
		goto fa
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = A9
	if A9 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
fa:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f4
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	S8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	S9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8459(m, c4, S7, S8, S9)
	a = m.M
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8380(m, c4, Ta, Tb, Tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f4
	c5 = c4
	c6 = b + 172
	c7 = b + 176
	c8 = f3
	c9 = b + 188
	goto G
lx:
	SM = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+84))
	if -1 < SN {
		goto H
	}
	if -1 < AI {
		goto H
	}
	SO = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if SO&1073741824 == 0 {
		goto H
	}
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if SP&64 == 0 {
		goto H
	}
	AJ = 1
	if a1 == aD {
		c1 = AJ
		goto t
	}
	na = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if na == 0 {
		goto lB
	}
	AK = *(*int32)(unsafe.Add(a, uint32(na)+8))
	if 1 <= AK {
		goto lC
	}
	AO = 0
lD:
	ne = AO
	goto e9
H:
	SR = m.Env.PyErr_GivenExceptionMatches(m, a1, aD)
	a = m.M
	ne = SR
	goto e9
t:
	AO = c1
	goto lD
lB:
	nd = a1
lE:
	if nd == 0 {
		goto lF
	}
	AN = *(*int32)(unsafe.Add(a, uint32(nd)+128))
	if AN != aD {
		nd = AN
		goto lE
	}
	c1 = AJ
	goto t
lC:
	nb = na + 16
	nc = AK + -1
lG:
	AL = *(*int32)(unsafe.Add(a, uint32(nb)))
	AM = base.B2i32(AL == aD)
	if AL == aD {
		c1 = AM
		goto t
	}
	if nc != 0 {
		nb = nb + 4
		nc = nc + -1
		goto lG
	}
	c1 = AM
	goto t
lF:
	SQ = m.G14
	c1 = base.B2i32(aD == SQ)
	goto t
lA:
	AU = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < AU {
		goto fb
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = AV
	if AV != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
fb:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ng
	nh = 177
	SW = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[12])))
	a2 = Fn8347(m, SX)
	a = m.M
	if a2 == ng {
		f3 = nh
		goto bX
	}
	SY = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	SZ = m.G43
	if SY == SZ {
		goto lH
	}
	nj = ng
	c3 = a2
	A0 = b + 148
	A1 = -2147483647
lI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nj
	S0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S1
	S2 = Fn8349(m, c3, A0, A1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S2
	Fn8336(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	A2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < A2 {
		goto fc
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = A3
	if A3 != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
fc:
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if A4 == 0 {
		f3 = nh
		goto bX
	}
	A5 = 0
	S3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn8385(m, A4, A5, A5, S3)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(b)+208))
	A6 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < A6 {
		goto fd
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = A7
	if A7 != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	f3 = nh
	goto bX
lH:
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f2
	ni = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	AW = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < AW {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = AW + 1
lJ:
	AX = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < AX {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(ni))) = AX + 1
lK:
	AY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < AY {
		goto fe
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = AZ
	if AZ != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
fe:
	nj = f2
	c3 = ni
	A0 = b + 144
	A1 = 2
	goto lI
gZ:
	Bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Bn == 0 {
		goto ff
	}
	Tg = m.G11
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)))
	Ti = m.Env.PyErr_GivenExceptionMatches(m, Bn, Th)
	a = m.M
	if Ti != 0 {
		goto lL
	}
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Bo
	g = l0
	i = l1
	n = Bo
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 124
	goto a
ff:
	Bp = Fn8355(m, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Bp
	if Bp == 0 {
		goto cm
	}
	goto g1
lL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ff
g2:
	Tm = m.Env.PyObject_GetAttr(m, nn, Bq)
	a = m.M
	no = Tm
	goto g3
g4:
	bM = *(*int32)(unsafe.Add(a, uint32(np)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bM
	nq = *(*int32)(unsafe.Add(a, uint32(np)+8))
	Bt = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Bt {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = Bt + 1
lM:
	Bu = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Bu {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(nq))) = Bu + 1
lN:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nq
	ns = 3
	nt = b + 144
	Bv = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Bv {
		a3 = bM
		gd = ns
		ge = nt
		goto aU
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = Bw
	if Bw != 0 {
		a3 = bM
		gd = ns
		ge = nt
		goto aU
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
	a3 = bM
	gd = ns
	ge = nt
	goto aU
g5:
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[50])))
	bN = Fn8347(m, Ty)
	a = m.M
	if bN == 0 {
		g = l0
		i = l1
		n = nx
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = 126
		goto a
	}
	Tz = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[51])))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+68))
	TA = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	BM = *(*int32)(unsafe.Add(a, uint32(TA)+72))
	if BM == 0 {
		goto lO
	}
	TB = m.T0[BM].(func(*base.Module, int32, int32) int32)(m, ny, BL)
	a = m.M
	nz = TB
lP:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nz
	if nz != 0 {
		goto lQ
	}
	g = l0
	i = l1
	n = bN
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 126
	goto a
lO:
	TC = m.Env.PyObject_GetAttr(m, ny, BL)
	a = m.M
	nz = TC
	goto lP
lQ:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	TD = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	TE = m.G43
	if TD != TE {
		db = 0
		gg = -2147483646
		gh = bF
		goto bY
	}
	bO = *(*int32)(unsafe.Add(a, uint32(nA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bO
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	BN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < BN {
		goto lR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = BN + 1
lR:
	BO = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < BO {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(nB))) = BO + 1
lS:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nB
	nD = 3
	nE = b + 144
	BP = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < BP {
		db = bO
		gg = nD
		gh = nE
		goto bY
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = BQ
	if BQ != 0 {
		db = bO
		gg = nD
		gh = nE
		goto bY
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
	db = bO
	gg = nD
	gh = nE
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = db
	TF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = TF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bN
	TG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	TH = Fn8349(m, TG, gh, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = TH
	Fn8336(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	BR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < BR {
		goto fg
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = BS
	if BS != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fg:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	BT = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < BT {
		goto fh
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = BU
	if BU != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
fh:
	BV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = BV
	nG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	BW = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < BW {
		goto fi
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = BX
	if BX != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	TI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if TI == 0 {
		g = l0
		i = l1
		n = BV
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = 126
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	TJ = *(*int32)(unsafe.Add(a, uint32(nH)+4))
	TK = m.G43
	if TJ != TK {
		gi = -2147483647
		gj = bF
		goto bZ
	}
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	BY = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < BY {
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(nI))) = BY + 1
lT:
	BZ = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < BZ {
		goto lU
	}
	*(*int32)(unsafe.Add(a, uint32(nJ))) = BZ + 1
lU:
	nK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nJ
	nL = 2
	nM = b + 144
	B0 = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < B0 {
		gi = nL
		gj = nM
		goto bZ
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = B1
	if B1 != 0 {
		gi = nL
		gj = nM
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
	gi = nL
	gj = nM
bZ:
	TL = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = TL
	TM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = TM
	TN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	TO = Fn8349(m, TN, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = TO
	TP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, TP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	nN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	B2 = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < B2 {
		goto fj
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = B3
	if B3 != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	nO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	B4 = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < B4 {
		goto fk
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = B5
	if B5 != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
fk:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nP
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if B6 == nP {
		g = l0
		i = l1
		n = nP
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = BJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B6
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[65])))
	dc = Fn8347(m, TR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dc
	B7 = 131
	if dc == gk {
		g = l0
		i = l1
		n = gk
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = B7
		goto a
	}
	TS = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	TT = m.G43
	if TS != TT {
		gl = -2147483648
		gm = bF
		goto b0
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	B8 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < B8 {
		goto lV
	}
	*(*int32)(unsafe.Add(a, uint32(nQ))) = B8 + 1
lV:
	B9 = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < B9 {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(nR))) = B9 + 1
lW:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nR
	nT = 1
	nU = b + 144
	Ca = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < Ca {
		gl = nT
		gm = nU
		goto b0
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = Cb
	if Cb != 0 {
		gl = nT
		gm = nU
		goto b0
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
	gl = nT
	gm = nU
b0:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nV
	TU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = TU
	TV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	TW = Fn8349(m, TV, gm, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = TW
	TX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, TX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Cc = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < Cc {
		goto fl
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = Cd
	if Cd != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
fl:
	Ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ce
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if Cf == Ce {
		g = l0
		i = l1
		n = nV
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = B7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Cf
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nX
	nY = m.Env.PyList_New(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nY
	if nY == 0 {
		g = l0
		i = l1
		n = nX
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = 132
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
lX:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	TY = m.G31
	if dd == TY {
		goto fm
	}
	TZ = m.G30
	if dd == TZ {
		goto fm
	}
	T1 = m.G5
	if dd != T1 {
		goto lY
	}
fm:
	T2 = m.G31
	Ci = base.B2i32(dd == T2)
lZ:
	if Ci == 0 {
		goto fn
	}
	gn = 0
	T3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	nZ = Fn8471(m, T3, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nZ
	de = 134
	if nZ == gn {
		g = l0
		i = l1
		n = gn
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = de
		goto a
	}
	Cj = Fn8471(m, nZ, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Cj
	if Cj == 0 {
		g = l0
		i = l1
		n = gn
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = de
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Ck = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Ck {
		goto fo
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = Cl
	if Cl != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
fo:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n1
	T4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Cm = Fn8472(m, T4, T5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Cm
	if Cm == n1 {
		g = l0
		i = l1
		n = n1
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = de
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Cn = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < Cn {
		goto fp
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = Co
	if Co != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
fp:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n3
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[66])))
	n4 = Fn8347(m, T7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n4
	if n4 == n3 {
		g = l0
		i = l1
		n = n3
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = de
		goto a
	}
	Cp = 0
	T8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Cq = Fn8473(m, T8, n4)
	a = m.M
	if Cq < Cp {
		g = l0
		i = l1
		n = Cp
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = de
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Cr = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < Cr {
		goto fq
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = Cs
	if Cs != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ct = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < Ct {
		goto fr
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Cu
	if Cu != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if Cq != 0 {
		goto fn
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gp
	Cv = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Cv {
		Cw = gp
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = Cv + 1
	T9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Cw = T9
l0:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Cw
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[67])))
	Uc = m.Env.PyObject_VectorcallMethod(m, Ub, b+144, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Uc
	Ud = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn8336(m, Ud)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bs
	a4 = 137
	aN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aN == bs {
		g = l0
		i = l1
		n = bs
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = a4
		goto a
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Ue = m.G21
	if Cx == Ue {
		goto l1
	}
	Uf = m.G20
	if Cx != Uf {
		goto l2
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if Cy != 2 {
		df = Cy
		goto fs
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(Cz)))
	CA = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < CA {
		CB = Cz
		goto l3
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = CA + 1
	Ug = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	CB = Ug
l3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(CB)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < CC {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = CC + 1
l4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n8
ft:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	CI = *(*int32)(unsafe.Add(a, uint32(oc)))
	if CI <= 1073741823 {
		goto l5
	}
	dg = b + 220
I:
	C1 = 0
	*(*int32)(unsafe.Add(a, uint32(dg))) = C1
	Ux = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Uy
	Fn8336(m, Ux)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Uz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Uz
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C1
	C2 = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < C2 {
		goto fu
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = C3
	if C3 != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
fu:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gq
	C4 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < C4 {
		C5 = gq
		goto l6
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = C4 + 1
	UA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	C5 = UA
l6:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C5
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[63])))
	UD = m.Env.PyObject_VectorcallMethod(m, UC, b+144, int32(-2147483647), gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = UD
	UE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, UE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if gs != 0 {
		goto l7
	}
	g = l0
	i = l1
	n = gr
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 138
	goto a
l8:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[2])))
	di = Fn8347(m, UP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = di
	dj = 142
	if di == dh {
		g = l0
		i = l1
		n = dh
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = dj
		goto a
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(di)+4))
	UR = m.G43
	if UQ != UR {
		gv = -2147483648
		gw = bF
		goto b1
	}
	om = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = om
	on = *(*int32)(unsafe.Add(a, uint32(di)+8))
	Dd = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < Dd {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(om))) = Dd + 1
l9:
	De = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < De {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(on))) = De + 1
ma:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = on
	op = 1
	oq = b + 144
	Df = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < Df {
		gv = op
		gw = oq
		goto b1
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = Dg
	if Dg != 0 {
		gv = op
		gw = oq
		goto b1
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
	gv = op
	gw = oq
b1:
	US = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = US
	UT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = UT
	UU = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dk
	if dk == 0 {
		g = l0
		i = l1
		n = dh
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = dj
		goto a
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Dh {
		Di = dk
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = Dh + 1
	UV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Di = UV
mb:
	UW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	UX = m.Env.PyObject_Vectorcall(m, UW, gw, gv, Di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = UX
	UY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, UY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	or = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Dj = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < Dj {
		goto fv
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = Dk
	if Dk != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	os = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Dl = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < Dl {
		goto fw
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = Dm
	if Dm != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fw:
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if Do == Dn {
		g = l0
		i = l1
		n = dh
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = dj
		goto a
	}
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[4])))
	bt = Fn8460(m, Do, U0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bt
	if bt == 0 {
		aP = dj
		goto h
	}
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Dp
	U1 = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	U3 = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[5])))
	dl = Fn8460(m, U2, U3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dl
	if dl == Dp {
		goto cQ
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	U5 = m.G43
	if U4 == U5 {
		goto mc
	}
	gx = -2147483648
	gy = bF
b2:
	Du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Du
	U6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U6
	U7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	U8 = Fn8349(m, U7, gy, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U8
	U9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn8336(m, U9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Du
	oy = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Dv = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < Dv {
		goto fx
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = Dw
	if Dw != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
fx:
	Dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Dx
	gz = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gz == Dx {
		goto cQ
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Dy {
		goto fy
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Dz
	if Dz != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
fy:
	oz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	DA = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < DA {
		goto fz
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = DB
	if DB != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Fn8465(m, l1, b+200, b+196, b+192)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oB
	DC = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < DC {
		gA = oz
		a5 = r
		a6 = q
		a7 = s
		a8 = t
		dm = bt
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = DC + 1
	gA = oz
	a5 = r
	a6 = q
	a7 = s
	a8 = t
	dm = bt
	goto aS
lY:
	Cg = 0
	Ch = m.Env.PyObject_IsTrue(m, dd)
	a = m.M
	if Cg <= Ch {
		Ci = Ch
		goto lZ
	}
	g = l0
	i = l1
	n = Cg
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 133
	goto a
fn:
	goto l8
fA:
	m.Env.X_Py_Dealloc(m, C0)
	a = m.M
	dg = CZ
	goto I
l5:
	CX = CI + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = CX
	CY = b + 220
	if CX != 0 {
		dg = CY
		goto I
	}
	CZ = CY
	C0 = oc
	goto fA
l2:
	CJ = m.Env.PyObject_GetIter(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = CJ
	if CJ == 0 {
		g = l0
		i = l1
		n = bs
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = a4
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+220))
	CK = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < CK {
		goto fB
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = CL
	if CL != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
fB:
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oe
	CM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Uo = *(*int32)(unsafe.Add(a, uint32(CM)+4))
	of = *(*int32)(unsafe.Add(a, uint32(Uo)+112))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, CM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = og
	if og == oe {
		CO = oe
		goto md
	}
	Up = *(*int32)(unsafe.Add(a, uint32(b)+216))
	CN = m.T0[of].(func(*base.Module, int32) int32)(m, Up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = CN
	if CN != 0 {
		goto me
	}
	CO = 1
md:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	CP = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < CP {
		goto fC
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = CQ
	if CQ != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
fC:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oi
	Uq = Fn8463(m)
	a = m.M
	if Uq != 0 {
		g = l0
		i = l1
		n = oi
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CO
	CR = m.G1
	if og != 0 {
		goto mf
	}
	CS = 30434
mg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CR + CS
	Ur = m.G25
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)))
	Ut = m.Env.PyErr_Format(m, Us, CR+59554, b+80)
	a = m.M
	g = l0
	i = l1
	n = oi
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = a4
	goto a
mh:
	oa = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oa
	CG = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < CG {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(oa))) = CG + 1
mi:
	ob = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ob
	CH = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < CH {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ob))) = CH + 1
	goto ft
fs:
	if df < 3 {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	Uh = m.G1
	Ui = m.G25
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)))
	Uk = m.Env.PyErr_Format(m, Uj, Uh+123429, b+48)
	a = m.M
	g = l0
	i = l1
	n = bs
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = a4
	goto a
l1:
	CD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if CD == 2 {
		goto mh
	}
	df = CD
	goto fs
mj:
	n9 = 0
	if df < n9 {
		g = l0
		i = l1
		n = n9
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = df
	CE = m.G1
	if df != 0 {
		goto mk
	}
	CF = 30434
ml:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CE + CF
	Ul = m.G25
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)))
	Un = m.Env.PyErr_Format(m, Um, CE+59554, b+64)
	a = m.M
	g = l0
	i = l1
	n = n9
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = a4
	goto a
mk:
	CF = 123923
	goto ml
me:
	CT = 0
	Uu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Uv = m.T0[of].(func(*base.Module, int32) int32)(m, Uu)
	a = m.M
	Uw = Fn8464(m, Uv)
	a = m.M
	if Uw < CT {
		g = l0
		i = l1
		n = CT
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = a4
		goto a
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	CU = *(*int32)(unsafe.Add(a, uint32(oj)))
	if CU <= 1073741823 {
		goto mm
	}
	dg = b + 216
	goto I
mf:
	CS = 123923
	goto mg
mm:
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = CV
	CW = b + 216
	if CV == 0 {
		CZ = CW
		C0 = oj
		goto fA
	}
	dg = CW
	goto I
l7:
	C6 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < C6 {
		goto fD
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = C7
	if C7 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gt
	C8 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < C8 {
		C9 = gt
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = C8 + 1
	UF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	C9 = UF
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C9
	UG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = UG
	ol = 0
	UH = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[49])))
	UJ = m.Env.PyObject_VectorcallMethod(m, UI, b+144, int32(-2147483646), ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = UJ
	UK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn8336(m, UK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ol
	gu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if gu == 0 {
		g = l0
		i = l1
		n = ol
		d = b
		f = c
		j = r
		h = q
		k = s
		l = t
		p = 139
		goto a
	}
	Da = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Da {
		goto fE
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Db
	if Db != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
fE:
	Dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Dc
	UL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	UM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	UN = Fn8474(m, UL, UM)
	a = m.M
	if UN != -1 {
		goto lX
	}
	g = l0
	i = l1
	n = Dc
	d = b
	f = c
	j = r
	h = q
	k = s
	l = t
	p = 140
	goto a
mc:
	ot = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	Dq = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < Dq {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(ot))) = Dq + 1
mo:
	Dr = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < Dr {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(ou))) = Dr + 1
mp:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ou
	ow = 1
	ox = b + 144
	Ds = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < Ds {
		gx = ow
		gy = ox
		goto b2
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = Dt
	if Dt != 0 {
		gx = ow
		gy = ox
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
	gx = ow
	gy = ox
	goto b2
gU:
	DT = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < DT {
		goto fF
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = DU
	if DU != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fF:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = do
	Vk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8336(m, Vk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = do
	Vl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8336(m, Vl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = do
	Vm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8336(m, Vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	if dm == do {
		aj = a5
		ak = a6
		al = a7
		am = a8
		goto A
	}
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[0])))
	dp = Fn8387(m, dm, Vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	DV = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < DV {
		goto fG
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = DW
	if DW != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
fG:
	DX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = DX
	if dp != 0 {
		goto gQ
	}
	g = l0
	i = l1
	n = DX
	d = b
	f = c
	j = a5
	h = a6
	k = a7
	l = a8
	p = 142
	goto a
gY:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a5
	Vg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Vg
	Vh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Vh
	Vi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Vi
	Vj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Vj
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gB + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gG == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	DR = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < DR {
		goto b3
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = DS
	if DS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ap = b
	goto e
gR:
	VC = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	oK = VC
	goto gS
gx:
	Eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Eg == 0 {
		goto fH
	}
	VS = m.G11
	VT = *(*int32)(unsafe.Add(a, uint32(VS)))
	VU = m.Env.PyErr_GivenExceptionMatches(m, Eg, VT)
	a = m.M
	if VU != 0 {
		goto mq
	}
	Eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Eh
	dI = l0
	dJ = l1
	dK = Eh
	dL = b
	dM = c
	dN = aj
	dO = ak
	dP = al
	dQ = am
	goto q
fH:
	Ei = Fn8355(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ei
	if Ei == 0 {
		goto v
	}
	goto gz
mq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fH
gA:
	Ej = 0
	Ek = m.Env.PyObject_IsTrue(m, dq)
	a = m.M
	if Ek < Ej {
		dI = l0
		dJ = l1
		dK = Ej
		dL = b
		dM = c
		dN = aj
		dO = ak
		dP = al
		dQ = am
		goto q
	}
	El = Ek
	goto gB
gC:
	gN = V0
	goto gD
gF:
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(oO)+8))
	En = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < En {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(oP))) = En + 1
mr:
	Eo = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < Eo {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(oQ))) = Eo + 1
ms:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oQ
	oS = 1
	oT = b + 144
	Ep = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < Ep {
		gO = oT
		gP = oS
		goto aM
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = Eq
	if Eq != 0 {
		gO = oT
		gP = oS
		goto aM
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
	gO = oT
	gP = oS
	goto aM
gH:
	oX = m.T0[ED].(func(*base.Module, int32, int32, int32) int32)(m, bv, oW, EB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oX
	if oX == 0 {
		goto v
	}
	bP = oX
	goto gJ
gK:
	gR = m.T0[EJ].(func(*base.Module, int32, int32, int32) int32)(m, bw, EF, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gR
	if gR == 0 {
		goto aI
	}
	Wb = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	oY = gR
	EL = Wb
	goto gM
gN:
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(oY)+12))
	EM = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < EM {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = EM + 1
mt:
	EN = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < EN {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(oZ))) = EN + 1
mu:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oZ
	o1 = 1
	o2 = b + 144
	EO = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < EO {
		a9 = dr
		gS = o2
		gT = o1
		goto aO
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = EP
	if EP != 0 {
		a9 = dr
		gS = o2
		gT = o1
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
	a9 = dr
	gS = o2
	gT = o1
	goto aO
gO:
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Wn
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aj
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Wo
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ds
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Wp
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bP
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Wq
	Wr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Wr
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Ws
	Fn8373(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	ap = b
	goto e
gv:
	o8 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	E4 = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < E4 {
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(o8))) = E4 + 1
mv:
	E5 = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < E5 {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(o9))) = E5 + 1
mw:
	pa = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = o9
	pb = 3
	pc = e + 144
	E6 = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < E6 {
		gV = pc
		gW = pb
		goto aK
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = E7
	if E7 != 0 {
		gV = pc
		gW = pb
		goto aK
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
	gV = pc
	gW = pb
	goto aK
gw:
	if Fi != 1 {
		goto cu
	}
	Fj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = Fj
	Fk = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[1])))
	ph = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[65])))
	WC = *(*int32)(unsafe.Add(a, uint32(ph)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, WB, ph, WC)
	a = m.M
	if du == Fj {
		goto mx
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Fl {
		goto my
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = Fl + 1
my:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = du
	gY = du
	goto cB
mx:
	Fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fm == 0 {
		goto fI
	}
	WD = m.G11
	WE = *(*int32)(unsafe.Add(a, uint32(WD)))
	WF = m.Env.PyErr_GivenExceptionMatches(m, Fm, WE)
	a = m.M
	if WF != 0 {
		goto mz
	}
	Hn = P
	Ho = X
	Hp = e + 208
	Hq = e
	Hr = R
	Hs = an
	Ht = S
	Hu = T
	Hv = U
	Hw = 188
	goto cs
fI:
	pi = Fn8355(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = pi
	if pi != 0 {
		gY = pi
		goto cB
	}
	ar = P
	Y = X
	u = e
	as = R
	at = an
	au = S
	av = T
	aw = U
	bB = 188
	goto j
mz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fI
gp:
	pj = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	Fq = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < Fq {
		goto mA
	}
	*(*int32)(unsafe.Add(a, uint32(pj))) = Fq + 1
mA:
	Fr = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < Fr {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(pk))) = Fr + 1
mB:
	pl = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = pk
	pm = 1
	pn = e + 144
	Fs = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < Fs {
		gZ = pn
		g0 = pm
		goto aG
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = Ft
	if Ft != 0 {
		gZ = pn
		g0 = pm
		goto aG
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
	gZ = pn
	g0 = pm
	goto aG
gr:
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ba
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bx
	FE = 0
	g4 = m.Env.PyObject_VectorcallMethod(m, WY, e+144, int32(-2147483646), FE)
	a = m.M
	if g4 == FE {
		ar = P
		Y = X
		u = e
		as = R
		at = an
		au = S
		av = T
		aw = U
		bB = g2
		goto j
	}
	FF = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < FF {
		goto y
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = FG
	if FG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto y
cD:
	WW = m.Env.PyList_Append(m, bx, ba)
	a = m.M
	if WW < 0 {
		ar = P
		Y = X
		u = e
		as = R
		at = an
		au = S
		av = T
		aw = U
		bB = g2
		goto j
	}
	goto y
gl:
	W3 = m.G1
	W4 = m.Env.Py_EnterRecursiveCall(m, W3+19374)
	a = m.M
	if W4 != 0 {
		goto fJ
	}
	FT = m.T0[FS].(func(*base.Module, int32, int32, int32) int32)(m, bQ, FR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if FT != 0 {
		by = FT
		goto cv
	}
	W5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if W5 != 0 {
		goto fJ
	}
	W6 = m.G1
	W7 = m.G12
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)))
	m.Env.PyErr_SetString(m, W8, W6+55649)
	a = m.M
fJ:
	by = 0
	goto cv
gm:
	Xd = m.G1
	Xe = m.Env.Py_EnterRecursiveCall(m, Xd+19374)
	a = m.M
	if Xe != 0 {
		goto fK
	}
	Ga = m.T0[F9].(func(*base.Module, int32, int32, int32) int32)(m, S, F8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Ga != 0 {
		bz = Ga
		goto cy
	}
	Xf = m.Env.PyErr_Occurred(m)
	a = m.M
	if Xf != 0 {
		goto fK
	}
	Xg = m.G1
	Xh = m.G12
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)))
	m.Env.PyErr_SetString(m, Xi, Xg+55649)
	a = m.M
fK:
	bz = 0
	goto cy
gn:
	*(*int32)(unsafe.Add(a, uint32(R)+100)) = pu
	*(*int64)(unsafe.Add(a, uint32(R)+92)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if g9 == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	Gh = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Gh {
		goto b4
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Gi
	if Gi != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = 10
	ap = e
	goto e
gg:
	pv = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	GK = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < GK {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(pv))) = GK + 1
mC:
	dE = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if dE != 0 {
		goto mD
	}
	pw = 0
fL:
	bU = pw
	bV = pv
	px = aO
	goto gh
mD:
	GL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < GL {
		pw = dE
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = GL + 1
	pw = dE
	goto fL
gi:
	if GN != 1 {
		goto mE
	}
	GO = 0
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = GO
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[65])))
	dF = Fn8347(m, Xo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = dF
	hk = 188
	if dF == GO {
		dG = hk
		goto w
	}
	Xp = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	Xq = m.G43
	if Xp == Xq {
		goto mF
	}
	hl = o + 148
	hm = -2147483648
b5:
	GT = 0
	*(*int32)(unsafe.Add(a, uint32(o)+148)) = GT
	Xr = *(*int32)(unsafe.Add(a, uint32(o)+208))
	*(*int32)(unsafe.Add(a, uint32(o)+144)) = Xr
	Xs = *(*int32)(unsafe.Add(a, uint32(o)+224))
	Xt = Fn8349(m, Xs, hl, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+232)) = Xt
	Xu = *(*int32)(unsafe.Add(a, uint32(o)+208))
	Fn8336(m, Xu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = GT
	pD = *(*int32)(unsafe.Add(a, uint32(o)+224))
	GU = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < GU {
		goto fM
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = GV
	if GV != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
fM:
	GW = 0
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = GW
	Xv = *(*int32)(unsafe.Add(a, uint32(o)+232))
	if Xv == GW {
		dG = hk
		goto w
	}
	pE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = pE
	if pE == 0 {
		dG = hk
		goto w
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	GX = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < GX {
		hn = pE
		GY = pF
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(pF))) = GX + 1
	Xw = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	Xx = *(*int32)(unsafe.Add(a, uint32(o)+224))
	hn = Xx
	GY = Xw
mG:
	Xy = *(*int32)(unsafe.Add(a, uint32(o)+232))
	*(*int32)(unsafe.Add(a, uint32(hn)+20)) = Xy
	*(*int32)(unsafe.Add(a, uint32(hn)+16)) = GY
	*(*int32)(unsafe.Add(a, uint32(o)+232)) = 0
	Xz = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	XA = Fn8475(m, Xz, hn)
	a = m.M
	if XA == -1 {
		dG = hk
		goto w
	}
	pG = *(*int32)(unsafe.Add(a, uint32(o)+224))
	GZ = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < GZ {
		goto fN
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = G2
	if G2 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = 0
mE:
	G3 = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	ho = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(G3))) = px
	if ho == 0 {
		goto b6
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < G6 {
		goto b6
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = G7
	if G7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
b6:
	if bV == 0 {
		goto b7
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < G8 {
		goto b7
	}
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Ha
	if Ha != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
b7:
	if bU == 0 {
		goto b8
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Hb {
		goto b8
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = Hc
	if Hc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b8:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+184))
	hp = *(*int32)(unsafe.Add(a, uint32(o)+176))
	hq = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if hq == 0 {
		goto fO
	}
	XB = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	if XB == bW {
		goto fO
	}
	XC = m.Env.PyException_SetTraceback(m, hq, bW)
	a = m.M
fO:
	hr = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	*(*int32)(unsafe.Add(a, uint32(bA)+88)) = hq
	if hr == 0 {
		goto b9
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Hd {
		goto b9
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = He
	if He != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
b9:
	if hp == 0 {
		goto ca
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Hf {
		goto ca
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Hg
	if Hg != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
ca:
	if bW == 0 {
		goto cb
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Hh {
		goto cb
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Hi
	if Hi != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cb:
	Hj = 0
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = Hj
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = Hj
	Hl = 185
	goto gj
mF:
	py = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	GP = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < GP {
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(py))) = GP + 1
mH:
	GQ = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < GQ {
		goto mI
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = GQ + 1
mI:
	pA = *(*int32)(unsafe.Add(a, uint32(o)+224))
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = pz
	pB = 1
	pC = o + 144
	GR = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < GR {
		hl = pC
		hm = pB
		goto b5
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = GS
	if GS != 0 {
		hl = pC
		hm = pB
		goto b5
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
	hl = pC
	hm = pB
	goto b5
ge:
	X1 = *(*int32)(unsafe.Add(a, uint32(u)+208))
	Fn8336(m, X1)
	a = m.M
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = pJ
	X2 = *(*int32)(unsafe.Add(a, uint32(u)+224))
	Fn8336(m, X2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+224)) = pJ
	X3 = *(*int32)(unsafe.Add(a, uint32(u)+232))
	Fn8336(m, X3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+232)) = pJ
	X4 = *(*int32)(unsafe.Add(a, uint32(u)+192))
	X5 = *(*int32)(unsafe.Add(a, uint32(u)+204))
	X6 = *(*int32)(unsafe.Add(a, uint32(u)+172))
	Fn8459(m, Y, X4, X5, X6)
	a = m.M
	Fn8336(m, av)
	a = m.M
	Fn8336(m, at)
	a = m.M
	Fn8336(m, aw)
	a = m.M
	ao = ar
	b5 = Y
	ay = u
	dT = as
	az = au
	goto p
gb:
	XL = m.G1
	XM = m.Env.Py_EnterRecursiveCall(m, XL+19374)
	a = m.M
	if XM != 0 {
		goto fP
	}
	HU = m.T0[HT].(func(*base.Module, int32, int32, int32) int32)(m, bY, bX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if HU != 0 {
		ax = HU
		goto cn
	}
	XN = m.Env.PyErr_Occurred(m)
	a = m.M
	if XN != 0 {
		goto fP
	}
	XO = m.G1
	XP = m.G12
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)))
	m.Env.PyErr_SetString(m, XQ, XO+55649)
	a = m.M
fP:
	ax = 0
	goto cn
gc:
	XV = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	pH = XV
	goto gd
f9:
	Yc = m.G1
	Yd = m.Env.Py_EnterRecursiveCall(m, Yc+19374)
	a = m.M
	if Yd != 0 {
		goto fQ
	}
	Ix = m.T0[Iw].(func(*base.Module, int32, int32, int32) int32)(m, h, b1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Ix != 0 {
		pK = Ix
		goto ci
	}
	Ye = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ye != 0 {
		goto fQ
	}
	Yf = m.G1
	Yg = m.G12
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)))
	m.Env.PyErr_SetString(m, Yh, Yf+55649)
	a = m.M
fQ:
	pK = 0
	goto ci
ga:
	Yj = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = Yj
	IG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = IG
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = j
	Yk = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = Yk
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = IG
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = l
	Yl = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = Yl
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 8
	ap = d
	goto e
f7:
	Yq = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	pL = Yq
	goto f8
f4:
	Yy = m.G1
	Yz = m.Env.Py_EnterRecursiveCall(m, Yy+19374)
	a = m.M
	if Yz != 0 {
		goto fR
	}
	I9 = m.T0[I8].(func(*base.Module, int32, int32, int32) int32)(m, az, I7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if I9 != 0 {
		bC = I9
		goto cd
	}
	YA = m.Env.PyErr_Occurred(m)
	a = m.M
	if YA != 0 {
		goto fR
	}
	YB = m.G1
	YC = m.G12
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	m.Env.PyErr_SetString(m, YD, YB+55649)
	a = m.M
fR:
	bC = 0
	goto cd
f5:
	*(*int64)(unsafe.Add(a, uint32(dT)+92)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if hQ == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 0
	Jg = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < Jg {
		goto cc
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Jh
	if Jh != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = 9
	ap = ay
	goto e
}
func Fn8491(m *base.Module) int32 {
	a := m.M
	var aP, qN, b, gv, qO, d0, qP, bH, gw, gx, qQ, qR, qS, gy, d1, aQ int32
	var qT, gz, qU, gA, qV, qW, s, gB, gC, gD, gE, qX, d2, qY, bI, gF int32
	var gG, qZ, q0, q1, gH, d3, aR, q2, gI, q3, gJ, q4, q5, q, gK, gL int32
	var d4, gM, q6, d5, q7, bJ, gN, gO, q8, q9, ra, gP, d6, aS, rb, gQ int32
	var rc, gR, rd, re, d7, bK, gS, gT, bL, rf, rg, rh, aT, d8, gU, gV int32
	var gW, gX, ri, d9, rj, bM, gY, gZ, rk, rl, rm, g0, ea, cD, rn, g1 int32
	var ro, g2, rp, rq, g3, g4, g5, g6, eb, g7, g8, ec, g9, rr, ed, rs int32
	var bN, ha, hb, rt, ru, rv, hc, ee, aU, rw, hd, rx, he, ry, rz, ef int32
	var bO, hf, hg, hh, rA, eg, rB, hi, cE, eh, rC, rD, rE, hj, hk, rF int32
	var rG, ei, ej, ek, hl, hm, rH, hn, ho, hp, rI, el, rJ, bP, hq, hr int32
	var rK, rL, rM, hs, em, cF, rN, ht, hu, rO, hv, rP, rQ, hw, hx, en int32
	var hy, hz, eo, hA, hB, ep, hC, rR, eq, rS, bQ, hD, hE, rT, rU, rV int32
	var hF, er, aV, rW, hG, rX, hH, rY, rZ, aW, bR, hI, hJ, r0, es, r1 int32
	var hK, cG, et, r2, r3, r4, hL, hM, r5, r6, hN, cH, hO, hP, eu, hQ int32
	var hR, hS, r7, hT, r8, ev, r9, bS, hU, hV, sa, sb, sc, hW, ew, aX int32
	var sd, hX, hY, se, hZ, sf, sg, h0, h1, ex, h2, h3, h4, h5, h6, sh int32
	var h7, si, h8, sj, sk, aY, h9, ia, sl, ib, ic, sm, sn, id, bT, cI int32
	var ie, ig, ey, ih, ii, ez, ij, ik, bh, af, aZ, ak, y, Y, c, f int32
	var h, g, al, a0, so, il, sp, im, in, sq, io, sr, ip, iq, ag, ss int32
	var eA, a1, st, ir, eB, is, eC, it, su, bU, B, C, iu, iv, sv, eD int32
	var sw, bV, iw, ix, sx, sy, sz, eE, cJ, sA, iy, sB, iz, sC, sD, am int32
	var eF, iA, iB, iC, sE, iD, sF, iE, sG, sH, eG, sI, sJ, eH, bi, iF int32
	var iG, eI, eJ, iH, iI, cK, cL, cM, sK, sL, bj, cN, iJ, iK, eK, iL int32
	var iM, eL, iN, iO, iP, iQ, iR, iS, iT, iU, sM, sN, d, sO, iV, eM int32
	var iW, iX, iY, iZ, i0, i1, e, i2, i3, sP, bW, sQ, sR, eN, i4, i5 int32
	var i6, eO, i7, i8, sS, sT, sU, cO, i9, ja, jb, jc, sV, sW, sX, eP int32
	var sY, sZ, s0, s1, jd, av, s2, s3, s4, s5, s6, eQ, je, jf, jg, bX int32
	var s7, s8, s9, ta, jh, ji, jj, tb, tc, td, jk, a2, jl, te, jm, eR int32
	var jn, aw, jo, jp, bY, tf, tg, jq, eS, jr, js, eT, jt, ju, th, jv int32
	var ti, jw, tj, cP, tk, tl, tm, tn, to, bk, tp, tq, tr, ts, tt, jx int32
	var eU, jy, cQ, jz, bl, tu, jA, tv, jB, tw, jC, jD, tx, eV, ty, tz int32
	var tA, tB, tC, tD, tE, bZ, tF, tG, eW, tH, tI, tJ, tK, tL, tM, tN int32
	var jE, ax, tO, tP, tQ, tR, tS, eX, jF, jG, jH, tT, jI, tU, tV, jJ int32
	var jK, cR, jL, tW, jM, eY, jN, jO, b0, tX, tY, tZ, t0, jP, jQ, jR int32
	var t1, t2, t3, b1, jS, eZ, jT, aa, cS, t4, e0, bm, jU, t5, t6, jV int32
	var jW, an, t7, t8, aH, jX, t9, jY, ua, jZ, ub, uc, j0, j1, j2, j3 int32
	var j4, j5, x, ud, ue, b2, e1, uf, j6, ug, j7, uh, ui, a3, e2, j8 int32
	var j9, uj, uk, ka, ul, kb, kc, um, un, uo, up, kd, ke, uq, ur, us int32
	var aI, cT, ut, kf, uu, kg, uv, uw, e3, kh, ki, cU, kj, ux, kk, uy int32
	var uz, kl, ao, uA, e4, km, kn, uB, uC, uD, uE, ko, kp, kq, kr, ks int32
	var uF, b3, e5, uG, uH, b4, kt, uI, uJ, e6, e7, ku, kv, e8, e9, fa int32
	var kw, kx, cV, cW, uK, uL, uM, uN, ay, uO, fb, ky, kz, fc, aJ, uP int32
	var uQ, b5, cX, uR, kA, uS, kB, uT, uU, ap, fd, kC, kD, uV, uW, fe int32
	var bn, kE, kF, ff, fg, kG, kH, cY, a4, cZ, uX, kI, uY, b6, kJ, uZ int32
	var kK, u0, u1, fh, kL, kM, kN, kO, kP, bo, kQ, u2, kR, u3, kS, u4 int32
	var u5, a5, kT, kU, u6, u7, kV, b7, fi, kW, kX, c0, kY, kZ, u8, u9 int32
	var az, bp, va, k0, vb, k1, vc, vd, fj, k2, k3, fk, ve, vf, vg, vh int32
	var fl, k4, k5, c1, vi, vj, b8, vk, k6, vl, k7, vm, vn, aK, fm, k8 int32
	var k9, vo, vp, la, vq, lb, lc, c2, vr, vs, vt, vu, bq, br, a6, a7 int32
	var a8, fn, c3, c4, c5, b9, vv, vw, vx, vy, vz, vA, ld, fo, le, c6 int32
	var lf, bs, vB, lg, vC, lh, vD, li, lj, vE, fp, vF, vG, vH, vI, vJ int32
	var vK, vL, vM, vN, lk, ll, lm, ln, vO, lo, lp, vP, vQ, vR, c7, fq int32
	var fr, fs, c8, c9, da, db, dc, dd, de, lq, df, lr, ls, lt, dg, lu int32
	var lv, lw, dh, lx, ly, lz, di, lA, lB, lC, ft, vS, a9, aL, vT, lD int32
	var vU, vV, vW, vX, vY, fu, lE, fv, lF, vZ, lG, fw, lH, v0, v1, fx int32
	var lI, v2, fy, v3, ba, aM, v4, lJ, v5, v6, v7, v8, v9, fz, lK, fA int32
	var lL, wa, lM, fB, lN, wb, wc, fC, lO, fD, lP, dj, lQ, bt, wd, lR int32
	var we, lS, wf, lT, lU, dk, lV, lW, lX, dl, lY, lZ, l0, dm, l1, l2 int32
	var l3, dn, l4, l5, l6, l7, l8, wg, l9, wh, ma, wi, wj, do, wk, fE int32
	var mb, dp, mc, md, wl, me, wm, mf, dq, mg, mh, mi, mj, wn, mk, wo int32
	var ml, wp, wq, bu, ah, D, E, F, G, H, A, I, ca, wr, fF, bb int32
	var ws, mm, fG, mn, fH, mo, wt, Z, ab, bc, wu, wv, fI, mp, ww, wx int32
	var aq, mq, mr, ms, mt, wy, fJ, wz, cb, mu, mv, wA, wB, wC, fK, wD int32
	var fL, mw, wE, wF, ai, mx, my, mz, mA, wG, fM, wH, cc, mB, mC, wI int32
	var wJ, wK, mD, aA, wL, mE, wM, mF, wN, wO, fN, dr, mG, mH, mI, wP int32
	var fO, wQ, cd, mJ, mK, wR, wS, wT, mL, aB, wU, mM, wV, mN, wW, wX int32
	var bd, mO, mP, fP, wY, wZ, fQ, fR, mQ, mR, fS, fT, fU, mS, mT, ds int32
	var dt, w0, w1, bv, du, mU, mV, mW, mX, fV, mY, mZ, m0, m1, be, w2 int32
	var m2, w3, m3, w4, w5, fW, dv, fX, m4, m5, m6, w6, fY, w7, ce, m7 int32
	var m8, w8, w9, xa, fZ, bf, xb, m9, xc, na, xd, xe, bw, nb, nc, f0 int32
	var xf, xg, f1, f2, nd, ne, f3, f4, f5, nf, ng, dw, dx, xh, xi, bx int32
	var dy, nh, ni, nj, nk, f6, nl, nm, nn, no, np, nq, nr, ns, ar, as int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, ac, aC, aD, dz, nC, nD, nE int32
	var nF, nG, f7, by, dA, nH, nI, nJ, dB, nK, nL, nM, dC, nN, nO, nP int32
	var nQ, xj, bg, aN, xk, nR, xl, xm, xn, xo, xp, f8, nS, f9, nT, xq int32
	var nU, ga, nV, xr, xs, gb, nW, gc, nX, dD, nY, J, nZ, n0, xt, gd int32
	var n1, xu, xv, bz, n2, n3, n4, xw, ge, xx, cf, n5, n6, xy, xz, xA int32
	var n7, aE, xB, n8, xC, n9, xD, xE, ad, oa, ob, oc, xF, gf, xG, cg int32
	var od, oe, xH, xI, xJ, of, aF, xK, og, xL, oh, xM, xN, bA, oi, oj int32
	var xO, xP, gg, gh, ok, ol, om, on, bB, ch, oo, op, xQ, oq, or, os int32
	var ot, ou, ov, ci, ow, ox, oy, oz, dE, oA, oB, oC, dF, oD, oE, oF int32
	var dG, oG, oH, oI, dH, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, t int32
	var r, u, xR, oT, xS, oU, xT, xU, bC, cj, bD, oV, oW, oX, aO, oY int32
	var xV, xW, xX, oZ, o0, o1, xY, xZ, x0, x1, o2, ck, dI, o3, o4, gi int32
	var o5, o6, gj, o7, o8, dJ, o9, pa, pb, x2, pc, x3, pd, x4, x5, at int32
	var pe, pf, x6, x7, cl, pg, ph, gk, pi, pj, gl, pk, pl, x8, gm, dK int32
	var gn, pm, gp, pn, x9, po, gq, pp, ya, dL, gr, bE, bF, cm, dM, pq int32
	var pr, ps, pt, dN, pu, pv, dO, pw, aG, yb, px, py, gs, pz, cn, pA int32
	var gt, pB, co, cp, pC, pD, pE, pF, dP, pG, pH, pI, pJ, pK, pL, bG int32
	var dQ, dR, yc, yd, dS, pM, pN, pO, pP, pQ, pR, gu, pS, pT, pU, pV int32
	var dT, pW, pX, pY, pZ, p0, p1, p2, i, j, k, l, n, o, p, p3 int32
	var dU, p4, p5, p6, p7, ye, p8, p9, yf, qa, yg, yh, cq, dV, v, w int32
	var au, qb, aj, qc, ae, z, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, dW, qd, qe, dX, qf, qg, dY, qh, qi, dZ, qj, qk, ql int32
	var qm, qn, qo, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, qM int32
	_, _, _, _, _, _, _ = sX, ta, td, t0, t3, vR, yd
	aP = 0
	qN = m.G0
	b = qN - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	gv = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	d0 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[48])))
	qP = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, qO, d0, qP)
	a = m.M
	if bH == aP {
		goto c5
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gw {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gw + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	aQ = bH
c7:
	qT = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[10])))
	qU = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if gA == 0 {
		goto c8
	}
	qV = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, aQ, gz)
	a = m.M
	s = qV
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s == 0 {
		goto a5
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gB {
		goto a6
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a6:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	gE = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[1])))
	d2 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[48])))
	qY = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, qX, d2, qY)
	a = m.M
	if bI == gD {
		goto da
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gF {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gF + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	aR = bI
dc:
	q2 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[51])))
	q3 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if gJ == 0 {
		goto dd
	}
	q4 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, aR, gI)
	a = m.M
	q = q4
de:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q == 0 {
		goto a7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gK {
		goto a8
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gL
	if gL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a8:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	gM = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[1])))
	d5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[69])))
	q7 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, q6, d5, q7)
	a = m.M
	if bJ == d4 {
		goto df
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gN {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gN + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	aS = bJ
dh:
	rb = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[70])))
	rc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if gR == 0 {
		goto di
	}
	rd = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, aS, gQ)
	a = m.M
	d7 = rd
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	bK = 212
	if d7 == 0 {
		dV = bK
		goto n
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gS {
		goto a9
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gT
	if gT != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a9:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	rf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rf
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[71])))
	aT = Fn8349(m, rh, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gU = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gU {
		goto ba
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = gV
	if gV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ba:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	if aT == gW {
		v = bL
		w = bK
		goto b
	}
	gX = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[1])))
	d9 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[48])))
	rj = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, ri, d9, rj)
	a = m.M
	if bM == 0 {
		goto dk
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gY + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	cD = bM
dm:
	rn = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[10])))
	ro = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(ro)+76))
	if g2 == 0 {
		goto dn
	}
	rp = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, cD, g1, aT)
	a = m.M
	g3 = rp
do:
	g4 = 0
	if g3 < g4 {
		v = g4
		w = bK
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g5 {
		goto bb
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g6
	if g6 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bb:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g7 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < g7 {
		goto bc
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = g8
	if g8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bc:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ec
	g9 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	ed = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[69])))
	rs = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, rr, ed, rs)
	a = m.M
	if bN == ec {
		goto dp
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ha {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ha + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	aU = bN
dr:
	rw = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[70])))
	rx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	he = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if he == 0 {
		goto ds
	}
	ry = m.T0[he].(func(*base.Module, int32, int32) int32)(m, aU, hd)
	a = m.M
	ef = ry
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	bO = 213
	if ef == 0 {
		dV = bO
		goto n
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hf {
		goto bd
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hg
	if hg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hh
	rA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rA
	eg = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rB
	hi = b + 92
	cE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[71])))
	eh = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[73])))
	if eh != rC {
		goto du
	}
	hj = 24
dv:
	hk = *(*int32)(unsafe.Add(a, uint32(cE+hj)))
	if hk == 0 {
		goto be
	}
	rF = m.T0[hk].(func(*base.Module, int32, int32, int32, int32) int32)(m, cE, hi, -2147483646, 0)
	a = m.M
	ei = rF
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hl = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hl {
		hn = ei
		goto dx
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = hm
	if hm != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
dy:
	rH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hn = rH
dx:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ho
	if hn == ho {
		v = ej
		w = bO
		goto b
	}
	hp = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[1])))
	el = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[48])))
	rJ = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, rI, el, rJ)
	a = m.M
	if bP == 0 {
		goto dz
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hq {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hq + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	cF = bP
dB:
	rN = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[51])))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	rO = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(rO)+76))
	if hv == 0 {
		goto dC
	}
	rP = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, cF, ht, hu)
	a = m.M
	hw = rP
dD:
	hx = 0
	if hw < hx {
		v = hx
		w = bO
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hy = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hy {
		goto bf
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = hz
	if hz != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hA = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hA {
		goto bg
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = hB
	if hB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bg:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ep
	hC = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1])))
	eq = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[69])))
	rS = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, rR, eq, rS)
	a = m.M
	if bQ == ep {
		goto dE
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hD {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	aV = bQ
dG:
	rW = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[70])))
	rX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if hH == 0 {
		goto dH
	}
	rY = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aV, hG)
	a = m.M
	aW = rY
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	bR = 214
	if aW == 0 {
		dV = bR
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hI {
		goto bh
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hJ
	if hJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r0
	es = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r1
	hK = b + 92
	cG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[71])))
	et = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[73])))
	if et != r2 {
		goto dJ
	}
	hL = 24
dK:
	hM = *(*int32)(unsafe.Add(a, uint32(cG+hL)))
	if hM == 0 {
		goto bi
	}
	r5 = m.T0[hM].(func(*base.Module, int32, int32, int32, int32) int32)(m, cG, hK, -2147483646, 0)
	a = m.M
	hN = r5
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hN
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cH == 0 {
		goto x
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hO {
		goto x
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = hP
	if hP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
x:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eu
	hQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hQ {
		goto bj
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hR
	if hR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bj:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hS
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r7 == hS {
		v = eu
		w = bR
		goto b
	}
	hT = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	ev = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[48])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, r8, ev, r9)
	a = m.M
	if bS == 0 {
		goto dM
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hU {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hU + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	aX = bS
dO:
	sd = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[74])))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	se = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(se)+76))
	if hZ == 0 {
		goto dP
	}
	sf = m.T0[hZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, hX, hY)
	a = m.M
	h0 = sf
dQ:
	h1 = 0
	if h0 < h1 {
		v = h1
		w = bR
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h2 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < h2 {
		goto bk
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = h3
	if h3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h4 {
		goto bl
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h5
	if h5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bl:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h6
	sh = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[75])))
	si = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if h8 == h6 {
		goto dR
	}
	sj = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, q, h7)
	a = m.M
	aY = sj
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	h9 = 216
	if aY == 0 {
		dV = h9
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	ia = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ia {
		ib = aY
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ia + 1
	sl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ib = sl
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	ic = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[76])))
	id = 0
	bT = m.Env.PyObject_VectorcallMethod(m, sn, b+88, int32(-2147483646), id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	cI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cI == id {
		goto y
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ie {
		goto y
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ig
	if ig != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ih = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ih {
		goto bm
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ii
	if ii != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bm:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ez
	if bT == ez {
		v = ez
		w = h9
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ij {
		goto bn
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ik
	if ik != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bn:
	bh = b + 92
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	aZ = af
	ak = af
	y = af
	Y = af
	c = af
	f = af
	h = af
	g = af
	al = af
	a0 = af
z:
	so = m.G5
	il = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < il {
		goto dU
	}
	sp = m.G5
	*(*int32)(unsafe.Add(a, uint32(sp))) = il + 1
dU:
	if a0 == 0 {
		goto A
	}
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < im {
		goto A
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = in
	if in != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
A:
	sq = m.G5
	io = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < io {
		goto dV
	}
	sr = m.G5
	*(*int32)(unsafe.Add(a, uint32(sr))) = io + 1
dV:
	if aZ == 0 {
		goto B
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ip {
		goto B
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iq
	if iq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	eA = ss
dW:
	a1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if a1 == 0 {
		goto dX
	}
	st = m.G5
	if a1 != st {
		goto dY
	}
dX:
	ir = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if ir != 0 {
		eA = ir
		goto dW
	}
	eB = 0
	bU = eB
	B = eB
	C = eB
dZ:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iu
	iv = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	eD = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[26])))
	sw = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, sv, eD, sw)
	a = m.M
	if bV == iu {
		goto d0
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iw {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iw + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bV
	cJ = bV
d2:
	sA = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[77])))
	sB = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(sB)+72))
	if iz == 0 {
		goto d3
	}
	sC = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, cJ, iy)
	a = m.M
	am = sC
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if am == 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iA = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < iA {
		goto bo
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = iB
	if iB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bo:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iC
	sE = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[75])))
	sF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if iE == iC {
		goto d5
	}
	sG = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, s, iD)
	a = m.M
	eG = sG
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	if eG == 0 {
		goto h
	}
	sI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	sJ = m.G43
	if sI == sJ {
		goto d7
	}
	cK = am
	cL = -2147483647
	cM = bh
C:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sK
	sL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sL
	bj = Fn8349(m, cK, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	cN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cN == 0 {
		goto D
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iJ {
		goto D
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iK
	if iK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < iL {
		goto bp
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = iM
	if iM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iN = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iN {
		goto bq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = iO
	if iO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bq:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iP
	if bj == iP {
		goto g
	}
	iQ = m.Env.PyObject_GetIter(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iQ
	if iQ == 0 {
		goto h
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iR {
		goto br
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iS
	if iS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
br:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sM = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+112))
	d = m.T0[sN].(func(*base.Module, int32) int32)(m, iU)
	a = m.M
	if d == iT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	sO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iV = m.Env.PySequence_List(m, sO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iV
	if iV == 0 {
		df = d
		goto bs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iW = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iW {
		goto bt
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = iX
	if iX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bt:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iY
	if al == iY {
		goto E
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iZ {
		goto E
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i0
	if i0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i1
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == i1 {
		goto F
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i2 {
		goto F
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i3
	if i3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	sP = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[35])))
	sQ = m.G5
	if bW != sQ {
		goto d9
	}
	sR = m.G5
	if d != sR {
		goto o
	}
G:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bX == 2 {
		goto ea
	}
	if bX < 3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s7 = m.G1
	s8 = m.G25
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_Format(m, s9, s7+123429, b+16)
	a = m.M
	i = 227
	j = d
	k = c
	l = f
	n = h
	o = g
	p = e
a:
	p3 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = bU
	if dU == 0 {
		goto H
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < p4 {
		goto H
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = p5
	if p5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
H:
	if B == 0 {
		goto I
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < p6 {
		goto I
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = p7
	if p7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ye = m.G5
	p8 = 0
	if C == p8 {
		cq = ye
		goto J
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(C)))
	yf = m.G5
	if 1073741823 < p9 {
		cq = yf
		goto J
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = qa
	yg = m.G5
	if qa != 0 {
		cq = yg
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	yh = m.G5
	cq = yh
J:
	z = p8
	K = q
	L = s
	N = cq
	O = i
	P = Y
	Q = p
	R = j
	S = k
	T = l
	U = n
	V = cq
	W = y
	X = o
c:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dW == 0 {
		goto K
	}
	qd = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < qd {
		goto K
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = qe
	if qe != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
K:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX == 0 {
		goto L
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < qf {
		goto L
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = qg
	if qg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
L:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dY == 0 {
		goto M
	}
	qh = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qh {
		goto M
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = qi
	if qi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
M:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dZ == 0 {
		goto N
	}
	qj = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < qj {
		goto N
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qk
	if qk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
N:
	if z == 0 {
		goto O
	}
	ql = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ql {
		goto O
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qm
	if qm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	qn = m.G1
	Fn8352(m, qn+40098, O, qn+1148)
	a = m.M
	qo = 0
	cr = K
	cs = L
	ct = N
	cu = P
	cv = Q
	cw = R
	cx = S
	cy = T
	cz = U
	cA = V
	cB = W
	cC = X
ec:
	if cs == 0 {
		goto P
	}
	qp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qp {
		goto P
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qq
	if qq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	if cr == 0 {
		goto Q
	}
	qr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qr {
		goto Q
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qs
	if qs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Q:
	if cA == 0 {
		goto R
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qt {
		goto R
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qu
	if qu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
R:
	if ct == 0 {
		goto S
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qv {
		goto S
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qw
	if qw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	if cw == 0 {
		goto T
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qx {
		goto T
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qy
	if qy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
T:
	if cv == 0 {
		goto U
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qz {
		goto U
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qA
	if qA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
U:
	if cC == 0 {
		goto V
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qB {
		goto V
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qC
	if qC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
V:
	if cz == 0 {
		goto W
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qD {
		goto W
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qE
	if qE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
W:
	if cy == 0 {
		goto X
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qF {
		goto X
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qG
	if qG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
X:
	if cx == 0 {
		goto Y
	}
	qH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qH {
		goto Y
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qI
	if qI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Y:
	if cu == 0 {
		goto Z
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qJ {
		goto Z
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qK
	if qK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
Z:
	if cB == 0 {
		goto aa
	}
	qL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qL {
		goto aa
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qM
	if qM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aa:
	m.G0 = b + 128
	return qo
bu:
	ae = 0
	z = qc
	K = ae
	L = ae
	N = ae
	O = 210
	P = ae
	Q = ae
	R = ae
	S = ae
	T = ae
	U = ae
	V = ae
	W = ae
	X = ae
	goto c
a5:
	qc = 0
	goto bu
c5:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto bv
	}
	qQ = m.G11
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = m.Env.PyErr_GivenExceptionMatches(m, gx, qR)
	a = m.M
	if qS != 0 {
		goto ed
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gy
	qc = gy
	goto bu
bv:
	d1 = Fn8355(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	if d1 == 0 {
		goto a5
	}
	aQ = d1
	goto c7
ed:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
c8:
	qW = m.Env.PyObject_GetAttr(m, aQ, gz)
	a = m.M
	s = qW
	goto c9
bw:
	aj = 0
	z = qb
	K = aj
	L = s
	N = aj
	O = 211
	P = aj
	Q = aj
	R = aj
	S = aj
	T = aj
	U = aj
	V = aj
	W = aj
	X = aj
	goto c
a7:
	qb = 0
	goto bw
da:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto bx
	}
	qZ = m.G11
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_GivenExceptionMatches(m, gG, q0)
	a = m.M
	if q1 != 0 {
		goto ee
	}
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gH
	qb = gH
	goto bw
bx:
	d3 = Fn8355(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	if d3 == 0 {
		goto a7
	}
	aR = d3
	goto dc
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
dd:
	q5 = m.Env.PyObject_GetAttr(m, aR, gI)
	a = m.M
	q = q5
	goto de
b:
	au = 0
	z = v
	K = q
	L = s
	N = au
	O = w
	P = au
	Q = au
	R = au
	S = au
	T = au
	U = au
	V = au
	W = au
	X = au
	goto c
df:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto by
	}
	q8 = m.G11
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_GivenExceptionMatches(m, gO, q9)
	a = m.M
	if ra != 0 {
		goto ef
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gP
	v = gP
	w = 212
	goto b
by:
	d6 = Fn8355(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d6
	if d6 != 0 {
		aS = d6
		goto dh
	}
	v = 0
	w = 212
	goto b
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
di:
	re = m.Env.PyObject_GetAttr(m, aS, gQ)
	a = m.M
	d7 = re
	goto dj
n:
	v = 0
	w = dV
	goto b
dk:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bz
	}
	rk = m.G11
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = m.Env.PyErr_GivenExceptionMatches(m, gZ, rl)
	a = m.M
	if rm != 0 {
		goto eg
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g0
	v = g0
	w = bK
	goto b
bz:
	ea = Fn8355(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	if ea == 0 {
		v = bL
		w = bK
		goto b
	}
	cD = ea
	goto dm
eg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bz
dn:
	rq = m.Env.PyObject_SetAttr(m, cD, g1, aT)
	a = m.M
	g3 = rq
	goto do
dp:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto bA
	}
	rt = m.G11
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_GivenExceptionMatches(m, hb, ru)
	a = m.M
	if rv != 0 {
		goto eh
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hc
	v = hc
	w = 213
	goto b
bA:
	ee = Fn8355(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	if ee != 0 {
		aU = ee
		goto dr
	}
	v = 0
	w = 213
	goto b
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
ds:
	rz = m.Env.PyObject_GetAttr(m, aU, hd)
	a = m.M
	ef = rz
	goto dt
be:
	rG = m.Env.PyObject_VectorcallDict(m, cE, hi, int32(-2147483646), int32(0))
	a = m.M
	ei = rG
	goto dw
du:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+85)))
	if rD&8 == 0 {
		goto be
	}
	rE = *(*int32)(unsafe.Add(a, uint32(eh)+28))
	hj = rE
	goto dv
dz:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto bB
	}
	rK = m.G11
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_GivenExceptionMatches(m, hr, rL)
	a = m.M
	if rM != 0 {
		goto ei
	}
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	v = hs
	w = bO
	goto b
bB:
	em = Fn8355(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if em == 0 {
		v = ej
		w = bO
		goto b
	}
	cF = em
	goto dB
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
dC:
	rQ = m.Env.PyObject_SetAttr(m, cF, ht, hu)
	a = m.M
	hw = rQ
	goto dD
dE:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto bC
	}
	rT = m.G11
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_GivenExceptionMatches(m, hE, rU)
	a = m.M
	if rV != 0 {
		goto ej
	}
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hF
	v = hF
	w = 214
	goto b
bC:
	er = Fn8355(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	if er != 0 {
		aV = er
		goto dG
	}
	v = 0
	w = 214
	goto b
ej:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
dH:
	rZ = m.Env.PyObject_GetAttr(m, aV, hG)
	a = m.M
	aW = rZ
	goto dI
bi:
	r6 = m.Env.PyObject_VectorcallDict(m, cG, hK, int32(-2147483646), int32(0))
	a = m.M
	hN = r6
	goto dL
dJ:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(et)+85)))
	if r3&8 == 0 {
		goto bi
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(et)+28))
	hL = r4
	goto dK
dM:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bD
	}
	sa = m.G11
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.Env.PyErr_GivenExceptionMatches(m, hV, sb)
	a = m.M
	if sc != 0 {
		goto ek
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hW
	v = hW
	w = bR
	goto b
bD:
	ew = Fn8355(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	if ew == 0 {
		v = eu
		w = bR
		goto b
	}
	aX = ew
	goto dO
ek:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
dP:
	sg = m.Env.PyObject_SetAttr(m, aX, hX, hY)
	a = m.M
	h0 = sg
	goto dQ
dR:
	sk = m.Env.PyObject_GetAttr(m, q, h7)
	a = m.M
	aY = sk
	goto dS
k:
	i = 220
	j = al
	k = c
	l = f
	n = h
	o = g
	p = ak
	goto a
bE:
	pV = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	dT = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = bc
	if dT == 0 {
		goto ab
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < pW {
		goto ab
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pX
	if pX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
ab:
	if Z == 0 {
		goto ac
	}
	pY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pY {
		goto ac
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = pZ
	if pZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	p0 = 0
	if ab == p0 {
		goto ad
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p1 {
		goto ad
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p2
	if p2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	z = p0
	K = q
	L = s
	N = pU
	O = pS
	P = pT
	Q = D
	R = E
	S = F
	T = G
	U = H
	V = A
	W = y
	X = I
	goto c
p:
	pS = f7
	pT = by
	pU = ah
	goto bE
ae:
	cm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM
	if bE == dM {
		goto af
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pq {
		goto af
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pr
	if pr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
af:
	if bF == 0 {
		goto ag
	}
	ps = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ps {
		goto ag
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = pt
	if pt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN == 0 {
		goto ah
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < pu {
		goto ah
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = pv
	if pv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ah:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dO
	pw = *(*int32)(unsafe.Add(a, uint32(cm)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = dO
	if aG == dO {
		goto el
	}
	yb = m.G5
	if aG != yb {
		goto em
	}
el:
	if aG == 0 {
		goto ai
	}
	px = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < px {
		goto ai
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = py
	if py != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ai:
	pB = 0
	co = pB
	cp = pB
	pC = dO
en:
	Fn8458(m, cm, b+108, b+104, b+100)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pD {
		goto bF
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pE
	if pE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bF:
	pF = *(*int32)(unsafe.Add(a, uint32(cm)+92))
	dP = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pC
	if dP == 0 {
		goto aj
	}
	pG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < pG {
		goto aj
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = pH
	if pH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aj:
	if cp == 0 {
		goto ak
	}
	pI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pI {
		goto ak
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pJ
	if pJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ak:
	if co == 0 {
		goto al
	}
	pK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pK {
		goto al
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pL
	if pL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
al:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dR == 0 {
		goto bG
	}
	yc = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if yc == bG {
		goto bG
	}
	yd = m.Env.PyException_SetTraceback(m, dR, bG)
	a = m.M
bG:
	dS = *(*int32)(unsafe.Add(a, uint32(cm)+88))
	*(*int32)(unsafe.Add(a, uint32(cm)+88)) = dR
	if dS == 0 {
		goto am
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < pM {
		goto am
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = pN
	if pN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
am:
	if dQ == 0 {
		goto an
	}
	pO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pO {
		goto an
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pP
	if pP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
an:
	if bG == 0 {
		goto ao
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pQ {
		goto ao
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = pR
	if pR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ao:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gu
	pS = 258
	pT = bz
	pU = J
	goto bE
ap:
	bE = 0
	bF = gr
	goto ae
aq:
	gr = 0
	goto ap
eo:
	dL = 0
	Fn8385(m, t, dL, dL, dL)
	a = m.M
	z = dL
	K = q
	L = s
	N = t
	O = 265
	P = r
	Q = D
	R = E
	S = F
	T = G
	U = H
	V = A
	W = u
	X = I
	goto c
dY:
	is = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < is {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = is + 1
ep:
	eC = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	it = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < it {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = it + 1
eq:
	su = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	bU = a1
	B = eC
	C = su
	goto dZ
bH:
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	wr = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	fF = wr
er:
	bb = *(*int32)(unsafe.Add(a, uint32(fF)))
	if bb == 0 {
		goto es
	}
	ws = m.G5
	if bb != ws {
		goto et
	}
es:
	mm = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if mm != 0 {
		fF = mm
		goto er
	}
	fG = 0
	Z = fG
	ab = fG
	bc = fG
eu:
	wu = m.G5
	if ah == wu {
		goto ev
	}
	wv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[78])))
	mp = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < mp {
		aq = fI
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = mp + 1
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[78])))
	aq = wx
ew:
	if Y == 0 {
		goto ar
	}
	mq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mq {
		goto ar
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mr
	if mr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ms
	mt = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[1])))
	fJ = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[26])))
	wz = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, wy, fJ, wz)
	a = m.M
	if cb == ms {
		goto ex
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mu {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = mu + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cb
	be = cb
ez:
	w2 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[25])))
	w3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(w3)+72))
	if m3 == 0 {
		goto eA
	}
	w4 = m.T0[m3].(func(*base.Module, int32, int32) int32)(m, be, m2)
	a = m.M
	fW = w4
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fW
	dv = 0
	fX = 251
	if fW == dv {
		ac = dv
		aC = fX
		aD = aq
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < m4 {
		goto bI
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = m5
	if m5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bI:
	m6 = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	fY = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[26])))
	w7 = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, w6, fY, w7)
	a = m.M
	if ce == 0 {
		goto eC
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < m7 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = m7 + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ce
	bf = ce
eE:
	xb = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[36])))
	xc = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	na = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if na == 0 {
		goto eF
	}
	xd = m.T0[na].(func(*base.Module, int32, int32) int32)(m, bf, m9)
	a = m.M
	bw = xd
eG:
	if bw == 0 {
		ac = dv
		aC = fX
		aD = aq
		goto d
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nb {
		goto bJ
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nc
	if nc != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	xf = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	xg = m.G43
	if xf != xg {
		dw = -2147483646
		dx = bh
		goto as
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nd {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = nd + 1
eH:
	ne = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ne {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = ne + 1
eI:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f2
	f4 = 3
	f5 = b + 88
	nf = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < nf {
		dw = f4
		dx = f5
		goto as
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = ng
	if ng != 0 {
		dw = f4
		dx = f5
		goto as
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	dw = f4
	dx = f5
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	xh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = xh
	xi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = Fn8349(m, xi, dx, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dy == 0 {
		goto at
	}
	nh = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nh {
		goto at
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ni
	if ni != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nj {
		goto bK
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nk
	if nk != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bK:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	nl = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nl {
		goto bL
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = nm
	if nm != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if bx != 0 {
		goto eJ
	}
	nn = 251
	no = aq
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f7 = nn
	by = no
eL:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dA == 0 {
		goto au
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nH {
		goto au
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nI
	if nI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
au:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nJ
	dB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dB == nJ {
		goto av
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nK {
		goto av
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nL
	if nL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
av:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	dC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dC == nM {
		goto aw
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nN {
		goto aw
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nO
	if nO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aw:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	xj = m.G70
	if nQ == nP {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(xj)))
	if bg == aN {
		goto ax
	}
	xk = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(xk)+84))
	if nR&67108864 == 0 {
		goto eM
	}
	xl = Fn8469(m, bg, aN)
	a = m.M
	gb = xl
bM:
	if gb == 0 {
		goto p
	}
ax:
	nW = m.G1
	Fn8352(m, nW+40098, f7, nW+1148)
	a = m.M
	Fn8458(m, ca, b+124, b+116, b+120)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nX = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < nX {
		J = gc
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = nX + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nY = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nY {
		J = dD
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = nY + 1
	J = dD
bN:
	nZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nZ {
		goto bO
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = n0
	if n0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bO:
	xt = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[78])))
	n1 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < n1 {
		bz = gd
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = n1 + 1
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[78])))
	bz = xv
eN:
	if by == 0 {
		goto ay
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ay:
	n4 = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	ge = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[26])))
	xx = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, xw, ge, xx)
	a = m.M
	if cf == 0 {
		goto eO
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < n5 {
		aE = cf
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = n5 + 1
	aE = cf
bP:
	xB = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[25])))
	xC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if n9 == 0 {
		goto eP
	}
	xD = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, aE, n8)
	a = m.M
	ad = xD
eQ:
	if ad != 0 {
		goto eR
	}
	bE = aE
	bF = 0
	goto ae
g:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lt
	dg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dg == lt {
		goto az
	}
	lu = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lu {
		goto az
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lv
	if lv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
az:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lw
	dh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dh == lw {
		goto aA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lx {
		goto aA
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ly
	if ly != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aA:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lz
	di = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if di == lz {
		goto aB
	}
	lA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lA {
		goto aB
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lB
	if lB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aB:
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lC
	ft = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	vS = m.G73
	if ft == lC {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(vS)))
	if a9 != aL {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = 0
	dp = ft
eT:
	mc = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mc {
		goto aC
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = md
	if md != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aC:
	wl = m.G5
	me = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < me {
		goto eU
	}
	wm = m.G5
	*(*int32)(unsafe.Add(a, uint32(wm))) = me + 1
eU:
	mf = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = bU
	if dq == 0 {
		goto aD
	}
	mg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mg {
		goto aD
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mh
	if mh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aD:
	if B == 0 {
		goto aE
	}
	mi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mi {
		goto aE
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mj
	if mj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	wn = m.G5
	if C == 0 {
		bu = wn
		goto aF
	}
	mk = *(*int32)(unsafe.Add(a, uint32(C)))
	wo = m.G5
	if 1073741823 < mk {
		bu = wo
		goto aF
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ml
	wp = m.G5
	if ml != 0 {
		bu = wp
		goto aF
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	wq = m.G5
	bu = wq
aF:
	qo = bu
	cr = q
	cs = s
	ct = bu
	cu = Y
	cv = ak
	cw = al
	cx = c
	cy = f
	cz = h
	cA = bu
	cB = y
	cC = g
	goto ec
bs:
	lr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lr {
		goto g
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ls
	if ls != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	goto g
h:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if lq == 0 {
		goto g
	}
	df = lq
	goto bs
d0:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto bQ
	}
	sx = m.G11
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_GivenExceptionMatches(m, ix, sy)
	a = m.M
	if sz != 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto h
bQ:
	eE = Fn8355(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eE
	if eE == 0 {
		goto h
	}
	cJ = eE
	goto d2
eV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
d3:
	sD = m.Env.PyObject_GetAttr(m, cJ, iy)
	a = m.M
	am = sD
	goto d4
d5:
	sH = m.Env.PyObject_GetAttr(m, s, iD)
	a = m.M
	eG = sH
	goto d6
d7:
	eH = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eH
	bi = *(*int32)(unsafe.Add(a, uint32(am)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < iF {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = iF + 1
eW:
	iG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iG {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iG + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	eI = 2
	eJ = b + 88
	iH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iH {
		cK = bi
		cL = eI
		cM = eJ
		goto C
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iI
	if iI != 0 {
		cK = bi
		cL = eI
		cM = eJ
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cK = bi
	cL = eI
	cM = eJ
	goto C
q:
	Fn8336(m, B)
	a = m.M
	Fn8336(m, bU)
	a = m.M
	Fn8336(m, C)
	a = m.M
	ah = c8
	D = c9
	E = d
	F = da
	G = db
	H = dc
	A = dd
	I = de
	goto bH
aG:
	c8 = c7
	c9 = e
	da = fq
	db = fr
	dc = fs
	dd = c7
	de = g
	goto q
r:
	jI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tU = m.G21
	if jI == tU {
		goto eY
	}
	tV = m.G20
	if jI != tV {
		goto eZ
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jJ != 2 {
		b0 = jJ
		goto bR
	}
	jK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jL {
		jM = jK
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = jL + 1
	tW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jM = tW
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR
	eY = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jN {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jN + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eY
	an = cR
l:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[48])))
	aH = Fn8347(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	jX = 234
	if aH == 0 {
		i = jX
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	t9 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[61])))
	ua = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(ua)+76))
	if jZ == 0 {
		goto e2
	}
	ub = m.T0[jZ].(func(*base.Module, int32, int32, int32) int32)(m, aH, jY, an)
	a = m.M
	j0 = ub
e3:
	if j0 < 0 {
		i = jX
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < j1 {
		goto bS
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j2
	if j2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < j3 {
		goto bT
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j4
	if j4 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bT:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j5
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8336(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j5
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[48])))
	b2 = Fn8347(m, ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	e1 = 235
	if b2 != 0 {
		goto e4
	}
	i = e1
	j = d
	k = c
	l = f
	n = x
	o = g
	p = e
	goto a
bU:
	tT = m.G5
	if jH == 0 {
		c7 = tT
		fq = c
		fr = f
		fs = h
		goto aG
	}
	goto r
s:
	jE = 232
	ax = m.Env.PyObject_RichCompare(m, d, bZ, int32(2))
	a = m.M
	if ax == 0 {
		i = jE
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	tO = m.G31
	if ax == tO {
		goto bV
	}
	tP = m.G30
	if ax == tP {
		goto bV
	}
	tQ = m.G5
	if ax != tQ {
		goto e5
	}
bV:
	tR = m.G31
	eX = base.B2i32(ax == tR)
e6:
	jF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jF {
		goto bW
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jG
	if jG != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bW:
	if eX < 0 {
		i = jE
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	jH = eX
	goto bU
e7:
	tL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8459(m, bY, tL, tM, tN)
	a = m.M
	i = 229
	j = d
	k = c
	l = f
	n = h
	o = a2
	p = aw
	goto a
e8:
	tE = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[62])))
	tF = m.G5
	if bZ != tF {
		goto e9
	}
	tG = m.G5
	if d != tG {
		goto s
	}
	goto r
bX:
	if jg == 0 {
		goto e8
	}
	goto G
o:
	jd = 226
	av = m.Env.PyObject_RichCompare(m, d, bW, int32(2))
	a = m.M
	if av == 0 {
		i = jd
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	s2 = m.G31
	if av == s2 {
		goto bY
	}
	s3 = m.G30
	if av == s3 {
		goto bY
	}
	s4 = m.G5
	if av != s4 {
		goto fa
	}
bY:
	s5 = m.G31
	eQ = base.B2i32(av == s5)
fb:
	je = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < je {
		goto bZ
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jf
	if jf != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bZ:
	if eQ < 0 {
		i = jd
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	jg = eQ
	goto bX
d9:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sY = m.G35
	if eP == sY {
		goto o
	}
	sZ = m.G36
	if eP != sZ {
		goto fc
	}
	if d == bW {
		goto G
	}
	goto o
d8:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < i4 {
		goto b0
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = i5
	if i5 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
b0:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i6
	eO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(eO)+88))
	if i7 == i6 {
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 == 0 {
		goto m
	}
	sS = m.G22
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = Fn8386(m, i8, sT)
	a = m.M
	if sU == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(eO)+88))
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(eO)+88)) = i9
	if cO == i9 {
		goto m
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ja {
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jb
	if jb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	jc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jc + 30434
	sV = m.G25
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, jc+59554, b)
	a = m.M
	goto h
fc:
	s0 = m.G17
	if eP != s0 {
		goto o
	}
	if d == bW {
		goto G
	}
	s1 = m.Env.PyUnicode_Equal(m, d, bW)
	a = m.M
	jg = base.B2i32(s1 != 0)
	goto bX
fa:
	s6 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	eQ = s6
	goto fb
ea:
	jk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jl {
		jm = jk
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = jl + 1
	te = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jm = te
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	eR = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jn {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jn + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eR
	Fn8336(m, g)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jo {
		goto b1
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jp
	if jp != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8465(m, bY, b+108, b+104, b+100)
	a = m.M
	tf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	tg = m.G21
	if tf != tg {
		goto ff
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jq {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = jq + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	jr = aw
fh:
	js = Fn8387(m, a2, jr)
	a = m.M
	if js == 0 {
		goto b2
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jt = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jt {
		goto b3
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = ju
	if ju != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	th = m.G5
	jv = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < jv {
		goto b4
	}
	ti = m.G5
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = jw
	if jw != 0 {
		goto b4
	}
	tj = m.G5
	m.Env.X_Py_Dealloc(m, tj)
	a = m.M
b4:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	tk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8336(m, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	tl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8336(m, tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	tm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8336(m, tm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	tn = m.G5
	c8 = tn
	c9 = aw
	da = c
	db = f
	dc = h
	dd = js
	de = a2
	goto q
eb:
	jh = 227
	if bX < 0 {
		i = jh
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	ji = m.G1
	if bX != 0 {
		goto fi
	}
	jj = 30434
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ji + jj
	tb = m.G25
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = m.Env.PyErr_Format(m, tc, ji+59554, b+32)
	a = m.M
	i = jh
	j = d
	k = c
	l = f
	n = h
	o = g
	p = e
	goto a
fi:
	jj = 123923
	goto fj
b2:
	to = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8336(m, to)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	Fn8336(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	tp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8336(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	tq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8336(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	tr = m.G70
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = Fn8457(m, bY, ts)
	a = m.M
	if tt == bk {
		goto e7
	}
	jx = m.G1
	Fn8352(m, jx+40098, 229, jx+1148)
	a = m.M
	Fn8458(m, bY, b+120, b+112, b+124)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jy = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jy {
		bl = eU
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jy + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jz {
		bl = cQ
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jz + 1
	bl = cQ
b5:
	tu = m.G5
	jA = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < jA {
		goto b6
	}
	tv = m.G5
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = jB
	if jB != 0 {
		goto b6
	}
	tw = m.G5
	m.Env.X_Py_Dealloc(m, tw)
	a = m.M
b6:
	jC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jC {
		goto b7
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jD
	if jD != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b7:
	tx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8336(m, tx)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	ty = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8336(m, ty)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eV
	tz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8336(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	tA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8459(m, bY, tA, tB, tC)
	a = m.M
	tD = m.G5
	c8 = bl
	c9 = aw
	da = c
	db = f
	dc = h
	dd = tD
	de = a2
	goto q
ff:
	eS = m.Env.PySequence_Tuple(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	if eS == 0 {
		goto b2
	}
	jr = eS
	goto fh
e9:
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tH = m.G35
	if eW == tH {
		goto s
	}
	tI = m.G36
	if eW != tI {
		goto fk
	}
	if d == bZ {
		goto r
	}
	goto s
fk:
	tJ = m.G17
	if eW != tJ {
		goto s
	}
	if d == bZ {
		goto r
	}
	tK = m.Env.PyUnicode_Equal(m, d, bZ)
	a = m.M
	jH = base.B2i32(tK != 0)
	goto bU
e5:
	tS = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	eX = tS
	goto e6
b8:
	lm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lm {
		goto b9
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ln
	if ln != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	vO = Fn8463(m)
	a = m.M
	if vO != 0 {
		i = cS
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ll
	lo = m.G1
	if bm != 0 {
		goto fl
	}
	lp = 30434
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lo + lp
	vP = m.G25
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = m.Env.PyErr_Format(m, vQ, lo+59554, b+80)
	a = m.M
	i = cS
	j = d
	k = c
	l = f
	n = h
	o = g
	p = e
	goto a
eZ:
	aa = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	cS = 234
	if aa == 0 {
		i = cS
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(t4)+112))
	bm = m.T0[e0].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	if bm != 0 {
		goto fn
	}
	ll = 0
	goto b8
fo:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
	jS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jS {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jS + 1
fp:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eZ
	jT = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jT {
		an = b1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jT + 1
	an = b1
	goto l
bR:
	if b0 < 3 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tX = m.G1
	tY = m.G25
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = m.Env.PyErr_Format(m, tZ, tX+123429, b+48)
	a = m.M
	i = 234
	j = d
	k = c
	l = f
	n = h
	o = g
	p = e
	goto a
eY:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jO == 2 {
		goto fo
	}
	b0 = jO
	goto bR
fq:
	jP = 234
	if b0 < 0 {
		i = jP
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	jQ = m.G1
	if b0 != 0 {
		goto fr
	}
	jR = 30434
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jQ + jR
	t1 = m.G25
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_Format(m, t2, jQ+59554, b+64)
	a = m.M
	i = jP
	j = d
	k = c
	l = f
	n = h
	o = g
	p = e
	goto a
fr:
	jR = 123923
	goto fs
fn:
	jU = m.T0[e0].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jU
	if jU == 0 {
		ll = 1
		goto b8
	}
	t5 = m.T0[e0].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	t6 = Fn8464(m, t5)
	a = m.M
	if t6 < 0 {
		i = cS
		j = d
		k = c
		l = f
		n = h
		o = g
		p = e
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jV {
		an = bm
		goto l
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jW
	if jW != 0 {
		an = bm
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	an = bm
	goto l
e2:
	uc = m.Env.PyObject_SetAttr(m, aH, jY, an)
	a = m.M
	j0 = uc
	goto e3
e4:
	uf = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[57])))
	ug = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if j7 == 0 {
		goto ft
	}
	uh = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, b2, j6)
	a = m.M
	a3 = uh
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	if a3 != 0 {
		goto fv
	}
	i = e1
	j = d
	k = c
	l = f
	n = x
	o = g
	p = e
	goto a
ft:
	ui = m.Env.PyObject_GetAttr(m, b2, j6)
	a = m.M
	a3 = ui
	goto fu
fv:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j8 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < j8 {
		goto ca
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = j9
	if j9 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ca:
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[58])))
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ka
	ul = m.Env.PyObject_DelItem(m, a3, uk)
	a = m.M
	if !(ka <= ul) {
		i = e1
		j = d
		k = c
		l = f
		n = x
		o = g
		p = e
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kb {
		goto cb
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kc
	if kc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	um = m.G31
	if x == um {
		goto cc
	}
	un = m.G30
	if x == un {
		goto cc
	}
	uo = m.G5
	if x != uo {
		goto fw
	}
cc:
	up = m.G31
	ke = base.B2i32(x == up)
fx:
	uq = m.G5
	if ke == 0 {
		lk = uq
		goto cd
	}
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[69])))
	aI = Fn8347(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cT = 236
	if aI != 0 {
		goto fy
	}
	i = cT
	j = d
	k = c
	l = f
	n = x
	o = g
	p = e
	goto a
fw:
	kd = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= kd {
		ke = kd
		goto fx
	}
	i = 236
	j = d
	k = c
	l = f
	n = x
	o = g
	p = e
	goto a
cd:
	c7 = lk
	fq = c
	fr = f
	fs = x
	goto aG
fy:
	ut = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[61])))
	uu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(uu)+72))
	if kg == 0 {
		goto fz
	}
	uv = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, aI, kf)
	a = m.M
	e3 = uv
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e3
	if e3 != 0 {
		goto fB
	}
	i = cT
	j = d
	k = c
	l = f
	n = x
	o = g
	p = e
	goto a
fz:
	uw = m.Env.PyObject_GetAttr(m, aI, kf)
	a = m.M
	e3 = uw
	goto fA
fB:
	kh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kh {
		goto ce
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ki
	if ki != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ce:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kj = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kj {
		kk = cU
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kj + 1
	ux = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kk = ux
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kk
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[79])))
	kl = 0
	ao = m.Env.PyObject_VectorcallMethod(m, uz, b+88, int32(-2147483646), kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	uA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8336(m, uA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kl
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	km = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < km {
		goto cf
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = kn
	if kn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ao == 0 {
		i = cT
		j = d
		k = c
		l = f
		n = x
		o = g
		p = e
		goto a
	}
	uB = m.G31
	if ao == uB {
		goto cg
	}
	uC = m.G30
	if ao == uC {
		goto cg
	}
	uD = m.G5
	if ao != uD {
		goto fD
	}
cg:
	uE = m.G31
	kp = base.B2i32(ao == uE)
fE:
	kq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kq {
		goto ch
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kr
	if kr != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ch:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ks
	uF = m.G5
	if kp == ks {
		lk = uF
		goto cd
	}
	b3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8465(m, b3, b+100, b+104, b+108)
	a = m.M
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e5
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[80])))
	b4 = Fn8347(m, uH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	kt = 240
	if b4 == e5 {
		fn = e5
		c3 = kt
		c4 = c
		c5 = f
		goto ci
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	uJ = m.G43
	if uI != uJ {
		cV = -2147483647
		cW = bh
		goto aH
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < ku {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = ku + 1
fF:
	kv = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < kv {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = kv + 1
fG:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e7
	e9 = 2
	fa = b + 88
	kw = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kw {
		cV = e9
		cW = fa
		goto aH
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = kx
	if kx != 0 {
		cV = e9
		cW = fa
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	cV = e9
	cW = fa
aH:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uK
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ay = Fn8349(m, uN, cW, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	uO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8336(m, uO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ky = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ky {
		goto cj
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = kz
	if kz != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
cj:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fc
	if ay == fc {
		fn = fc
		c3 = kt
		c4 = c
		c5 = f
		goto ci
	}
	Fn8336(m, f)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[82])))
	b5 = Fn8347(m, uQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	cX = 241
	if b5 == aJ {
		a6 = aJ
		a7 = cX
		a8 = c
		goto i
	}
	uR = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[83])))
	uS = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if kB == 0 {
		goto fH
	}
	uT = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, b5, kA)
	a = m.M
	ap = uT
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	if ap == 0 {
		a6 = aJ
		a7 = cX
		a8 = c
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kC = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kC {
		goto ck
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = kD
	if kD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	uV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	uW = m.G43
	if uV == uW {
		goto fJ
	}
	cY = -2147483647
	a4 = ap
	cZ = bh
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	uX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uX
	kI = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = uY
	b6 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	if b6 == 0 {
		a6 = aJ
		a7 = cX
		a8 = c
		goto i
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kJ {
		kK = b6
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kJ + 1
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kK = uZ
fK:
	u0 = m.Env.PyObject_Vectorcall(m, a4, cZ, cY, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8336(m, u1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kL = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < kL {
		goto cl
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = kM
	if kM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kN {
		goto cm
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kO
	if kO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cm:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kP
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bo == kP {
		a6 = aJ
		a7 = cX
		a8 = c
		goto i
	}
	Fn8336(m, c)
	a = m.M
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kQ
	u2 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[85])))
	u3 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(u3)+72))
	if kS == kQ {
		goto fL
	}
	u4 = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, ay, kR)
	a = m.M
	a5 = u4
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	kT = 244
	if a5 == 0 {
		bq = aJ
		br = kT
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kU {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = kU + 1
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[86])))
	kV = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, u7, b+88, int32(-2147483646), kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	Fn8336(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kV
	fi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kW = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < kW {
		goto cn
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = kX
	if kX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
cn:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	if b7 == c0 {
		bq = c0
		br = kT
		goto j
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kY {
		goto co
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kZ
	if kZ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
co:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[48])))
	az = Fn8347(m, u9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	bp = 245
	if az == 0 {
		bq = c0
		br = bp
		goto j
	}
	va = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[57])))
	vb = *(*int32)(unsafe.Add(a, uint32(az)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if k1 == 0 {
		goto fO
	}
	vc = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, az, k0)
	a = m.M
	fj = vc
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fj
	if fj != 0 {
		goto fQ
	}
	a6 = az
	a7 = bp
	a8 = bo
i:
	fn = a6
	c3 = a7
	c4 = a8
	c5 = ay
ci:
	Fn8336(m, fn)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	vv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8336(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	vw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8336(m, vw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	vx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8336(m, vx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	vy = m.G70
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = Fn8457(m, b3, vz)
	a = m.M
	if vA == b9 {
		goto fR
	}
	ld = m.G1
	Fn8352(m, ld+40098, c3, ld+1148)
	a = m.M
	Fn8458(m, b3, b+124, b+116, b+120)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	le = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < le {
		bs = fo
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = le + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lf {
		bs = c6
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = lf + 1
	bs = c6
cp:
	vB = m.G5
	lg = *(*int32)(unsafe.Add(a, uint32(vB)))
	if 1073741823 < lg {
		goto cq
	}
	vC = m.G5
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(vC))) = lh
	if lh != 0 {
		goto cq
	}
	vD = m.G5
	m.Env.X_Py_Dealloc(m, vD)
	a = m.M
cq:
	li = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < li {
		goto cr
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lj
	if lj != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cr:
	vE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8336(m, vE)
	a = m.M
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fp
	vF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8336(m, vF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fp
	vG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8336(m, vG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	vH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	vI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8459(m, b3, vH, vI, vJ)
	a = m.M
	vK = m.G5
	c8 = bs
	c9 = e
	da = c4
	db = c5
	dc = x
	dd = vK
	de = g
	goto q
fD:
	ko = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if 0 <= ko {
		kp = ko
		goto fE
	}
	i = cT
	j = d
	k = c
	l = f
	n = x
	o = g
	p = e
	goto a
fH:
	uU = m.Env.PyObject_GetAttr(m, b5, kA)
	a = m.M
	ap = uU
	goto fI
fJ:
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fe
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < kE {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = kE + 1
fS:
	kF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kF {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kF + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	ff = 2
	fg = b + 88
	kG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kG {
		cY = ff
		a4 = bn
		cZ = fg
		goto aI
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kH
	if kH != 0 {
		cY = ff
		a4 = bn
		cZ = fg
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	cY = ff
	a4 = bn
	cZ = fg
	goto aI
fL:
	u5 = m.Env.PyObject_GetAttr(m, ay, kR)
	a = m.M
	a5 = u5
	goto fM
j:
	a6 = bq
	a7 = br
	a8 = bo
	goto i
fO:
	vd = m.Env.PyObject_GetAttr(m, az, k0)
	a = m.M
	fj = vd
	goto fP
fQ:
	k2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < k2 {
		goto cs
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = k3
	if k3 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cs:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fk
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	vg = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[58])))
	vh = m.Env.PyObject_SetItem(m, vf, vg, ay)
	a = m.M
	if vh < fk {
		bq = fk
		br = bp
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k4 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < k4 {
		goto ct
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = k5
	if k5 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ct:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[48])))
	b8 = Fn8347(m, vj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	if b8 == c1 {
		bq = c1
		br = bp
		goto j
	}
	vk = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[57])))
	vl = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if k7 == 0 {
		goto fU
	}
	vm = m.T0[k7].(func(*base.Module, int32, int32) int32)(m, b8, k6)
	a = m.M
	aK = vm
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	if aK == 0 {
		bq = c1
		br = bp
		goto j
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < k8 {
		goto cu
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = k9
	if k9 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cu:
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[81])))
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = la
	vq = m.Env.PyObject_SetItem(m, aK, vp, ay)
	a = m.M
	if la <= vq {
		goto fW
	}
	a6 = aK
	a7 = bp
	a8 = bo
	goto i
fU:
	vn = m.Env.PyObject_GetAttr(m, b8, k6)
	a = m.M
	aK = vn
	goto fV
fW:
	lb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lb {
		goto cv
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lc
	if lc != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cv:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	vr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8336(m, vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	vs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8336(m, vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	vt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8336(m, vt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	vu = m.G5
	c7 = vu
	fq = bo
	fr = ay
	fs = x
	goto aG
fR:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8459(m, b3, vL, vM, vN)
	a = m.M
	i = c3
	j = d
	k = c4
	l = c5
	n = x
	o = g
	p = e
	goto a
fl:
	lp = 123923
	goto fm
eS:
	vT = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(vT)+84))
	if lD&67108864 == 0 {
		goto fX
	}
	vU = Fn8469(m, a9, aL)
	a = m.M
	fx = vU
cw:
	lI = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fx == 0 {
		fy = lI
		goto cx
	}
	fE = lI
fY:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = mb
	if fE == mb {
		goto aC
	}
	dp = fE
	goto eT
cy:
	wk = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	fE = wk
	goto fY
cx:
	v3 = m.G70
	if fy == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(v3)))
	if ba == aM {
		goto aJ
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(v4)+84))
	if lJ&67108864 == 0 {
		goto fZ
	}
	v5 = Fn8469(m, ba, aM)
	a = m.M
	fC = v5
cz:
	if fC == 0 {
		goto k
	}
aJ:
	lO = m.G1
	Fn8352(m, lO+40098, 220, lO+1148)
	a = m.M
	Fn8458(m, ag, b+120, b+116, b+124)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lP = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lP {
		bt = fD
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lP + 1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lQ {
		bt = dj
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = lQ + 1
	bt = dj
cA:
	wd = m.G5
	lR = *(*int32)(unsafe.Add(a, uint32(wd)))
	if 1073741823 < lR {
		goto cB
	}
	we = m.G5
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(we))) = lS
	if lS != 0 {
		goto cB
	}
	wf = m.G5
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
cB:
	lT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lT {
		goto cC
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lU
	if lU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cC:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dk == 0 {
		goto aK
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lV {
		goto aK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lW
	if lW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aK:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lX
	dl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dl == lX {
		goto aL
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lY {
		goto aL
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lZ
	if lZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aL:
	l0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	dm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dm == l0 {
		goto aM
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < l1 {
		goto aM
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = l2
	if l2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aM:
	l3 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bU
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l4
	if dn == l4 {
		goto aN
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < l5 {
		goto aN
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = l6
	if l6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aN:
	if B == 0 {
		goto aO
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < l7 {
		goto aO
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = l8
	if l8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	wg = m.G5
	if C == 0 {
		do = wg
		goto aP
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)))
	wh = m.G5
	if 1073741823 < l9 {
		do = wh
		goto aP
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ma
	wi = m.G5
	if ma != 0 {
		do = wi
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	wj = m.G5
	do = wj
aP:
	ah = bt
	D = ak
	E = al
	F = c
	G = f
	H = h
	A = do
	I = g
	goto bH
cD:
	v2 = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	fy = v2
	goto cx
fX:
	vV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+84))
	if -1 < vW {
		goto t
	}
	if -1 < lD {
		goto t
	}
	vX = *(*int32)(unsafe.Add(a, uint32(a9)+84))
	if vX&1073741824 == 0 {
		goto t
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if vY&64 == 0 {
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a9)+172))
	if fu == 0 {
		goto f0
	}
	lE = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if lE < 1 {
		goto cD
	}
	fv = fu + 16
	lF = lE
f1:
	vZ = *(*int32)(unsafe.Add(a, uint32(fv)))
	if vZ == aL {
		goto cy
	}
	lG = lF + -1
	if lG == 0 {
		goto cD
	}
	fv = fv + 4
	lF = lG
	goto f1
f2:
	v1 = m.G14
	fx = base.B2i32(aL == v1)
	goto cw
t:
	v0 = m.Env.PyErr_GivenExceptionMatches(m, a9, aL)
	a = m.M
	fx = v0
	goto cw
f0:
	fw = a9
f3:
	if fw == 0 {
		goto f2
	}
	lH = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	if lH == aL {
		goto cy
	}
	fw = lH
	goto f3
fZ:
	v6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+84))
	if -1 < v7 {
		goto u
	}
	if -1 < lJ {
		goto u
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(ba)+84))
	if v8&1073741824 == 0 {
		goto u
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if v9&64 == 0 {
		goto u
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ba)+172))
	if fz == 0 {
		goto f4
	}
	lK = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if lK < 1 {
		goto k
	}
	fA = fz + 16
	lL = lK
f5:
	wa = *(*int32)(unsafe.Add(a, uint32(fA)))
	if wa == aM {
		goto aJ
	}
	lM = lL + -1
	if lM == 0 {
		goto k
	}
	fA = fA + 4
	lL = lM
	goto f5
u:
	wc = m.Env.PyErr_GivenExceptionMatches(m, ba, aM)
	a = m.M
	fC = wc
	goto cz
f4:
	fB = ba
f6:
	if fB == 0 {
		goto f7
	}
	lN = *(*int32)(unsafe.Add(a, uint32(fB)+128))
	if lN != aM {
		fB = lN
		goto f6
	}
	goto aJ
f7:
	wb = m.G14
	fC = base.B2i32(aM == wb)
	goto cz
et:
	mn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mn {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = mn + 1
f8:
	fH = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < mo {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = mo + 1
f9:
	wt = m.Env.PyException_GetTraceback(m, bb)
	a = m.M
	Z = fH
	ab = wt
	bc = bb
	goto eu
e:
	xR = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[75])))
	xS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(xS)+72))
	if oU == 0 {
		goto ga
	}
	xT = m.T0[oU].(func(*base.Module, int32, int32) int32)(m, q, oT)
	a = m.M
	bC = xT
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC
	cj = 0
	bD = 260
	if bC == cj {
		z = cj
		K = q
		L = s
		N = t
		O = bD
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	oV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oV {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = oV + 1
gc:
	oW = m.Env.PyObject_Size(m, u)
	a = m.M
	if oW == -1 {
		z = cj
		K = q
		L = s
		N = t
		O = bD
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	oX = m.Env.PyLong_FromSsize_t(m, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oX
	if oX == 0 {
		z = cj
		K = q
		L = s
		N = t
		O = bD
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO == 0 {
		z = cj
		K = q
		L = s
		N = t
		O = bD
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	oY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oY {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = oY + 1
gd:
	xV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = xV
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[87])))
	oZ = m.Env.PyNumber_Remainder(m, xX, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oZ
	if oZ != 0 {
		goto ge
	}
	z = aO
	K = q
	L = s
	N = t
	O = bD
	P = r
	Q = D
	R = E
	S = F
	T = G
	U = H
	V = A
	W = u
	X = I
	goto c
cE:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	t = oQ
	r = oR
	u = oS
	goto e
d:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dz == 0 {
		goto aQ
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nC {
		goto aQ
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = nD
	if nD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aQ:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nE
	if ac == nE {
		goto aR
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nF {
		goto aR
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nG
	if nG != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	f7 = aC
	by = aD
	goto eL
cF:
	ac = nB
	aC = 251
	aD = aq
	goto d
cG:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nA
	nB = nA
	goto cF
f:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nt
	if Z == nt {
		goto aS
	}
	nu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nu {
		goto aS
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nv
	if nv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aS:
	if bc == 0 {
		goto aT
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nw {
		goto aT
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nx
	if nx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aT:
	if ab == 0 {
		t = ah
		r = ar
		u = as
		goto e
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ny {
		t = ah
		r = ar
		u = as
		goto e
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nz
	if nz == 0 {
		oQ = ah
		oR = ar
		oS = as
		goto cE
	}
	t = ah
	r = ar
	u = as
	goto e
cH:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ar = nr
	as = ns
	goto f
eJ:
	if y == 0 {
		ar = aq
		as = bx
		goto f
	}
	np = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < np {
		ar = aq
		as = bx
		goto f
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nq
	if nq != 0 {
		ar = aq
		as = bx
		goto f
	}
	nr = aq
	ns = bx
	goto cH
ev:
	wD = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[88])))
	mw = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mw {
		ai = fL
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mw + 1
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[88])))
	ai = wF
gf:
	if Y == 0 {
		goto aU
	}
	mx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mx {
		goto aU
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = my
	if my != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mz
	mA = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[1])))
	fM = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[26])))
	wH = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, wG, fM, wH)
	a = m.M
	if cc == mz {
		goto gg
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < mB {
		aA = cc
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = mB + 1
	aA = cc
cI:
	wL = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[25])))
	wM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if mF == 0 {
		goto gh
	}
	wN = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, aA, mE)
	a = m.M
	fN = wN
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fN
	dr = 254
	if fN == 0 {
		ac = aA
		aC = dr
		aD = ai
		goto d
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mG {
		goto cJ
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mH
	if mH != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cJ:
	mI = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	fO = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[26])))
	wQ = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, wP, fO, wQ)
	a = m.M
	if cd == 0 {
		goto gj
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mJ {
		aB = cd
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mJ + 1
	aB = cd
cK:
	wU = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[36])))
	wV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(wV)+72))
	if mN == 0 {
		goto gk
	}
	wW = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, aB, mM)
	a = m.M
	bd = wW
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	if bd == 0 {
		ac = aB
		aC = dr
		aD = ai
		goto d
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mO {
		goto cL
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mP
	if mP != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cL:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	wY = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	wZ = m.G43
	if wY != wZ {
		ds = -2147483646
		dt = bh
		goto aV
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mQ {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mQ + 1
gm:
	mR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mR {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = mR + 1
gn:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fR
	fT = 3
	fU = b + 88
	mS = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < mS {
		ds = fT
		dt = fU
		goto aV
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = mT
	if mT != 0 {
		ds = fT
		dt = fU
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	ds = fT
	dt = fU
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w0
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bv = Fn8349(m, w1, dt, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if du == 0 {
		goto aW
	}
	mU = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mU {
		goto aW
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = mV
	if mV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	mW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mW {
		goto cM
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mX
	if mX != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mY = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < mY {
		goto cN
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = mZ
	if mZ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bv != 0 {
		goto gp
	}
	nn = 254
	no = ai
	goto eK
ex:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto gq
	}
	wA = m.G11
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_GivenExceptionMatches(m, mv, wB)
	a = m.M
	if wC == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gq:
	fK = Fn8355(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fK
	if fK != 0 {
		be = fK
		goto ez
	}
	nB = 0
	goto cF
cO:
	ac = 0
	aC = 254
	aD = ai
	goto d
gg:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto gr
	}
	wI = m.G11
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	wK = m.Env.PyErr_GivenExceptionMatches(m, mC, wJ)
	a = m.M
	if wK == 0 {
		goto cO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gr:
	mD = Fn8355(m, fM)
	a = m.M
	if mD == 0 {
		goto cO
	}
	aA = mD
	goto cI
gh:
	wO = m.Env.PyObject_GetAttr(m, aA, mE)
	a = m.M
	fN = wO
	goto gi
gj:
	mK = m.Env.PyErr_Occurred(m)
	a = m.M
	if mK == 0 {
		goto cP
	}
	wR = m.G11
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_GivenExceptionMatches(m, mK, wS)
	a = m.M
	if wT != 0 {
		goto gs
	}
	ac = 0
	aC = dr
	aD = ai
	goto d
cP:
	mL = Fn8355(m, fO)
	a = m.M
	if mL != 0 {
		aB = mL
		goto cK
	}
	ac = 0
	aC = dr
	aD = ai
	goto d
gs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cP
gk:
	wX = m.Env.PyObject_GetAttr(m, aB, mM)
	a = m.M
	bd = wX
	goto gl
gp:
	if y == 0 {
		ar = ai
		as = bv
		goto f
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < m0 {
		ar = ai
		as = bv
		goto f
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = m1
	if m1 != 0 {
		ar = ai
		as = bv
		goto f
	}
	nr = ai
	ns = bv
	goto cH
eA:
	w5 = m.Env.PyObject_GetAttr(m, be, m2)
	a = m.M
	fW = w5
	goto eB
eC:
	m8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m8 == 0 {
		goto gt
	}
	w8 = m.G11
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = m.Env.PyErr_GivenExceptionMatches(m, m8, w9)
	a = m.M
	if xa == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	fZ = Fn8355(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	if fZ == 0 {
		ac = dv
		aC = fX
		aD = aq
		goto d
	}
	bf = fZ
	goto eE
eF:
	xe = m.Env.PyObject_GetAttr(m, bf, m9)
	a = m.M
	bw = xe
	goto eG
eM:
	xm = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+84))
	if -1 < xn {
		goto v
	}
	if -1 < nR {
		goto v
	}
	xo = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if xo&1073741824 == 0 {
		goto v
	}
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if xp&64 == 0 {
		goto v
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+172))
	if f8 == 0 {
		goto gu
	}
	nS = *(*int32)(unsafe.Add(a, uint32(f8)+8))
	if nS < 1 {
		goto p
	}
	f9 = f8 + 16
	nT = nS
gv:
	xq = *(*int32)(unsafe.Add(a, uint32(f9)))
	if xq == aN {
		goto ax
	}
	nU = nT + -1
	if nU == 0 {
		goto p
	}
	f9 = f9 + 4
	nT = nU
	goto gv
v:
	xs = m.Env.PyErr_GivenExceptionMatches(m, bg, aN)
	a = m.M
	gb = xs
	goto bM
gu:
	ga = bg
gw:
	if ga == 0 {
		goto gx
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ga)+128))
	if nV != aN {
		ga = nV
		goto gw
	}
	goto ax
gx:
	xr = m.G14
	gb = base.B2i32(aN == xr)
	goto bM
eO:
	n6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n6 == 0 {
		goto gy
	}
	xy = m.G11
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	xA = m.Env.PyErr_GivenExceptionMatches(m, n6, xz)
	a = m.M
	if xA == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gy:
	n7 = Fn8355(m, ge)
	a = m.M
	if n7 == 0 {
		goto aq
	}
	aE = n7
	goto bP
eP:
	xE = m.Env.PyObject_GetAttr(m, aE, n8)
	a = m.M
	ad = xE
	goto eQ
eR:
	oa = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < oa {
		goto cQ
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ob
	if ob != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cQ:
	oc = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	gf = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[26])))
	xG = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, xF, gf, xG)
	a = m.M
	if cg == 0 {
		goto gz
	}
	od = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < od {
		aF = cg
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = od + 1
	aF = cg
cR:
	xK = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[36])))
	xL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(xL)+72))
	if oh == 0 {
		goto gA
	}
	xM = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, aF, og)
	a = m.M
	bA = xM
gB:
	if bA == 0 {
		bE = aF
		bF = ad
		goto ae
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oi {
		goto cS
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oj
	if oj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cS:
	xO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	xP = m.G43
	if xO == xP {
		goto gC
	}
	bB = 0
	ch = ad
	oo = -2147483646
	op = bh
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	xQ = Fn8349(m, ch, op, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = xQ
	if bB == 0 {
		goto aX
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < oq {
		goto aX
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = or
	if or != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aX:
	os = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < os {
		goto cT
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ot
	if ot != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ou {
		goto cU
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ov
	if ov != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cU:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ci == 0 {
		goto aq
	}
	if y == 0 {
		goto aY
	}
	ow = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ow {
		goto aY
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ox
	if ox != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	oy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oy {
		goto cV
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oz
	if oz != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cV:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dE == 0 {
		goto aZ
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < oA {
		goto aZ
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = oB
	if oB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aZ:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = oC
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dF == oC {
		goto a0
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oD {
		goto a0
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oE
	if oE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a0:
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oF
	dG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dG == oF {
		goto a1
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oG {
		goto a1
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oH
	if oH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
a1:
	oI = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = bc
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oJ
	if dH == oJ {
		goto a2
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < oK {
		goto a2
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = oL
	if oL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
a2:
	if Z == 0 {
		goto a3
	}
	oM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oM {
		goto a3
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oN
	if oN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	if ab != 0 {
		goto gE
	}
	t = J
	r = bz
	u = ci
	goto e
gz:
	oe = m.Env.PyErr_Occurred(m)
	a = m.M
	if oe == 0 {
		goto gF
	}
	xH = m.G11
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_GivenExceptionMatches(m, oe, xI)
	a = m.M
	if xJ == 0 {
		gr = ad
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gF:
	of = Fn8355(m, gf)
	a = m.M
	if of == 0 {
		gr = ad
		goto ap
	}
	aF = of
	goto cR
gA:
	xN = m.Env.PyObject_GetAttr(m, aF, og)
	a = m.M
	bA = xN
	goto gB
gC:
	gg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < ok {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = ok + 1
gG:
	ol = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < ol {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = ol + 1
gH:
	om = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < om {
		goto cW
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = on
	if on != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cW:
	bB = gh
	ch = gg
	oo = 3
	op = b + 88
	goto gD
gE:
	oO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if !(oO <= 1073741823) {
		t = J
		r = bz
		u = ci
		goto e
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oP
	if oP != 0 {
		t = J
		r = bz
		u = ci
		goto e
	}
	oQ = J
	oR = bz
	oS = ci
	goto cE
ga:
	xU = m.Env.PyObject_GetAttr(m, q, oT)
	a = m.M
	bC = xU
	goto gb
ge:
	o0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o0 {
		goto cX
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o1
	if o1 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cX:
	xY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xZ
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[76])))
	o2 = 0
	ck = m.Env.PyObject_VectorcallMethod(m, x1, b+88, int32(-2147483646), o2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	dI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dI == o2 {
		goto a4
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < o3 {
		goto a4
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = o4
	if o4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o5 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < o5 {
		goto cY
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = o6
	if o6 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	o7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < o7 {
		goto cZ
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = o8
	if o8 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cZ:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	if ck == dJ {
		z = dJ
		K = q
		L = s
		N = t
		O = bD
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < o9 {
		goto c0
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pa
	if pa != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
c0:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pb
	x2 = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[75])))
	x3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if pd == pb {
		goto gI
	}
	x4 = m.T0[pd].(func(*base.Module, int32, int32) int32)(m, q, pc)
	a = m.M
	at = x4
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	pe = 261
	if at == 0 {
		z = dJ
		K = q
		L = s
		N = t
		O = pe
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	pf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pf {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = pf + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	cl = m.Env.PyObject_VectorcallMethod(m, x7, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	pg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pg {
		goto c1
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ph
	if ph != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	pi = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pi {
		goto c2
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = pj
	if pj != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
c2:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gl
	if cl == gl {
		z = gl
		K = q
		L = s
		N = t
		O = pe
		P = r
		Q = D
		R = E
		S = F
		T = G
		U = H
		V = A
		W = u
		X = I
		goto c
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pk {
		goto c3
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pl
	if pl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	x8 = m.G74
	gm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(x8)))
	if gm == dK {
		goto w
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+172))
	if gn == 0 {
		goto gL
	}
	pm = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	if pm < 1 {
		aZ = t
		ak = D
		y = u
		Y = r
		c = F
		f = G
		h = H
		g = I
		al = E
		a0 = A
		goto z
	}
	gp = gn + 16
	pn = pm
gM:
	x9 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if x9 == dK {
		goto w
	}
	po = pn + -1
	if po != 0 {
		gp = gp + 4
		pn = po
		goto gM
	}
	aZ = t
	ak = D
	y = u
	Y = r
	c = F
	f = G
	h = H
	g = I
	al = E
	a0 = A
	goto z
gI:
	x5 = m.Env.PyObject_GetAttr(m, q, pc)
	a = m.M
	at = x5
	goto gJ
w:
	goto eo
gL:
	gq = gm
gN:
	if gq == 0 {
		goto gO
	}
	pp = *(*int32)(unsafe.Add(a, uint32(gq)+128))
	if pp != dK {
		gq = pp
		goto gN
	}
	goto w
gO:
	ya = m.G14
	if dK != ya {
		aZ = t
		ak = D
		y = u
		Y = r
		c = F
		f = G
		h = H
		g = I
		al = E
		a0 = A
		goto z
	}
	goto w
em:
	gs = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pz {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = pz + 1
gP:
	cn = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if cn != 0 {
		goto gQ
	}
	gt = 0
c4:
	co = gt
	cp = gs
	pC = aG
	goto en
gQ:
	pA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < pA {
		gt = cn
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = pA + 1
	gt = cn
	goto c4
}
