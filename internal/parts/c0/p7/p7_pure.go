//go:build !arm64 && !amd64

package p7

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p6"
	"unsafe"
)

func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, k, l, n, o, p, q, g int32
	var r float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = m.G36
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
a:
	return g
b:
	o = m.G35
	if c != o {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_mul(r, base.F64_convert_i32_s(l2)))
	a = m.M
	return p
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	i = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)*base.I64_extend_i32_s(l2))
	a = m.M
	return i
e:
	j = m.G36
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return n
f:
	f = 0 - e
	goto g
d:
	q = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = q
	goto a
}
func Fn1345(m *base.Module, l0 int32) int32 {
	a := m.M
	var DX, c, DY, ja, DZ, D0, D1, jb, jc, gb, g8, jd, je, jf, jg, jh int32
	var ji, g9, D2, D3, D4, D5, ha, hb, jj, D6, jk, hc, D7, jl, D8, jm int32
	var jn, jo, jp, jq, jr, js, hd, ae, ek, jt, ju, he, D9, Ea, dd, gc int32
	var bZ, Eb, Ec, jv, jw, Ed, jx, jy, hf, el, Ee, Ef, hg, gd, hh, hi int32
	var ge, gf, hj, hk, gg, hl, Eg, Eh, jz, jA, gh, Ei, gi, jB, jC, Ej int32
	var jD, jE, hm, gj, jF, Ek, jG, jH, hn, ho, jI, jJ, jK, jL, jM, hp int32
	var hq, El, Em, En, jN, av, Eo, jO, Ep, jP, de, Eq, jQ, Er, jR, Es int32
	var jS, Et, jT, Eu, jU, Ev, jV, Ew, em, en, jW, jX, jY, jZ, j0, Ex int32
	var j1, Ey, Ez, EA, j2, eo, j3, j4, j5, j6, EB, EC, j7, ED, EE, hr int32
	var EF, j8, EG, EH, EI, hs, EJ, EK, EL, EM, ht, EN, EO, j9, EP, EQ int32
	var ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, ag, E3, E4, E5 int32
	var df, ka, kb, E6, E7, E8, kc, kd, E9, Fa, dg, ke, kf, Fb, Fc, Fd int32
	var kg, kh, Fe, Ff, dh, ki, kj, Fg, Fh, Fi, kk, kl, Fj, Fk, di, km int32
	var kn, Fl, Fm, Fn, ko, kp, Fo, Fp, dj, kq, kr, Fq, Fr, Fs, ks, kt int32
	var Ft, Fu, dk, ku, kv, Fv, Fw, Fx, kw, kx, ep, Fy, Fz, dl, hu, ky int32
	var FA, FB, FC, kz, kA, FD, FE, aK, FF, kB, FG, kC, FH, FI, b0, kD int32
	var kE, Y, kF, kG, kH, kI, gk, Z, kJ, kK, af, hv, kL, kM, FJ, D int32
	var kN, FK, FL, kO, kP, FM, FN, kQ, kR, kS, FO, FP, kT, kU, FQ, FR int32
	var kV, kW, kX, FS, FT, kY, kZ, FU, FV, k0, k1, k2, FW, FX, k3, k4 int32
	var FY, FZ, k5, k6, k7, F0, F1, k8, hw, F2, F3, b1, F4, k9, la, F5 int32
	var F6, F7, lb, lc, ld, le, lf, lg, lh, li, F8, F9, dm, lj, lk, Ga int32
	var Gb, Gc, ll, lm, hx, Gd, Ge, Gf, Gg, hy, Gh, Gi, Gj, Gk, ln, gl int32
	var Gl, lo, Gm, Gn, d, Go, Gp, b2, Gq, Gr, Gs, lp, Gt, Gu, lq, lr int32
	var ls, lt, al, lu, lv, Gv, Gw, Gx, Gy, lw, Gz, GA, GB, GC, lx, GD int32
	var GE, GF, GG, ly, GH, GI, GJ, GK, gm, eq, GL, GM, GN, GO, aw, GP int32
	var er, GQ, GR, GS, lz, GT, GU, lA, lB, lC, lD, gn, lE, es, GV, GW int32
	var GX, GY, b3, GZ, b4, hz, lF, lG, G4, Ha, Hb, lH, Hc, Hd, lI, lJ int32
	var lK, lL, hA, et, He, Hf, Hg, Hh, am, Hi, gp, Hj, Hk, lM, Hl, Hm int32
	var aL, Hn, lN, Ho, lO, Hp, Hq, hB, lP, lQ, Hr, Hs, Ht, Hu, Hv, lR int32
	var Hw, Hx, lS, lT, lU, lV, hC, eu, Hy, Hz, HA, HB, aq, HC, gq, HD int32
	var HE, lW, HF, HG, lX, HH, HI, HJ, HK, HL, lY, HM, HN, lZ, l1, l2 int32
	var l3, gr, l4, ev, HO, HP, HQ, HR, dn, HS, l5, HT, HU, b5, l6, l7 int32
	var HV, HW, HX, l8, HY, HZ, l9, ma, mb, mc, gs, md, ew, H0, H1, H2 int32
	var H3, do, H4, me, H5, H6, b6, mf, mg, H7, H8, H9, mh, Ia, Ib, mi int32
	var mj, mk, ml, gt, mm, ex, Ic, Id, Ie, If, dp, Ig, mn, Ih, Ii, b7 int32
	var mo, mp, Ij, Ik, Il, mq, Im, In, mr, ms, mt, mu, hD, ey, Io, Ip int32
	var Iq, Ir, aM, Is, It, Iu, Iv, mv, Iw, Ix, mw, mx, my, mz, hE, ez int32
	var Iy, Iz, IA, IB, aN, IC, ID, IE, IF, mA, IG, IH, mB, mC, mD, mE int32
	var hF, eA, II, IJ, IK, IL, aO, IM, IN, IO, IP, mF, IQ, IR, mG, mH int32
	var mI, mJ, hG, eB, IS, IT, IU, IV, aP, IW, IX, IY, IZ, mK, I0, I1 int32
	var mL, mM, mN, mO, hH, eC, I2, I3, I4, I5, aQ, I6, I7, I8, I9, mP int32
	var Ja, Jb, mQ, mR, mS, mT, mU, Jc, Jd, Je, b8, Jf, mV, mW, Jg, Jh int32
	var Ji, mX, mY, mZ, m0, m1, Jj, Jk, dq, m2, m3, Jl, Jm, Jn, Jo, m4 int32
	var m5, hI, hJ, Jp, m6, Jq, b, Jr, Js, b9, Jt, Ju, Jv, m7, Jw, Jx int32
	var m8, m9, na, nb, aR, nc, Jy, Jz, JA, JB, gu, eD, JC, JD, JE, JF int32
	var as, JG, JH, hK, nd, eE, JI, JJ, JK, ne, JL, JM, nf, ng, nh, ni int32
	var gv, nj, eF, JN, JO, JP, JQ, aS, JR, JS, JT, JU, nk, JV, JW, nl int32
	var nm, hL, nn, no, gw, np, eG, JX, JY, JZ, J0, aT, J1, J2, J3, J4 int32
	var nq, J5, J6, nr, ns, hM, nt, nu, gx, nv, eH, J7, J8, J9, Ka, aU int32
	var Kb, Kc, Kd, Ke, nw, Kf, Kg, nx, ny, hN, nz, nA, gy, nB, eI, Kh int32
	var Ki, Kj, Kk, ax, Kl, Km, hO, nC, Kn, Ko, Kp, nD, Kq, Kr, nE, nF int32
	var hP, nG, nH, gz, nI, eJ, Ks, Kt, Ku, Kv, aV, Kw, Kx, Ky, Kz, nJ int32
	var KA, KB, nK, nL, hQ, nM, nN, gA, nO, eK, KC, KD, KE, KF, aW, KG int32
	var KH, KI, KJ, nP, KK, KL, nQ, nR, hR, nS, nT, gB, nU, eL, KM, KN int32
	var KO, KP, aX, KQ, KR, KS, KT, nV, KU, KV, nW, nX, hS, nY, nZ, gC int32
	var n0, eM, KW, KX, KY, KZ, aY, K0, K1, K2, K3, n1, K4, K5, n2, n3 int32
	var hT, n4, n5, gD, n6, eN, K6, K7, K8, K9, aZ, La, Lb, Lc, Ld, n7 int32
	var Le, Lf, n8, n9, hU, oa, ob, gE, oc, eO, Lg, Lh, Li, Lj, a0, Lk int32
	var Ll, Lm, Ln, od, Lo, Lp, oe, of, hV, og, oh, gF, oi, eP, Lq, Lr int32
	var Ls, Lt, a1, Lu, Lv, Lw, Lx, oj, Ly, Lz, ok, ol, hW, om, on, hX int32
	var ay, oo, op, LA, LB, LC, hY, hZ, eQ, LD, LE, LF, LG, az, h0, LH int32
	var eR, LI, LJ, LK, oq, LL, LM, or, os, ot, ou, LN, LO, ov, LP, LQ int32
	var ow, a2, h1, gG, LR, LS, a3, LT, ox, LU, oy, LV, LW, dr, oz, oA int32
	var oB, eS, oC, oD, ca, oE, oF, oG, oH, LX, LY, LZ, oI, L0, L3, oJ int32
	var oK, oL, oM, L5, L7, oN, Ma, Mb, oO, cb, h2, Mc, Md, a4, Me, oP int32
	var Mf, oQ, Mg, Mh, ds, h3, oR, oS, eT, oT, oU, cc, oV, oW, oX, oY int32
	var Mi, Mj, Mk, oZ, Ml, Mm, o0, o1, o2, o3, Mn, Mo, o4, Mp, Mq, o5 int32
	var dt, o6, o7, Mr, Ms, a5, Mt, o8, Mu, o9, Mv, Mw, du, pa, pb, eU int32
	var pc, pd, cd, pe, pf, pg, ph, Mx, My, Mz, pi, MA, MB, pj, pk, pl int32
	var pm, MC, MD, pn, ME, MF, po, a6, h4, gH, MG, MH, a7, MI, pp, MJ int32
	var pq, MK, ML, dv, pr, ps, pt, eV, pu, pv, ce, pw, px, py, pz, MM int32
	var MN, MO, pA, MP, MQ, pB, pC, pD, pE, MR, MS, pF, MT, MU, pG, cf int32
	var h5, MV, MW, a8, MX, pH, MY, pI, MZ, M0, dw, h6, pJ, pK, eW, pL int32
	var pM, cg, pN, pO, pP, pQ, M1, M2, M3, pR, M4, M5, pS, pT, pU, pV int32
	var M6, M7, pW, M8, M9, pX, dx, pY, pZ, Na, Nb, a9, Nc, p0, Nd, p1 int32
	var Ne, Nf, dy, p2, p3, eX, p4, p5, ch, p6, p7, p8, p9, Ng, Nh, Ni int32
	var qa, Nj, Nk, qb, qc, qd, qe, Nl, Nm, qf, Nn, No, qg, ba, h7, gI int32
	var Np, Nq, bb, Nr, qh, Ns, qi, Nt, Nu, dz, qj, qk, ql, eY, qm, qn int32
	var ci, qo, qp, qq, qr, Nv, Nw, Nx, qs, Ny, Nz, qt, qu, qv, qw, NA int32
	var NB, qx, NC, ND, qy, cj, h8, NE, NF, bc, NG, qz, NH, qA, NI, NJ int32
	var dA, h9, qB, qC, eZ, qD, qE, ck, qF, qG, qH, qI, NK, NL, NM, qJ int32
	var NN, NO, qK, qL, qM, qN, NP, NQ, qO, NR, NS, qP, dB, qQ, qR, NT int32
	var NU, bd, NV, qS, NW, qT, NX, NY, dC, qU, qV, e0, qW, qX, cl, qY int32
	var qZ, q0, q1, NZ, N0, N1, q2, N2, N3, q3, q4, q5, q6, N4, N5, q7 int32
	var N6, N7, q8, be, ia, gJ, N8, N9, bf, Oa, q9, Ob, ra, Oc, Od, dD int32
	var rb, rc, rd, e1, re, rf, cm, rg, rh, ri, rj, Oe, Of, Og, rk, Oh int32
	var Oi, rl, rm, rn, ro, Oj, Ok, rp, Ol, Om, rq, cn, ib, On, Oo, bg int32
	var Op, rr, Oq, rs, Or, Os, dE, ic, rt, ru, e2, rv, rw, co, rx, ry int32
	var rz, rA, Ot, Ou, Ov, rB, Ow, Ox, rC, rD, rE, rF, Oy, Oz, rG, OA int32
	var OB, rH, dF, rI, rJ, OC, OD, bh, OE, rK, OF, rL, OG, OH, dG, rM int32
	var rN, e3, rO, rP, cp, rQ, rR, rS, rT, OI, OJ, OK, rU, OL, OM, rV int32
	var rW, rX, rY, ON, OO, rZ, OP, OQ, r0, bi, id, gK, OR, OS, bj, OT int32
	var r1, OU, r2, OV, OW, dH, r3, r4, r5, e4, r6, r7, cq, r8, r9, sa int32
	var sb, OX, OY, OZ, sc, O0, O1, sd, se, sf, sg, O2, O3, O4, O5, sh int32
	var O6, O7, O8, bk, si, sj, O9, Pa, Pb, gL, e5, Pc, Pd, Pe, Pf, aA int32
	var Pg, e6, Ph, Pi, Pj, sk, Pk, Pl, sl, sm, sn, so, Pm, Pn, sp, Po int32
	var Pp, sq, dI, sr, Pq, Pr, bl, Ps, ss, Pt, st, Pu, Pv, dJ, su, sv int32
	var sw, e7, sx, sy, cr, sz, sA, sB, sC, Pw, Px, Py, sD, Pz, PA, sE int32
	var sF, sG, sH, PB, PC, sI, PD, PE, sJ, dK, sK, sL, PF, PG, bm, PH int32
	var sM, PI, sN, PJ, PK, dL, sO, sP, e8, sQ, sR, cs, sS, sT, sU, sV int32
	var PL, PM, PN, sW, PO, PP, sX, sY, sZ, s0, PQ, PR, s1, PS, PT, s2 int32
	var ct, s3, ie, PU, PV, bn, PW, s4, PX, s5, PY, PZ, dM, s6, s7, e9 int32
	var s8, s9, cu, ta, tb, tc, td, P0, P1, P2, te, P3, P4, tf, tg, th int32
	var ti, P5, P6, tj, P7, P8, tk, tl, dN, tm, P9, Qa, bo, Qb, tn, Qc int32
	var to, Qd, Qe, dO, tp, tq, tr, fa, ts, tt, cv, tu, tv, tw, tx, Qf int32
	var Qg, Qh, ty, Qi, Qj, tz, tA, tB, tC, Qk, Ql, tD, Qm, Qn, tE, tF int32
	var dP, tG, tH, Qo, Qp, bp, Qq, tI, Qr, tJ, Qs, Qt, dQ, tK, tL, fb int32
	var tM, tN, cw, tO, tP, tQ, tR, Qu, Qv, Qw, tS, Qx, Qy, tT, tU, tV int32
	var tW, Qz, QA, tX, QB, QC, tY, cx, tZ, ig, QD, QE, bq, QF, t0, QG int32
	var t1, QH, QI, dR, t2, t3, fc, t4, t5, cy, t6, t7, t8, t9, QJ, QK int32
	var QL, ua, QM, QN, ub, uc, ud, ue, QO, QP, uf, QQ, QR, ug, uh, dS int32
	var ui, QS, QT, br, QU, uj, QV, uk, QW, QX, dT, ul, um, un, fd, uo int32
	var up, cz, uq, ur, us, ut, QY, QZ, Q0, uu, Q1, Q2, uv, uw, ux, uy int32
	var Q3, Q4, uz, Q5, Q6, uA, uB, dU, uC, uD, Q7, Q8, bs, Q9, uE, Ra int32
	var uF, Rb, Rc, dV, uG, uH, fe, uI, uJ, cA, uK, uL, uM, uN, Rd, Re int32
	var Rf, uO, Rg, Rh, uP, uQ, uR, uS, Ri, Rj, uT, Rk, Rl, uU, cB, uV int32
	var ih, Rm, Rn, bt, Ro, uW, Rp, uX, Rq, Rr, dW, uY, uZ, ff, u0, u1 int32
	var cC, u2, u3, u4, u5, Rs, Rt, Ru, u6, Rv, Rw, u7, u8, u9, va, Rx int32
	var Ry, vb, Rz, RA, vc, vd, dX, ve, RB, RC, bu, RD, vf, RE, vg, RF int32
	var RG, dY, vh, vi, vj, fg, vk, vl, cD, vm, vn, vo, vp, RH, RI, RJ int32
	var vq, RK, RL, vr, vs, vt, vu, RM, RN, vv, RO, RP, vw, vx, dZ, vy int32
	var vz, RQ, RR, bv, RS, vA, RT, vB, RU, RV, d0, vC, vD, fh, vE, vF int32
	var cE, vG, vH, vI, vJ, RW, RX, RY, vK, RZ, R0, vL, vM, vN, vO, R1 int32
	var R2, vP, R3, R4, vQ, cF, vR, ii, R5, R6, bw, R7, vS, R8, vT, R9 int32
	var Sa, d1, vU, vV, fi, vW, vX, cG, vY, vZ, v0, v1, Sb, Sc, Sd, v2 int32
	var Se, Sf, v3, v4, v5, v6, Sg, Sh, v7, Si, Sj, v8, v9, d2, wa, Sk int32
	var Sl, bx, Sm, wb, Sn, wc, So, Sp, d3, wd, we, wf, fj, wg, wh, cH int32
	var wi, wj, wk, wl, Sq, Sr, Ss, wm, St, Su, wn, wo, wp, wq, Sv, Sw int32
	var Sx, Sy, wr, Sz, SA, SB, ij, fk, SC, SD, SE, SF, by, SG, SH, SI int32
	var SJ, ws, SK, SL, wt, wu, wv, ww, SM, SN, wx, SO, SP, wy, wz, d4 int32
	var wA, wB, SQ, SR, bz, SS, wC, ST, wD, SU, SV, d5, wE, wF, fl, wG int32
	var wH, cI, wI, wJ, wK, wL, SW, SX, SY, wM, SZ, S0, wN, wO, wP, wQ int32
	var S1, S2, wR, S3, S4, wS, cJ, wT, S5, S6, bA, S7, wU, S8, wV, S9 int32
	var Ta, d6, wW, wX, wY, fm, wZ, w0, cK, w1, w2, w3, w4, Tb, Tc, Td int32
	var w5, Te, Tf, w6, w7, w8, w9, Tg, Th, xa, Ti, Tj, xb, xc, d7, xd int32
	var Tk, Tl, bB, Tm, xe, Tn, xf, To, Tp, d8, xg, xh, xi, fn, xj, xk int32
	var cL, xl, xm, xn, xo, Tq, Tr, Ts, xp, Tt, Tu, xq, xr, xs, xt, Tv int32
	var Tw, xu, Tx, Ty, xv, xw, d9, xx, xy, Tz, TA, bC, TB, xz, TC, xA int32
	var TD, TE, ea, xB, xC, fo, xD, xE, cM, xF, xG, xH, xI, TF, TG, TH int32
	var xJ, TI, TJ, xK, xL, xM, xN, TK, TL, xO, TM, TN, xP, xQ, cN, xR int32
	var TO, TP, bD, TQ, xS, TR, xT, TS, TT, eb, xU, xV, xW, fp, xX, xY int32
	var cO, xZ, x0, x1, x2, TU, TV, TW, x3, TX, TY, x4, x5, x6, x7, TZ int32
	var T1, x8, T2, T3, x9, ec, ya, T4, T5, bE, T6, yb, T7, yc, T8, T9 int32
	var ed, yd, ye, yf, fq, yg, yh, cP, yi, yj, yk, yl, Ua, Ub, Uc, ym int32
	var Ud, Ue, yn, yo, yp, yq, Uf, Ug, Uh, Ui, yr, Uj, Uk, Ul, ik, fr int32
	var Um, Un, Uo, Up, bF, Uq, Ur, Us, Ut, ys, Uu, Uv, yt, yu, yv, yw int32
	var Uw, Ux, yx, Uy, Uz, yy, ee, yz, yA, UA, UB, bG, UC, yB, UD, yC int32
	var UE, UF, ef, yD, yE, fs, yF, yG, cQ, yH, yI, yJ, yK, UG, UH, UI int32
	var yL, UJ, UK, yM, yN, yO, yP, UL, UM, yQ, UN, UO, yR, cR, yS, UP int32
	var UQ, bH, UR, yT, US, yU, UT, UU, eg, yV, yW, yX, ft, yY, yZ, cS int32
	var y0, y1, y2, y3, UV, UW, UX, y4, UY, UZ, y5, y6, y7, y8, U0, U1 int32
	var y9, U2, U3, za, eh, zb, U4, U5, bI, U6, zc, U7, zd, U8, U9, ei int32
	var ze, zf, zg, fu, zh, zi, cT, zj, zk, zl, zm, Va, Vb, Vc, zn, Vd int32
	var Ve, zo, zp, zq, zr, Vf, Vg, Vh, Vi, zs, Vj, Vk, Vl, zt, Vm, Vn int32
	var Vo, cU, Vp, zu, zv, Vq, Vr, Vs, zw, zx, zy, zz, il, fv, Vt, Vu int32
	var Vv, Vw, cV, Vx, zA, Vy, Vz, VA, zB, zC, im, fw, VB, VC, VD, VE int32
	var cW, VF, zD, VG, VH, VI, zE, zF, in, fx, VJ, VK, VL, VM, cX, VN int32
	var zG, VO, VP, VQ, zH, zI, VR, aa, zJ, E, zK, zL, N, gM, fy, io int32
	var zM, zN, VS, z, zO, VT, VU, zP, zQ, ip, ad, at, VV, VW, VX, VY int32
	var VZ, V0, V1, V2, V3, V4, V5, V6, fz, iq, V7, V8, V9, Wa, au, Wb int32
	var Wc, fA, Wd, We, Wf, zR, Wg, Wh, zS, zT, zU, zV, ir, fB, Wi, Wj int32
	var Wk, Wl, bJ, Wm, Wn, Wo, Wp, zW, Wq, Wr, zX, zY, zZ, z0, is, fC int32
	var Ws, Wt, Wu, Wv, bK, Ww, Wx, Wy, Wz, z1, WA, WB, z2, z3, z4, z5 int32
	var it, fD, WC, WD, WE, WF, bL, WG, WH, WI, WJ, z6, WK, WL, z7, z8 int32
	var z9, Aa, WM, WN, bM, WO, Ab, Ac, Ad, Ae, WP, WQ, WR, Af, Ag, Ah int32
	var Ai, Aj, Ak, Al, Am, bN, An, WS, WT, WU, WV, gN, fE, WW, WX, WY int32
	var WZ, bO, W0, fF, Ao, Ap, W1, W2, W3, Aq, Ar, aB, As, W4, W5, W6 int32
	var W7, At, W8, W9, Xa, Xb, gO, fG, Xc, Xd, Xe, Xf, bP, Xg, fH, Au int32
	var Av, Xh, Xi, Xj, Aw, Ax, iu, fI, Xk, Xl, Xm, Xn, cY, Xo, Ay, Xp int32
	var Xq, Xr, Az, AA, iv, fJ, Xs, Xt, Xu, Xv, cZ, Xw, AB, Xx, Xy, Xz int32
	var AC, AD, iw, fK, XA, XB, XC, XD, c0, XE, AE, XF, XG, XH, AF, AG int32
	var gP, fL, XI, XJ, XK, XL, an, XM, XN, XO, AH, AI, XP, XQ, bQ, XR int32
	var AJ, XS, AK, XT, XU, ix, iy, AL, AM, XV, XW, AN, AO, XX, XY, XZ int32
	var AP, AQ, iz, fM, X0, X1, X2, X3, c1, X4, AR, X5, X6, X7, AS, AT int32
	var iA, fN, X8, X9, Ya, Yb, c2, Yc, AU, Yd, Ye, Yf, AV, AW, iB, fO int32
	var Yg, Yh, Yi, Yj, c3, Yk, AX, Yl, Ym, Yn, AY, AZ, gQ, fP, Yo, Yp int32
	var Yq, Yr, c4, Ys, A0, Yt, Yu, Yv, A1, A2, Yw, A3, Yx, Yy, A4, Yz int32
	var YA, YB, YC, aC, A5, YD, YE, A6, YF, YG, YH, aD, A7, A8, YI, A9 int32
	var YJ, Ba, YK, YL, c5, Bb, Bc, Bd, Be, Bf, YM, YN, YO, Bg, Bh, gR int32
	var fQ, YP, YQ, YR, YS, c6, YT, Bi, YU, YV, YW, Bj, Bk, YX, YY, bR int32
	var YZ, Bl, Y0, Bm, Y1, Y2, c7, Bn, Bo, Bp, Bq, ab, Br, Bs, Bt, ah int32
	var iC, iD, iE, iF, Bu, Bv, Bw, ar, Bx, iG, By, Y3, Y4, ac, Bz, BA int32
	var BB, Y5, Y6, BC, BD, BE, iH, fR, Y7, Y8, Y9, Za, bS, Zb, Zc, Zd int32
	var Ze, BF, Zf, Zg, BG, BH, BI, BJ, gS, aE, BK, BL, BM, Zh, Zi, Zj int32
	var gT, fS, Zk, Zl, Zm, Zn, aF, Zo, fT, Zp, Zq, Zr, BN, Zs, Zt, BO int32
	var BP, BQ, BR, Zu, Zv, c8, iI, Zw, BS, BT, Zx, Zy, Zz, BU, BV, BW int32
	var BX, BY, BZ, B0, B1, ej, B2, B3, ZA, ZB, ZC, B4, B5, iJ, iK, iL int32
	var B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, ai, aj, ak, Ch, iM int32
	var Ci, Cj, Ck, iN, Cl, Cm, Cn, Co, Cp, fU, iO, Cq, Cr, Cs, Ct, Cu int32
	var iP, Cv, Cw, Cx, Cy, Cz, CA, iQ, CB, CC, CD, CE, CF, CG, iR, CH int32
	var CI, CJ, CK, CL, CM, iS, CN, CO, CP, CQ, CR, CS, iT, CT, CU, CV int32
	var CW, ao, CX, CY, CZ, iU, C0, C1, C2, C3, gU, gV, ZD, ZE, ZF, ZG int32
	var ap, C4, C5, gW, C6, C7, gX, C8, C9, gY, Da, Db, gZ, g, h, i int32
	var j, Dc, s, t, u, O, P, Q, R, Dd, iV, iW, g0, iX, De, Df int32
	var A, B, C, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, iY, Dr int32
	var aG, aH, aI, aJ, Ds, iZ, v, w, x, y, Dt, Du, Dv, Dw, Dx, Dy int32
	var bT, bU, bV, bW, bX, bY, G, F, H, I, J, K, L, Dz, DA, S int32
	var T, U, V, W, X, DB, DC, fV, fW, fX, fY, fZ, f0, l, n, o int32
	var p, q, k, r, DD, DE, i0, i1, i2, i3, i4, i5, g1, g2, g3, g4 int32
	var g5, g6, DF, DG, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, DH, DI int32
	var c9, da, db, dc, DJ, DK, DL, DM, DN, DO, DP, ZH, ZI, ZJ, i6, i7 int32
	var DQ, DR, e, f, ZK, DS, ZL, ZM, i8, DT, g7, ZN, DU, DV, ZO, ZP int32
	var ZQ, ZR, ZS, ZT, DW, i9 int32
	var ZU, ZV, ZW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D6, F4, GP, GZ, Hi, HC, HS, H4, Ig, Is, IC, IM, IW, I6, Jf, JG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = JR, J1, Kb, Kl, Kw, KG, KQ, K0, La, Lk, Lu, LH, Pg, SG, Uq, Vp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vx, VF, VN, Wb, Wc, Wm, Ww, WG, WO, W0, Xg, Xo, Xw, XE, XM, X4
	_, _, _, _, _, _, _, _ = Yc, Yk, Ys, YT, Zb, Zo, Zw, ZG
	DX = m.G0
	c = DX - 272
	m.G0 = c
	DY = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[0])))
	if ja == 0 {
		goto fP
	}
	if ja != l0 {
		goto fQ
	}
	i9 = 0
M:
	m.G0 = c + 272
	return i9
fP:
	jb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jb {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jb + 1
fR:
	jc = m.G1
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[0]))) = l0
	gb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1]))) = gb
	g8 = 0
	if gb != 0 {
		goto fS
	}
	e = g8
	f = 1
a:
	ZK = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[0])))
	if DS == 0 {
		goto fT
	}
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[1])))
	if e^1|base.B2i32(ZM == 0) != 0 {
		g7 = DS
		goto fU
	}
	i8 = m.G1
	Fn1375(m, i8+75338, f, i8+2201)
	a = m.M
	DT = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[0])))
	if DT == 0 {
		goto o
	}
	g7 = DT
fU:
	ZN = m.G1
	*(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[0]))) = 0
	DU = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < DU {
		goto o
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = DV
	if DV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
o:
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[0])))
	if ZT != 0 {
		goto fV
	}
	DW = -1
fW:
	i9 = DW
	goto M
fQ:
	DZ = m.G1
	D0 = m.G6
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	m.Env.PyErr_SetString(m, D1, DZ+97897)
	a = m.M
	i9 = -1
	goto M
fS:
	jd = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < jd {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = jd + 1
fX:
	je = m.G1
	jf = m.Env.PyImport_AddModuleRef(m, je+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[2]))) = jf
	if jf == 0 {
		e = g8
		f = 1
		goto a
	}
	jg = m.G1
	jh = m.Env.PyImport_AddModuleRef(m, jg+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[3]))) = jh
	if jh == 0 {
		e = g8
		f = 1
		goto a
	}
	ji = 0
	g9 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[0])))
	D3 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[2])))
	D4 = m.Env.PyObject_SetAttrString(m, D2, g9+83040, D3)
	a = m.M
	if !(ji <= D4) {
		e = ji
		f = 1
		goto a
	}
	D5 = m.G7
	ha = *(*int32)(unsafe.Add(a, uint32(D5)))
	if ha&-65536 == 51314688 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = int32(uint32(ha) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+52))) = int32(uint32(ha)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 64424509443
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hb + 75343
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hb + 50801
	jj = c + 64
	D6 = m.Env.PyOS_snprintf(m, jj, int32(200), hb+74492, c+32)
	a = m.M
	jk = 1
	hc = 0
	D7 = m.Env.PyErr_WarnEx(m, hc, jj, jk)
	a = m.M
	if D7 < hc {
		e = hc
		f = jk
		goto a
	}
fY:
	jl = 0
	D8 = m.G1
	jm = m.Env.PyTuple_New(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[4]))) = jm
	if jm == 0 {
		e = jl
		f = 1
		goto a
	}
	jn = 0
	jo = m.G1
	jp = m.Env.PyBytes_FromStringAndSize(m, jo+98896, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[5]))) = jp
	if jp == 0 {
		e = jn
		f = 1
		goto a
	}
	jq = 0
	jr = m.G1
	js = m.Env.PyUnicode_FromStringAndSize(m, jr+98896, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[6]))) = js
	if js == 0 {
		e = jq
		f = 1
		goto a
	}
	hd = 0
	ae = m.Env.PyBytes_FromStringAndSize(m, hd, int32(11786))
	a = m.M
	if ae == hd {
		e = hd
		f = 1
		goto a
	}
	ek = ae + 16
	jt = 0
	ju = jt
	he = jt
fZ:
	D9 = m.G1
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(D9+238352+he))))
	dd = ju
	gc = Ea | 65280
	bZ = he + 1
f0:
	if gc&1 == 0 {
		goto f1
	}
	Eb = m.G1
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(Eb+238352+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(ek+dd))) = uint8(Ec)
	jv = 1
	ge = dd + jv
	gf = bZ + jv
f2:
	if 11786 <= uint32(ge) {
		goto f3
	}
	if gc&512 == 0 {
		ju = ge
		he = gf
		goto fZ
	}
	dd = ge
	gc = int32(uint32(gc) >> 1)
	bZ = gf
	goto f0
f3:
	if gf != 7776 {
		goto f4
	}
	hj = 0
	hk = hj
	gg = hj
	hl = hj
f5:
	Eg = m.G1
	Eh = int32(*(*uint16)(unsafe.Add(a, uint32(Eg+236400+gg))))
	jz = Eh & 511
	jA = 0
	gh = m.Env.PyUnicode_DecodeUTF8(m, ek+hk, jz, jA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gh
	if gh == jA {
		gi = gh
		goto N
	}
	if uint32(hl) < 39 {
		gi = gh
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, c+64)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gi = Ei
N:
	if gi != 0 {
		goto f6
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jB {
		goto O
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jC
	if jC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	e = 0
	f = 1
	goto a
f1:
	jw = bZ + 2
	Ed = m.G1
	jx = Ed + 238352 + bZ
	jy = int32(*(*int8)(unsafe.Add(a, uint32(jx))))
	hf = jy & 255
	el = int32(*(*uint8)(unsafe.Add(a, uint32(jx+1))))
	if jy <= -1 {
		goto f7
	}
	hg = jw
	gd = el
	hh = hf
P:
	hi = gd + 3
	if hi == 0 {
		goto f8
	}
	base.MemoryCopy(m, ek+dd, ek+(dd-(hh+gd))+-3, hi)
f8:
	ge = hi + dd
	gf = hg
	goto f2
f7:
	if !(base.I32_extend8_s(el) < 0) {
		hg = jw
		gd = el & 31
		hh = el<<2&384 + hf
		goto P
	}
	Ee = m.G1
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(Ee+238352+bZ+2))))
	hg = bZ + 3
	gd = Ef
	hh = el<<7&16256 + hf
	goto P
f4:
	ZH = m.G1
	ZI = m.G6
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)))
	m.Env.PyErr_SetString(m, ZJ, ZH+73750)
	a = m.M
	i6 = 0
	i7 = 1
	DQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < DQ {
		e = i6
		f = i7
		goto a
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = DR
	if DR != 0 {
		e = i6
		f = i7
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = i6
	f = i7
	goto a
f9:
	hm = jD
	gj = -216
ga:
	jF = m.G1
	Ek = int32(*(*uint16)(unsafe.Add(a, uint32(jF+238128+gj+216))))
	jG = Ek & 1023
	jH = m.Env.PyBytes_FromStringAndSize(m, ek+hm, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF+782420+gj+2456))) = jH
	if jH != 0 {
		goto gb
	}
	hn = 0
	ho = 1
	jI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jI {
		e = hn
		f = ho
		goto a
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jJ
	if jJ != 0 {
		e = hn
		f = ho
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = hn
	f = ho
	goto a
f6:
	Ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ej+782420+gg+516))) = gi
	jD = hk + jz
	jE = hl + 1
	if jE != 431 {
		hk = jD
		gg = gg + 4
		hl = jE
		goto f5
	}
	goto f9
gc:
	jL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jL {
		goto Q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jM
	if jM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	hp = 516
gd:
	hq = 1
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El+782420+hp)))
	En = m.Env.PyObject_Hash(m, Em)
	a = m.M
	if En == -1 {
		goto ge
	}
	jN = hp + 4
	if jN != 2456 {
		hp = jN
		goto gd
	}
	av = 0
	Eo = m.G1
	jO = m.Env.PyLong_FromLong(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[7]))) = jO
	if jO == av {
		e = av
		f = hq
		goto a
	}
	Ep = m.G1
	jP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[8]))) = jP
	if jP == 0 {
		e = av
		f = hq
		goto a
	}
	de = 1
	Eq = m.G1
	jQ = m.Env.PyLong_FromLong(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[9]))) = jQ
	if jQ == 0 {
		e = av
		f = de
		goto a
	}
	Er = m.G1
	jR = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[10]))) = jR
	if jR == 0 {
		e = av
		f = de
		goto a
	}
	Es = m.G1
	jS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[11]))) = jS
	if jS == 0 {
		e = av
		f = de
		goto a
	}
	Et = m.G1
	jT = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[12]))) = jT
	if jT == 0 {
		e = av
		f = de
		goto a
	}
	Eu = m.G1
	jU = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[13]))) = jU
	if jU == 0 {
		e = av
		f = de
		goto a
	}
	Ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ev != 0 {
		goto g
	}
	jV = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jV == 0 {
		goto r
	}
	Ew = m.G1
	em = m.Env.PyUnicode_FromStringAndSize(m, Ew+89535, int32(9))
	a = m.M
	if em == 0 {
		goto r
	}
	en = m.Env.PyObject_GetItem(m, jV, em)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jW {
		goto R
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jX
	if jX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
R:
	if en == 0 {
		goto r
	}
	jY = m.Env.PyObject_IsTrue(m, en)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jZ {
		goto S
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = j0
	if j0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
S:
	if jY == -1 {
		goto r
	}
	Ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[14]))) = jY
gf:
	EA = m.G8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = EA
	j2 = 1
	eo = m.Env.PyTuple_Pack(m, j2, c+16)
	a = m.M
	if eo == 0 {
		goto gg
	}
	j3 = m.G1
	j4 = Fn1346(m, 0, j3+630608, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[15]))) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < j5 {
		j7 = j4
		goto gh
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = j6
	if j6 != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
gi:
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[15])))
	j7 = EC
gh:
	if j7 != 0 {
		goto T
	}
gg:
	ED = m.Env.PyErr_Occurred(m)
	a = m.M
	if ED == 0 {
		goto T
	}
	e = 1
	f = j2
	goto a
gb:
	jK = gj + 4
	if jK != 0 {
		hm = hm + jG
		gj = jK
		goto ga
	}
	goto gc
g:
	DP = 1
	e = DP
	f = DP
	goto a
ge:
	e = 0
	f = hq
	goto a
r:
	j1 = 1
	Ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[14]))) = j1
	Ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ez == 0 {
		goto gf
	}
	e = 1
	f = j1
	goto a
T:
	EE = m.Env.PyErr_Occurred(m)
	a = m.M
	if EE != 0 {
		goto g
	}
	hr = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[15])))
	j8 = Fn1346(m, EF, hr+630696, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[16]))) = j8
	if j8 != 0 {
		goto gj
	}
	EG = m.Env.PyErr_Occurred(m)
	a = m.M
	if EG != 0 {
		goto g
	}
gj:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[17])))
	if EI == 0 {
		goto gk
	}
	hs = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[0])))
	EK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[18])))
	EL = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[19])))
	EM = m.Env.PyObject_SetAttr(m, EJ, EK, EL)
	a = m.M
	if EM < 0 {
		goto g
	}
gk:
	ht = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ht == 0 {
		goto g
	}
	EN = m.G1
	EO = m.Env.PyDict_GetItemString(m, ht, EN+75343)
	a = m.M
	if EO != 0 {
		goto gl
	}
	j9 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[0])))
	EQ = m.Env.PyDict_SetItemString(m, ht, j9+75343, EP)
	a = m.M
	if EQ < 0 {
		goto g
	}
gl:
	ER = Fn1347(m)
	a = m.M
	if ER < 0 {
		goto g
	}
	ES = Fn1348(m)
	a = m.M
	if ES < 0 {
		goto g
	}
	ET = Fn1349(m)
	a = m.M
	if ET < 0 {
		goto g
	}
	EU = Fn1350(m)
	a = m.M
	if EU < 0 {
		goto g
	}
	EV = Fn1351(m)
	a = m.M
	if EV < 0 {
		goto g
	}
	EW = Fn1352(m)
	a = m.M
	if EW < 0 {
		goto g
	}
	EX = Fn1353(m)
	a = m.M
	if EX < 0 {
		goto g
	}
	EY = Fn1354(m)
	a = m.M
	if EY < 0 {
		goto g
	}
	EZ = Fn1355(m)
	a = m.M
	if EZ < 0 {
		goto g
	}
	E0 = Fn1356(m)
	a = m.M
	if E0 < 0 {
		goto g
	}
	E1 = Fn1357(m)
	a = m.M
	if E1 < 0 {
		goto g
	}
	E2 = Fn1358(m)
	a = m.M
	if E2 < 0 {
		goto g
	}
	ag = 1
	E3 = Fn1359(m)
	a = m.M
	if !(0 <= E3) {
		e = ag
		f = 1
		goto a
	}
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[20])))
	df = Fn1360(m, E5)
	a = m.M
	if df == 0 {
		e = ag
		f = 3
		goto a
	}
	ka = 0
	kb = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	E7 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[20])))
	E8 = m.Env.PyDict_SetItem(m, E6, E7, df)
	a = m.M
	if ka <= E8 {
		goto gm
	}
	g = 3
	h = df
	i = ka
	j = 0
b:
	Dc = 0
	bT = g
	bU = h
	bV = i
	bW = Dc
	bX = j
	bY = Dc
p:
	G = bT
	F = bU
	H = bV
	I = 0
	J = bW
	K = bX
	L = bY
h:
	Dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Dz {
		goto U
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = DA
	if DA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if H == 0 {
		fV = G
		fW = I
		fX = J
		fY = K
		fZ = L
		goto t
	}
	S = G
	T = H
	U = I
	V = J
	W = K
	X = L
j:
	DB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < DB {
		fV = S
		fW = U
		fX = V
		fY = W
		fZ = X
		goto t
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = DC
	if DC != 0 {
		fV = S
		fW = U
		fX = V
		fY = W
		fZ = X
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	fV = S
	fW = U
	fX = V
	fY = W
	fZ = X
t:
	f0 = 0
	if fY == f0 {
		i0 = fV
		i1 = f0
		i2 = f0
		i3 = fW
		i4 = fX
		i5 = fZ
		goto gn
	}
	l = fV
	n = f0
	o = f0
	p = fW
	q = fX
	k = fY
	r = fZ
c:
	DD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < DD {
		goto V
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = DE
	if DE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	i0 = l
	i1 = n
	i2 = o
	i3 = p
	i4 = q
	i5 = r
gn:
	if i4 == 0 {
		f1 = i0
		f2 = i1
		f3 = i2
		f4 = i3
		f5 = i5
		goto u
	}
	g1 = i0
	g2 = i1
	g3 = i2
	g4 = i3
	g5 = i4
	g6 = i5
gp:
	DF = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < DF {
		f1 = g1
		f2 = g2
		f3 = g3
		f4 = g4
		f5 = g6
		goto u
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = DG
	if DG != 0 {
		f1 = g1
		f2 = g2
		f3 = g3
		f4 = g4
		f5 = g6
		goto u
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	f1 = g1
	f2 = g2
	f3 = g3
	f4 = g4
	f5 = g6
u:
	if f5 == 0 {
		c9 = f1
		da = f2
		db = f3
		dc = f4
		goto v
	}
	f6 = f1
	f7 = f2
	f8 = f3
	f9 = f4
	ga = f5
W:
	DH = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < DH {
		c9 = f6
		da = f7
		db = f8
		dc = f9
		goto v
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = DI
	if DI != 0 {
		c9 = f6
		da = f7
		db = f8
		dc = f9
		goto v
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	c9 = f6
	da = f7
	db = f8
	dc = f9
v:
	if db == 0 {
		goto w
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < DJ {
		goto w
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = DK
	if DK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
w:
	if dc == 0 {
		goto x
	}
	DL = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < DL {
		goto x
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = DM
	if DM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	if da == 0 {
		e = ag
		f = c9
		goto a
	}
	DN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < DN {
		e = ag
		f = c9
		goto a
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = DO
	if DO != 0 {
		e = ag
		f = c9
		goto a
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	e = ag
	f = c9
	goto a
X:
	bT = Du
	bU = Dv
	bV = Dw
	bW = 0
	bX = Dx
	bY = Dy
	goto p
d:
	Dt = 0
	S = v
	T = w
	U = Dt
	V = x
	W = y
	X = Dt
	goto j
y:
	v = lv
	w = al
	x = iZ
	y = d
	goto d
n:
	Ds = 0
	S = aG
	T = aH
	U = Ds
	V = Ds
	W = aI
	X = aJ
	goto j
Y:
	aG = lv
	aH = al
	aI = d
	aJ = Dr
	goto n
Z:
	iY = 0
	l = Dn
	n = Do
	o = iY
	p = iY
	q = Dp
	k = Dq
	r = iY
	goto c
aa:
	Dm = 0
	l = Dh
	n = Di
	o = Dj
	p = Dk
	q = Dm
	k = Dl
	r = Dm
	goto c
f:
	Dg = 0
	Dh = A
	Di = Dg
	Dj = B
	Dk = Dg
	Dl = C
	goto aa
ab:
	aG = 103
	aH = am
	aI = d
	aJ = Df
	goto n
ac:
	S = 110
	T = am
	U = 0
	V = De
	W = d
	X = gp
	goto j
z:
	aG = 244
	aH = aq
	aI = d
	aJ = iX
	goto n
A:
	g0 = 0
	l = iV
	n = g0
	o = iW
	p = g0
	q = g0
	k = d
	r = g0
	goto c
ad:
	aG = 370
	aH = aR
	aI = b
	aJ = Dd
	goto n
i:
	Dh = O
	Di = P
	Dj = 0
	Dk = Q
	Dl = R
	goto aa
e:
	O = s
	P = t
	Q = 0
	R = u
	goto i
ae:
	s = 546
	t = 0
	u = b
	goto e
gm:
	kc = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kc {
		goto af
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kd
	if kd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
af:
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[21])))
	dg = Fn1360(m, Fa)
	a = m.M
	if dg == 0 {
		e = ag
		f = 4
		goto a
	}
	ke = 0
	kf = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[21])))
	Fd = m.Env.PyDict_SetItem(m, Fb, Fc, dg)
	a = m.M
	if !(ke <= Fd) {
		g = 4
		h = dg
		i = ke
		j = 0
		goto b
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kg {
		goto ag
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kh
	if kh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ag:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[22])))
	dh = Fn1360(m, Ff)
	a = m.M
	if dh == 0 {
		e = ag
		f = 5
		goto a
	}
	ki = 0
	kj = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	Fh = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[22])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, dh)
	a = m.M
	if !(ki <= Fi) {
		g = 5
		h = dh
		i = ki
		j = 0
		goto b
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kk {
		goto ah
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kl
	if kl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ah:
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[23])))
	di = Fn1360(m, Fk)
	a = m.M
	if di == 0 {
		e = ag
		f = 6
		goto a
	}
	km = 0
	kn = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[23])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, di)
	a = m.M
	if !(km <= Fn) {
		g = 6
		h = di
		i = km
		j = 0
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ko {
		goto ai
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kp
	if kp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ai:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[24])))
	dj = Fn1360(m, Fp)
	a = m.M
	if dj == 0 {
		e = ag
		f = 7
		goto a
	}
	kq = 0
	kr = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	Fr = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[24])))
	Fs = m.Env.PyDict_SetItem(m, Fq, Fr, dj)
	a = m.M
	if !(kq <= Fs) {
		g = 7
		h = dj
		i = kq
		j = 0
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ks {
		goto aj
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kt
	if kt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	Ft = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[25])))
	dk = Fn1360(m, Fu)
	a = m.M
	if dk == 0 {
		e = ag
		f = 8
		goto a
	}
	ku = 0
	kv = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	Fw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[25])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, dk)
	a = m.M
	if !(ku <= Fx) {
		g = 8
		h = dk
		i = ku
		j = 0
		goto b
	}
	kw = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kw {
		goto ak
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = kx
	if kx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ak:
	ep = m.G1
	ZU = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ZW
	Fy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Fy
	Fz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Fz
	dl = Fn1361(m, c+64)
	a = m.M
	if dl == 0 {
		e = ag
		f = 10
		goto a
	}
	hu = 0
	ky = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	FB = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[31])))
	FC = m.Env.PyDict_SetItem(m, FA, FB, dl)
	a = m.M
	if !(hu <= FC) {
		g = 10
		h = dl
		i = hu
		j = 0
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kz {
		goto al
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kA
	if kA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
al:
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[22])))
	aK = Fn1362(m, FE)
	a = m.M
	if aK == 0 {
		e = ag
		f = 22
		goto a
	}
	FF = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[32])))
	FG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(FG)+72))
	if kC == 0 {
		goto gq
	}
	FH = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, aK, kB)
	a = m.M
	b0 = FH
gr:
	if b0 != 0 {
		goto gs
	}
	g = 22
	h = aK
	i = hu
	j = 0
	goto b
gq:
	FI = m.Env.PyObject_GetAttr(m, aK, kB)
	a = m.M
	b0 = FI
	goto gr
gs:
	kD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kD {
		goto am
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kE
	if kE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b0
	Y = m.Env.PyTuple_FromArray(m, c+64, int32(1))
	a = m.M
	if Y == 0 {
		kF = 0
		v = 22
		w = b0
		x = kF
		y = kF
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kG {
		goto an
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kH
	if kH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
an:
	kI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kI {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = kI + 1
gt:
	gk = 22
	Z = Fn1363(m, Y)
	a = m.M
	if Z == 0 {
		g = gk
		h = Y
		i = Y
		j = 0
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kJ {
		goto ao
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kK
	if kK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	af = Fn1364(m, Z)
	a = m.M
	if af == 0 {
		g = gk
		h = Y
		i = 0
		j = Z
		goto b
	}
	hv = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[26])))
	FJ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[33])))
	D = Fn1365(m, af, Z, kM, kM, FJ, hv)
	a = m.M
	if D == hv {
		Du = gk
		Dv = Y
		Dw = af
		Dx = Z
		Dy = hv
		goto X
	}
	if Z == Y {
		goto gu
	}
	kN = 0
	FK = m.G1
	FL = m.Env.PyDict_SetItemString(m, D, FK+83216, Y)
	a = m.M
	if FL < kN {
		bT = gk
		bU = Y
		bV = af
		bW = D
		bX = Z
		bY = kN
		goto p
	}
gu:
	kO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	FM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FN = m.G9
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[9])))
	kS = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[34])))
	if FM != FN {
		goto gv
	}
	FO = m.Env.PyDict_SetItem(m, D, kS, kR)
	a = m.M
	kT = FO
gw:
	kU = 0
	if kU <= kT {
		goto gx
	}
	S = 23
	T = af
	U = 0
	V = D
	W = Z
	X = kU
	goto j
gv:
	FP = m.Env.PyObject_SetItem(m, D, kS, kR)
	a = m.M
	kT = FP
	goto gw
gx:
	FQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FR = m.G9
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[10])))
	kX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[35])))
	if FQ != FR {
		goto gy
	}
	FS = m.Env.PyDict_SetItem(m, D, kX, kW)
	a = m.M
	kY = FS
gz:
	kZ = 0
	if kZ <= kY {
		goto gA
	}
	S = 24
	T = af
	U = 0
	V = D
	W = Z
	X = kZ
	goto j
gy:
	FT = m.Env.PyObject_SetItem(m, D, kX, kW)
	a = m.M
	kY = FT
	goto gz
gA:
	FU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FV = m.G9
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[11])))
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[36])))
	if FU != FV {
		goto gB
	}
	FW = m.Env.PyDict_SetItem(m, D, k2, k1)
	a = m.M
	k3 = FW
gC:
	k4 = 0
	if k4 <= k3 {
		goto gD
	}
	S = 25
	T = af
	U = 0
	V = D
	W = Z
	X = k4
	goto j
gB:
	FX = m.Env.PyObject_SetItem(m, D, k2, k1)
	a = m.M
	k3 = FX
	goto gC
gD:
	FY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FZ = m.G9
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[12])))
	k7 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[37])))
	if FY != FZ {
		goto gE
	}
	F0 = m.Env.PyDict_SetItem(m, D, k7, k6)
	a = m.M
	k8 = F0
gF:
	hw = 0
	if hw <= k8 {
		goto gG
	}
	S = 26
	T = af
	U = 0
	V = D
	W = Z
	X = hw
	goto j
gE:
	F1 = m.Env.PyObject_SetItem(m, D, k7, k6)
	a = m.M
	k8 = F1
	goto gF
gG:
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[26])))
	b1 = Fn1366(m, af, F3, Z, D)
	a = m.M
	if b1 == 0 {
		S = 22
		T = af
		U = 0
		V = D
		W = Z
		X = hw
		goto j
	}
	F4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	k9 = 0
	la = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[1])))
	F6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[26])))
	F7 = m.Env.PyDict_SetItem(m, F5, F6, b1)
	a = m.M
	if !(k9 <= F7) {
		bT = 22
		bU = b1
		bV = af
		bW = D
		bX = Z
		bY = k9
		goto p
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lb {
		goto aq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lc
	if lc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aq:
	ld = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ld {
		goto ar
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = le
	if le != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	lf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lf {
		goto as
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lg
	if lg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	lh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lh {
		goto at
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = li
	if li != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[38])))
	dm = Fn1367(m, F9, c+68, -2147483648)
	a = m.M
	if dm == 0 {
		e = 1
		f = 29
		goto a
	}
	lj = 0
	lk = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	Gb = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[39])))
	Gc = m.Env.PyDict_SetItem(m, Ga, Gb, dm)
	a = m.M
	if !(lj <= Gc) {
		s = 29
		t = lj
		u = dm
		goto e
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ll {
		goto au
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lm
	if lm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
au:
	hx = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[1])))
	Ge = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[40])))
	Gf = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[41])))
	Gg = m.Env.PyDict_SetItem(m, Gd, Ge, Gf)
	a = m.M
	if !(0 <= Gg) {
		e = 1
		f = 31
		goto a
	}
	hy = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	Gi = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[42])))
	Gj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[43])))
	Gk = m.Env.PyDict_SetItem(m, Gh, Gi, Gj)
	a = m.M
	if !(0 <= Gk) {
		e = 1
		f = 37
		goto a
	}
	ln = 0
	gl = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	lo = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[44])))
	Gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[33])))
	Gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[45])))
	d = Fn1365(m, ln, Gl, lo, lo, Gm, Gn)
	a = m.M
	if d == 0 {
		e = 1
		f = 54
		goto a
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[42])))
	b2 = Fn1362(m, Gp)
	a = m.M
	if b2 == 0 {
		s = 67
		t = ln
		u = d
		goto e
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gr = m.G9
	Gs = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[46])))
	if Gq != Gr {
		goto gH
	}
	Gt = m.Env.PyDict_SetItem(m, d, lp, b2)
	a = m.M
	lq = Gt
gI:
	lr = 0
	if lr <= lq {
		goto gJ
	}
	v = 67
	w = b2
	x = lr
	y = d
	goto d
gH:
	Gu = m.Env.PyObject_SetItem(m, d, lp, b2)
	a = m.M
	lq = Gu
	goto gI
gJ:
	ls = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ls {
		goto av
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lt
	if lt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
av:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		s = 69
		t = 0
		u = d
		goto e
	}
	lu = 0
	lv = 69
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[47])))
	Gx = m.G5
	Gy = m.Env.PyDict_SetItem(m, al, Gw, Gx)
	a = m.M
	if Gy < lu {
		iZ = lu
		goto y
	}
	lw = 0
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[48])))
	GB = m.G5
	GC = m.Env.PyDict_SetItem(m, al, GA, GB)
	a = m.M
	if GC < lw {
		iZ = lw
		goto y
	}
	lx = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[49])))
	GF = m.G31
	GG = m.Env.PyDict_SetItem(m, al, GE, GF)
	a = m.M
	if GG < lx {
		iZ = lx
		goto y
	}
	ly = 0
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[50])))
	GJ = m.G30
	GK = m.Env.PyDict_SetItem(m, al, GI, GJ)
	a = m.M
	if GK < ly {
		Dr = ly
		goto Y
	}
	gm = 0
	eq = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[51])))
	GM = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	GN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[52])))
	aw = Fn1368(m, eq+629840, gm, GL, gm, GM, GN, GO)
	a = m.M
	if aw == gm {
		Dr = gm
		goto Y
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+68)) = al
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = er + 1
	if er == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	GQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GR = m.G9
	GS = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[53])))
	if GQ != GR {
		goto gK
	}
	GT = m.Env.PyDict_SetItem(m, d, lz, aw)
	a = m.M
	lA = GT
gL:
	lB = 0
	if lB <= lA {
		goto gM
	}
	Dn = 69
	Do = lB
	Dp = aw
	Dq = d
	goto Z
gK:
	GU = m.Env.PyObject_SetItem(m, d, lz, aw)
	a = m.M
	lA = GU
	goto gL
gM:
	lC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lC {
		goto aw
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lD
	if lD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	gn = 0
	lE = 100
	es = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[54])))
	GW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[33])))
	GX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	GY = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[55])))
	b3 = Fn1368(m, es+629856, 2, GV, gn, GW, GX, GY)
	a = m.M
	if b3 == gn {
		A = lE
		B = gn
		C = d
		goto f
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	b4 = Fn1369(m, b3)
	a = m.M
	if b4 == 0 {
		hz = 0
		l = lE
		n = hz
		o = gn
		p = hz
		q = b3
		k = d
		r = hz
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lF {
		goto ax
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lG
	if lG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ax:
	G4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ha = m.G9
	Hb = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[56])))
	if G4 != Ha {
		goto gN
	}
	Hc = m.Env.PyDict_SetItem(m, d, lH, b4)
	a = m.M
	lI = Hc
gO:
	lJ = 0
	if lJ <= lI {
		goto gP
	}
	v = 100
	w = b4
	x = lJ
	y = d
	goto d
gN:
	Hd = m.Env.PyObject_SetItem(m, d, lH, b4)
	a = m.M
	lI = Hd
	goto gO
gP:
	lK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lK {
		goto ay
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lL
	if lL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ay:
	hA = 0
	et = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[57])))
	Hf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[33])))
	Hg = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	Hh = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[58])))
	am = Fn1368(m, et+629872, hA, He, hA, Hf, Hg, Hh)
	a = m.M
	if am == 0 {
		s = 103
		t = hA
		u = d
		goto e
	}
	Hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gp = 0
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[59])))
	lM = m.Env.PyObject_CallObject(m, Hk, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+56)) = lM
	if lM == gp {
		Df = gp
		goto ab
	}
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[26])))
	aL = Fn1362(m, Hm)
	a = m.M
	if aL == 0 {
		De = 0
		goto ac
	}
	Hn = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[34])))
	Ho = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(Ho)+72))
	if lO == 0 {
		goto gQ
	}
	Hp = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, aL, lN)
	a = m.M
	hB = Hp
gR:
	if hB != 0 {
		goto gS
	}
	De = aL
	goto ac
gQ:
	Hq = m.Env.PyObject_GetAttr(m, aL, lN)
	a = m.M
	hB = Hq
	goto gR
gS:
	lP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lP {
		goto az
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lQ
	if lQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	Hr = *(*int32)(unsafe.Add(a, uint32(am)+56))
	*(*int32)(unsafe.Add(a, uint32(Hr)+8)) = hB
	Hs = m.G2
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = Hs + 654
	Ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hu = m.G9
	Hv = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[60])))
	if Ht != Hu {
		goto gT
	}
	Hw = m.Env.PyDict_SetItem(m, d, lR, am)
	a = m.M
	lS = Hw
gU:
	lT = 0
	if lS < lT {
		Df = lT
		goto ab
	}
	lU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lU {
		goto aA
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lV
	if lV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	hC = 0
	eu = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[61])))
	Hz = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[33])))
	HA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	HB = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[62])))
	aq = Fn1368(m, eu+629888, hC, Hy, hC, Hz, HA, HB)
	a = m.M
	if aq != 0 {
		goto gV
	}
	s = 244
	t = hC
	u = d
	goto e
gT:
	Hx = m.Env.PyObject_SetItem(m, d, lR, am)
	a = m.M
	lS = Hx
	goto gU
gV:
	HC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gq = 0
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[59])))
	lW = m.Env.PyObject_CallObject(m, HE, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = lW
	if lW == gq {
		iX = gq
		goto z
	}
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[39])))
	lX = Fn1362(m, HG)
	a = m.M
	if lX == 0 {
		iX = gq
		goto z
	}
	HH = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	*(*int32)(unsafe.Add(a, uint32(HH)+8)) = lX
	HI = m.G2
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = HI + 655
	HJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HK = m.G9
	HL = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[63])))
	if HJ != HK {
		goto gW
	}
	HM = m.Env.PyDict_SetItem(m, d, lY, aq)
	a = m.M
	lZ = HM
gX:
	l1 = 0
	if lZ < l1 {
		iX = l1
		goto z
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < l2 {
		goto aB
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = l3
	if l3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	gr = 0
	l4 = 267
	ev = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[64])))
	HP = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[33])))
	HQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	HR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[65])))
	dn = Fn1368(m, ev+629904, gr, HO, gr, HP, HQ, HR)
	a = m.M
	if dn == gr {
		A = l4
		B = gr
		C = d
		goto f
	}
	HS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dn
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[66])))
	b5 = Fn1367(m, HU, c+68, -2147483647)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < l6 {
		goto aC
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = l7
	if l7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aC:
	if b5 == 0 {
		iV = l4
		iW = l5
		goto A
	}
	HV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HW = m.G9
	HX = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[67])))
	if HV != HW {
		goto gY
	}
	HY = m.Env.PyDict_SetItem(m, d, l8, b5)
	a = m.M
	l9 = HY
gZ:
	ma = 0
	if ma <= l9 {
		goto g0
	}
	v = 267
	w = b5
	x = ma
	y = d
	goto d
gW:
	HN = m.Env.PyObject_SetItem(m, d, lY, aq)
	a = m.M
	lZ = HN
	goto gX
gY:
	HZ = m.Env.PyObject_SetItem(m, d, l8, b5)
	a = m.M
	l9 = HZ
	goto gZ
g0:
	mb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mb {
		goto aD
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = mc
	if mc != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aD:
	gs = 0
	md = 278
	ew = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[68])))
	H1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[33])))
	H2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	H3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[69])))
	do = Fn1368(m, ew+629920, gs, H0, gs, H1, H2, H3)
	a = m.M
	if do == gs {
		A = md
		B = gs
		C = d
		goto f
	}
	H4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = do
	me = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = me
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[66])))
	b6 = Fn1367(m, H6, c+68, -2147483647)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mf {
		goto aE
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mg
	if mg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aE:
	if b6 == 0 {
		iV = md
		iW = me
		goto A
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H8 = m.G9
	H9 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[70])))
	if H7 != H8 {
		goto g1
	}
	Ia = m.Env.PyDict_SetItem(m, d, mh, b6)
	a = m.M
	mi = Ia
g2:
	mj = 0
	if mj <= mi {
		goto g3
	}
	v = 278
	w = b6
	x = mj
	y = d
	goto d
g1:
	Ib = m.Env.PyObject_SetItem(m, d, mh, b6)
	a = m.M
	mi = Ib
	goto g2
g3:
	mk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mk {
		goto aF
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ml
	if ml != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aF:
	gt = 0
	mm = 296
	ex = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[71])))
	Id = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	Ie = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	If = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[72])))
	dp = Fn1368(m, ex+629936, gt, Ic, gt, Id, Ie, If)
	a = m.M
	if dp == gt {
		A = mm
		B = gt
		C = d
		goto f
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dp
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mn
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[66])))
	b7 = Fn1367(m, Ii, c+68, -2147483647)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mo {
		goto aG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mp
	if mp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aG:
	if b7 == 0 {
		iV = mm
		iW = mn
		goto A
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ik = m.G9
	Il = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[73])))
	if Ij != Ik {
		goto g4
	}
	Im = m.Env.PyDict_SetItem(m, d, mq, b7)
	a = m.M
	mr = Im
g5:
	ms = 0
	if ms <= mr {
		goto g6
	}
	v = 296
	w = b7
	x = ms
	y = d
	goto d
g4:
	In = m.Env.PyObject_SetItem(m, d, mq, b7)
	a = m.M
	mr = In
	goto g5
g6:
	mt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mt {
		goto aH
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mu
	if mu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aH:
	hD = 0
	ey = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[74])))
	Ip = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[33])))
	Iq = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Ir = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[75])))
	aM = Fn1368(m, ey+629952, hD, Io, hD, Ip, Iq, Ir)
	a = m.M
	if aM == 0 {
		s = 307
		t = hD
		u = d
		goto e
	}
	Is = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	It = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Iu = m.G9
	Iv = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[76])))
	if It != Iu {
		goto g7
	}
	Iw = m.Env.PyDict_SetItem(m, d, mv, aM)
	a = m.M
	mw = Iw
g8:
	mx = 0
	if mx <= mw {
		goto g9
	}
	v = 307
	w = aM
	x = mx
	y = d
	goto d
g7:
	Ix = m.Env.PyObject_SetItem(m, d, mv, aM)
	a = m.M
	mw = Ix
	goto g8
g9:
	my = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < my {
		goto aI
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mz
	if mz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	hE = 0
	ez = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[77])))
	Iz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[33])))
	IA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	IB = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[78])))
	aN = Fn1368(m, ez+629968, hE, Iy, hE, Iz, IA, IB)
	a = m.M
	if aN == 0 {
		s = 331
		t = hE
		u = d
		goto e
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	ID = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IE = m.G9
	IF = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[79])))
	if ID != IE {
		goto ha
	}
	IG = m.Env.PyDict_SetItem(m, d, mA, aN)
	a = m.M
	mB = IG
hb:
	mC = 0
	if mC <= mB {
		goto hc
	}
	v = 331
	w = aN
	x = mC
	y = d
	goto d
ha:
	IH = m.Env.PyObject_SetItem(m, d, mA, aN)
	a = m.M
	mB = IH
	goto hb
hc:
	mD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mD {
		goto aJ
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mE
	if mE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aJ:
	hF = 0
	eA = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[80])))
	IJ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[33])))
	IK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	IL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[81])))
	aO = Fn1368(m, eA+629984, hF, II, hF, IJ, IK, IL)
	a = m.M
	if aO == 0 {
		s = 345
		t = hF
		u = d
		goto e
	}
	IM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	IN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IO = m.G9
	IP = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[82])))
	if IN != IO {
		goto hd
	}
	IQ = m.Env.PyDict_SetItem(m, d, mF, aO)
	a = m.M
	mG = IQ
he:
	mH = 0
	if mH <= mG {
		goto hf
	}
	v = 345
	w = aO
	x = mH
	y = d
	goto d
hd:
	IR = m.Env.PyObject_SetItem(m, d, mF, aO)
	a = m.M
	mG = IR
	goto he
hf:
	mI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mI {
		goto aK
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mJ
	if mJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	hG = 0
	eB = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	IT = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[33])))
	IU = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	IV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[84])))
	aP = Fn1368(m, eB+630000, hG, IS, hG, IT, IU, IV)
	a = m.M
	if aP == 0 {
		s = 348
		t = hG
		u = d
		goto e
	}
	IW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	IX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IY = m.G9
	IZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[85])))
	if IX != IY {
		goto hg
	}
	I0 = m.Env.PyDict_SetItem(m, d, mK, aP)
	a = m.M
	mL = I0
hh:
	mM = 0
	if mM <= mL {
		goto hi
	}
	v = 348
	w = aP
	x = mM
	y = d
	goto d
hg:
	I1 = m.Env.PyObject_SetItem(m, d, mK, aP)
	a = m.M
	mL = I1
	goto hh
hi:
	mN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mN {
		goto aL
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mO
	if mO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	hH = 0
	eC = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[86])))
	I3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[33])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	I5 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[87])))
	aQ = Fn1368(m, eC+630016, hH, I2, hH, I3, I4, I5)
	a = m.M
	if aQ == 0 {
		s = 351
		t = hH
		u = d
		goto e
	}
	I6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I8 = m.G9
	I9 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[88])))
	if I7 != I8 {
		goto hj
	}
	Ja = m.Env.PyDict_SetItem(m, d, mP, aQ)
	a = m.M
	mQ = Ja
hk:
	mR = 0
	if mR <= mQ {
		goto hl
	}
	v = 351
	w = aQ
	x = mR
	y = d
	goto d
hj:
	Jb = m.Env.PyObject_SetItem(m, d, mP, aQ)
	a = m.M
	mQ = Jb
	goto hk
hl:
	mS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mS {
		goto aM
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mT
	if mT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aM:
	mU = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[4])))
	Jd = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[44])))
	Je = m.G8
	b8 = Fn1366(m, Je, Jd, Jc, d)
	a = m.M
	if b8 == 0 {
		s = 54
		t = 0
		u = d
		goto e
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	mV = 0
	mW = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	Jh = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[44])))
	Ji = m.Env.PyDict_SetItem(m, Jg, Jh, b8)
	a = m.M
	if !(mV <= Ji) {
		v = 54
		w = b8
		x = mV
		y = d
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mX {
		goto aN
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mY
	if mY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aN:
	mZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mZ {
		goto aO
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m0
	if m0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	m1 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[89])))
	Jk = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[4])))
	dq = m.Env.X_PyTemplate_Build(m, Jj, Jk)
	a = m.M
	if dq == 0 {
		e = 1
		f = 362
		goto a
	}
	m2 = 0
	m3 = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	Jm = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[90])))
	Jn = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	Jo = m.Env.PyDict_SetItem(m, Jl, Jm, Jn)
	a = m.M
	if !(m2 <= Jo) {
		s = 362
		t = m2
		u = dq
		goto e
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < m4 {
		goto aP
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = m5
	if m5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aP:
	hI = 0
	hJ = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[4])))
	m6 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[91])))
	Jq = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[33])))
	b = Fn1365(m, hI, Jp, m6, m6, Jq, hI)
	a = m.M
	if b == 0 {
		e = 1
		f = 365
		goto a
	}
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[42])))
	b9 = Fn1362(m, Js)
	a = m.M
	if b9 == 0 {
		s = 368
		t = hI
		u = b
		goto e
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ju = m.G9
	Jv = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[46])))
	if Jt != Ju {
		goto hm
	}
	Jw = m.Env.PyDict_SetItem(m, b, m7, b9)
	a = m.M
	m8 = Jw
hn:
	m9 = 0
	if m9 <= m8 {
		goto ho
	}
	v = 368
	w = b9
	x = m9
	y = b
	goto d
hm:
	Jx = m.Env.PyObject_SetItem(m, b, m7, b9)
	a = m.M
	m8 = Jx
	goto hn
ho:
	na = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < na {
		goto aQ
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nb
	if nb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		s = 370
		t = 0
		u = b
		goto e
	}
	nc = 0
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[92])))
	JA = m.G5
	JB = m.Env.PyDict_SetItem(m, aR, Jz, JA)
	a = m.M
	if JB < nc {
		Dd = nc
		goto ad
	}
	gu = 0
	eD = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[93])))
	JD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[33])))
	JE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	JF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[94])))
	as = Fn1368(m, eD+630032, gu, JC, gu, JD, JE, JF)
	a = m.M
	if as == gu {
		Dd = gu
		goto ad
	}
	JG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	JH = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = hK
	nd = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < nd {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = nd + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
	if eE == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	JI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JJ = m.G9
	JK = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[53])))
	if JI != JJ {
		goto hq
	}
	JL = m.Env.PyDict_SetItem(m, b, ne, as)
	a = m.M
	nf = JL
hr:
	ng = 0
	if ng <= nf {
		goto hs
	}
	Dn = 370
	Do = ng
	Dp = as
	Dq = b
	goto Z
hq:
	JM = m.Env.PyObject_SetItem(m, b, ne, as)
	a = m.M
	nf = JM
	goto hr
hs:
	nh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nh {
		goto aR
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ni
	if ni != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	gv = 0
	nj = 397
	eF = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[96])))
	JO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[33])))
	JP = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	JQ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[97])))
	aS = Fn1368(m, eF+630048, gv, JN, gv, JO, JP, JQ)
	a = m.M
	if aS == gv {
		A = nj
		B = gv
		C = b
		goto f
	}
	JR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	JS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JT = m.G9
	JU = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[98])))
	if JS != JT {
		goto ht
	}
	JV = m.Env.PyDict_SetItem(m, b, nk, aS)
	a = m.M
	nl = JV
hu:
	nm = 0
	if nm <= nl {
		goto hv
	}
	hL = 0
	l = nj
	n = hL
	o = nm
	p = hL
	q = aS
	k = b
	r = hL
	goto c
ht:
	JW = m.Env.PyObject_SetItem(m, b, nk, aS)
	a = m.M
	nl = JW
	goto hu
hv:
	nn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nn {
		goto aS
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = no
	if no != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	gw = 0
	np = 440
	eG = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[99])))
	JY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[33])))
	JZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	J0 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[100])))
	aT = Fn1368(m, eG+630064, gw, JX, gw, JY, JZ, J0)
	a = m.M
	if aT == gw {
		A = np
		B = gw
		C = b
		goto f
	}
	J1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J3 = m.G9
	J4 = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[101])))
	if J2 != J3 {
		goto hw
	}
	J5 = m.Env.PyDict_SetItem(m, b, nq, aT)
	a = m.M
	nr = J5
hx:
	ns = 0
	if ns <= nr {
		goto hy
	}
	hM = 0
	l = np
	n = hM
	o = ns
	p = hM
	q = aT
	k = b
	r = hM
	goto c
hw:
	J6 = m.Env.PyObject_SetItem(m, b, nq, aT)
	a = m.M
	nr = J6
	goto hx
hy:
	nt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nt {
		goto aT
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nu
	if nu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aT:
	gx = 0
	nv = 460
	eH = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[102])))
	J8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[33])))
	J9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	Ka = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[103])))
	aU = Fn1368(m, eH+630080, gx, J7, gx, J8, J9, Ka)
	a = m.M
	if aU == gx {
		A = nv
		B = gx
		C = b
		goto f
	}
	Kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kd = m.G9
	Ke = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[104])))
	if Kc != Kd {
		goto hz
	}
	Kf = m.Env.PyDict_SetItem(m, b, nw, aU)
	a = m.M
	nx = Kf
hA:
	ny = 0
	if ny <= nx {
		goto hB
	}
	hN = 0
	l = nv
	n = hN
	o = ny
	p = hN
	q = aU
	k = b
	r = hN
	goto c
hz:
	Kg = m.Env.PyObject_SetItem(m, b, nw, aU)
	a = m.M
	nx = Kg
	goto hA
hB:
	nz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nz {
		goto aU
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nA
	if nA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aU:
	gy = 0
	nB = 466
	eI = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[105])))
	Ki = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[33])))
	Kj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	Kk = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[106])))
	ax = Fn1368(m, eI+630096, gy, Kh, gy, Ki, Kj, Kk)
	a = m.M
	if ax == gy {
		A = nB
		B = gy
		C = b
		goto f
	}
	Kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	Km = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(ax)+64)) = hO
	nC = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < nC {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = nC + 1
hC:
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ko = m.G9
	Kp = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[108])))
	if Kn != Ko {
		goto hD
	}
	Kq = m.Env.PyDict_SetItem(m, b, nD, ax)
	a = m.M
	nE = Kq
hE:
	nF = 0
	if nF <= nE {
		goto hF
	}
	hP = 0
	l = nB
	n = hP
	o = nF
	p = hP
	q = ax
	k = b
	r = hP
	goto c
hD:
	Kr = m.Env.PyObject_SetItem(m, b, nD, ax)
	a = m.M
	nE = Kr
	goto hE
hF:
	nG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < nG {
		goto aV
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nH
	if nH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	gz = 0
	nI = 485
	eJ = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[109])))
	Kt = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	Ku = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	Kv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	aV = Fn1368(m, eJ+630112, gz, Ks, gz, Kt, Ku, Kv)
	a = m.M
	if aV == gz {
		A = nI
		B = gz
		C = b
		goto f
	}
	Kw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ky = m.G9
	Kz = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[79])))
	if Kx != Ky {
		goto hG
	}
	KA = m.Env.PyDict_SetItem(m, b, nJ, aV)
	a = m.M
	nK = KA
hH:
	nL = 0
	if nL <= nK {
		goto hI
	}
	hQ = 0
	l = nI
	n = hQ
	o = nL
	p = hQ
	q = aV
	k = b
	r = hQ
	goto c
hG:
	KB = m.Env.PyObject_SetItem(m, b, nJ, aV)
	a = m.M
	nK = KB
	goto hH
hI:
	nM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nM {
		goto aW
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nN
	if nN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aW:
	gA = 0
	nO = 488
	eK = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[111])))
	KD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[33])))
	KE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	KF = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[112])))
	aW = Fn1368(m, eK+630128, gA, KC, gA, KD, KE, KF)
	a = m.M
	if aW == gA {
		A = nO
		B = gA
		C = b
		goto f
	}
	KG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KI = m.G9
	KJ = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[113])))
	if KH != KI {
		goto hJ
	}
	KK = m.Env.PyDict_SetItem(m, b, nP, aW)
	a = m.M
	nQ = KK
hK:
	nR = 0
	if nR <= nQ {
		goto hL
	}
	hR = 0
	l = nO
	n = hR
	o = nR
	p = hR
	q = aW
	k = b
	r = hR
	goto c
hJ:
	KL = m.Env.PyObject_SetItem(m, b, nP, aW)
	a = m.M
	nQ = KL
	goto hK
hL:
	nS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nS {
		goto aX
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nT
	if nT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	gB = 0
	nU = 507
	eL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[114])))
	KN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[33])))
	KO = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	KP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[115])))
	aX = Fn1368(m, eL+630144, gB, KM, gB, KN, KO, KP)
	a = m.M
	if aX == gB {
		A = nU
		B = gB
		C = b
		goto f
	}
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KS = m.G9
	KT = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[116])))
	if KR != KS {
		goto hM
	}
	KU = m.Env.PyDict_SetItem(m, b, nV, aX)
	a = m.M
	nW = KU
hN:
	nX = 0
	if nX <= nW {
		goto hO
	}
	hS = 0
	l = nU
	n = hS
	o = nX
	p = hS
	q = aX
	k = b
	r = hS
	goto c
hM:
	KV = m.Env.PyObject_SetItem(m, b, nV, aX)
	a = m.M
	nW = KV
	goto hN
hO:
	nY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nY {
		goto aY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nZ
	if nZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aY:
	gC = 0
	n0 = 510
	eM = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[117])))
	KX = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[33])))
	KY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	KZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[118])))
	aY = Fn1368(m, eM+630160, gC, KW, gC, KX, KY, KZ)
	a = m.M
	if aY == gC {
		A = n0
		B = gC
		C = b
		goto f
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K2 = m.G9
	K3 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[119])))
	if K1 != K2 {
		goto hP
	}
	K4 = m.Env.PyDict_SetItem(m, b, n1, aY)
	a = m.M
	n2 = K4
hQ:
	n3 = 0
	if n3 <= n2 {
		goto hR
	}
	hT = 0
	l = n0
	n = hT
	o = n3
	p = hT
	q = aY
	k = b
	r = hT
	goto c
hP:
	K5 = m.Env.PyObject_SetItem(m, b, n1, aY)
	a = m.M
	n2 = K5
	goto hQ
hR:
	n4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < n4 {
		goto aZ
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = n5
	if n5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	gD = 0
	n6 = 526
	eN = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[120])))
	K7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[33])))
	K8 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	K9 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[121])))
	aZ = Fn1368(m, eN+630176, gD, K6, gD, K7, K8, K9)
	a = m.M
	if aZ == gD {
		A = n6
		B = gD
		C = b
		goto f
	}
	La = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lc = m.G9
	Ld = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[122])))
	if Lb != Lc {
		goto hS
	}
	Le = m.Env.PyDict_SetItem(m, b, n7, aZ)
	a = m.M
	n8 = Le
hT:
	n9 = 0
	if n9 <= n8 {
		goto hU
	}
	hU = 0
	l = n6
	n = hU
	o = n9
	p = hU
	q = aZ
	k = b
	r = hU
	goto c
hS:
	Lf = m.Env.PyObject_SetItem(m, b, n7, aZ)
	a = m.M
	n8 = Lf
	goto hT
hU:
	oa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < oa {
		goto a0
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ob
	if ob != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a0:
	gE = 0
	oc = 529
	eO = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123])))
	Lh = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[33])))
	Li = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	Lj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[124])))
	a0 = Fn1368(m, eO+630192, gE, Lg, gE, Lh, Li, Lj)
	a = m.M
	if a0 == gE {
		A = oc
		B = gE
		C = b
		goto f
	}
	Lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lm = m.G9
	Ln = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[88])))
	if Ll != Lm {
		goto hV
	}
	Lo = m.Env.PyDict_SetItem(m, b, od, a0)
	a = m.M
	oe = Lo
hW:
	of = 0
	if of <= oe {
		goto hX
	}
	hV = 0
	l = oc
	n = hV
	o = of
	p = hV
	q = a0
	k = b
	r = hV
	goto c
hV:
	Lp = m.Env.PyObject_SetItem(m, b, od, a0)
	a = m.M
	oe = Lp
	goto hW
hX:
	og = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < og {
		goto a1
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = oh
	if oh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a1:
	gF = 0
	oi = 534
	eP = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[125])))
	Lr = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[33])))
	Ls = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	Lt = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[126])))
	a1 = Fn1368(m, eP+630208, gF, Lq, gF, Lr, Ls, Lt)
	a = m.M
	if a1 == gF {
		A = oi
		B = gF
		C = b
		goto f
	}
	Lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lw = m.G9
	Lx = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[127])))
	if Lv != Lw {
		goto hY
	}
	Ly = m.Env.PyDict_SetItem(m, b, oj, a1)
	a = m.M
	ok = Ly
hZ:
	ol = 0
	if ol <= ok {
		goto h0
	}
	hW = 0
	l = oi
	n = hW
	o = ol
	p = hW
	q = a1
	k = b
	r = hW
	goto c
hY:
	Lz = m.Env.PyObject_SetItem(m, b, oj, a1)
	a = m.M
	ok = Lz
	goto hZ
h0:
	om = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < om {
		goto a2
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = on
	if on != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a2:
	hX = 537
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		ap = hX
		goto k
	}
	oo = 0
	op = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[128])))
	LB = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[129])))
	LC = m.Env.PyDict_SetItem(m, ay, LA, LB)
	a = m.M
	if oo <= LC {
		goto h1
	}
	hY = 0
	l = hX
	n = hY
	o = oo
	p = hY
	q = ay
	k = b
	r = hY
	goto c
a3:
	gZ = 0
	l = h2
	n = gZ
	o = gZ
	p = gZ
	q = gZ
	k = b
	r = cb
	goto c
a4:
	Db = 0
	l = o7
	n = Da
	o = o6
	p = Db
	q = dt
	k = b
	r = Db
	goto c
a5:
	Da = 0
	goto a4
a6:
	s = 549
	t = 0
	u = b
	goto e
a7:
	gY = 0
	l = h5
	n = gY
	o = gY
	p = gY
	q = gY
	k = b
	r = cf
	goto c
a8:
	C9 = 0
	l = pZ
	n = C8
	o = pY
	p = C9
	q = dx
	k = b
	r = C9
	goto c
a9:
	C8 = 0
	goto a8
ba:
	s = 552
	t = 0
	u = b
	goto e
bb:
	gX = 0
	l = h8
	n = gX
	o = gX
	p = gX
	q = gX
	k = b
	r = cj
	goto c
bc:
	C7 = 0
	l = qR
	n = C6
	o = qQ
	p = C7
	q = dB
	k = b
	r = C7
	goto c
bd:
	C6 = 0
	goto bc
be:
	s = 555
	t = 0
	u = b
	goto e
bf:
	gW = 0
	l = ib
	n = gW
	o = gW
	p = gW
	q = gW
	k = b
	r = cn
	goto c
bg:
	C5 = 0
	l = rJ
	n = C4
	o = rI
	p = C5
	q = dF
	k = b
	r = C5
	goto c
bh:
	C4 = 0
	goto bg
bi:
	s = 558
	t = 0
	u = b
	goto e
k:
	s = ap
	t = 0
	u = b
	goto e
h1:
	hZ = 0
	eQ = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[130])))
	LE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[33])))
	LF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	LG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[131])))
	az = Fn1368(m, eQ+630224, hZ, LD, hZ, LE, LF, LG)
	a = m.M
	if az == 0 {
		h0 = 0
		l = hX
		n = h0
		o = hZ
		p = h0
		q = ay
		k = b
		r = h0
		goto c
	}
	LH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	eR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eR {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eR + 1
	if eR == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	LI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LJ = m.G9
	LK = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[132])))
	if LI != LJ {
		goto h2
	}
	LL = m.Env.PyDict_SetItem(m, b, oq, az)
	a = m.M
	or = LL
h3:
	os = 0
	if os <= or {
		goto h4
	}
	v = 537
	w = az
	x = os
	y = b
	goto d
h2:
	LM = m.Env.PyObject_SetItem(m, b, oq, az)
	a = m.M
	or = LM
	goto h3
h4:
	ot = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ot {
		goto bj
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ou
	if ou != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bj:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[132])))
	ov = m.Env.PyObject_GetItem(m, b, LO)
	a = m.M
	if ov != 0 {
		a2 = ov
		goto h5
	}
	LP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[132])))
	ow = Fn1362(m, LQ)
	a = m.M
	if ow == 0 {
		goto ae
	}
	a2 = ow
h5:
	h1 = 546
	gG = 0
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[20])))
	a3 = Fn1362(m, LS)
	a = m.M
	if a3 == gG {
		g = h1
		h = a2
		i = gG
		j = b
		goto b
	}
	LT = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[133])))
	LU = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(LU)+72))
	if oy == 0 {
		goto h6
	}
	LV = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, a3, ox)
	a = m.M
	dr = LV
h7:
	if dr != 0 {
		goto h8
	}
	oz = 0
	G = h1
	F = a2
	H = gG
	I = a3
	J = oz
	K = b
	L = oz
	goto h
h6:
	LW = m.Env.PyObject_GetAttr(m, a3, ox)
	a = m.M
	dr = LW
	goto h7
h8:
	oA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oA {
		goto bk
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oB
	if oB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eS = Fn1367(m, dr, c+68, -2147483648)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oC {
		goto bl
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oD
	if oD != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bl:
	if eS == 0 {
		g = h1
		h = a2
		i = gG
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eS
	ca = Fn1367(m, a2, c+68, -2147483647)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oE {
		goto bm
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = oF
	if oF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bm:
	oG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oG {
		goto bn
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oH
	if oH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bn:
	if ca == 0 {
		goto ae
	}
	LX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LY = m.G9
	LZ = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[134])))
	if LX != LY {
		goto h9
	}
	L0 = m.Env.PyDict_SetItem(m, b, oI, ca)
	a = m.M
	oJ = L0
ia:
	oK = 0
	if oK <= oJ {
		goto ib
	}
	v = 546
	w = ca
	x = oK
	y = b
	goto d
h9:
	L3 = m.Env.PyObject_SetItem(m, b, oI, ca)
	a = m.M
	oJ = L3
	goto ia
ib:
	oL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < oL {
		goto bo
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = oM
	if oM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bo:
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[132])))
	oN = m.Env.PyObject_GetItem(m, b, L7)
	a = m.M
	if oN != 0 {
		cb = oN
		goto bp
	}
	Ma = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[132])))
	oO = Fn1362(m, Mb)
	a = m.M
	if oO != 0 {
		cb = oO
		goto bp
	}
	s = 547
	t = 0
	u = b
	goto e
bp:
	h2 = 547
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[20])))
	a4 = Fn1362(m, Md)
	a = m.M
	if a4 == 0 {
		goto a3
	}
	Me = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[135])))
	Mf = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(Mf)+72))
	if oQ == 0 {
		goto ic
	}
	Mg = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, a4, oP)
	a = m.M
	ds = Mg
id:
	if ds != 0 {
		goto ie
	}
	h3 = 0
	l = h2
	n = h3
	o = a4
	p = h3
	q = h3
	k = b
	r = cb
	goto c
ic:
	Mh = m.Env.PyObject_GetAttr(m, a4, oP)
	a = m.M
	ds = Mh
	goto id
ie:
	oR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oR {
		goto bq
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oS
	if oS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eT = Fn1367(m, ds, c+68, -2147483648)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oT {
		goto br
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oU
	if oU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
br:
	if eT == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eT
	cc = Fn1367(m, cb, c+68, -2147483647)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oV {
		goto bs
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oW
	if oW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bs:
	oX = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < oX {
		goto bt
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = oY
	if oY != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bt:
	if cc == 0 {
		ap = h2
		goto k
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mj = m.G9
	Mk = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[136])))
	if Mi != Mj {
		goto ig
	}
	Ml = m.Env.PyDict_SetItem(m, b, oZ, cc)
	a = m.M
	o0 = Ml
ih:
	o1 = 0
	if o1 <= o0 {
		goto ii
	}
	v = 547
	w = cc
	x = o1
	y = b
	goto d
ig:
	Mm = m.Env.PyObject_SetItem(m, b, oZ, cc)
	a = m.M
	o0 = Mm
	goto ih
ii:
	o2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < o2 {
		goto bu
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = o3
	if o3 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bu:
	Mn = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[132])))
	o4 = m.Env.PyObject_GetItem(m, b, Mo)
	a = m.M
	if o4 != 0 {
		dt = o4
		goto bv
	}
	Mp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[132])))
	o5 = Fn1362(m, Mq)
	a = m.M
	if o5 != 0 {
		dt = o5
		goto bv
	}
	s = 548
	t = 0
	u = b
	goto e
bv:
	o6 = 0
	o7 = 548
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[20])))
	a5 = Fn1362(m, Ms)
	a = m.M
	if a5 == o6 {
		goto a5
	}
	Mt = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[137])))
	Mu = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if o9 == 0 {
		goto ij
	}
	Mv = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, a5, o8)
	a = m.M
	du = Mv
ik:
	if du != 0 {
		goto il
	}
	Da = a5
	goto a4
ij:
	Mw = m.Env.PyObject_GetAttr(m, a5, o8)
	a = m.M
	du = Mw
	goto ik
il:
	pa = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pa {
		goto bw
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pb
	if pb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bw:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eU = Fn1367(m, du, c+68, -2147483648)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pc {
		goto bx
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pd
	if pd != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bx:
	if eU == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU
	cd = Fn1367(m, dt, c+68, -2147483647)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < pe {
		goto by
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = pf
	if pf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
by:
	pg = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pg {
		goto bz
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ph
	if ph != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bz:
	if cd == 0 {
		ap = o7
		goto k
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	My = m.G9
	Mz = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[138])))
	if Mx != My {
		goto im
	}
	MA = m.Env.PyDict_SetItem(m, b, pi, cd)
	a = m.M
	pj = MA
in:
	pk = 0
	if pk <= pj {
		goto io
	}
	v = 548
	w = cd
	x = pk
	y = b
	goto d
im:
	MB = m.Env.PyObject_SetItem(m, b, pi, cd)
	a = m.M
	pj = MB
	goto in
io:
	pl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < pl {
		goto bA
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = pm
	if pm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bA:
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[132])))
	pn = m.Env.PyObject_GetItem(m, b, MD)
	a = m.M
	if pn != 0 {
		a6 = pn
		goto ip
	}
	ME = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[132])))
	po = Fn1362(m, MF)
	a = m.M
	if po == 0 {
		goto a6
	}
	a6 = po
ip:
	h4 = 549
	gH = 0
	MG = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[20])))
	a7 = Fn1362(m, MH)
	a = m.M
	if a7 == gH {
		g = h4
		h = a6
		i = gH
		j = b
		goto b
	}
	MI = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[139])))
	MJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(MJ)+72))
	if pq == 0 {
		goto iq
	}
	MK = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, a7, pp)
	a = m.M
	dv = MK
ir:
	if dv != 0 {
		goto is
	}
	pr = 0
	G = h4
	F = a6
	H = gH
	I = a7
	J = pr
	K = b
	L = pr
	goto h
iq:
	ML = m.Env.PyObject_GetAttr(m, a7, pp)
	a = m.M
	dv = ML
	goto ir
is:
	ps = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ps {
		goto bB
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pt
	if pt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bB:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eV = Fn1367(m, dv, c+68, -2147483648)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto bC
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pv
	if pv != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bC:
	if eV == 0 {
		g = h4
		h = a6
		i = gH
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eV
	ce = Fn1367(m, a6, c+68, -2147483647)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < pw {
		goto bD
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = px
	if px != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bD:
	py = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < py {
		goto bE
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pz
	if pz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bE:
	if ce == 0 {
		goto a6
	}
	MM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MN = m.G9
	MO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[140])))
	if MM != MN {
		goto it
	}
	MP = m.Env.PyDict_SetItem(m, b, pA, ce)
	a = m.M
	pB = MP
iu:
	pC = 0
	if pC <= pB {
		goto iv
	}
	v = 549
	w = ce
	x = pC
	y = b
	goto d
it:
	MQ = m.Env.PyObject_SetItem(m, b, pA, ce)
	a = m.M
	pB = MQ
	goto iu
iv:
	pD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < pD {
		goto bF
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = pE
	if pE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bF:
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[132])))
	pF = m.Env.PyObject_GetItem(m, b, MS)
	a = m.M
	if pF != 0 {
		cf = pF
		goto bG
	}
	MT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	MU = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[132])))
	pG = Fn1362(m, MU)
	a = m.M
	if pG != 0 {
		cf = pG
		goto bG
	}
	s = 550
	t = 0
	u = b
	goto e
bG:
	h5 = 550
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[20])))
	a8 = Fn1362(m, MW)
	a = m.M
	if a8 == 0 {
		goto a7
	}
	MX = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[141])))
	MY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(MY)+72))
	if pI == 0 {
		goto iw
	}
	MZ = m.T0[pI].(func(*base.Module, int32, int32) int32)(m, a8, pH)
	a = m.M
	dw = MZ
ix:
	if dw != 0 {
		goto iy
	}
	h6 = 0
	l = h5
	n = h6
	o = a8
	p = h6
	q = h6
	k = b
	r = cf
	goto c
iw:
	M0 = m.Env.PyObject_GetAttr(m, a8, pH)
	a = m.M
	dw = M0
	goto ix
iy:
	pJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pJ {
		goto bH
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pK
	if pK != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bH:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eW = Fn1367(m, dw, c+68, -2147483648)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pL {
		goto bI
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pM
	if pM != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bI:
	if eW == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eW
	cg = Fn1367(m, cf, c+68, -2147483647)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < pN {
		goto bJ
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = pO
	if pO != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bJ:
	pP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < pP {
		goto bK
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = pQ
	if pQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bK:
	if cg == 0 {
		ap = h5
		goto k
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	M2 = m.G9
	M3 = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[142])))
	if M1 != M2 {
		goto iz
	}
	M4 = m.Env.PyDict_SetItem(m, b, pR, cg)
	a = m.M
	pS = M4
iA:
	pT = 0
	if pT <= pS {
		goto iB
	}
	v = 550
	w = cg
	x = pT
	y = b
	goto d
iz:
	M5 = m.Env.PyObject_SetItem(m, b, pR, cg)
	a = m.M
	pS = M5
	goto iA
iB:
	pU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pU {
		goto bL
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pV
	if pV != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bL:
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[132])))
	pW = m.Env.PyObject_GetItem(m, b, M7)
	a = m.M
	if pW != 0 {
		dx = pW
		goto bM
	}
	M8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	M9 = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[132])))
	pX = Fn1362(m, M9)
	a = m.M
	if pX != 0 {
		dx = pX
		goto bM
	}
	s = 551
	t = 0
	u = b
	goto e
bM:
	pY = 0
	pZ = 551
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[20])))
	a9 = Fn1362(m, Nb)
	a = m.M
	if a9 == pY {
		goto a9
	}
	Nc = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[143])))
	Nd = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(Nd)+72))
	if p1 == 0 {
		goto iC
	}
	Ne = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, a9, p0)
	a = m.M
	dy = Ne
iD:
	if dy != 0 {
		goto iE
	}
	C8 = a9
	goto a8
iC:
	Nf = m.Env.PyObject_GetAttr(m, a9, p0)
	a = m.M
	dy = Nf
	goto iD
iE:
	p2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < p2 {
		goto bN
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = p3
	if p3 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bN:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eX = Fn1367(m, dy, c+68, -2147483648)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < p4 {
		goto bO
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = p5
	if p5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bO:
	if eX == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eX
	ch = Fn1367(m, dx, c+68, -2147483647)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < p6 {
		goto bP
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = p7
	if p7 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bP:
	p8 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < p8 {
		goto bQ
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = p9
	if p9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bQ:
	if ch == 0 {
		ap = pZ
		goto k
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Nh = m.G9
	Ni = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[144])))
	if Ng != Nh {
		goto iF
	}
	Nj = m.Env.PyDict_SetItem(m, b, qa, ch)
	a = m.M
	qb = Nj
iG:
	qc = 0
	if qc <= qb {
		goto iH
	}
	v = 551
	w = ch
	x = qc
	y = b
	goto d
iF:
	Nk = m.Env.PyObject_SetItem(m, b, qa, ch)
	a = m.M
	qb = Nk
	goto iG
iH:
	qd = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qd {
		goto bR
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qe
	if qe != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bR:
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[132])))
	qf = m.Env.PyObject_GetItem(m, b, Nm)
	a = m.M
	if qf != 0 {
		ba = qf
		goto iI
	}
	Nn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[132])))
	qg = Fn1362(m, No)
	a = m.M
	if qg == 0 {
		goto ba
	}
	ba = qg
iI:
	h7 = 552
	gI = 0
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[20])))
	bb = Fn1362(m, Nq)
	a = m.M
	if bb == gI {
		g = h7
		h = ba
		i = gI
		j = b
		goto b
	}
	Nr = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[145])))
	Ns = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(Ns)+72))
	if qi == 0 {
		goto iJ
	}
	Nt = m.T0[qi].(func(*base.Module, int32, int32) int32)(m, bb, qh)
	a = m.M
	dz = Nt
iK:
	if dz != 0 {
		goto iL
	}
	qj = 0
	G = h7
	F = ba
	H = gI
	I = bb
	J = qj
	K = b
	L = qj
	goto h
iJ:
	Nu = m.Env.PyObject_GetAttr(m, bb, qh)
	a = m.M
	dz = Nu
	goto iK
iL:
	qk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qk {
		goto bS
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ql
	if ql != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bS:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eY = Fn1367(m, dz, c+68, -2147483648)
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qm {
		goto bT
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = qn
	if qn != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bT:
	if eY == 0 {
		g = h7
		h = ba
		i = gI
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eY
	ci = Fn1367(m, ba, c+68, -2147483647)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < qo {
		goto bU
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = qp
	if qp != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bU:
	qq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qq {
		goto bV
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qr
	if qr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bV:
	if ci == 0 {
		goto ba
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Nw = m.G9
	Nx = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[146])))
	if Nv != Nw {
		goto iM
	}
	Ny = m.Env.PyDict_SetItem(m, b, qs, ci)
	a = m.M
	qt = Ny
iN:
	qu = 0
	if qu <= qt {
		goto iO
	}
	v = 552
	w = ci
	x = qu
	y = b
	goto d
iM:
	Nz = m.Env.PyObject_SetItem(m, b, qs, ci)
	a = m.M
	qt = Nz
	goto iN
iO:
	qv = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < qv {
		goto bW
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = qw
	if qw != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bW:
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[132])))
	qx = m.Env.PyObject_GetItem(m, b, NB)
	a = m.M
	if qx != 0 {
		cj = qx
		goto bX
	}
	NC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ND = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[132])))
	qy = Fn1362(m, ND)
	a = m.M
	if qy != 0 {
		cj = qy
		goto bX
	}
	s = 553
	t = 0
	u = b
	goto e
bX:
	h8 = 553
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[20])))
	bc = Fn1362(m, NF)
	a = m.M
	if bc == 0 {
		goto bb
	}
	NG = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[147])))
	NH = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	qA = *(*int32)(unsafe.Add(a, uint32(NH)+72))
	if qA == 0 {
		goto iP
	}
	NI = m.T0[qA].(func(*base.Module, int32, int32) int32)(m, bc, qz)
	a = m.M
	dA = NI
iQ:
	if dA != 0 {
		goto iR
	}
	h9 = 0
	l = h8
	n = h9
	o = bc
	p = h9
	q = h9
	k = b
	r = cj
	goto c
iP:
	NJ = m.Env.PyObject_GetAttr(m, bc, qz)
	a = m.M
	dA = NJ
	goto iQ
iR:
	qB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < qB {
		goto bY
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = qC
	if qC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bY:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eZ = Fn1367(m, dA, c+68, -2147483648)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qD {
		goto bZ
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = qE
	if qE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bZ:
	if eZ == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eZ
	ck = Fn1367(m, cj, c+68, -2147483647)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < qF {
		goto b0
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = qG
	if qG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
b0:
	qH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < qH {
		goto b1
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = qI
	if qI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b1:
	if ck == 0 {
		ap = h8
		goto k
	}
	NK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	NL = m.G9
	NM = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[148])))
	if NK != NL {
		goto iS
	}
	NN = m.Env.PyDict_SetItem(m, b, qJ, ck)
	a = m.M
	qK = NN
iT:
	qL = 0
	if qL <= qK {
		goto iU
	}
	v = 553
	w = ck
	x = qL
	y = b
	goto d
iS:
	NO = m.Env.PyObject_SetItem(m, b, qJ, ck)
	a = m.M
	qK = NO
	goto iT
iU:
	qM = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < qM {
		goto b2
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = qN
	if qN != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b2:
	NP = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[132])))
	qO = m.Env.PyObject_GetItem(m, b, NQ)
	a = m.M
	if qO != 0 {
		dB = qO
		goto b3
	}
	NR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	NS = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[132])))
	qP = Fn1362(m, NS)
	a = m.M
	if qP != 0 {
		dB = qP
		goto b3
	}
	s = 554
	t = 0
	u = b
	goto e
b3:
	qQ = 0
	qR = 554
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[20])))
	bd = Fn1362(m, NU)
	a = m.M
	if bd == qQ {
		goto bd
	}
	NV = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[149])))
	NW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(NW)+72))
	if qT == 0 {
		goto iV
	}
	NX = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, bd, qS)
	a = m.M
	dC = NX
iW:
	if dC != 0 {
		goto iX
	}
	C6 = bd
	goto bc
iV:
	NY = m.Env.PyObject_GetAttr(m, bd, qS)
	a = m.M
	dC = NY
	goto iW
iX:
	qU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qU {
		goto b4
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qV
	if qV != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b4:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e0 = Fn1367(m, dC, c+68, -2147483648)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qW {
		goto b5
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = qX
	if qX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
b5:
	if e0 == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e0
	cl = Fn1367(m, dB, c+68, -2147483647)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < qY {
		goto b6
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = qZ
	if qZ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
b6:
	q0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < q0 {
		goto b7
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q1
	if q1 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
b7:
	if cl == 0 {
		ap = qR
		goto k
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N0 = m.G9
	N1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[82])))
	if NZ != N0 {
		goto iY
	}
	N2 = m.Env.PyDict_SetItem(m, b, q2, cl)
	a = m.M
	q3 = N2
iZ:
	q4 = 0
	if q4 <= q3 {
		goto i0
	}
	v = 554
	w = cl
	x = q4
	y = b
	goto d
iY:
	N3 = m.Env.PyObject_SetItem(m, b, q2, cl)
	a = m.M
	q3 = N3
	goto iZ
i0:
	q5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < q5 {
		goto b8
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = q6
	if q6 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
b8:
	N4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[132])))
	q7 = m.Env.PyObject_GetItem(m, b, N5)
	a = m.M
	if q7 != 0 {
		be = q7
		goto i1
	}
	N6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[132])))
	q8 = Fn1362(m, N7)
	a = m.M
	if q8 == 0 {
		goto be
	}
	be = q8
i1:
	ia = 555
	gJ = 0
	N8 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[20])))
	bf = Fn1362(m, N9)
	a = m.M
	if bf == gJ {
		g = ia
		h = be
		i = gJ
		j = b
		goto b
	}
	Oa = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[150])))
	Ob = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ob)+72))
	if ra == 0 {
		goto i2
	}
	Oc = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, bf, q9)
	a = m.M
	dD = Oc
i3:
	if dD != 0 {
		goto i4
	}
	rb = 0
	G = ia
	F = be
	H = gJ
	I = bf
	J = rb
	K = b
	L = rb
	goto h
i2:
	Od = m.Env.PyObject_GetAttr(m, bf, q9)
	a = m.M
	dD = Od
	goto i3
i4:
	rc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rc {
		goto b9
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rd
	if rd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b9:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e1 = Fn1367(m, dD, c+68, -2147483648)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < re {
		goto ca
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = rf
	if rf != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ca:
	if e1 == 0 {
		g = ia
		h = be
		i = gJ
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e1
	cm = Fn1367(m, be, c+68, -2147483647)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < rg {
		goto cb
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = rh
	if rh != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cb:
	ri = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ri {
		goto cc
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = rj
	if rj != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cc:
	if cm == 0 {
		goto be
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Of = m.G9
	Og = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[151])))
	if Oe != Of {
		goto i5
	}
	Oh = m.Env.PyDict_SetItem(m, b, rk, cm)
	a = m.M
	rl = Oh
i6:
	rm = 0
	if rm <= rl {
		goto i7
	}
	v = 555
	w = cm
	x = rm
	y = b
	goto d
i5:
	Oi = m.Env.PyObject_SetItem(m, b, rk, cm)
	a = m.M
	rl = Oi
	goto i6
i7:
	rn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < rn {
		goto cd
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ro
	if ro != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cd:
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[132])))
	rp = m.Env.PyObject_GetItem(m, b, Ok)
	a = m.M
	if rp != 0 {
		cn = rp
		goto ce
	}
	Ol = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[132])))
	rq = Fn1362(m, Om)
	a = m.M
	if rq != 0 {
		cn = rq
		goto ce
	}
	s = 556
	t = 0
	u = b
	goto e
ce:
	ib = 556
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[20])))
	bg = Fn1362(m, Oo)
	a = m.M
	if bg == 0 {
		goto bf
	}
	Op = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[152])))
	Oq = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(Oq)+72))
	if rs == 0 {
		goto i8
	}
	Or = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, bg, rr)
	a = m.M
	dE = Or
i9:
	if dE != 0 {
		goto ja
	}
	ic = 0
	l = ib
	n = ic
	o = bg
	p = ic
	q = ic
	k = b
	r = cn
	goto c
i8:
	Os = m.Env.PyObject_GetAttr(m, bg, rr)
	a = m.M
	dE = Os
	goto i9
ja:
	rt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rt {
		goto cf
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ru
	if ru != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cf:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e2 = Fn1367(m, dE, c+68, -2147483648)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rv {
		goto cg
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rw
	if rw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cg:
	if e2 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e2
	co = Fn1367(m, cn, c+68, -2147483647)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rx {
		goto ch
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ry
	if ry != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ch:
	rz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < rz {
		goto ci
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = rA
	if rA != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ci:
	if co == 0 {
		ap = ib
		goto k
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ou = m.G9
	Ov = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[153])))
	if Ot != Ou {
		goto jb
	}
	Ow = m.Env.PyDict_SetItem(m, b, rB, co)
	a = m.M
	rC = Ow
jc:
	rD = 0
	if rD <= rC {
		goto jd
	}
	v = 556
	w = co
	x = rD
	y = b
	goto d
jb:
	Ox = m.Env.PyObject_SetItem(m, b, rB, co)
	a = m.M
	rC = Ox
	goto jc
jd:
	rE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < rE {
		goto cj
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = rF
	if rF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cj:
	Oy = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[132])))
	rG = m.Env.PyObject_GetItem(m, b, Oz)
	a = m.M
	if rG != 0 {
		dF = rG
		goto ck
	}
	OA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[132])))
	rH = Fn1362(m, OB)
	a = m.M
	if rH != 0 {
		dF = rH
		goto ck
	}
	s = 557
	t = 0
	u = b
	goto e
ck:
	rI = 0
	rJ = 557
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[20])))
	bh = Fn1362(m, OD)
	a = m.M
	if bh == rI {
		goto bh
	}
	OE = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[154])))
	OF = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(OF)+72))
	if rL == 0 {
		goto je
	}
	OG = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, bh, rK)
	a = m.M
	dG = OG
jf:
	if dG != 0 {
		goto jg
	}
	C4 = bh
	goto bg
je:
	OH = m.Env.PyObject_GetAttr(m, bh, rK)
	a = m.M
	dG = OH
	goto jf
jg:
	rM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rM {
		goto cl
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rN
	if rN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cl:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e3 = Fn1367(m, dG, c+68, -2147483648)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < rO {
		goto cm
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = rP
	if rP != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cm:
	if e3 == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e3
	cp = Fn1367(m, dF, c+68, -2147483647)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < rQ {
		goto cn
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = rR
	if rR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cn:
	rS = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < rS {
		goto co
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rT
	if rT != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
co:
	if cp == 0 {
		ap = rJ
		goto k
	}
	OI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OJ = m.G9
	OK = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[155])))
	if OI != OJ {
		goto jh
	}
	OL = m.Env.PyDict_SetItem(m, b, rU, cp)
	a = m.M
	rV = OL
ji:
	rW = 0
	if rW <= rV {
		goto jj
	}
	v = 557
	w = cp
	x = rW
	y = b
	goto d
jh:
	OM = m.Env.PyObject_SetItem(m, b, rU, cp)
	a = m.M
	rV = OM
	goto ji
jj:
	rX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < rX {
		goto cp
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rY
	if rY != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cp:
	ON = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[132])))
	rZ = m.Env.PyObject_GetItem(m, b, OO)
	a = m.M
	if rZ != 0 {
		bi = rZ
		goto jk
	}
	OP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[132])))
	r0 = Fn1362(m, OQ)
	a = m.M
	if r0 == 0 {
		goto bi
	}
	bi = r0
jk:
	id = 558
	gK = 0
	OR = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[20])))
	bj = Fn1362(m, OS)
	a = m.M
	if bj == gK {
		g = id
		h = bi
		i = gK
		j = b
		goto b
	}
	OT = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[156])))
	OU = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(OU)+72))
	if r2 == 0 {
		goto jl
	}
	OV = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, bj, r1)
	a = m.M
	dH = OV
jm:
	if dH != 0 {
		goto jn
	}
	r3 = 0
	G = id
	F = bi
	H = gK
	I = bj
	J = r3
	K = b
	L = r3
	goto h
jl:
	OW = m.Env.PyObject_GetAttr(m, bj, r1)
	a = m.M
	dH = OW
	goto jm
jn:
	r4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < r4 {
		goto cq
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = r5
	if r5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e4 = Fn1367(m, dH, c+68, -2147483648)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < r6 {
		goto cr
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = r7
	if r7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cr:
	if e4 == 0 {
		g = id
		h = bi
		i = gK
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e4
	cq = Fn1367(m, bi, c+68, -2147483647)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < r8 {
		goto cs
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = r9
	if r9 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cs:
	sa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sa {
		goto ct
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sb
	if sb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ct:
	if cq == 0 {
		goto bi
	}
	OX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OY = m.G9
	OZ = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[157])))
	if OX != OY {
		goto jo
	}
	O0 = m.Env.PyDict_SetItem(m, b, sc, cq)
	a = m.M
	sd = O0
jp:
	se = 0
	if se <= sd {
		goto jq
	}
	v = 558
	w = cq
	x = se
	y = b
	goto d
jo:
	O1 = m.Env.PyObject_SetItem(m, b, sc, cq)
	a = m.M
	sd = O1
	goto jp
jq:
	sf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sf {
		goto cu
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = sg
	if sg != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cu:
	O2 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[132])))
	O4 = m.Env.PyObject_DelItem(m, b, O3)
	a = m.M
	if -1 < O4 {
		goto jr
	}
	O5 = m.G1
	sh = 560
	O6 = m.G54
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)))
	O8 = m.Env.PyErr_ExceptionMatches(m, O7)
	a = m.M
	if O8 == 0 {
		ap = sh
		goto k
	}
	gU = sh
	gV = O5 + 37693
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = gV
	ZD = m.G1
	ZE = m.G15
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)))
	ZG = m.Env.PyErr_Format(m, ZF, ZD+73317, c)
	a = m.M
	ap = gU
	goto k
jr:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		s = 562
		t = 0
		u = b
		goto e
	}
	si = 0
	sj = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[128])))
	Pa = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[129])))
	Pb = m.Env.PyDict_SetItem(m, bk, O9, Pa)
	a = m.M
	if Pb < si {
		C3 = si
		goto cv
	}
	gL = 0
	e5 = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[158])))
	Pd = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[33])))
	Pe = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	Pf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[159])))
	aA = Fn1368(m, e5+630240, gL, Pc, gL, Pd, Pe, Pf)
	a = m.M
	if aA == gL {
		C3 = gL
		goto cv
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = bk
	e6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6 + 1
	if e6 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6
	if e6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
F:
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Pi = m.G9
	Pj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[160])))
	if Ph != Pi {
		goto js
	}
	Pk = m.Env.PyDict_SetItem(m, b, sk, aA)
	a = m.M
	sl = Pk
jt:
	sm = 0
	if sm <= sl {
		goto ju
	}
	g = 562
	h = aA
	i = sm
	j = b
	goto b
cv:
	aG = 562
	aH = bk
	aI = b
	aJ = C3
	goto n
js:
	Pl = m.Env.PyObject_SetItem(m, b, sk, aA)
	a = m.M
	sl = Pl
	goto jt
ju:
	sn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sn {
		goto cw
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = so
	if so != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cw:
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[160])))
	sp = m.Env.PyObject_GetItem(m, b, Pn)
	a = m.M
	if sp != 0 {
		dI = sp
		goto cx
	}
	Po = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[160])))
	sq = Fn1362(m, Pp)
	a = m.M
	if sq != 0 {
		dI = sq
		goto cx
	}
	s = 571
	t = 0
	u = b
	goto e
cx:
	sr = 571
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[20])))
	bl = Fn1362(m, Pr)
	a = m.M
	if bl == 0 {
		goto cy
	}
	Ps = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[133])))
	Pt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	st = *(*int32)(unsafe.Add(a, uint32(Pt)+72))
	if st == 0 {
		goto jv
	}
	Pu = m.T0[st].(func(*base.Module, int32, int32) int32)(m, bl, ss)
	a = m.M
	dJ = Pu
jw:
	if dJ != 0 {
		goto jx
	}
	su = 0
	C0 = su
	C1 = bl
	C2 = su
jy:
	l = sr
	n = C0
	o = C1
	p = C2
	q = 0
	k = b
	r = dI
	goto c
cy:
	iU = 0
	C0 = iU
	C1 = iU
	C2 = iU
	goto jy
jv:
	Pv = m.Env.PyObject_GetAttr(m, bl, ss)
	a = m.M
	dJ = Pv
	goto jw
jx:
	sv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sv {
		goto cz
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sw
	if sw != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cz:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e7 = Fn1367(m, dJ, c+68, -2147483648)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sx {
		goto cA
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sy
	if sy != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cA:
	if e7 == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e7
	cr = Fn1367(m, dI, c+68, -2147483647)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < sz {
		goto cB
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = sA
	if sA != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cB:
	sB = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sB {
		goto cC
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sC
	if sC != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cC:
	if cr == 0 {
		ap = sr
		goto k
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Px = m.G9
	Py = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[161])))
	if Pw != Px {
		goto jz
	}
	Pz = m.Env.PyDict_SetItem(m, b, sD, cr)
	a = m.M
	sE = Pz
jA:
	sF = 0
	if sF <= sE {
		goto jB
	}
	g = 571
	h = cr
	i = sF
	j = b
	goto b
jz:
	PA = m.Env.PyObject_SetItem(m, b, sD, cr)
	a = m.M
	sE = PA
	goto jA
jB:
	sG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sG {
		goto cD
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sH
	if sH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cD:
	PB = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[160])))
	sI = m.Env.PyObject_GetItem(m, b, PC)
	a = m.M
	if sI != 0 {
		dK = sI
		goto cE
	}
	PD = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[160])))
	sJ = Fn1362(m, PE)
	a = m.M
	if sJ != 0 {
		dK = sJ
		goto cE
	}
	s = 572
	t = 0
	u = b
	goto e
cE:
	sK = 0
	sL = 572
	PF = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[20])))
	bm = Fn1362(m, PG)
	a = m.M
	if bm == sK {
		goto cF
	}
	PH = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[135])))
	PI = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(PI)+72))
	if sN == 0 {
		goto jC
	}
	PJ = m.T0[sN].(func(*base.Module, int32, int32) int32)(m, bm, sM)
	a = m.M
	dL = PJ
jD:
	if dL != 0 {
		goto jE
	}
	CY = bm
jF:
	CZ = 0
	l = sL
	n = CY
	o = sK
	p = CZ
	q = dK
	k = b
	r = CZ
	goto c
cF:
	CY = 0
	goto jF
jC:
	PK = m.Env.PyObject_GetAttr(m, bm, sM)
	a = m.M
	dL = PK
	goto jD
jE:
	sO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < sO {
		goto cG
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = sP
	if sP != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cG:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e8 = Fn1367(m, dL, c+68, -2147483648)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < sQ {
		goto cH
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = sR
	if sR != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cH:
	if e8 == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e8
	cs = Fn1367(m, dK, c+68, -2147483647)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < sS {
		goto cI
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = sT
	if sT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cI:
	sU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < sU {
		goto cJ
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = sV
	if sV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cJ:
	if cs == 0 {
		ao = sL
		goto l
	}
	PL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	PM = m.G9
	PN = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[162])))
	if PL != PM {
		goto jG
	}
	PO = m.Env.PyDict_SetItem(m, b, sW, cs)
	a = m.M
	sX = PO
jH:
	sY = 0
	if sY <= sX {
		goto jI
	}
	g = 572
	h = cs
	i = sY
	j = b
	goto b
l:
	CX = 0
	O = ao
	P = CX
	Q = CX
	R = b
	goto i
jG:
	PP = m.Env.PyObject_SetItem(m, b, sW, cs)
	a = m.M
	sX = PP
	goto jH
jI:
	sZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < sZ {
		goto cK
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = s0
	if s0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cK:
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[160])))
	s1 = m.Env.PyObject_GetItem(m, b, PR)
	a = m.M
	if s1 != 0 {
		ct = s1
		goto jJ
	}
	PS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	PT = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[160])))
	s2 = Fn1362(m, PT)
	a = m.M
	if s2 == 0 {
		goto cL
	}
	ct = s2
jJ:
	s3 = 573
	ie = 0
	PU = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[20])))
	bn = Fn1362(m, PV)
	a = m.M
	if bn == ie {
		goto cM
	}
	PW = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[137])))
	PX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(PX)+72))
	if s5 == 0 {
		goto jK
	}
	PY = m.T0[s5].(func(*base.Module, int32, int32) int32)(m, bn, s4)
	a = m.M
	dM = PY
jL:
	if dM != 0 {
		goto jM
	}
	S = s3
	T = ct
	U = bn
	V = 0
	W = b
	X = ie
	goto j
cL:
	CW = 0
	O = 573
	P = CW
	Q = CW
	R = b
	goto i
cM:
	aG = s3
	aH = ct
	aI = b
	aJ = ie
	goto n
jK:
	PZ = m.Env.PyObject_GetAttr(m, bn, s4)
	a = m.M
	dM = PZ
	goto jL
jM:
	s6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < s6 {
		goto cN
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = s7
	if s7 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cN:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e9 = Fn1367(m, dM, c+68, -2147483648)
	a = m.M
	s8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < s8 {
		goto cO
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = s9
	if s9 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
cO:
	if e9 == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e9
	cu = Fn1367(m, ct, c+68, -2147483647)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < ta {
		goto cP
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = tb
	if tb != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cP:
	tc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < tc {
		goto cQ
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = td
	if td != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cQ:
	if cu == 0 {
		goto cL
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P1 = m.G9
	P2 = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[163])))
	if P0 != P1 {
		goto jN
	}
	P3 = m.Env.PyDict_SetItem(m, b, te, cu)
	a = m.M
	tf = P3
jO:
	tg = 0
	if tg <= tf {
		goto jP
	}
	g = 573
	h = cu
	i = tg
	j = b
	goto b
jN:
	P4 = m.Env.PyObject_SetItem(m, b, te, cu)
	a = m.M
	tf = P4
	goto jO
jP:
	th = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < th {
		goto cR
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ti
	if ti != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cR:
	P5 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[160])))
	tj = m.Env.PyObject_GetItem(m, b, P6)
	a = m.M
	if tj != 0 {
		dN = tj
		goto cS
	}
	P7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[160])))
	tk = Fn1362(m, P8)
	a = m.M
	if tk != 0 {
		dN = tk
		goto cS
	}
	tl = 0
	O = 574
	P = tl
	Q = tl
	R = b
	goto i
cS:
	tm = 574
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[20])))
	bo = Fn1362(m, Qa)
	a = m.M
	if bo == 0 {
		goto cT
	}
	Qb = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[139])))
	Qc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	to = *(*int32)(unsafe.Add(a, uint32(Qc)+72))
	if to == 0 {
		goto jQ
	}
	Qd = m.T0[to].(func(*base.Module, int32, int32) int32)(m, bo, tn)
	a = m.M
	dO = Qd
jR:
	if dO != 0 {
		goto jS
	}
	tp = 0
	CT = tp
	CU = bo
	CV = tp
jT:
	l = tm
	n = CT
	o = CU
	p = CV
	q = 0
	k = b
	r = dN
	goto c
cT:
	iT = 0
	CT = iT
	CU = iT
	CV = iT
	goto jT
jQ:
	Qe = m.Env.PyObject_GetAttr(m, bo, tn)
	a = m.M
	dO = Qe
	goto jR
jS:
	tq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tq {
		goto cU
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tr
	if tr != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cU:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fa = Fn1367(m, dO, c+68, -2147483648)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ts {
		goto cV
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = tt
	if tt != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cV:
	if fa == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fa
	cv = Fn1367(m, dN, c+68, -2147483647)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < tu {
		goto cW
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = tv
	if tv != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
cW:
	tw = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < tw {
		goto cX
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = tx
	if tx != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cX:
	if cv == 0 {
		ao = tm
		goto l
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qg = m.G9
	Qh = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[164])))
	if Qf != Qg {
		goto jU
	}
	Qi = m.Env.PyDict_SetItem(m, b, ty, cv)
	a = m.M
	tz = Qi
jV:
	tA = 0
	if tA <= tz {
		goto jW
	}
	g = 574
	h = cv
	i = tA
	j = b
	goto b
jU:
	Qj = m.Env.PyObject_SetItem(m, b, ty, cv)
	a = m.M
	tz = Qj
	goto jV
jW:
	tB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tB {
		goto cY
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tC
	if tC != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cY:
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[160])))
	tD = m.Env.PyObject_GetItem(m, b, Ql)
	a = m.M
	if tD != 0 {
		dP = tD
		goto cZ
	}
	Qm = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[160])))
	tE = Fn1362(m, Qn)
	a = m.M
	if tE != 0 {
		dP = tE
		goto cZ
	}
	tF = 0
	O = 575
	P = tF
	Q = tF
	R = b
	goto i
cZ:
	tG = 0
	tH = 575
	Qo = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[20])))
	bp = Fn1362(m, Qp)
	a = m.M
	if bp == tG {
		goto c0
	}
	Qq = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[141])))
	Qr = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(Qr)+72))
	if tJ == 0 {
		goto jX
	}
	Qs = m.T0[tJ].(func(*base.Module, int32, int32) int32)(m, bp, tI)
	a = m.M
	dQ = Qs
jY:
	if dQ != 0 {
		goto jZ
	}
	CR = bp
j0:
	CS = 0
	l = tH
	n = CR
	o = tG
	p = CS
	q = dP
	k = b
	r = CS
	goto c
c0:
	CR = 0
	goto j0
jX:
	Qt = m.Env.PyObject_GetAttr(m, bp, tI)
	a = m.M
	dQ = Qt
	goto jY
jZ:
	tK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tK {
		goto c1
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tL
	if tL != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
c1:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fb = Fn1367(m, dQ, c+68, -2147483648)
	a = m.M
	tM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < tM {
		goto c2
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = tN
	if tN != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
c2:
	if fb == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fb
	cw = Fn1367(m, dP, c+68, -2147483647)
	a = m.M
	tO = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < tO {
		goto c3
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = tP
	if tP != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
c3:
	tQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tQ {
		goto c4
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tR
	if tR != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
c4:
	if cw == 0 {
		ao = tH
		goto l
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qv = m.G9
	Qw = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(Qw)+uint32(_consts[165])))
	if Qu != Qv {
		goto j1
	}
	Qx = m.Env.PyDict_SetItem(m, b, tS, cw)
	a = m.M
	tT = Qx
j2:
	tU = 0
	if tU <= tT {
		goto j3
	}
	g = 575
	h = cw
	i = tU
	j = b
	goto b
j1:
	Qy = m.Env.PyObject_SetItem(m, b, tS, cw)
	a = m.M
	tT = Qy
	goto j2
j3:
	tV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tV {
		goto c5
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tW
	if tW != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
c5:
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[160])))
	tX = m.Env.PyObject_GetItem(m, b, QA)
	a = m.M
	if tX != 0 {
		cx = tX
		goto j4
	}
	QB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[160])))
	tY = Fn1362(m, QC)
	a = m.M
	if tY == 0 {
		goto c6
	}
	cx = tY
j4:
	tZ = 576
	ig = 0
	QD = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[20])))
	bq = Fn1362(m, QE)
	a = m.M
	if bq == ig {
		goto c7
	}
	QF = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[143])))
	QG = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	t1 = *(*int32)(unsafe.Add(a, uint32(QG)+72))
	if t1 == 0 {
		goto j5
	}
	QH = m.T0[t1].(func(*base.Module, int32, int32) int32)(m, bq, t0)
	a = m.M
	dR = QH
j6:
	if dR != 0 {
		goto j7
	}
	S = tZ
	T = cx
	U = bq
	V = 0
	W = b
	X = ig
	goto j
c6:
	CQ = 0
	O = 576
	P = CQ
	Q = CQ
	R = b
	goto i
c7:
	aG = tZ
	aH = cx
	aI = b
	aJ = ig
	goto n
j5:
	QI = m.Env.PyObject_GetAttr(m, bq, t0)
	a = m.M
	dR = QI
	goto j6
j7:
	t2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < t2 {
		goto c8
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = t3
	if t3 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
c8:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fc = Fn1367(m, dR, c+68, -2147483648)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < t4 {
		goto c9
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = t5
	if t5 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
c9:
	if fc == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fc
	cy = Fn1367(m, cx, c+68, -2147483647)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < t6 {
		goto da
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = t7
	if t7 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
da:
	t8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < t8 {
		goto db
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = t9
	if t9 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
db:
	if cy == 0 {
		goto c6
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	QK = m.G9
	QL = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[166])))
	if QJ != QK {
		goto j8
	}
	QM = m.Env.PyDict_SetItem(m, b, ua, cy)
	a = m.M
	ub = QM
j9:
	uc = 0
	if uc <= ub {
		goto ka
	}
	g = 576
	h = cy
	i = uc
	j = b
	goto b
j8:
	QN = m.Env.PyObject_SetItem(m, b, ua, cy)
	a = m.M
	ub = QN
	goto j9
ka:
	ud = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ud {
		goto dc
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ue
	if ue != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dc:
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[160])))
	uf = m.Env.PyObject_GetItem(m, b, QP)
	a = m.M
	if uf != 0 {
		dS = uf
		goto dd
	}
	QQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[160])))
	ug = Fn1362(m, QR)
	a = m.M
	if ug != 0 {
		dS = ug
		goto dd
	}
	uh = 0
	O = 577
	P = uh
	Q = uh
	R = b
	goto i
dd:
	ui = 577
	QS = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[20])))
	br = Fn1362(m, QT)
	a = m.M
	if br == 0 {
		goto de
	}
	QU = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[145])))
	QV = *(*int32)(unsafe.Add(a, uint32(br)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(QV)+72))
	if uk == 0 {
		goto kb
	}
	QW = m.T0[uk].(func(*base.Module, int32, int32) int32)(m, br, uj)
	a = m.M
	dT = QW
kc:
	if dT != 0 {
		goto kd
	}
	ul = 0
	CN = ul
	CO = br
	CP = ul
ke:
	l = ui
	n = CN
	o = CO
	p = CP
	q = 0
	k = b
	r = dS
	goto c
de:
	iS = 0
	CN = iS
	CO = iS
	CP = iS
	goto ke
kb:
	QX = m.Env.PyObject_GetAttr(m, br, uj)
	a = m.M
	dT = QX
	goto kc
kd:
	um = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < um {
		goto df
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = un
	if un != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
df:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fd = Fn1367(m, dT, c+68, -2147483648)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < uo {
		goto dg
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = up
	if up != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dg:
	if fd == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fd
	cz = Fn1367(m, dS, c+68, -2147483647)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < uq {
		goto dh
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = ur
	if ur != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dh:
	us = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < us {
		goto di
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ut
	if ut != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
di:
	if cz == 0 {
		ao = ui
		goto l
	}
	QY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	QZ = m.G9
	Q0 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[167])))
	if QY != QZ {
		goto kf
	}
	Q1 = m.Env.PyDict_SetItem(m, b, uu, cz)
	a = m.M
	uv = Q1
kg:
	uw = 0
	if uw <= uv {
		goto kh
	}
	g = 577
	h = cz
	i = uw
	j = b
	goto b
kf:
	Q2 = m.Env.PyObject_SetItem(m, b, uu, cz)
	a = m.M
	uv = Q2
	goto kg
kh:
	ux = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ux {
		goto dj
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = uy
	if uy != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
dj:
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[160])))
	uz = m.Env.PyObject_GetItem(m, b, Q4)
	a = m.M
	if uz != 0 {
		dU = uz
		goto dk
	}
	Q5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[160])))
	uA = Fn1362(m, Q6)
	a = m.M
	if uA != 0 {
		dU = uA
		goto dk
	}
	uB = 0
	O = 578
	P = uB
	Q = uB
	R = b
	goto i
dk:
	uC = 0
	uD = 578
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[20])))
	bs = Fn1362(m, Q8)
	a = m.M
	if bs == uC {
		goto dl
	}
	Q9 = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[147])))
	Ra = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	uF = *(*int32)(unsafe.Add(a, uint32(Ra)+72))
	if uF == 0 {
		goto ki
	}
	Rb = m.T0[uF].(func(*base.Module, int32, int32) int32)(m, bs, uE)
	a = m.M
	dV = Rb
kj:
	if dV != 0 {
		goto kk
	}
	CL = bs
kl:
	CM = 0
	l = uD
	n = CL
	o = uC
	p = CM
	q = dU
	k = b
	r = CM
	goto c
dl:
	CL = 0
	goto kl
ki:
	Rc = m.Env.PyObject_GetAttr(m, bs, uE)
	a = m.M
	dV = Rc
	goto kj
kk:
	uG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < uG {
		goto dm
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = uH
	if uH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dm:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fe = Fn1367(m, dV, c+68, -2147483648)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < uI {
		goto dn
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = uJ
	if uJ != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
dn:
	if fe == 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fe
	cA = Fn1367(m, dU, c+68, -2147483647)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < uK {
		goto do
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = uL
	if uL != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
do:
	uM = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < uM {
		goto dp
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = uN
	if uN != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dp:
	if cA == 0 {
		ao = uD
		goto l
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Re = m.G9
	Rf = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[168])))
	if Rd != Re {
		goto km
	}
	Rg = m.Env.PyDict_SetItem(m, b, uO, cA)
	a = m.M
	uP = Rg
kn:
	uQ = 0
	if uQ <= uP {
		goto ko
	}
	g = 578
	h = cA
	i = uQ
	j = b
	goto b
km:
	Rh = m.Env.PyObject_SetItem(m, b, uO, cA)
	a = m.M
	uP = Rh
	goto kn
ko:
	uR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uR {
		goto dq
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = uS
	if uS != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dq:
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[160])))
	uT = m.Env.PyObject_GetItem(m, b, Rj)
	a = m.M
	if uT != 0 {
		cB = uT
		goto kp
	}
	Rk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[160])))
	uU = Fn1362(m, Rl)
	a = m.M
	if uU == 0 {
		goto dr
	}
	cB = uU
kp:
	uV = 579
	ih = 0
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[20])))
	bt = Fn1362(m, Rn)
	a = m.M
	if bt == ih {
		goto ds
	}
	Ro = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[149])))
	Rp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(Rp)+72))
	if uX == 0 {
		goto kq
	}
	Rq = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, bt, uW)
	a = m.M
	dW = Rq
kr:
	if dW != 0 {
		goto ks
	}
	S = uV
	T = cB
	U = bt
	V = 0
	W = b
	X = ih
	goto j
dr:
	CK = 0
	O = 579
	P = CK
	Q = CK
	R = b
	goto i
ds:
	aG = uV
	aH = cB
	aI = b
	aJ = ih
	goto n
kq:
	Rr = m.Env.PyObject_GetAttr(m, bt, uW)
	a = m.M
	dW = Rr
	goto kr
ks:
	uY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < uY {
		goto dt
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = uZ
	if uZ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dt:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	ff = Fn1367(m, dW, c+68, -2147483648)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < u0 {
		goto du
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = u1
	if u1 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
du:
	if ff == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ff
	cC = Fn1367(m, cB, c+68, -2147483647)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < u2 {
		goto dv
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = u3
	if u3 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dv:
	u4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < u4 {
		goto dw
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = u5
	if u5 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dw:
	if cC == 0 {
		goto dr
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Rt = m.G9
	Ru = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[85])))
	if Rs != Rt {
		goto kt
	}
	Rv = m.Env.PyDict_SetItem(m, b, u6, cC)
	a = m.M
	u7 = Rv
ku:
	u8 = 0
	if u8 <= u7 {
		goto kv
	}
	g = 579
	h = cC
	i = u8
	j = b
	goto b
kt:
	Rw = m.Env.PyObject_SetItem(m, b, u6, cC)
	a = m.M
	u7 = Rw
	goto ku
kv:
	u9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < u9 {
		goto dx
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = va
	if va != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dx:
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[160])))
	vb = m.Env.PyObject_GetItem(m, b, Ry)
	a = m.M
	if vb != 0 {
		dX = vb
		goto dy
	}
	Rz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[160])))
	vc = Fn1362(m, RA)
	a = m.M
	if vc != 0 {
		dX = vc
		goto dy
	}
	vd = 0
	O = 580
	P = vd
	Q = vd
	R = b
	goto i
dy:
	ve = 580
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[20])))
	bu = Fn1362(m, RC)
	a = m.M
	if bu == 0 {
		goto dz
	}
	RD = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[150])))
	RE = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	vg = *(*int32)(unsafe.Add(a, uint32(RE)+72))
	if vg == 0 {
		goto kw
	}
	RF = m.T0[vg].(func(*base.Module, int32, int32) int32)(m, bu, vf)
	a = m.M
	dY = RF
kx:
	if dY != 0 {
		goto ky
	}
	vh = 0
	CH = vh
	CI = bu
	CJ = vh
kz:
	l = ve
	n = CH
	o = CI
	p = CJ
	q = 0
	k = b
	r = dX
	goto c
dz:
	iR = 0
	CH = iR
	CI = iR
	CJ = iR
	goto kz
kw:
	RG = m.Env.PyObject_GetAttr(m, bu, vf)
	a = m.M
	dY = RG
	goto kx
ky:
	vi = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < vi {
		goto dA
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = vj
	if vj != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dA:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fg = Fn1367(m, dY, c+68, -2147483648)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < vk {
		goto dB
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = vl
	if vl != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dB:
	if fg == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fg
	cD = Fn1367(m, dX, c+68, -2147483647)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < vm {
		goto dC
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = vn
	if vn != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
dC:
	vo = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < vo {
		goto dD
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = vp
	if vp != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
dD:
	if cD == 0 {
		ao = ve
		goto l
	}
	RH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	RI = m.G9
	RJ = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[169])))
	if RH != RI {
		goto kA
	}
	RK = m.Env.PyDict_SetItem(m, b, vq, cD)
	a = m.M
	vr = RK
kB:
	vs = 0
	if vs <= vr {
		goto kC
	}
	g = 580
	h = cD
	i = vs
	j = b
	goto b
kA:
	RL = m.Env.PyObject_SetItem(m, b, vq, cD)
	a = m.M
	vr = RL
	goto kB
kC:
	vt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < vt {
		goto dE
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = vu
	if vu != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dE:
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[160])))
	vv = m.Env.PyObject_GetItem(m, b, RN)
	a = m.M
	if vv != 0 {
		dZ = vv
		goto dF
	}
	RO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[160])))
	vw = Fn1362(m, RP)
	a = m.M
	if vw != 0 {
		dZ = vw
		goto dF
	}
	vx = 0
	O = 581
	P = vx
	Q = vx
	R = b
	goto i
dF:
	vy = 0
	vz = 581
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[20])))
	bv = Fn1362(m, RR)
	a = m.M
	if bv == vy {
		goto dG
	}
	RS = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[152])))
	RT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(RT)+72))
	if vB == 0 {
		goto kD
	}
	RU = m.T0[vB].(func(*base.Module, int32, int32) int32)(m, bv, vA)
	a = m.M
	d0 = RU
kE:
	if d0 != 0 {
		goto kF
	}
	CF = bv
kG:
	CG = 0
	l = vz
	n = CF
	o = vy
	p = CG
	q = dZ
	k = b
	r = CG
	goto c
dG:
	CF = 0
	goto kG
kD:
	RV = m.Env.PyObject_GetAttr(m, bv, vA)
	a = m.M
	d0 = RV
	goto kE
kF:
	vC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < vC {
		goto dH
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = vD
	if vD != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dH:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fh = Fn1367(m, d0, c+68, -2147483648)
	a = m.M
	vE = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < vE {
		goto dI
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = vF
	if vF != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dI:
	if fh == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fh
	cE = Fn1367(m, dZ, c+68, -2147483647)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < vG {
		goto dJ
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = vH
	if vH != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
dJ:
	vI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < vI {
		goto dK
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = vJ
	if vJ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dK:
	if cE == 0 {
		ao = vz
		goto l
	}
	RW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	RX = m.G9
	RY = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[170])))
	if RW != RX {
		goto kH
	}
	RZ = m.Env.PyDict_SetItem(m, b, vK, cE)
	a = m.M
	vL = RZ
kI:
	vM = 0
	if vM <= vL {
		goto kJ
	}
	g = 581
	h = cE
	i = vM
	j = b
	goto b
kH:
	R0 = m.Env.PyObject_SetItem(m, b, vK, cE)
	a = m.M
	vL = R0
	goto kI
kJ:
	vN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < vN {
		goto dL
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = vO
	if vO != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dL:
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[160])))
	vP = m.Env.PyObject_GetItem(m, b, R2)
	a = m.M
	if vP != 0 {
		cF = vP
		goto kK
	}
	R3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[160])))
	vQ = Fn1362(m, R4)
	a = m.M
	if vQ == 0 {
		goto dM
	}
	cF = vQ
kK:
	vR = 582
	ii = 0
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[20])))
	bw = Fn1362(m, R6)
	a = m.M
	if bw == ii {
		goto dN
	}
	R7 = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[154])))
	R8 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	vT = *(*int32)(unsafe.Add(a, uint32(R8)+72))
	if vT == 0 {
		goto kL
	}
	R9 = m.T0[vT].(func(*base.Module, int32, int32) int32)(m, bw, vS)
	a = m.M
	d1 = R9
kM:
	if d1 != 0 {
		goto kN
	}
	S = vR
	T = cF
	U = bw
	V = 0
	W = b
	X = ii
	goto j
dM:
	CE = 0
	O = 582
	P = CE
	Q = CE
	R = b
	goto i
dN:
	aG = vR
	aH = cF
	aI = b
	aJ = ii
	goto n
kL:
	Sa = m.Env.PyObject_GetAttr(m, bw, vS)
	a = m.M
	d1 = Sa
	goto kM
kN:
	vU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < vU {
		goto dO
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = vV
	if vV != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
dO:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fi = Fn1367(m, d1, c+68, -2147483648)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < vW {
		goto dP
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = vX
	if vX != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
dP:
	if fi == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fi
	cG = Fn1367(m, cF, c+68, -2147483647)
	a = m.M
	vY = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < vY {
		goto dQ
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = vZ
	if vZ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dQ:
	v0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < v0 {
		goto dR
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = v1
	if v1 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dR:
	if cG == 0 {
		goto dM
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Sc = m.G9
	Sd = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Sd)+uint32(_consts[171])))
	if Sb != Sc {
		goto kO
	}
	Se = m.Env.PyDict_SetItem(m, b, v2, cG)
	a = m.M
	v3 = Se
kP:
	v4 = 0
	if v4 <= v3 {
		goto kQ
	}
	g = 582
	h = cG
	i = v4
	j = b
	goto b
kO:
	Sf = m.Env.PyObject_SetItem(m, b, v2, cG)
	a = m.M
	v3 = Sf
	goto kP
kQ:
	v5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < v5 {
		goto dS
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = v6
	if v6 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dS:
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[160])))
	v7 = m.Env.PyObject_GetItem(m, b, Sh)
	a = m.M
	if v7 != 0 {
		d2 = v7
		goto dT
	}
	Si = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[160])))
	v8 = Fn1362(m, Sj)
	a = m.M
	if v8 != 0 {
		d2 = v8
		goto dT
	}
	v9 = 0
	O = 583
	P = v9
	Q = v9
	R = b
	goto i
dT:
	wa = 583
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[20])))
	bx = Fn1362(m, Sl)
	a = m.M
	if bx == 0 {
		goto dU
	}
	Sm = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[156])))
	Sn = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(Sn)+72))
	if wc == 0 {
		goto kR
	}
	So = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, bx, wb)
	a = m.M
	d3 = So
kS:
	if d3 != 0 {
		goto kT
	}
	wd = 0
	CB = wd
	CC = bx
	CD = wd
kU:
	l = wa
	n = CB
	o = CC
	p = CD
	q = 0
	k = b
	r = d2
	goto c
dU:
	iQ = 0
	CB = iQ
	CC = iQ
	CD = iQ
	goto kU
kR:
	Sp = m.Env.PyObject_GetAttr(m, bx, wb)
	a = m.M
	d3 = Sp
	goto kS
kT:
	we = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < we {
		goto dV
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = wf
	if wf != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dV:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fj = Fn1367(m, d3, c+68, -2147483648)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < wg {
		goto dW
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = wh
	if wh != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dW:
	if fj == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fj
	cH = Fn1367(m, d2, c+68, -2147483647)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < wi {
		goto dX
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = wj
	if wj != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
dX:
	wk = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < wk {
		goto dY
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = wl
	if wl != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
dY:
	if cH == 0 {
		ao = wa
		goto l
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Sr = m.G9
	Ss = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[172])))
	if Sq != Sr {
		goto kV
	}
	St = m.Env.PyDict_SetItem(m, b, wm, cH)
	a = m.M
	wn = St
kW:
	wo = 0
	if wo <= wn {
		goto kX
	}
	g = 583
	h = cH
	i = wo
	j = b
	goto b
kV:
	Su = m.Env.PyObject_SetItem(m, b, wm, cH)
	a = m.M
	wn = Su
	goto kW
kX:
	wp = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < wp {
		goto dZ
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = wq
	if wq != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dZ:
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[160])))
	Sx = m.Env.PyObject_DelItem(m, b, Sw)
	a = m.M
	if -1 < Sx {
		goto kY
	}
	Sy = m.G1
	wr = 585
	Sz = m.G54
	SA = *(*int32)(unsafe.Add(a, uint32(Sz)))
	SB = m.Env.PyErr_ExceptionMatches(m, SA)
	a = m.M
	if SB == 0 {
		ao = wr
		goto l
	}
	gU = wr
	gV = Sy + 37559
	goto E
kY:
	ij = 0
	fk = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[173])))
	SD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[33])))
	SE = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	SF = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[174])))
	by = Fn1368(m, fk+630256, ij, SC, ij, SD, SE, SF)
	a = m.M
	if by == 0 {
		O = 587
		P = 0
		Q = ij
		R = b
		goto i
	}
	SG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	SH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	SI = m.G9
	SJ = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[175])))
	if SH != SI {
		goto kZ
	}
	SK = m.Env.PyDict_SetItem(m, b, ws, by)
	a = m.M
	wt = SK
k0:
	wu = 0
	if wu <= wt {
		goto k1
	}
	g = 587
	h = by
	i = wu
	j = b
	goto b
kZ:
	SL = m.Env.PyObject_SetItem(m, b, ws, by)
	a = m.M
	wt = SL
	goto k0
k1:
	wv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wv {
		goto d0
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ww
	if ww != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
d0:
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[175])))
	wx = m.Env.PyObject_GetItem(m, b, SN)
	a = m.M
	if wx != 0 {
		d4 = wx
		goto d1
	}
	SO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[175])))
	wy = Fn1362(m, SP)
	a = m.M
	if wy != 0 {
		d4 = wy
		goto d1
	}
	wz = 0
	O = 601
	P = wz
	Q = wz
	R = b
	goto i
d1:
	wA = 0
	wB = 601
	SQ = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[20])))
	bz = Fn1362(m, SR)
	a = m.M
	if bz == wA {
		goto d2
	}
	SS = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[176])))
	ST = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	wD = *(*int32)(unsafe.Add(a, uint32(ST)+72))
	if wD == 0 {
		goto k2
	}
	SU = m.T0[wD].(func(*base.Module, int32, int32) int32)(m, bz, wC)
	a = m.M
	d5 = SU
k3:
	if d5 != 0 {
		goto k4
	}
	Cz = bz
k5:
	CA = 0
	l = wB
	n = Cz
	o = wA
	p = CA
	q = d4
	k = b
	r = CA
	goto c
d2:
	Cz = 0
	goto k5
k2:
	SV = m.Env.PyObject_GetAttr(m, bz, wC)
	a = m.M
	d5 = SV
	goto k3
k4:
	wE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < wE {
		goto d3
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = wF
	if wF != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
d3:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fl = Fn1367(m, d5, c+68, -2147483648)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < wG {
		goto d4
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = wH
	if wH != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
d4:
	if fl == 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fl
	cI = Fn1367(m, d4, c+68, -2147483647)
	a = m.M
	wI = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < wI {
		goto d5
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = wJ
	if wJ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
d5:
	wK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < wK {
		goto d6
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = wL
	if wL != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
d6:
	if cI == 0 {
		ao = wB
		goto l
	}
	SW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	SX = m.G9
	SY = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[177])))
	if SW != SX {
		goto k6
	}
	SZ = m.Env.PyDict_SetItem(m, b, wM, cI)
	a = m.M
	wN = SZ
k7:
	wO = 0
	if wO <= wN {
		goto k8
	}
	g = 601
	h = cI
	i = wO
	j = b
	goto b
k6:
	S0 = m.Env.PyObject_SetItem(m, b, wM, cI)
	a = m.M
	wN = S0
	goto k7
k8:
	wP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < wP {
		goto d7
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = wQ
	if wQ != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
d7:
	S1 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[175])))
	wR = m.Env.PyObject_GetItem(m, b, S2)
	a = m.M
	if wR != 0 {
		cJ = wR
		goto k9
	}
	S3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[175])))
	wS = Fn1362(m, S4)
	a = m.M
	if wS == 0 {
		goto d8
	}
	cJ = wS
k9:
	wT = 602
	S5 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[20])))
	bA = Fn1362(m, S6)
	a = m.M
	if bA == 0 {
		goto d9
	}
	S7 = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[178])))
	S8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(S8)+72))
	if wV == 0 {
		goto la
	}
	S9 = m.T0[wV].(func(*base.Module, int32, int32) int32)(m, bA, wU)
	a = m.M
	d6 = S9
lb:
	if d6 != 0 {
		goto lc
	}
	wW = 0
	S = wT
	T = cJ
	U = bA
	V = wW
	W = b
	X = wW
	goto j
d8:
	Cy = 0
	O = 602
	P = Cy
	Q = Cy
	R = b
	goto i
d9:
	v = wT
	w = cJ
	x = 0
	y = b
	goto d
la:
	Ta = m.Env.PyObject_GetAttr(m, bA, wU)
	a = m.M
	d6 = Ta
	goto lb
lc:
	wX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < wX {
		goto ea
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = wY
	if wY != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ea:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fm = Fn1367(m, d6, c+68, -2147483648)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < wZ {
		goto eb
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = w0
	if w0 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
eb:
	if fm == 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fm
	cK = Fn1367(m, cJ, c+68, -2147483647)
	a = m.M
	w1 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < w1 {
		goto ec
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = w2
	if w2 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ec:
	w3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < w3 {
		goto ed
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = w4
	if w4 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ed:
	if cK == 0 {
		goto d8
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Tc = m.G9
	Td = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[179])))
	if Tb != Tc {
		goto ld
	}
	Te = m.Env.PyDict_SetItem(m, b, w5, cK)
	a = m.M
	w6 = Te
le:
	w7 = 0
	if w7 <= w6 {
		goto lf
	}
	g = 602
	h = cK
	i = w7
	j = b
	goto b
ld:
	Tf = m.Env.PyObject_SetItem(m, b, w5, cK)
	a = m.M
	w6 = Tf
	goto le
lf:
	w8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < w8 {
		goto ee
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = w9
	if w9 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ee:
	Tg = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[175])))
	xa = m.Env.PyObject_GetItem(m, b, Th)
	a = m.M
	if xa != 0 {
		d7 = xa
		goto ef
	}
	Ti = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[175])))
	xb = Fn1362(m, Tj)
	a = m.M
	if xb != 0 {
		d7 = xb
		goto ef
	}
	xc = 0
	O = 603
	P = xc
	Q = xc
	R = b
	goto i
ef:
	xd = 603
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[20])))
	bB = Fn1362(m, Tl)
	a = m.M
	if bB == 0 {
		goto eg
	}
	Tm = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[180])))
	Tn = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(Tn)+72))
	if xf == 0 {
		goto lg
	}
	To = m.T0[xf].(func(*base.Module, int32, int32) int32)(m, bB, xe)
	a = m.M
	d8 = To
lh:
	if d8 != 0 {
		goto li
	}
	xg = 0
	Cv = xg
	Cw = bB
	Cx = xg
lj:
	l = xd
	n = Cv
	o = Cw
	p = Cx
	q = 0
	k = b
	r = d7
	goto c
eg:
	iP = 0
	Cv = iP
	Cw = iP
	Cx = iP
	goto lj
lg:
	Tp = m.Env.PyObject_GetAttr(m, bB, xe)
	a = m.M
	d8 = Tp
	goto lh
li:
	xh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < xh {
		goto eh
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = xi
	if xi != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
eh:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fn = Fn1367(m, d8, c+68, -2147483648)
	a = m.M
	xj = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < xj {
		goto ei
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = xk
	if xk != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ei:
	if fn == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fn
	cL = Fn1367(m, d7, c+68, -2147483647)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < xl {
		goto ej
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = xm
	if xm != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ej:
	xn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < xn {
		goto ek
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = xo
	if xo != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ek:
	if cL == 0 {
		ao = xd
		goto l
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Tr = m.G9
	Ts = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[76])))
	if Tq != Tr {
		goto lk
	}
	Tt = m.Env.PyDict_SetItem(m, b, xp, cL)
	a = m.M
	xq = Tt
ll:
	xr = 0
	if xr <= xq {
		goto lm
	}
	g = 603
	h = cL
	i = xr
	j = b
	goto b
lk:
	Tu = m.Env.PyObject_SetItem(m, b, xp, cL)
	a = m.M
	xq = Tu
	goto ll
lm:
	xs = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < xs {
		goto el
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = xt
	if xt != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
el:
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[175])))
	xu = m.Env.PyObject_GetItem(m, b, Tw)
	a = m.M
	if xu != 0 {
		d9 = xu
		goto em
	}
	Tx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[175])))
	xv = Fn1362(m, Ty)
	a = m.M
	if xv != 0 {
		d9 = xv
		goto em
	}
	xw = 0
	O = 604
	P = xw
	Q = xw
	R = b
	goto i
em:
	xx = 0
	xy = 604
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[20])))
	bC = Fn1362(m, TA)
	a = m.M
	if bC == xx {
		goto en
	}
	TB = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[181])))
	TC = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(TC)+72))
	if xA == 0 {
		goto ln
	}
	TD = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, bC, xz)
	a = m.M
	ea = TD
lo:
	if ea != 0 {
		goto lp
	}
	Ct = bC
lq:
	Cu = 0
	l = xy
	n = Ct
	o = xx
	p = Cu
	q = d9
	k = b
	r = Cu
	goto c
en:
	Ct = 0
	goto lq
ln:
	TE = m.Env.PyObject_GetAttr(m, bC, xz)
	a = m.M
	ea = TE
	goto lo
lp:
	xB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < xB {
		goto eo
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = xC
	if xC != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
eo:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fo = Fn1367(m, ea, c+68, -2147483648)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xD {
		goto ep
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xE
	if xE != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ep:
	if fo == 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fo
	cM = Fn1367(m, d9, c+68, -2147483647)
	a = m.M
	xF = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < xF {
		goto eq
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = xG
	if xG != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
eq:
	xH = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < xH {
		goto er
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = xI
	if xI != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
er:
	if cM == 0 {
		ao = xy
		goto l
	}
	TF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	TG = m.G9
	TH = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[182])))
	if TF != TG {
		goto lr
	}
	TI = m.Env.PyDict_SetItem(m, b, xJ, cM)
	a = m.M
	xK = TI
ls:
	xL = 0
	if xL <= xK {
		goto lt
	}
	g = 604
	h = cM
	i = xL
	j = b
	goto b
lr:
	TJ = m.Env.PyObject_SetItem(m, b, xJ, cM)
	a = m.M
	xK = TJ
	goto ls
lt:
	xM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < xM {
		goto es
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = xN
	if xN != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
es:
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[175])))
	xO = m.Env.PyObject_GetItem(m, b, TL)
	a = m.M
	if xO != 0 {
		cN = xO
		goto et
	}
	TM = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[175])))
	xP = Fn1362(m, TN)
	a = m.M
	if xP != 0 {
		cN = xP
		goto et
	}
	xQ = 0
	O = 605
	P = xQ
	Q = xQ
	R = b
	goto i
et:
	xR = 605
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[20])))
	bD = Fn1362(m, TP)
	a = m.M
	if bD == 0 {
		goto eu
	}
	TQ = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[183])))
	TR = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	xT = *(*int32)(unsafe.Add(a, uint32(TR)+72))
	if xT == 0 {
		goto lu
	}
	TS = m.T0[xT].(func(*base.Module, int32, int32) int32)(m, bD, xS)
	a = m.M
	eb = TS
lv:
	if eb != 0 {
		goto lw
	}
	xU = 0
	S = xR
	T = cN
	U = bD
	V = xU
	W = b
	X = xU
	goto j
eu:
	v = xR
	w = cN
	x = 0
	y = b
	goto d
lu:
	TT = m.Env.PyObject_GetAttr(m, bD, xS)
	a = m.M
	eb = TT
	goto lv
lw:
	xV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < xV {
		goto ev
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = xW
	if xW != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ev:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fp = Fn1367(m, eb, c+68, -2147483648)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < xX {
		goto ew
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = xY
	if xY != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ew:
	if fp == 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fp
	cO = Fn1367(m, cN, c+68, -2147483647)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < xZ {
		goto ex
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = x0
	if x0 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ex:
	x1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < x1 {
		goto ey
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = x2
	if x2 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ey:
	if cO == 0 {
		A = 605
		B = 0
		C = b
		goto f
	}
	TU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	TV = m.G9
	TW = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[184])))
	if TU != TV {
		goto lx
	}
	TX = m.Env.PyDict_SetItem(m, b, x3, cO)
	a = m.M
	x4 = TX
ly:
	x5 = 0
	if x5 <= x4 {
		goto lz
	}
	g = 605
	h = cO
	i = x5
	j = b
	goto b
lx:
	TY = m.Env.PyObject_SetItem(m, b, x3, cO)
	a = m.M
	x4 = TY
	goto ly
lz:
	x6 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < x6 {
		goto ez
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = x7
	if x7 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ez:
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[175])))
	x8 = m.Env.PyObject_GetItem(m, b, T1)
	a = m.M
	if x8 != 0 {
		ec = x8
		goto eA
	}
	T2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[175])))
	x9 = Fn1362(m, T3)
	a = m.M
	if x9 != 0 {
		ec = x9
		goto eA
	}
	A = 606
	B = 0
	C = b
	goto f
eA:
	ya = 606
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[20])))
	bE = Fn1362(m, T5)
	a = m.M
	if bE == 0 {
		goto eB
	}
	T6 = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[185])))
	T7 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(T7)+72))
	if yc == 0 {
		goto lA
	}
	T8 = m.T0[yc].(func(*base.Module, int32, int32) int32)(m, bE, yb)
	a = m.M
	ed = T8
lB:
	if ed != 0 {
		goto lC
	}
	yd = 0
	Cq = yd
	Cr = bE
	Cs = yd
lD:
	l = ya
	n = Cq
	o = Cr
	p = Cs
	q = 0
	k = b
	r = ec
	goto c
eB:
	iO = 0
	Cq = iO
	Cr = iO
	Cs = iO
	goto lD
lA:
	T9 = m.Env.PyObject_GetAttr(m, bE, yb)
	a = m.M
	ed = T9
	goto lB
lC:
	ye = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ye {
		goto eC
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = yf
	if yf != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
eC:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fq = Fn1367(m, ed, c+68, -2147483648)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < yg {
		goto eD
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = yh
	if yh != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
eD:
	if fq == 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fq
	cP = Fn1367(m, ec, c+68, -2147483647)
	a = m.M
	yi = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < yi {
		goto eE
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = yj
	if yj != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
eE:
	yk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < yk {
		goto eF
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = yl
	if yl != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
eF:
	if cP == 0 {
		fU = ya
		goto q
	}
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ub = m.G9
	Uc = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[186])))
	if Ua != Ub {
		goto lE
	}
	Ud = m.Env.PyDict_SetItem(m, b, ym, cP)
	a = m.M
	yn = Ud
lF:
	yo = 0
	if yo <= yn {
		goto lG
	}
	g = 606
	h = cP
	i = yo
	j = b
	goto b
q:
	A = fU
	B = 0
	C = b
	goto f
lE:
	Ue = m.Env.PyObject_SetItem(m, b, ym, cP)
	a = m.M
	yn = Ue
	goto lF
lG:
	yp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < yp {
		goto eG
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = yq
	if yq != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
eG:
	Uf = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[175])))
	Uh = m.Env.PyObject_DelItem(m, b, Ug)
	a = m.M
	if -1 < Uh {
		goto lH
	}
	Ui = m.G1
	yr = 608
	Uj = m.G54
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)))
	Ul = m.Env.PyErr_ExceptionMatches(m, Uk)
	a = m.M
	if Ul == 0 {
		fU = yr
		goto q
	}
	gU = yr
	gV = Ui + 62394
	goto E
lH:
	ik = 0
	fr = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[187])))
	Un = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[33])))
	Uo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	Up = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[188])))
	bF = Fn1368(m, fr+630272, ik, Um, ik, Un, Uo, Up)
	a = m.M
	if bF == 0 {
		A = 610
		B = ik
		C = b
		goto f
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Us = m.G9
	Ut = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[189])))
	if Ur != Us {
		goto lI
	}
	Uu = m.Env.PyDict_SetItem(m, b, ys, bF)
	a = m.M
	yt = Uu
lJ:
	yu = 0
	if yu <= yt {
		goto lK
	}
	g = 610
	h = bF
	i = yu
	j = b
	goto b
lI:
	Uv = m.Env.PyObject_SetItem(m, b, ys, bF)
	a = m.M
	yt = Uv
	goto lJ
lK:
	yv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < yv {
		goto eH
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yw
	if yw != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
eH:
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[189])))
	yx = m.Env.PyObject_GetItem(m, b, Ux)
	a = m.M
	if yx != 0 {
		ee = yx
		goto eI
	}
	Uy = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[189])))
	yy = Fn1362(m, Uz)
	a = m.M
	if yy != 0 {
		ee = yy
		goto eI
	}
	A = 616
	B = 0
	C = b
	goto f
eI:
	yz = 0
	yA = 616
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[20])))
	bG = Fn1362(m, UB)
	a = m.M
	if bG == yz {
		goto eJ
	}
	UC = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[190])))
	UD = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	yC = *(*int32)(unsafe.Add(a, uint32(UD)+72))
	if yC == 0 {
		goto lL
	}
	UE = m.T0[yC].(func(*base.Module, int32, int32) int32)(m, bG, yB)
	a = m.M
	ef = UE
lM:
	if ef != 0 {
		goto lN
	}
	Co = bG
lO:
	Cp = 0
	l = yA
	n = Co
	o = yz
	p = Cp
	q = ee
	k = b
	r = Cp
	goto c
eJ:
	Co = 0
	goto lO
lL:
	UF = m.Env.PyObject_GetAttr(m, bG, yB)
	a = m.M
	ef = UF
	goto lM
lN:
	yD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yD {
		goto eK
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yE
	if yE != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eK:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fs = Fn1367(m, ef, c+68, -2147483648)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < yF {
		goto eL
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = yG
	if yG != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
eL:
	if fs == 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fs
	cQ = Fn1367(m, ee, c+68, -2147483647)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < yH {
		goto eM
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = yI
	if yI != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
eM:
	yJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < yJ {
		goto eN
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = yK
	if yK != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
eN:
	if cQ == 0 {
		fU = yA
		goto q
	}
	UG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	UH = m.G9
	UI = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[191])))
	if UG != UH {
		goto lP
	}
	UJ = m.Env.PyDict_SetItem(m, b, yL, cQ)
	a = m.M
	yM = UJ
lQ:
	yN = 0
	if yN <= yM {
		goto lR
	}
	g = 616
	h = cQ
	i = yN
	j = b
	goto b
lP:
	UK = m.Env.PyObject_SetItem(m, b, yL, cQ)
	a = m.M
	yM = UK
	goto lQ
lR:
	yO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yO {
		goto eO
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yP
	if yP != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
eO:
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[189])))
	yQ = m.Env.PyObject_GetItem(m, b, UM)
	a = m.M
	if yQ != 0 {
		cR = yQ
		goto lS
	}
	UN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[189])))
	yR = Fn1362(m, UO)
	a = m.M
	if yR == 0 {
		goto eP
	}
	cR = yR
lS:
	yS = 617
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[20])))
	bH = Fn1362(m, UQ)
	a = m.M
	if bH == 0 {
		goto eQ
	}
	UR = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[192])))
	US = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(US)+72))
	if yU == 0 {
		goto lT
	}
	UT = m.T0[yU].(func(*base.Module, int32, int32) int32)(m, bH, yT)
	a = m.M
	eg = UT
lU:
	if eg != 0 {
		goto lV
	}
	yV = 0
	S = yS
	T = cR
	U = bH
	V = yV
	W = b
	X = yV
	goto j
eP:
	A = 617
	B = 0
	C = b
	goto f
eQ:
	v = yS
	w = cR
	x = 0
	y = b
	goto d
lT:
	UU = m.Env.PyObject_GetAttr(m, bH, yT)
	a = m.M
	eg = UU
	goto lU
lV:
	yW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yW {
		goto eR
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yX
	if yX != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eR:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	ft = Fn1367(m, eg, c+68, -2147483648)
	a = m.M
	yY = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < yY {
		goto eS
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = yZ
	if yZ != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
eS:
	if ft == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ft
	cS = Fn1367(m, cR, c+68, -2147483647)
	a = m.M
	y0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < y0 {
		goto eT
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = y1
	if y1 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
eT:
	y2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < y2 {
		goto eU
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = y3
	if y3 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eU:
	if cS == 0 {
		goto eP
	}
	UV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	UW = m.G9
	UX = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[193])))
	if UV != UW {
		goto lW
	}
	UY = m.Env.PyDict_SetItem(m, b, y4, cS)
	a = m.M
	y5 = UY
lX:
	y6 = 0
	if y6 <= y5 {
		goto lY
	}
	g = 617
	h = cS
	i = y6
	j = b
	goto b
lW:
	UZ = m.Env.PyObject_SetItem(m, b, y4, cS)
	a = m.M
	y5 = UZ
	goto lX
lY:
	y7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < y7 {
		goto eV
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = y8
	if y8 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
eV:
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[189])))
	y9 = m.Env.PyObject_GetItem(m, b, U1)
	a = m.M
	if y9 != 0 {
		eh = y9
		goto eW
	}
	U2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[189])))
	za = Fn1362(m, U3)
	a = m.M
	if za != 0 {
		eh = za
		goto eW
	}
	A = 618
	B = 0
	C = b
	goto f
eW:
	zb = 618
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[20])))
	bI = Fn1362(m, U5)
	a = m.M
	if bI == 0 {
		goto eX
	}
	U6 = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[194])))
	U7 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	zd = *(*int32)(unsafe.Add(a, uint32(U7)+72))
	if zd == 0 {
		goto lZ
	}
	U8 = m.T0[zd].(func(*base.Module, int32, int32) int32)(m, bI, zc)
	a = m.M
	ei = U8
l0:
	if ei != 0 {
		goto l1
	}
	ze = 0
	Cl = ze
	Cm = bI
	Cn = ze
l2:
	l = zb
	n = Cl
	o = Cm
	p = Cn
	q = 0
	k = b
	r = eh
	goto c
eX:
	iN = 0
	Cl = iN
	Cm = iN
	Cn = iN
	goto l2
lZ:
	U9 = m.Env.PyObject_GetAttr(m, bI, zc)
	a = m.M
	ei = U9
	goto l0
l1:
	zf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zf {
		goto eY
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zg
	if zg != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eY:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fu = Fn1367(m, ei, c+68, -2147483648)
	a = m.M
	zh = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < zh {
		goto eZ
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = zi
	if zi != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
eZ:
	if fu == 0 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fu
	cT = Fn1367(m, eh, c+68, -2147483647)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < zj {
		goto e0
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = zk
	if zk != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
e0:
	zl = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < zl {
		goto e1
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = zm
	if zm != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
e1:
	if cT == 0 {
		fU = zb
		goto q
	}
	Va = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Vb = m.G9
	Vc = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[195])))
	if Va != Vb {
		goto l3
	}
	Vd = m.Env.PyDict_SetItem(m, b, zn, cT)
	a = m.M
	zo = Vd
l4:
	zp = 0
	if zp <= zo {
		goto l5
	}
	g = 618
	h = cT
	i = zp
	j = b
	goto b
l3:
	Ve = m.Env.PyObject_SetItem(m, b, zn, cT)
	a = m.M
	zo = Ve
	goto l4
l5:
	zq = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < zq {
		goto e2
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = zr
	if zr != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
e2:
	Vf = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[189])))
	Vh = m.Env.PyObject_DelItem(m, b, Vg)
	a = m.M
	if -1 < Vh {
		goto l6
	}
	Vi = m.G1
	zs = 620
	Vj = m.G54
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)))
	Vl = m.Env.PyErr_ExceptionMatches(m, Vk)
	a = m.M
	if Vl == 0 {
		fU = zs
		goto q
	}
	gU = zs
	gV = Vi + 37839
	goto E
l6:
	zt = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[4])))
	Vn = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[91])))
	Vo = m.G8
	cU = Fn1366(m, Vo, Vn, Vm, b)
	a = m.M
	if cU == 0 {
		A = 365
		B = 0
		C = b
		goto f
	}
	Vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	zu = 0
	zv = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[1])))
	Vr = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[91])))
	Vs = m.Env.PyDict_SetItem(m, Vq, Vr, cU)
	a = m.M
	if !(zu <= Vs) {
		g = 365
		h = cU
		i = zu
		j = b
		goto b
	}
	zw = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < zw {
		goto e3
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = zx
	if zx != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
e3:
	zy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < zy {
		goto e4
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = zz
	if zz != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e4:
	il = 0
	fv = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[196])))
	Vu = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[33])))
	Vv = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	Vw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[197])))
	cV = Fn1368(m, fv+630288, il, Vt, il, Vu, Vv, Vw)
	a = m.M
	if cV == 0 {
		e = 1
		f = 623
		goto a
	}
	Vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	zA = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[1])))
	Vz = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[196])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, cV)
	a = m.M
	if !(0 <= VA) {
		A = 623
		B = il
		C = cV
		goto f
	}
	zB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < zB {
		goto e5
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = zC
	if zC != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
e5:
	im = 0
	fw = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[198])))
	VC = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[33])))
	VD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	VE = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[199])))
	cW = Fn1368(m, fw+630304, im, VB, im, VC, VD, VE)
	a = m.M
	if cW == 0 {
		e = 1
		f = 644
		goto a
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	zD = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[1])))
	VH = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[198])))
	VI = m.Env.PyDict_SetItem(m, VG, VH, cW)
	a = m.M
	if !(0 <= VI) {
		A = 644
		B = im
		C = cW
		goto f
	}
	zE = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < zE {
		goto e6
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = zF
	if zF != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
e6:
	in = 0
	fx = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[200])))
	VK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[33])))
	VL = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	VM = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[201])))
	cX = Fn1368(m, fx+630320, in, VJ, in, VK, VL, VM)
	a = m.M
	if cX == 0 {
		e = 1
		f = 666
		goto a
	}
	VN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	zG = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[1])))
	VP = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[200])))
	VQ = m.Env.PyDict_SetItem(m, VO, VP, cX)
	a = m.M
	if !(0 <= VQ) {
		A = 666
		B = in
		C = cX
		goto f
	}
	zH = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < zH {
		goto e7
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = zI
	if zI != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
e7:
	VR = m.G9
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = VR
	aa = m.Env.PyTuple_FromArray(m, c+64, int32(1))
	a = m.M
	if aa == 0 {
		e = 1
		f = 687
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zJ {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = zJ + 1
l7:
	E = Fn1363(m, aa)
	a = m.M
	if E == 0 {
		g = 687
		h = aa
		i = 0
		j = aa
		goto b
	}
	zK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zK {
		goto e8
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zL
	if zL != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
e8:
	N = Fn1364(m, E)
	a = m.M
	if N == 0 {
		gM = 0
		l = 687
		n = gM
		o = gM
		p = gM
		q = gM
		k = aa
		r = E
		goto c
	}
	fy = 687
	io = 0
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[202])))
	VS = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[33])))
	z = Fn1365(m, N, E, zN, zN, VS, io)
	a = m.M
	if z == io {
		Du = fy
		Dv = N
		Dw = io
		Dx = aa
		Dy = E
		goto X
	}
	if E == aa {
		goto l8
	}
	zO = 0
	VT = m.G1
	VU = m.Env.PyDict_SetItemString(m, z, VT+83216, aa)
	a = m.M
	if VU < zO {
		bT = fy
		bU = N
		bV = zO
		bW = z
		bX = aa
		bY = E
		goto p
	}
l8:
	zP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zP {
		goto e9
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zQ
	if zQ != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
e9:
	ip = 0
	ad = m.Env.PyList_New(m, ip)
	a = m.M
	if ad == 0 {
		bT = fy
		bU = N
		bV = ip
		bW = z
		bX = 0
		bY = E
		goto p
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		Ck = ip
		goto fa
	}
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[203])))
	VX = m.G5
	VY = m.Env.PyDict_SetItem(m, at, VW, VX)
	a = m.M
	if VY < 0 {
		goto s
	}
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[48])))
	V1 = m.G5
	V2 = m.Env.PyDict_SetItem(m, at, V0, V1)
	a = m.M
	if V2 < 0 {
		goto s
	}
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[50])))
	V5 = m.G30
	V6 = m.Env.PyDict_SetItem(m, at, V4, V5)
	a = m.M
	if V6 < 0 {
		goto s
	}
	fz = m.G1
	iq = 0
	V7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[204])))
	V8 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[33])))
	V9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	Wa = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[205])))
	au = Fn1368(m, fz+630336, iq, V7, iq, V8, V9, Wa)
	a = m.M
	if au == iq {
		goto s
	}
	Wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	Wc = m.Env.PyList_Append(m, ad, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+68)) = at
	fA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fA + 1
	if fA == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fA
	if fA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	Wd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	We = m.G9
	Wf = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[53])))
	if Wd != We {
		goto l9
	}
	Wg = m.Env.PyDict_SetItem(m, z, zR, au)
	a = m.M
	zS = Wg
ma:
	zT = 0
	if zT <= zS {
		goto mb
	}
	G = 688
	F = N
	H = zT
	I = au
	J = z
	K = ad
	L = E
	goto h
fa:
	G = 688
	F = N
	H = Ck
	I = 0
	J = z
	K = ad
	L = E
	goto h
s:
	Ck = at
	goto fa
l9:
	Wh = m.Env.PyObject_SetItem(m, z, zR, au)
	a = m.M
	zS = Wh
	goto ma
mb:
	zU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zU {
		goto fb
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zV
	if zV != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fb:
	ir = 0
	fB = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[206])))
	Wj = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[33])))
	Wk = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	Wl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[207])))
	bJ = Fn1368(m, fB+630352, ir, Wi, ir, Wj, Wk, Wl)
	a = m.M
	if bJ == 0 {
		G = 698
		F = N
		H = ir
		I = 0
		J = z
		K = ad
		L = E
		goto h
	}
	Wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Wn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Wo = m.G9
	Wp = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[208])))
	if Wn != Wo {
		goto mc
	}
	Wq = m.Env.PyDict_SetItem(m, z, zW, bJ)
	a = m.M
	zX = Wq
md:
	zY = 0
	if zY <= zX {
		goto me
	}
	G = 698
	F = N
	H = zY
	I = bJ
	J = z
	K = ad
	L = E
	goto h
mc:
	Wr = m.Env.PyObject_SetItem(m, z, zW, bJ)
	a = m.M
	zX = Wr
	goto md
me:
	zZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < zZ {
		goto fc
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = z0
	if z0 != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fc:
	is = 0
	fC = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[209])))
	Wt = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[33])))
	Wu = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	Wv = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[210])))
	bK = Fn1368(m, fC+630368, is, Ws, is, Wt, Wu, Wv)
	a = m.M
	if bK == 0 {
		G = 709
		F = N
		H = is
		I = 0
		J = z
		K = ad
		L = E
		goto h
	}
	Ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	Wx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Wy = m.G9
	Wz = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[211])))
	if Wx != Wy {
		goto mf
	}
	WA = m.Env.PyDict_SetItem(m, z, z1, bK)
	a = m.M
	z2 = WA
mg:
	z3 = 0
	if z3 <= z2 {
		goto mh
	}
	G = 709
	F = N
	H = z3
	I = bK
	J = z
	K = ad
	L = E
	goto h
mf:
	WB = m.Env.PyObject_SetItem(m, z, z1, bK)
	a = m.M
	z2 = WB
	goto mg
mh:
	z4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < z4 {
		goto fd
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = z5
	if z5 != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fd:
	it = 0
	fD = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[212])))
	WD = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[33])))
	WE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	WF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[213])))
	bL = Fn1368(m, fD+630384, it, WC, it, WD, WE, WF)
	a = m.M
	if bL == 0 {
		G = 719
		F = N
		H = it
		I = 0
		J = z
		K = ad
		L = E
		goto h
	}
	WG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	WH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	WI = m.G9
	WJ = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[214])))
	if WH != WI {
		goto mi
	}
	WK = m.Env.PyDict_SetItem(m, z, z6, bL)
	a = m.M
	z7 = WK
mj:
	z8 = 0
	if z8 <= z7 {
		goto mk
	}
	G = 719
	F = N
	H = z8
	I = bL
	J = z
	K = ad
	L = E
	goto h
mi:
	WL = m.Env.PyObject_SetItem(m, z, z6, bL)
	a = m.M
	z7 = WL
	goto mj
mk:
	z9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < z9 {
		goto fe
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Aa
	if Aa != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
fe:
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[202])))
	bM = Fn1366(m, N, WN, E, z)
	a = m.M
	if bM == 0 {
		bT = fy
		bU = N
		bV = 0
		bW = z
		bX = ad
		bY = E
		goto p
	}
	WO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Fn1372(m, ad, bM)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Ab {
		goto ff
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Ac
	if Ac != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ff:
	Ad = 0
	Ae = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[1])))
	WQ = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[202])))
	WR = m.Env.PyDict_SetItem(m, WP, WQ, bM)
	a = m.M
	if !(Ad <= WR) {
		G = fy
		F = N
		H = Ad
		I = bM
		J = z
		K = 0
		L = E
		goto h
	}
	Af = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Af {
		goto fg
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Ag
	if Ag != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fg:
	Ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Ah {
		goto fh
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Ai
	if Ai != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
fh:
	Aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Aj {
		goto fi
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Ak
	if Ak != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
fi:
	Al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Al {
		goto fj
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Am
	if Am != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
fj:
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		e = 1
		f = 725
		goto a
	}
	An = 0
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[48])))
	WU = m.G5
	WV = m.Env.PyDict_SetItem(m, bN, WT, WU)
	a = m.M
	if WV < An {
		Ci = An
		goto fk
	}
	gN = 0
	fE = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[215])))
	WX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[33])))
	WY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[1])))
	WZ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[216])))
	bO = Fn1368(m, fE+630400, gN, WW, gN, WX, WY, WZ)
	a = m.M
	if bO == gN {
		Ci = gN
		goto fk
	}
	W0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = bN
	fF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fF + 1
	if fF == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fF
	if fF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
H:
	Ao = 0
	Ap = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[1])))
	W2 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[215])))
	W3 = m.Env.PyDict_SetItem(m, W1, W2, bO)
	a = m.M
	if Ao <= W3 {
		goto ml
	}
	g = 725
	h = bO
	i = Ao
	j = 0
	goto b
fk:
	Cj = 0
	f6 = 725
	f7 = Cj
	f8 = Ci
	f9 = Cj
	ga = bN
	goto W
ml:
	Aq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Aq {
		goto fl
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Ar
	if Ar != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
fl:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		e = 1
		f = 733
		goto a
	}
	As = 0
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[48])))
	W6 = m.G5
	W7 = m.Env.PyDict_SetItem(m, aB, W5, W6)
	a = m.M
	if W7 < As {
		iM = As
		goto I
	}
	At = 0
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[217])))
	Xa = m.G30
	Xb = m.Env.PyDict_SetItem(m, aB, W9, Xa)
	a = m.M
	if Xb < At {
		iM = At
		goto I
	}
	gO = 0
	fG = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[27])))
	Xd = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[33])))
	Xe = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	Xf = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[218])))
	bP = Fn1368(m, fG+630416, gO, Xc, gO, Xd, Xe, Xf)
	a = m.M
	if bP == gO {
		iM = gO
		goto I
	}
	Xg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = aB
	fH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fH {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fH + 1
	if fH == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	Au = 0
	Av = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[1])))
	Xi = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[27])))
	Xj = m.Env.PyDict_SetItem(m, Xh, Xi, bP)
	a = m.M
	if Au <= Xj {
		goto mm
	}
	ai = 733
	aj = Au
	ak = bP
m:
	Ch = 0
	f6 = ai
	f7 = Ch
	f8 = aj
	f9 = Ch
	ga = ak
	goto W
I:
	g = 733
	h = aB
	i = iM
	j = 0
	goto b
mm:
	Aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Aw {
		goto fm
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Ax
	if Ax != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
fm:
	iu = 0
	fI = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[219])))
	Xl = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[33])))
	Xm = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	Xn = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[220])))
	cY = Fn1368(m, fI+630432, iu, Xk, iu, Xl, Xm, Xn)
	a = m.M
	if cY == 0 {
		e = 1
		f = 889
		goto a
	}
	Xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	Ay = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[1])))
	Xq = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[219])))
	Xr = m.Env.PyDict_SetItem(m, Xp, Xq, cY)
	a = m.M
	if !(0 <= Xr) {
		ai = 889
		aj = iu
		ak = cY
		goto m
	}
	Az = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Az {
		goto fn
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = AA
	if AA != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
fn:
	iv = 0
	fJ = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[221])))
	Xt = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[33])))
	Xu = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Xv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[222])))
	cZ = Fn1368(m, fJ+630448, iv, Xs, iv, Xt, Xu, Xv)
	a = m.M
	if cZ == 0 {
		e = 1
		f = 919
		goto a
	}
	Xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	AB = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	Xy = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[221])))
	Xz = m.Env.PyDict_SetItem(m, Xx, Xy, cZ)
	a = m.M
	if !(0 <= Xz) {
		ai = 919
		aj = iv
		ak = cZ
		goto m
	}
	AC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < AC {
		goto fo
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = AD
	if AD != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
fo:
	iw = 0
	fK = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[28])))
	XB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[33])))
	XC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	XD = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[223])))
	c0 = Fn1368(m, fK+630464, iw, XA, iw, XB, XC, XD)
	a = m.M
	if c0 == 0 {
		e = 1
		f = 931
		goto a
	}
	XE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	AE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	XG = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[28])))
	XH = m.Env.PyDict_SetItem(m, XF, XG, c0)
	a = m.M
	if !(0 <= XH) {
		ai = 931
		aj = iw
		ak = c0
		goto m
	}
	AF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < AF {
		goto fp
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = AG
	if AG != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
fp:
	gP = 0
	fL = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[224])))
	XJ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[33])))
	XK = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	XL = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[225])))
	an = Fn1368(m, fL+630480, gP, XI, gP, XJ, XK, XL)
	a = m.M
	if an == 0 {
		e = 1
		f = 943
		goto a
	}
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[59])))
	AH = 0
	AI = m.Env.PyObject_CallObject(m, XO, AH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = AI
	if AI == AH {
		Cg = gP
		goto fq
	}
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[26])))
	bQ = Fn1362(m, XQ)
	a = m.M
	if bQ != 0 {
		goto mn
	}
	ai = 944
	aj = gP
	ak = an
	goto m
fq:
	ai = 943
	aj = Cg
	ak = an
	goto m
mn:
	XR = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[34])))
	XS = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	AK = *(*int32)(unsafe.Add(a, uint32(XS)+72))
	if AK == 0 {
		goto mo
	}
	XT = m.T0[AK].(func(*base.Module, int32, int32) int32)(m, bQ, AJ)
	a = m.M
	ix = XT
mp:
	if ix != 0 {
		goto mq
	}
	iy = 0
	bT = 944
	bU = bQ
	bV = iy
	bW = iy
	bX = iy
	bY = an
	goto p
mo:
	XU = m.Env.PyObject_GetAttr(m, bQ, AJ)
	a = m.M
	ix = XU
	goto mp
mq:
	AL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < AL {
		goto fr
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = AM
	if AM != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fr:
	XV = *(*int32)(unsafe.Add(a, uint32(an)+56))
	*(*int32)(unsafe.Add(a, uint32(XV)+8)) = ix
	XW = m.G2
	*(*int32)(unsafe.Add(a, uint32(an)+72)) = XW + 656
	AN = 0
	AO = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[1])))
	XY = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[224])))
	XZ = m.Env.PyDict_SetItem(m, XX, XY, an)
	a = m.M
	if XZ < AN {
		Cg = AN
		goto fq
	}
	AP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < AP {
		goto fs
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = AQ
	if AQ != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
fs:
	iz = 0
	fM = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[30])))
	X1 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[33])))
	X2 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	X3 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[226])))
	c1 = Fn1368(m, fM+630496, iz, X0, iz, X1, X2, X3)
	a = m.M
	if c1 == 0 {
		e = 1
		f = 1122
		goto a
	}
	X4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	AR = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[1])))
	X6 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[30])))
	X7 = m.Env.PyDict_SetItem(m, X5, X6, c1)
	a = m.M
	if !(0 <= X7) {
		ai = 1122
		aj = iz
		ak = c1
		goto m
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < AS {
		goto ft
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = AT
	if AT != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ft:
	iA = 0
	fN = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[29])))
	X9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[33])))
	Ya = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	Yb = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[227])))
	c2 = Fn1368(m, fN+630512, iA, X8, iA, X9, Ya, Yb)
	a = m.M
	if c2 == 0 {
		e = 1
		f = 1150
		goto a
	}
	Yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	AU = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[1])))
	Ye = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[29])))
	Yf = m.Env.PyDict_SetItem(m, Yd, Ye, c2)
	a = m.M
	if !(0 <= Yf) {
		ai = 1150
		aj = iA
		ak = c2
		goto m
	}
	AV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < AV {
		goto fu
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = AW
	if AW != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fu:
	iB = 0
	fO = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[228])))
	Yh = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[33])))
	Yi = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	Yj = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[229])))
	c3 = Fn1368(m, fO+630528, iB, Yg, iB, Yh, Yi, Yj)
	a = m.M
	if c3 == 0 {
		e = 1
		f = 1161
		goto a
	}
	Yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	AX = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[1])))
	Ym = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[228])))
	Yn = m.Env.PyDict_SetItem(m, Yl, Ym, c3)
	a = m.M
	if !(0 <= Yn) {
		ai = 1161
		aj = iB
		ak = c3
		goto m
	}
	AY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < AY {
		goto fv
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = AZ
	if AZ != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
fv:
	gQ = 0
	fP = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[230])))
	Yp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	Yq = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	Yr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[231])))
	c4 = Fn1368(m, fP+630544, gQ, Yo, gQ, Yp, Yq, Yr)
	a = m.M
	if c4 == 0 {
		e = 1
		f = 1171
		goto a
	}
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	A0 = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[1])))
	Yu = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[230])))
	Yv = m.Env.PyDict_SetItem(m, Yt, Yu, c4)
	a = m.M
	if !(0 <= Yv) {
		ai = 1171
		aj = gQ
		ak = c4
		goto m
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < A1 {
		goto fw
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = A2
	if A2 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fw:
	Yw = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[232])))
	Yx = m.G8
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+4))
	A4 = *(*int32)(unsafe.Add(a, uint32(Yy)+72))
	if A4 == 0 {
		goto mr
	}
	Yz = m.G8
	YA = m.T0[A4].(func(*base.Module, int32, int32) int32)(m, Yz, A3)
	a = m.M
	aC = YA
ms:
	if aC != 0 {
		goto mt
	}
	e = 1
	f = 1185
	goto a
mr:
	YB = m.G8
	YC = m.Env.PyObject_GetAttr(m, YB, A3)
	a = m.M
	aC = YC
	goto ms
mt:
	A5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	YD = m.G9
	YE = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[233])))
	if A5 == YD {
		goto mu
	}
	YF = m.G28
	if A5 != YF {
		goto mv
	}
mu:
	YG = Fn1374(m, aC, A6)
	a = m.M
	aD = YG
mw:
	if aD == 0 {
		Ce = gQ
		Cf = aC
		goto fx
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < A7 {
		goto fy
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = A8
	if A8 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
fy:
	YI = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[234])))
	YJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(YJ)+72))
	if Ba == 0 {
		goto mx
	}
	YK = m.T0[Ba].(func(*base.Module, int32, int32) int32)(m, aD, A9)
	a = m.M
	c5 = YK
my:
	if c5 != 0 {
		goto mz
	}
	Bb = 0
	iC = 1185
	iD = Bb
	iE = aD
	iF = Bb
fz:
	Bu = 0
	g1 = iC
	g2 = Bu
	g3 = iD
	g4 = Bu
	g5 = iE
	g6 = iF
	goto gp
mv:
	YH = m.Env.PyObject_GetItem(m, aC, A6)
	a = m.M
	aD = YH
	goto mw
fx:
	ai = 1185
	aj = Ce
	ak = Cf
	goto m
mx:
	YL = m.Env.PyObject_GetAttr(m, aD, A9)
	a = m.M
	c5 = YL
	goto my
mA:
	Bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Bv {
		goto fA
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Bw
	if Bw != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fA:
	ar = Fn1364(m, ah)
	a = m.M
	if ar != 0 {
		goto mB
	}
	Bx = 0
	Bz = Bx
	BA = Bx
mC:
	G = 1212
	F = ah
	H = 0
	I = 0
	J = Bz
	K = BA
	L = ab
	goto h
mz:
	Bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Bc {
		goto fB
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Bd
	if Bd != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
fB:
	Be = 0
	Bf = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[235])))
	YO = m.Env.PyDict_SetItem(m, YM, YN, c5)
	a = m.M
	if YO < Be {
		Ce = Be
		Cf = c5
		goto fx
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Bg {
		goto fC
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bh
	if Bh != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
fC:
	gR = 0
	fQ = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[236])))
	YQ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[33])))
	YR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	YS = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[237])))
	c6 = Fn1368(m, fQ+630560, gR, YP, gR, YQ, YR, YS)
	a = m.M
	if c6 == 0 {
		e = 1
		f = 1188
		goto a
	}
	YT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	Bi = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[1])))
	YV = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[236])))
	YW = m.Env.PyDict_SetItem(m, YU, YV, c6)
	a = m.M
	if !(0 <= YW) {
		ai = 1188
		aj = gR
		ak = c6
		goto m
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Bj {
		goto fD
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Bk
	if Bk != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
fD:
	YX = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[20])))
	bR = Fn1362(m, YY)
	a = m.M
	if bR == 0 {
		e = 1
		f = 1212
		goto a
	}
	YZ = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[238])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	Bm = *(*int32)(unsafe.Add(a, uint32(Y0)+72))
	if Bm == 0 {
		goto mD
	}
	Y1 = m.T0[Bm].(func(*base.Module, int32, int32) int32)(m, bR, Bl)
	a = m.M
	c7 = Y1
mE:
	if c7 != 0 {
		goto mF
	}
	ai = 1212
	aj = gR
	ak = bR
	goto m
mD:
	Y2 = m.Env.PyObject_GetAttr(m, bR, Bl)
	a = m.M
	c7 = Y2
	goto mE
mF:
	Bn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Bn {
		goto fE
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Bo
	if Bo != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c7
	Bp = 1212
	Bq = 0
	ab = m.Env.PyTuple_FromArray(m, c+64, int32(1))
	a = m.M
	if ab == 0 {
		iC = Bp
		iD = Bq
		iE = c7
		iF = 0
		goto fz
	}
	Br = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Br {
		goto fF
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Bs
	if Bs != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
fF:
	Bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Bt {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = Bt + 1
mG:
	ah = Fn1363(m, ab)
	a = m.M
	if ah != 0 {
		goto mA
	}
	iC = Bp
	iD = Bq
	iE = ab
	iF = ab
	goto fz
mH:
	if ah == ab {
		goto mI
	}
	BB = 0
	Y5 = m.G1
	Y6 = m.Env.PyDict_SetItemString(m, ac, Y5+83216, ab)
	a = m.M
	if Y6 < BB {
		B9 = BB
		Ca = ab
		goto fG
	}
mI:
	BC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < BC {
		goto fH
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = BD
	if BD != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fH:
	BE = 1214
	iH = 0
	fR = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[239])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[33])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[1])))
	Za = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[240])))
	bS = Fn1368(m, fR+630576, iH, Y7, iH, Y8, Y9, Za)
	a = m.M
	if bS != 0 {
		goto mJ
	}
	B6 = BE
	B7 = 0
	B8 = iH
mK:
	G = B6
	F = ah
	H = B7
	I = ac
	J = ar
	K = B8
	L = 0
	goto h
mB:
	iG = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[241])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[33])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[242])))
	ac = Fn1365(m, ar, ah, By, By, Y3, Y4)
	a = m.M
	if ac != 0 {
		goto mH
	}
	Bz = ar
	BA = 0
	goto mC
fI:
	G = 1212
	F = ah
	H = Cb
	I = ac
	J = ar
	K = Cc
	L = Cd
	goto h
fG:
	Cb = 0
	Cc = B9
	Cd = Ca
	goto fI
mJ:
	Zb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	Zc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Zd = m.G9
	Ze = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[53])))
	if Zc != Zd {
		goto mL
	}
	Zf = m.Env.PyDict_SetItem(m, ac, BF, bS)
	a = m.M
	BG = Zf
mM:
	BH = 0
	if BG < BH {
		iJ = BE
		iK = BH
		iL = bS
		goto K
	}
	BI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < BI {
		goto fJ
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = BJ
	if BJ != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
fJ:
	gS = 1217
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto mN
	}
	BK = 0
	B6 = gS
	B7 = BK
	B8 = BK
	goto mK
mL:
	Zg = m.Env.PyObject_SetItem(m, ac, BF, bS)
	a = m.M
	BG = Zg
	goto mM
K:
	G = iJ
	F = ah
	H = 0
	I = ac
	J = ar
	K = iK
	L = iL
	goto h
mN:
	BL = 0
	BM = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[243])))
	Zi = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[244])))
	Zj = m.Env.PyDict_SetItem(m, aE, Zh, Zi)
	a = m.M
	if Zj < BL {
		iJ = gS
		iK = BL
		iL = aE
		goto K
	}
	gT = 0
	fS = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[245])))
	Zl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[33])))
	Zm = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	Zn = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[246])))
	aF = Fn1368(m, fS+630592, gT, Zk, gT, Zl, Zm, Zn)
	a = m.M
	if aF == gT {
		iJ = gS
		iK = gT
		iL = aE
		goto K
	}
	Zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	fT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fT + 1
	if fT == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fT
	if fT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
L:
	Zp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Zq = m.G9
	Zr = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[247])))
	if Zp != Zq {
		goto mO
	}
	Zs = m.Env.PyDict_SetItem(m, ac, BN, aF)
	a = m.M
	BO = Zs
mP:
	BP = 0
	if BP <= BO {
		goto mQ
	}
	G = gS
	F = ah
	H = 0
	I = ac
	J = ar
	K = aF
	L = BP
	goto h
mO:
	Zt = m.Env.PyObject_SetItem(m, ac, BN, aF)
	a = m.M
	BO = Zt
	goto mP
mQ:
	BQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < BQ {
		goto fK
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = BR
	if BR != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
fK:
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[241])))
	c8 = Fn1366(m, ar, Zv, ah, ac)
	a = m.M
	if c8 == 0 {
		iI = 0
		Cb = iI
		Cc = iI
		Cd = iI
		goto fI
	}
	Zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	BS = 0
	BT = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[1])))
	Zy = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[241])))
	Zz = m.Env.PyDict_SetItem(m, Zx, Zy, c8)
	a = m.M
	if Zz < BS {
		B9 = c8
		Ca = BS
		goto fG
	}
	BU = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < BU {
		goto fL
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = BV
	if BV != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fL:
	BW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < BW {
		goto fM
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = BX
	if BX != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
fM:
	BY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < BY {
		goto fN
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = BZ
	if BZ != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fN:
	B0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < B0 {
		goto fO
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = B1
	if B1 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
fO:
	ej = m.Env.PyDict_New(m)
	a = m.M
	if ej == 0 {
		goto g
	}
	B2 = 0
	B3 = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[1])))
	ZB = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[248])))
	ZC = m.Env.PyDict_SetItem(m, ZA, ZB, ej)
	a = m.M
	if !(B2 <= ZC) {
		g = 1
		h = ej
		i = B2
		j = 0
		goto b
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < B4 {
		goto o
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = B5
	if B5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	goto o
fT:
	ZO = m.Env.PyErr_Occurred(m)
	a = m.M
	if ZO != 0 {
		goto o
	}
	ZP = m.G1
	ZQ = m.G3
	ZR = *(*int32)(unsafe.Add(a, uint32(ZQ)))
	m.Env.PyErr_SetString(m, ZR, ZP+75338)
	a = m.M
	goto o
fV:
	DW = 0
	goto fW
}
func Fn8308(m *base.Module, l0 int32) int32 {
	a := m.M
	var sF, b, gQ, gR, gS, sG, eO, sH, ca, gT, gU, sI, sJ, sK, gV, eP int32
	var aZ, sL, sM, dt, du, gW, gX, gY, gZ, cb, by, g0, g1, g2, c, g3 int32
	var g4, g5, g6, g7, eQ, bd, I, eR, e, F, t, sN, sO, sP, sQ, g8 int32
	var g9, ha, a0, sR, eS, be, sS, hb, eT, hc, eU, hd, sT, bf, J, N int32
	var he, hf, sU, eV, sV, cc, hg, hh, sW, sX, sY, hi, eW, dv, hj, hk int32
	var sZ, eX, a1, s0, s1, dw, dx, hl, hm, hn, ho, cd, hp, bz, hq, u int32
	var hr, hs, ht, hu, ce, dy, hv, s2, s3, hw, hx, dz, hy, s4, hz, eY int32
	var hA, hB, cf, s5, s6, s7, s8, eZ, hC, hD, s9, ta, tb, cg, hE, e0 int32
	var hF, e1, hG, hH, O, hI, hJ, e2, tc, e3, bA, hK, hL, hM, hN, hO int32
	var td, hP, hQ, te, tf, tg, th, ti, hR, hS, K, hT, hU, ch, hV, hW int32
	var tj, tk, hX, dA, hY, tl, hZ, tm, tn, to, e4, dB, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, ci, h, ak, a2, g, dC, h9, ia, dD, ib, ic int32
	var dE, id, ie, ig, ih, a3, e5, ii, bB, ij, bC, ik, aB, k, il, tp int32
	var e6, tq, cj, im, in, tr, ts, tt, io, aC, tu, ip, tv, iq, tw, tx int32
	var p, ir, is, ty, tz, tA, tB, it, tC, iu, e7, iv, e8, e9, iw, ix int32
	var fa, iy, tD, ck, iz, fb, fc, iA, tE, iB, fd, bD, tF, tG, tH, dF int32
	var fe, iC, ff, iD, tI, iE, fg, iF, tJ, iG, cl, fh, tK, dG, iH, iI int32
	var tL, tM, dH, iJ, iK, iL, iM, iN, iO, cm, iP, tN, iQ, tO, iR, iS int32
	var tP, bE, dI, a4, iT, tQ, fi, tR, cn, iU, iV, tS, tT, tU, tV, tW int32
	var iW, bg, iX, iY, tX, iZ, i0, i1, i2, i3, i4, tY, fj, tZ, co, i5 int32
	var i6, t0, t1, t2, t3, t4, i7, aD, t5, t6, fk, fl, i8, i9, ja, jb int32
	var jc, cp, bF, jd, i, je, jf, jg, jh, t7, bh, a5, ji, t8, t9, jj int32
	var jk, dJ, jl, ua, jm, fm, jn, jo, cq, ub, uc, ud, ue, uf, fn, ug int32
	var jp, jq, uh, ui, uj, uk, dK, jr, fo, js, fp, jt, ju, cr, cs, jv int32
	var jw, ul, P, ct, cu, cv, cw, fq, jx, jy, um, fr, a6, cx, jz, un int32
	var uo, up, jA, jB, jC, jD, jE, l, f, uq, jF, ur, jG, us, jH, jI int32
	var ut, uu, uv, uw, jJ, jK, ux, bi, jL, q, jM, uy, jN, uz, uA, uB int32
	var uC, cy, fs, jO, jP, uD, jQ, uE, uF, uG, uH, uI, jR, uJ, jS, uK int32
	var cz, jT, uL, jU, uM, dL, jV, jW, uN, jX, uO, jY, uP, uQ, v, uR int32
	var cA, jZ, uS, ft, uT, cB, j0, j1, uU, uV, uW, uX, uY, j2, aE, uZ int32
	var j3, u0, j4, u1, u2, aF, u3, j5, j6, u4, u5, fu, fv, j7, j8, j9 int32
	var ka, cC, bG, kb, kc, u6, u7, al, kd, ke, kf, kg, u8, u9, va, kh int32
	var dM, ki, vb, kj, vc, vd, ve, vf, kk, dN, vg, kl, km, kn, ko, kp int32
	var kq, kr, ks, vh, kt, ku, kv, vi, fw, vj, cD, kw, kx, vk, vl, vm int32
	var vn, vo, ky, aG, vp, vq, fx, fy, kz, kA, kB, kC, cE, bH, kD, kE int32
	var vr, vs, j, kF, kG, kH, kI, vt, bI, bJ, kJ, vu, vv, kK, kL, dO int32
	var kM, vw, kN, fz, kO, kP, cF, vx, vy, vz, vA, vB, fA, vC, kQ, kR int32
	var vD, vE, vF, vG, dP, kS, fB, kT, kU, fC, kV, cG, cH, kW, kX, vH int32
	var Q, kY, kZ, vI, fD, bK, cI, k0, vJ, vK, vL, k1, k2, k3, k4, k5 int32
	var am, L, k6, k7, k8, k9, la, vM, fE, vN, cJ, lb, lc, vO, vP, vQ int32
	var vR, vS, ld, an, vT, fF, bL, fG, le, vU, vV, vW, fH, fI, lf, lg int32
	var lh, li, cK, bM, lj, lk, ao, ll, lm, ln, lo, lp, lq, vX, dQ, vY int32
	var vZ, lr, dR, ls, v0, lt, v1, v2, v3, v4, lu, dS, v5, lv, lw, lx int32
	var ly, lz, lA, v6, lB, v7, lC, v8, v9, w, wa, cL, lD, wb, fJ, wc int32
	var cM, lE, lF, wd, we, wf, wg, wh, lG, aH, wi, lH, wj, lI, wk, wl int32
	var aI, wm, lJ, lK, wn, wo, fK, fL, lL, lM, lN, lO, bN, cN, lP, lQ int32
	var wp, wq, ap, lR, lS, lT, lU, wr, lV, ws, wt, lW, dT, lX, wu, lY int32
	var wv, ww, wx, wy, lZ, dU, wz, l1, l2, l3, l4, l5, l6, l7, l8, wA int32
	var l9, ma, mb, dV, dW, dX, dY, dZ, mc, md, me, mf, mg, mh, mi, mj int32
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, wB, wC, mt, mu, wD, wE, wF int32
	var wG, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, cO, mI int32
	var r, mJ, wH, mK, wI, wJ, wK, wL, cP, fM, mL, mM, wM, mN, wN, wO int32
	var wP, wQ, wR, mO, wS, mP, wT, cQ, mQ, wU, mR, fN, d0, mS, mT, wV int32
	var wW, mU, d1, mV, wX, mW, wY, wZ, w0, fO, d2, mX, mY, w1, mZ, w2 int32
	var m0, w3, w4, H, fP, m1, w5, fQ, w6, cR, m2, m3, w7, w8, w9, m4 int32
	var aJ, xa, m5, xb, m6, xc, xd, aK, m7, m8, xe, xf, fR, fS, m9, na int32
	var nb, nc, cS, bO, nd, ne, xg, xh, aq, nf, ng, nh, ni, nj, xi, xj int32
	var nk, d3, nl, xk, nm, xl, xm, xn, nn, d4, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, xo, fT, xp, cT, nx, ny, xq, xr, xs, nz, aL, xt, xu int32
	var fU, fV, nA, nB, nC, nD, bP, cU, nE, nF, xv, xw, x, nG, nH, nI int32
	var nJ, bj, cV, nK, xx, xy, nL, nM, d5, nN, xz, nO, fW, nP, nQ, cW int32
	var xA, xB, xC, xD, fX, nR, nS, xE, xF, xG, d6, nT, fY, nU, fZ, nV int32
	var nW, cX, cY, nX, nY, R, f0, f1, nZ, n0, xH, f2, a7, cZ, n1, xI int32
	var xJ, n2, n3, n4, n5, n6, ar, G, n7, n8, n9, oa, xK, f3, a8, ob int32
	var xL, oc, od, oe, xM, xN, xO, xP, xQ, of, xR, xS, xT, og, oh, oi int32
	var xU, f4, xV, c0, oj, ok, xW, xX, xY, ol, as, d7, bQ, om, xZ, x0 int32
	var x1, f5, f6, on, oo, op, oq, c1, bR, or, os, Z, ot, ou, ov, ow int32
	var ox, oy, c2, x2, x3, oz, d8, oA, x4, oB, x5, x6, x7, f7, d9, oC int32
	var oD, oE, oF, x8, oG, x9, oH, ya, yb, aa, bS, oI, yc, f8, yd, c3 int32
	var oJ, oK, ye, yf, yg, oL, aM, yh, oM, yi, oN, yj, yk, aN, oO, oP int32
	var oQ, yl, ym, f9, ga, oR, oS, oT, oU, bT, oV, c4, oW, yn, yo, bU int32
	var oX, oY, oZ, o0, o1, gb, gc, gd, yp, o2, o3, o4, o5, ea, eb, ec int32
	var ed, S, T, U, ee, o6, o7, o8, ef, o9, pa, pb, eg, pc, pd, pe int32
	var eh, pf, pg, ph, pi, pj, pk, pl, ge, gf, gg, ei, ej, ek, el, pm int32
	var pn, em, en, eo, gh, po, pp, pq, gi, yq, pr, ps, yr, ys, yt, gj int32
	var gk, pt, pu, c5, c6, ep, eq, er, pv, pw, px, py, pz, pA, c7, c8 int32
	var c9, da, db, dc, pB, pC, pD, yu, gl, yv, gm, pE, pF, yw, yx, yy int32
	var gn, yz, pG, bV, bW, bX, bY, gp, bk, bl, bm, pH, bZ, b0, b1, b2 int32
	var b3, pI, aO, aP, aQ, aR, aS, aT, aU, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, pJ, es, pK, pL, pM, pN, pO, pP, pQ, pR, pS, n, d, V int32
	var yA, yB, yC, yD, pT, pU, pV, et, s, pW, pX, yE, pY, yF, yG, yH int32
	var yI, dd, gq, pZ, p0, yJ, p1, yK, yL, yM, yN, yO, p2, yP, p3, yQ int32
	var de, p4, yR, p5, df, p6, p7, p8, p9, qa, yS, gr, yT, dg, qb, qc int32
	var yU, yV, yW, qd, gs, a9, yX, yY, eu, ev, qe, qf, qg, qh, b4, dh int32
	var qi, qj, yZ, y0, y, qk, ql, qm, qn, bn, ba, qo, y1, y2, qp, qq int32
	var ew, qr, y3, qs, gt, qt, qu, di, y4, y5, y6, y7, gu, qv, qw, y8 int32
	var y9, za, dj, qx, gv, qy, gw, qz, qA, W, qB, qC, gx, zb, gy, b5 int32
	var qD, qE, qF, qG, qH, zc, qI, qJ, zd, ze, zf, qK, zg, zh, gz, qL int32
	var qM, z, qN, qO, at, qP, qQ, qR, qS, zi, gA, zj, dk, qT, qU, zk int32
	var zl, zm, qV, gB, qW, bo, ex, b6, qX, zn, zo, zp, zq, zr, b7, b8 int32
	var qY, qZ, gC, gD, q0, q1, bb, bp, ey, ez, au, q2, q3, q4, q5, q6 int32
	var q7, b9, zs, zt, q8, eA, q9, zu, ra, zv, zw, zx, gE, eB, rb, rc int32
	var rd, re, zy, rf, zz, rg, zA, zB, gF, bq, rh, zC, gG, zD, dl, ri int32
	var rj, zE, zF, zG, rk, gH, br, zH, rl, zI, rm, zJ, zK, aV, rn, ro int32
	var rp, zL, zM, dm, dn, rq, rr, gI, gJ, rs, rt, bc, bs, eC, eD, zN int32
	var zO, zP, ru, rv, rw, rx, aW, av, zQ, zR, ry, eE, rz, zS, rA, zT int32
	var zU, zV, gK, eF, rB, rC, rD, rE, rF, rG, eG, eH, X, Y, eI, rH int32
	var rI, rJ, rK, rL, rM, o, aX, zW, zX, zY, zZ, rN, rO, rP, rQ, z0 int32
	var gL, z1, do, rR, rS, z2, z3, z4, rT, gM, aY, z5, z6, rU, eJ, rV int32
	var z7, rW, z8, z9, Aa, gN, eK, rX, rY, rZ, r0, r1, r2, r3, r4, Ab int32
	var Ac, Ad, Ae, Af, r5, Ag, Ah, gO, r6, r7, r8, A, B, C, D, E int32
	var r9, sa, sb, sc, sd, se, gP, bt, aw, ax, bu, bv, bw, ay, az, aA int32
	var bx, eL, sf, sg, eM, sh, si, eN, sj, sk, sl, sm, sn, so, sp, sq int32
	var sr, ss, st, su, sv, dp, sw, dq, dr, ds, sx, sy, sz, sA, sB, sC int32
	var sD, sE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s8, tb, tg, tM, ue, uj, vA, vF, wF, xD, xG, xQ, yt, yy, y7, za
	_, _ = zf, Af
	sF = m.G0
	b = sF - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gQ + 1
dt:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gR
	gS = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[249])))
	eO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[250])))
	sH = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, sG, eO, sH)
	a = m.M
	if ca == gR {
		goto du
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gT {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gT + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	aZ = ca
dw:
	sL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	sM = m.G43
	if sL == sM {
		goto dx
	}
	cb = aZ
	by = 0
	g0 = -2147483648
	g1 = b + 268
dy:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = by
	c = Fn7958(m, cb, g1, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	if by == g2 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g4
	if g4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
P:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g6 {
		goto aY
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = g7
	if g7 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if c != 0 {
		goto dz
	}
	eQ = g5
aZ:
	bd = 0
	bt = l0
	aw = bd
	ax = eQ
	bu = bd
	bv = bd
	bw = 2044
	ay = bd
	az = bd
	aA = bd
	bx = bd
h:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eL == 0 {
		goto Q
	}
	sf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < sf {
		goto Q
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = sg
	if sg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
Q:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if eM == 0 {
		goto R
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sh {
		goto R
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = si
	if si != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
R:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if eN == 0 {
		goto S
	}
	sj = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sj {
		goto S
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sk
	if sk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
S:
	if aw == 0 {
		goto T
	}
	sl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sl {
		goto T
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sm
	if sm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	if aA == 0 {
		goto U
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sn {
		goto U
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = so
	if so != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	if az == 0 {
		goto V
	}
	sp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < sp {
		goto V
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = sq
	if sq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	if ay == 0 {
		goto W
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < sr {
		goto W
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ss
	if ss != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	if ax == 0 {
		goto X
	}
	st = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < st {
		goto X
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = su
	if su != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	sv = m.G1
	Fn7966(m, sv+6701, bw, sv+1698)
	a = m.M
	dp = bt
	sw = 0
	dq = bu
	dr = bv
	ds = bx
dA:
	if dq == 0 {
		goto Y
	}
	sx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sx {
		goto Y
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sy
	if sy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Y:
	if dr == 0 {
		goto Z
	}
	sz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sz {
		goto Z
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sA
	if sA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
Z:
	if ds == 0 {
		goto aa
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sB {
		goto aa
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sC
	if sC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aa:
	if dp == 0 {
		goto ab
	}
	sD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sD {
		goto ab
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sE
	if sE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ab:
	m.G0 = b + 288
	return sw
dz:
	I = b + 268
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eR
	e = l0
	F = eR
	t = eR
a0:
	sN = m.G31
	if e == sN {
		goto a1
	}
	sO = m.G30
	if e == sO {
		goto a1
	}
	sP = m.G5
	if e != sP {
		goto dB
	}
a1:
	sQ = m.G31
	ha = base.B2i32(e == sQ)
dC:
	if ha == 0 {
		goto dD
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eS = sR
dE:
	be = *(*int32)(unsafe.Add(a, uint32(eS)))
	if be == 0 {
		goto dF
	}
	sS = m.G5
	if be != sS {
		goto dG
	}
dF:
	hb = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if hb != 0 {
		eS = hb
		goto dE
	}
	eT = 0
	bf = eT
	J = eT
	N = eT
dH:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = he
	hf = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[249])))
	eV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[251])))
	sV = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, sU, eV, sV)
	a = m.M
	if cc == he {
		goto dI
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hg {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hg + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cc
	a1 = cc
dK:
	s0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	s1 = m.G43
	if s0 == s1 {
		goto dL
	}
	cd = a1
	hp = -2147483647
	bz = 0
	hq = I
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bz
	u = Fn7958(m, cd, hq, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	if bz == 0 {
		goto ac
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hr {
		goto ac
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hs
	if hs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ht {
		goto a2
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hu
	if hu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a2:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	dy = 2047
	if u == ce {
		ci = ce
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	s2 = m.G21
	if hv == s2 {
		goto dN
	}
	s3 = m.G20
	if hv != s3 {
		goto dO
	}
	hw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hw != 2 {
		cf = hw
		goto a3
	}
	hx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hy {
		hz = hx
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hy + 1
	s4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hz = s4
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dz
	eY = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < hA {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = hA + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eY
	e1 = dz
a4:
	hG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hG {
		goto a5
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hH
	if hH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	K = e1
ad:
	if F == 0 {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto a6
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hW
	if hW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tk = m.G20
	if tj != tk {
		goto dR
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hX <= dA {
		goto a7
	}
	if dA <= hX>>1 {
		goto a7
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = hY + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA + 1
	tl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+dA<<2))) = K
s:
	if J == 0 {
		goto af
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto af
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if bf == 0 {
		goto ag
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < h4 {
		goto ag
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = h5
	if h5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if N == 0 {
		n = ch
		d = t
		V = K
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h6 {
		n = ch
		d = t
		V = K
		goto i
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h7
	if h7 != 0 {
		n = ch
		d = t
		V = K
		goto i
	}
	pQ = ch
	pR = t
	pS = K
dT:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = pQ
	d = pR
	V = pS
i:
	yA = m.G31
	if n == yA {
		goto a8
	}
	yB = m.G30
	if n == yB {
		goto a8
	}
	yC = m.G5
	if n != yC {
		goto dU
	}
a8:
	yD = m.G31
	pV = base.B2i32(n == yD)
dV:
	if pV == 0 {
		goto a9
	}
	et = 0
	s = Fn8133(m, n, et, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = s
	pW = 2074
	if s == et {
		X = et
		Y = pW
		goto b
	}
	pX = 0
	yE = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[252])))
	if s == pY {
		df = pX
		goto t
	}
	yF = m.G5
	if s != yF {
		goto dW
	}
	df = 1
t:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p6 {
		goto ba
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p7
	if p7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ba:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = p8
	if df == p8 {
		goto a9
	}
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p9
	qa = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[249])))
	gr = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[253])))
	yT = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, yS, gr, yT)
	a = m.M
	if dg == p9 {
		goto dX
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qb {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = qb + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dg
	a9 = dg
dZ:
	yX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	yY = m.G43
	if yX == yY {
		goto d0
	}
	b4 = 0
	dh = a9
	qi = -2147483646
	qj = I
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = y0
	y = Fn7958(m, dh, qj, qi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = y
	if b4 == 0 {
		goto ah
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < qk {
		goto ah
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ql
	if ql != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	qm = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qm {
		goto bb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qn
	if qn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bb:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bn
	ba = 2077
	if y == bn {
		X = bn
		Y = ba
		goto b
	}
	qo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	y1 = m.G21
	if qo == y1 {
		goto d2
	}
	y2 = m.G20
	if qo != y2 {
		goto d3
	}
	qp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if qp != 2 {
		di = qp
		goto bc
	}
	qq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qr {
		qs = qq
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = qr + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qs = y3
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ew
	gt = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < qt {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = qt + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gt
	gw = ew
bd:
	qz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qz {
		goto be
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qA
	if qA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	z = gw
ai:
	if V == 0 {
		goto aj
	}
	qN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qN {
		goto aj
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qO
	if qO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+276))
	qP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qP {
		goto bf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qQ
	if qQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bf:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qR
	qS = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[249])))
	gA = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[254])))
	zj = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, zi, gA, zj)
	a = m.M
	if dk == qR {
		goto d6
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qT {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = qT + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dk
	bo = dk
d8:
	ex = 2078
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		A = at
		B = bn
		C = z
		D = ex
		E = d
		goto a
	}
	qX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qX {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qX + 1
d9:
	zn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(zn))) = z
	zo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	zp = m.G43
	if zo == zp {
		goto ea
	}
	zq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	zr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bb = zr
	bp = zq
	ey = I
	ez = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bb
	au = Fn7958(m, bp, ey, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = au
	if bb == 0 {
		goto al
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < q2 {
		goto al
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = q3
	if q3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	q4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < q4 {
		goto bg
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = q5
	if q5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bg:
	q6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < q6 {
		goto bh
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = q7
	if q7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bh:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b9
	if au == b9 {
		A = at
		B = b9
		C = z
		D = ex
		E = d
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zt = m.G20
	if zs != zt {
		goto eb
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q8 <= eA {
		goto bi
	}
	if eA <= q8>>1 {
		goto bi
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < q9 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = q9 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eA + 1
	zu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zu+eA<<2))) = au
u:
	rd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rd {
		goto bj
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = re
	if re != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bj:
	zy = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[255])))
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(zz)+72))
	if rg == 0 {
		goto ed
	}
	zA = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, c, rf)
	a = m.M
	gF = zA
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gF
	bq = 2079
	if gF == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	rh = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[249])))
	gG = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[256])))
	zD = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	dl = m.Env.X_PyDict_GetItem_KnownHash(m, zC, gG, zD)
	a = m.M
	if dl == 0 {
		goto ef
	}
	ri = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ri {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ri + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	br = dl
eh:
	zH = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[257])))
	zI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if rm == 0 {
		goto ei
	}
	zJ = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, br, rl)
	a = m.M
	aV = zJ
ej:
	if aV == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rn {
		goto bk
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ro
	if ro != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bk:
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rp
	zL = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	zM = m.G43
	if zL == zM {
		goto ek
	}
	bc = rp
	bs = aV
	eC = -2147483647
	eD = I
am:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = zO
	zP = Fn7958(m, bs, eD, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = zP
	if bc == 0 {
		goto an
	}
	ru = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ru {
		goto an
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rv
	if rv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
an:
	rw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < rw {
		goto bl
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rx
	if rx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bl:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aW != 0 {
		goto el
	}
	A = at
	B = 0
	C = z
	D = bq
	E = d
a:
	r9 = A
	sa = B
	sb = C
	sc = D
	sd = 0
	se = E
em:
	gP = 0
	bt = r9
	aw = gP
	ax = sa
	bu = c
	bv = sb
	bw = sc
	ay = sd
	az = gP
	aA = gP
	bx = se
	goto h
du:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto bm
	}
	sI = m.G11
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, gU, sJ)
	a = m.M
	if sK != 0 {
		goto en
	}
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gV
	eQ = gV
	goto aZ
bm:
	eP = Fn7969(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eP
	if eP != 0 {
		aZ = eP
		goto dw
	}
	eQ = 0
	goto aZ
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dx:
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gW {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gW + 1
eo:
	gX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gX {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gX + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = du
	gY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gY {
		goto bn
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gZ
	if gZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	cb = du
	by = dt
	g0 = 1
	g1 = b + 264
	goto dy
eq:
	A = o
	B = r8
	C = aX
	D = 2082
	E = d
	goto a
dB:
	g8 = 0
	g9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if g8 <= g9 {
		ha = g9
		goto dC
	}
	A = e
	B = g8
	C = F
	D = 2045
	E = t
	goto a
e:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dC == 0 {
		goto ao
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < h9 {
		goto ao
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ia
	if ia != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dD == 0 {
		goto ap
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ib {
		goto ap
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = ic
	if ic != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dE == 0 {
		goto aq
	}
	id = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < id {
		goto aq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ie
	if ie != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aq:
	if ak == 0 {
		goto ar
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ig {
		goto ar
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ih
	if ih != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a3
	if a3 != 0 {
		goto er
	}
	ii = 0
	aB = ii
	k = ii
as:
	il = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[249])))
	e6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[256])))
	tq = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, tp, e6, tq)
	a = m.M
	if cj == 0 {
		goto es
	}
	im = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < im {
		aC = cj
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = im + 1
	aC = cj
bo:
	tu = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[259])))
	tv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if iq == 0 {
		goto et
	}
	tw = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, aC, ip)
	a = m.M
	p = tw
eu:
	if p != 0 {
		goto ev
	}
	ct = aC
	cu = 0
	cv = 2049
	cw = t
v:
	fq = 0
	aO = ct
	aP = cu
	aQ = cv
	aR = fq
	aS = fq
	aT = fq
	aU = cw
d:
	ab = h
	ac = aO
	ad = aP
	ae = g
	af = aQ
	ag = aR
	ah = aS
	ai = aT
	aj = aU
f:
	pJ = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	es = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = bf
	if es == 0 {
		goto at
	}
	pK = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pK {
		goto at
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = pL
	if pL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
at:
	if J == 0 {
		goto au
	}
	pM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pM {
		goto au
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pN
	if pN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if N == 0 {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	pO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pO {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pP
	if pP != 0 {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bt = ab
	aw = ac
	ax = ad
	bu = c
	bv = ae
	bw = af
	ay = ag
	az = ah
	aA = ai
	bx = aj
	goto h
dD:
	dv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dv
	if dv != 0 {
		goto ew
	}
	A = e
	B = 0
	C = F
	D = 2084
	E = t
	goto a
dG:
	hc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hc {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hc + 1
ex:
	eU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < hd {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = hd + 1
ey:
	sT = m.Env.PyException_GetTraceback(m, be)
	a = m.M
	bf = be
	J = eU
	N = sT
	goto dH
dI:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh == 0 {
		goto bp
	}
	sW = m.G11
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, hh, sX)
	a = m.M
	if sY != 0 {
		goto ez
	}
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hi
	h = e
	ak = hi
	a2 = 2047
	g = F
	goto e
bp:
	eW = Fn7969(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eW
	if eW != 0 {
		a1 = eW
		goto dK
	}
	h = e
	ak = 0
	a2 = 2047
	g = F
	goto e
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
ew:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hj {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hj + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(dv)+16)) = c
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hk {
		eX = dv
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hk + 1
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eX = sZ
eB:
	*(*int32)(unsafe.Add(a, uint32(eX)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	dp = e
	sw = eX
	dq = c
	dr = F
	ds = t
	goto dA
dL:
	dw = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hl {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hl + 1
eC:
	hm = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hm {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hm + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dx
	hn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hn {
		goto bq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ho
	if ho != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	cd = dx
	hp = 2
	bz = dw
	hq = b + 264
	goto dM
l:
	h = e
	ak = ci
	a2 = dy
	g = F
	goto e
dO:
	O = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if O == 0 {
		ci = ce
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hI {
		goto br
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hJ
	if hJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
br:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e2
	tc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(tc)+112))
	bA = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bA
	if bA == e2 {
		hL = e2
		goto eE
	}
	hK = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hK
	if hK != 0 {
		goto eF
	}
	hL = 1
eE:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bs:
	hO = 0
	td = Fn8220(m)
	a = m.M
	if td != 0 {
		ci = hO
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hL
	hP = m.G1
	if bA != 0 {
		goto eG
	}
	hQ = 24710
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP + hQ
	te = m.G25
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_Format(m, tf, hP+49421, b+256)
	a = m.M
	h = e
	ak = hO
	a2 = dy
	g = F
	goto e
eI:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	hE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hE {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hE + 1
eJ:
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e0
	hF = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < hF {
		e1 = cg
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = hF + 1
	e1 = cg
	goto a4
a3:
	if cf < 3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	s5 = m.G1
	s6 = m.G25
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, s5+98363, b+224)
	a = m.M
	h = e
	ak = ce
	a2 = dy
	g = F
	goto e
dN:
	hB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hB == 2 {
		goto eI
	}
	cf = hB
	goto a3
eK:
	eZ = 0
	if cf < eZ {
		ci = eZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cf
	hC = m.G1
	if cf == 1 {
		goto eL
	}
	hD = 24710
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hC + hD
	s9 = m.G25
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_Format(m, ta, hC+49421, b+240)
	a = m.M
	ci = eZ
	goto l
eL:
	hD = 98896
	goto eM
eF:
	th = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ti = Fn8223(m, th, 2)
	a = m.M
	if 0 <= ti {
		goto eN
	}
	h = e
	ak = O
	a2 = dy
	g = F
	goto e
eG:
	hQ = 98896
	goto eH
eN:
	hR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hR {
		K = bA
		goto ad
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hS
	if hS != 0 {
		K = bA
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = bA
	goto ad
bt:
	h = ch
	ak = h8
	a2 = 2048
	g = K
	goto e
dR:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	e4 = 0
	dB = m.Env.PyObject_VectorcallMethod(m, to, b+264, int32(-2147483646), e4)
	a = m.M
	if dB == e4 {
		h8 = e4
		goto bt
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < h0 {
		goto s
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = h1
	if h1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	goto s
a7:
	hZ = 0
	tm = m.Env.PyList_Append(m, c, K)
	a = m.M
	if hZ <= tm {
		goto s
	}
	h8 = hZ
	goto bt
er:
	bB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bB
	ij = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ij {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ij + 1
eO:
	bC = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bC
	if bC == 0 {
		aB = 0
		k = bB
		goto as
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ik {
		aB = bC
		k = bB
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ik + 1
	aB = bC
	k = bB
	goto as
j:
	pI = 0
	aO = pI
	aP = bZ
	aQ = b0
	aR = b1
	aS = b2
	aT = pI
	aU = b3
	goto d
g:
	pH = 0
	bZ = bk
	b0 = bl
	b1 = pH
	b2 = pH
	b3 = bm
	goto j
bu:
	bk = 0
	bl = 2049
	bm = t
	goto g
es:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto eP
	}
	tr = m.G11
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = m.Env.PyErr_GivenExceptionMatches(m, in, ts)
	a = m.M
	if tt == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eP:
	io = Fn7969(m, e6)
	a = m.M
	if io == 0 {
		goto bu
	}
	aC = io
	goto bo
et:
	tx = m.Env.PyObject_GetAttr(m, aC, ip)
	a = m.M
	p = tx
	goto eu
k:
	gp = 0
	aO = gp
	aP = bV
	aQ = bW
	aR = gp
	aS = gp
	aT = bX
	aU = bY
	goto d
bv:
	bk = 0
	bl = 2052
	bm = pG
	goto g
bw:
	pC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pC {
		goto bx
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pD
	if pD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bx:
	yu = m.G5
	gl = 0
	yv = Fn8220(m)
	a = m.M
	if yv == gl {
		goto eQ
	}
	gm = 0
	aO = gm
	aP = gl
	aQ = a5
	aR = gm
	aS = a6
	aT = gm
	aU = yu
	goto d
m:
	ab = l
	ac = c7
	ad = c8
	ae = g
	af = c9
	ag = da
	ah = db
	ai = dc
	aj = f
	goto f
by:
	c7 = 0
	c8 = pw
	c9 = px
	da = py
	db = pz
	dc = pA
	goto m
w:
	pv = 0
	pw = ep
	px = eq
	py = er
	pz = pv
	pA = pv
	goto by
n:
	ep = 0
	eq = c5
	er = c6
	goto w
bz:
	c5 = 2054
	c6 = pu
	goto n
av:
	pt = 0
	c7 = H
	c8 = gj
	c9 = fP
	da = gk
	db = pt
	dc = pt
	goto m
bA:
	gj = bh
	gk = 0
	goto av
bB:
	c5 = 2058
	c6 = cO
	goto n
bC:
	pp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pp {
		goto bD
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pq
	if pq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	gi = 0
	yq = Fn8220(m)
	a = m.M
	if yq == gi {
		goto eR
	}
	ep = a7
	eq = cV
	er = gi
	goto w
x:
	gh = 0
	ab = ar
	ac = gh
	ad = em
	ae = G
	af = en
	ag = eo
	ah = gh
	ai = gh
	aj = f
	goto f
bE:
	em = 0
	en = 2061
	eo = bj
	goto x
bF:
	em = c2
	en = pn
	eo = 0
	goto x
y:
	pm = 0
	ab = ar
	ac = pm
	ad = ei
	ae = G
	af = ej
	ag = ek
	ah = pm
	ai = el
	aj = f
	goto f
aw:
	ei = ge
	ej = gf
	ek = 0
	el = gg
	goto y
c:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ee == 0 {
		goto ax
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < o6 {
		goto ax
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = o7
	if o7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ax:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = o8
	ef = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ef == o8 {
		goto ay
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < o9 {
		goto ay
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pa
	if pa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ay:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pb
	eg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eg == pb {
		goto az
	}
	pc = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pc {
		goto az
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = pd
	if pd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
az:
	pe = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eh = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = bf
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pf
	if eh == pf {
		goto aA
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < pg {
		goto aA
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ph
	if ph != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aA:
	if J == 0 {
		goto aB
	}
	pi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pi {
		goto aB
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pj
	if pj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	if N == 0 {
		n = S
		d = T
		V = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pk {
		n = S
		d = T
		V = U
		goto i
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pl
	if pl == 0 {
		pQ = S
		pR = T
		pS = U
		goto dT
	}
	n = S
	d = T
	V = U
	goto i
z:
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	S = ea
	T = eb
	U = ec
	goto c
bG:
	if mH == 0 {
		goto eS
	}
	cO = 0
	mI = 2053
	r = Fn8133(m, l, cO, cO)
	a = m.M
	if r == cO {
		c5 = mI
		c6 = cO
		goto n
	}
	mJ = 1
	wH = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[252])))
	if r == mK {
		d0 = mJ
		goto aC
	}
	wI = m.G5
	if r == wI {
		goto bH
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	wK = m.G17
	if wJ != wK {
		goto eT
	}
	wL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if wL != 1 {
		goto bH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fM = cP & 32
	mL = int32(uint32(cP)>>2) & 7
	if mL == 1 {
		goto eU
	}
	if mL != 2 {
		goto eV
	}
	if fM == 0 {
		goto eW
	}
	if cP&64 != 0 {
		goto eX
	}
	mM = 28
eY:
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(r+mM))))
	cQ = wM
A:
	if cQ == 44 {
		d0 = mJ
		goto aC
	}
bH:
	d0 = 0
aC:
	mS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mS {
		goto bI
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mT
	if mT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	if d0 == 0 {
		goto eZ
	}
eS:
	wV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wW = m.G20
	if wV != wW {
		goto e0
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mU <= d1 {
		goto bJ
	}
	if d1 <= mU>>1 {
		goto bJ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mV {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mV + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1 + 1
	wX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wX+d1<<2))) = f
B:
	w1 = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[255])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if m0 == 0 {
		goto e2
	}
	w3 = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, c, mZ)
	a = m.M
	H = w3
e3:
	fP = 2055
	if H != 0 {
		goto e4
	}
	ep = bh
	eq = fP
	er = 0
	goto w
e5:
	ux = m.G5
	bi = 0
	jL = 2064
	q = Fn8133(m, h, bi, bi)
	a = m.M
	if q == bi {
		mE = jL
		mF = ux
		goto bK
	}
	jM = 1
	uy = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[252])))
	if q == jN {
		dL = jM
		goto aD
	}
	uz = m.G5
	if q == uz {
		goto bL
	}
	uA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uB = m.G17
	if uA != uB {
		goto e6
	}
	uC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uC != 1 {
		goto bL
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fs = cy & 32
	jO = int32(uint32(cy)>>2) & 7
	if jO == 1 {
		goto e7
	}
	if jO != 2 {
		goto e8
	}
	if fs == 0 {
		goto e9
	}
	if cy&64 != 0 {
		goto fa
	}
	jP = 28
fb:
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(q+jP))))
	cz = uD
C:
	if cz == 44 {
		dL = jM
		goto aD
	}
bL:
	dL = 0
aD:
	jV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jV {
		goto bM
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jW
	if jW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	if dL == 0 {
		goto fc
	}
	uN = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[255])))
	uO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if jY == 0 {
		goto fd
	}
	uP = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	v = uP
fe:
	uR = m.G5
	cA = 2065
	if v == 0 {
		mE = cA
		mF = uR
		goto bK
	}
	jZ = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[249])))
	ft = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[256])))
	uT = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, uS, ft, uT)
	a = m.M
	if cB == 0 {
		goto ff
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j0 {
		aE = cB
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = j0 + 1
	aE = cB
bN:
	uZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[261])))
	u0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if j4 == 0 {
		goto fg
	}
	u1 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, aE, j3)
	a = m.M
	aF = u1
fh:
	u3 = m.G5
	if aF == 0 {
		bZ = v
		b0 = cA
		b1 = bi
		b2 = aE
		b3 = u3
		goto j
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bO:
	u4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u5 = m.G43
	if u4 == u5 {
		goto fi
	}
	cC = aF
	bG = 0
	kb = -2147483647
	kc = I
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bG
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	al = Fn7958(m, cC, kc, kb)
	a = m.M
	if bG == 0 {
		goto aE
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kd {
		goto aE
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ke
	if ke != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	kf = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kf {
		goto bP
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kg
	if kg != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bP:
	u8 = m.G5
	if al == 0 {
		bk = v
		bl = cA
		bm = u8
		goto g
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	va = m.G20
	if u9 != va {
		goto fk
	}
	kh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kh <= dM {
		goto bQ
	}
	if dM <= kh>>1 {
		goto bQ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ki {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ki + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dM + 1
	vb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(vb+dM<<2))) = al
D:
	kq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kq {
		goto bR
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kr
	if kr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bR:
	ks = *(*int32)(unsafe.Add(a, uint32(al)))
	vh = m.G5
	if ks <= 1073741823 {
		goto fm
	}
	S = h
	T = vh
	U = g
	goto c
o:
	uq = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < jF {
		goto bS
	}
	ur = m.G5
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = jG
	if jG != 0 {
		goto bS
	}
	us = m.G5
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
bS:
	jH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jH {
		goto bT
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jI
	if jI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bT:
	ut = m.G31
	if l == ut {
		goto bU
	}
	uu = m.G30
	if l == uu {
		goto bU
	}
	uv = m.G5
	if l != uv {
		goto fn
	}
bU:
	uw = m.G31
	mH = base.B2i32(l == uw)
	goto bG
bV:
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
	l = jD
	f = jE
	goto o
fo:
	jx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jx {
		goto bW
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jy
	if jy != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bW:
	um = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(um)+112))
	a6 = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if a6 != 0 {
		goto fp
	}
	pB = 0
	goto bw
ev:
	ir = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ir {
		goto bX
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = is
	if is != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bX:
	if k == p {
		dG = 1
		goto aF
	}
	ty = *(*int32)(unsafe.Add(a, uint32(k)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+84))
	if -1 < tz {
		goto aG
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if tA&64 == 0 {
		goto aG
	}
	tB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	it = *(*int32)(unsafe.Add(a, uint32(tB)+84))
	if -1 < it {
		goto bY
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if tC&64 == 0 {
		goto bY
	}
	iu = 1
	if k == p {
		ck = iu
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if e7 == 0 {
		goto fq
	}
	iv = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if 1 <= iv {
		goto fr
	}
	iz = 0
fs:
	dG = iz
aF:
	iH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iH {
		goto bZ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iI
	if iI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bZ:
	if a3 == 0 {
		goto b0
	}
	tL = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if tL == aB {
		goto b0
	}
	tM = m.Env.PyException_SetTraceback(m, a3, aB)
	a = m.M
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = a3
	if dH == 0 {
		goto aH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aH:
	if k == 0 {
		goto aI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iL {
		goto aI
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	if iM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	if aB == 0 {
		goto aJ
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iN {
		goto aJ
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iO
	if iO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	if dG == cm {
		bk = cm
		bl = a2
		bm = t
		goto g
	}
	iP = m.G1
	Fn7966(m, iP+6701, a2, iP+1698)
	a = m.M
	Fn8126(m, a0, b+280, b+276, b+284)
	a = m.M
	tN = m.G5
	iQ = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < iQ {
		goto ft
	}
	tO = m.G5
	*(*int32)(unsafe.Add(a, uint32(tO))) = iQ + 1
ft:
	if t == 0 {
		goto aK
	}
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto aK
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	tP = m.G5
	bE = 0
	dI = 2051
	a4 = Fn8133(m, h, bE, bE)
	a = m.M
	if a4 == bE {
		bk = bE
		bl = dI
		bm = tP
		goto g
	}
	iT = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[249])))
	fi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[263])))
	tR = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fi, tR)
	a = m.M
	if cn == 0 {
		goto fu
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iU {
		bg = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iU + 1
	bg = cn
b1:
	iX = 0
	iY = m.Env.PySequence_Contains(m, bg, a4)
	a = m.M
	tX = m.G5
	if iX <= iY {
		goto fv
	}
	iZ = 0
	aO = bg
	aP = iX
	aQ = dI
	aR = iZ
	aS = iZ
	aT = a4
	aU = tX
	goto d
aG:
	tK = m.Env.PyErr_GivenExceptionMatches(m, k, p)
	a = m.M
	dG = tK
	goto aF
bY:
	if it&67108864 == 0 {
		goto aG
	}
	fb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= fb {
		goto fw
	}
	fh = 0
b2:
	dG = fh
	goto aF
p:
	iz = ck
	goto fs
fq:
	fa = k
fx:
	if fa == 0 {
		goto fy
	}
	iy = *(*int32)(unsafe.Add(a, uint32(fa)+128))
	if iy != p {
		fa = iy
		goto fx
	}
	ck = iu
	goto p
fr:
	e8 = e7 + 16
	e9 = iv + -1
fz:
	iw = *(*int32)(unsafe.Add(a, uint32(e8)))
	ix = base.B2i32(iw == p)
	if iw == p {
		ck = ix
		goto p
	}
	if e9 != 0 {
		e8 = e8 + 4
		e9 = e9 + -1
		goto fz
	}
	ck = ix
	goto p
fy:
	tD = m.G14
	ck = base.B2i32(p == tD)
	goto p
fw:
	fc = p + 16
	iA = fb
fA:
	tE = *(*int32)(unsafe.Add(a, uint32(fc)))
	if k == tE {
		goto fB
	}
	iB = iA + -1
	if iB != 0 {
		fc = fc + 4
		iA = iB
		goto fA
	}
	fd = 0
fC:
	bD = *(*int32)(unsafe.Add(a, uint32(p+16+fd<<2)))
	tF = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+84))
	if -1 < tG {
		goto q
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if tH&64 == 0 {
		goto q
	}
	dF = 1
	if k == bD {
		cl = dF
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fe == 0 {
		goto fD
	}
	iC = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	if iC < 1 {
		goto q
	}
	ff = fe + 16
	iD = iC
fE:
	tI = *(*int32)(unsafe.Add(a, uint32(ff)))
	if tI == bD {
		cl = dF
		goto r
	}
	iE = iD + -1
	if iE == 0 {
		goto q
	}
	ff = ff + 4
	iD = iE
	goto fE
fB:
	fh = 1
	goto b2
r:
	fh = cl
	goto b2
fF:
	cl = 0
	goto r
q:
	iG = fd + 1
	if iG != fb {
		fd = iG
		goto fC
	}
	goto fF
fD:
	fg = k
fG:
	if fg == 0 {
		goto fH
	}
	iF = *(*int32)(unsafe.Add(a, uint32(fg)+128))
	if iF != bD {
		fg = iF
		goto fG
	}
	cl = dF
	goto r
fH:
	tJ = m.G14
	if bD == tJ {
		cl = dF
		goto r
	}
	goto q
fu:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto fI
	}
	tS = m.G11
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.G5
	tV = m.Env.PyErr_GivenExceptionMatches(m, iV, tT)
	a = m.M
	if tV == 0 {
		bV = bE
		bW = dI
		bX = a4
		bY = tU
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fI:
	tW = m.G5
	iW = Fn7969(m, fi)
	a = m.M
	if iW == 0 {
		bV = bE
		bW = dI
		bX = a4
		bY = tW
		goto k
	}
	bg = iW
	goto b1
fv:
	i0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i0 {
		goto b3
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i1
	if i1 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b3:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i2 {
		goto b4
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i3
	if i3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b4:
	if iY != 1 {
		goto e5
	}
	i4 = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[249])))
	fj = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[264])))
	tZ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, tY, fj, tZ)
	a = m.M
	if co == 0 {
		goto fJ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i5 {
		aD = co
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i5 + 1
	aD = co
b5:
	t5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	t6 = m.G43
	if t5 == t6 {
		goto fK
	}
	jc = -2147483647
	cp = aD
	bF = 0
	jd = I
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bF
	i = Fn7958(m, cp, jd, jc)
	a = m.M
	if bF == 0 {
		goto aL
	}
	je = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < je {
		goto aL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aL:
	jg = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jg {
		goto b6
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jh
	if jh != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
b6:
	t7 = m.G5
	bh = 0
	a5 = 2052
	if i == bh {
		bk = bh
		bl = a5
		bm = t7
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t8 = m.G21
	if ji == t8 {
		goto fM
	}
	t9 = m.G20
	if ji != t9 {
		goto fN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jj != 2 {
		cq = jj
		goto b7
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jl {
		jm = jk
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jl + 1
	ua = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jm = ua
fO:
	fm = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if jn <= 1073741823 {
		fp = fm
		jt = jn
		ju = dJ
		goto b8
	}
	cr = fm
	cs = dJ
b9:
	jv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jv {
		l = cr
		f = cs
		goto o
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jw
	if jw == 0 {
		jC = i
		jD = cr
		jE = cs
		goto bV
	}
	l = cr
	f = cs
	goto o
fJ:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto fP
	}
	t0 = m.G11
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.G5
	t3 = m.Env.PyErr_GivenExceptionMatches(m, i6, t1)
	a = m.M
	if t3 == 0 {
		pG = t2
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	t4 = m.G5
	i7 = Fn7969(m, fj)
	a = m.M
	if i7 == 0 {
		pG = t4
		goto bv
	}
	aD = i7
	goto b5
fK:
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < i8 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = i8 + 1
fQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < i9 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = i9 + 1
fR:
	ja = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ja {
		goto ca
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jb
	if jb != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ca:
	jc = 2
	cp = fk
	bF = fl
	jd = b + 264
	goto fL
fN:
	ul = m.G5
	P = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if P != 0 {
		goto fo
	}
	ct = i
	cu = bh
	cv = a5
	cw = ul
	goto v
b8:
	*(*int32)(unsafe.Add(a, uint32(fp))) = jt + 1
	cr = fp
	cs = ju
	goto b9
fS:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jr {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jr + 1
fT:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741824 <= js {
		cr = fo
		cs = dK
		goto b9
	}
	fp = fo
	jt = js
	ju = dK
	goto b8
b7:
	if cq < 3 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	ub = m.G1
	uc = m.G25
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, ub+98363, b+128)
	a = m.M
	uf = m.G5
	ct = i
	cu = bh
	cv = a5
	cw = uf
	goto v
fM:
	jo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jo == 2 {
		goto fS
	}
	cq = jo
	goto b7
fU:
	fn = 0
	ug = m.G5
	if cq < fn {
		ct = i
		cu = fn
		cv = a5
		cw = ug
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	jp = m.G1
	if cq == 1 {
		goto fV
	}
	jq = 24710
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jp + jq
	uh = m.G25
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = m.Env.PyErr_Format(m, ui, jp+49421, b+144)
	a = m.M
	uk = m.G5
	ct = i
	cu = fn
	cv = a5
	cw = uk
	goto v
fV:
	jq = 98896
	goto fW
fp:
	cx = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if cx == 0 {
		pB = 1
		goto bw
	}
	jz = 0
	un = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	uo = Fn8223(m, un, 2)
	a = m.M
	up = m.G5
	if !(jz <= uo) {
		aO = jz
		aP = 0
		aQ = a5
		aR = P
		aS = a6
		aT = cx
		aU = up
		goto d
	}
	jA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jA {
		l = cx
		f = a6
		goto o
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jB
	if jB != 0 {
		l = cx
		f = a6
		goto o
	}
	jC = P
	jD = cx
	jE = a6
	goto bV
fn:
	jJ = 0
	jK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if jJ <= jK {
		mH = jK
		goto bG
	}
	c5 = 2053
	c6 = jJ
	goto n
bK:
	mG = 0
	bZ = mG
	b0 = mE
	b1 = bi
	b2 = mG
	b3 = mF
	goto j
e6:
	jT = 0
	uL = m.Env.PyObject_RichCompare(m, q, jN, int32(2))
	a = m.M
	jU = Fn8148(m, uL)
	a = m.M
	uM = m.G5
	if jT <= jU {
		dL = jU
		goto aD
	}
	bZ = q
	b0 = jL
	b1 = 0
	b2 = jT
	b3 = uM
	goto j
e8:
	if fs == 0 {
		goto fX
	}
	if cy&64 != 0 {
		goto fY
	}
	jR = 28
fZ:
	jS = q + jR
f0:
	uK = *(*int32)(unsafe.Add(a, uint32(jS)))
	cz = uK
	goto C
e9:
	uH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(uH))))
	cz = uI
	goto C
e7:
	if fs == 0 {
		goto f1
	}
	if cy&64 != 0 {
		goto f2
	}
	jQ = 28
f3:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(q+jQ))))
	cz = uE
	goto C
fa:
	jP = 20
	goto fb
f1:
	uF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(uF))))
	cz = uG
	goto C
f2:
	jQ = 20
	goto f3
fX:
	uJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jS = uJ
	goto f0
fY:
	jR = 20
	goto fZ
cb:
	bZ = v
	b0 = cA
	b1 = bi
	b2 = 0
	b3 = mD
	goto j
fc:
	kv = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[249])))
	fw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[253])))
	vj = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, vi, fw, vj)
	a = m.M
	if cD == 0 {
		goto f4
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kw {
		aG = cD
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kw + 1
	aG = cD
cc:
	vp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vq = m.G43
	if vp == vq {
		goto f5
	}
	cE = aG
	bH = 0
	kD = -2147483646
	kE = I
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vs
	j = Fn7958(m, cE, kE, kD)
	a = m.M
	if bH == 0 {
		goto aM
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kF {
		goto aM
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kG
	if kG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aM:
	kH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kH {
		goto cd
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kI
	if kI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cd:
	vt = m.G5
	bI = 0
	bJ = 2068
	if j == bI {
		bk = bI
		bl = bJ
		bm = vt
		goto g
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vu = m.G21
	if kJ == vu {
		goto f7
	}
	vv = m.G20
	if kJ != vv {
		goto f8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kK != 2 {
		cF = kK
		goto ce
	}
	kL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kM {
		kN = kL
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kM + 1
	vw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kN = vw
f9:
	fz = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(fz)))
	if kO <= 1073741823 {
		kU = kO
		fC = fz
		kV = dO
		goto cf
	}
	cG = fz
	cH = dO
cg:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		am = cG
		L = cH
		goto E
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX == 0 {
		k3 = cG
		k4 = cH
		k5 = j
		goto ch
	}
	am = cG
	L = cH
E:
	if g == 0 {
		goto aN
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k6 {
		goto aN
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k7
	if k7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	k8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k8 {
		goto ci
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = k9
	if k9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ci:
	la = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[249])))
	fE = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[254])))
	vN = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, vM, fE, vN)
	a = m.M
	if cJ == 0 {
		goto ga
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lb {
		an = cJ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lb + 1
	an = cJ
cj:
	vT = m.G5
	fF = 2071
	bL = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bL != 0 {
		goto gb
	}
	fG = 0
	ab = am
	ac = an
	ad = bI
	ae = L
	af = fF
	ag = fG
	ah = fG
	ai = fG
	aj = vT
	goto f
fd:
	uQ = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	v = uQ
	goto fe
ff:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto gc
	}
	uU = m.G11
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.G5
	uX = m.Env.PyErr_GivenExceptionMatches(m, j1, uV)
	a = m.M
	if uX == 0 {
		mD = uW
		goto cb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gc:
	uY = m.G5
	j2 = Fn7969(m, ft)
	a = m.M
	if j2 == 0 {
		mD = uY
		goto cb
	}
	aE = j2
	goto bN
fg:
	u2 = m.Env.PyObject_GetAttr(m, aE, j3)
	a = m.M
	aF = u2
	goto fh
fi:
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < j7 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = j7 + 1
gd:
	j8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < j8 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = j8 + 1
ge:
	j9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j9 {
		goto ck
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ka
	if ka != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	cC = fu
	bG = fv
	kb = 2
	kc = b + 264
	goto fj
gf:
	ko = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	goto D
cl:
	kn = 0
	aO = kn
	aP = v
	aQ = cA
	aR = kl
	aS = kn
	aT = al
	aU = km
	goto d
fk:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	kk = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vf, b+264, int32(-2147483646), kk)
	a = m.M
	vg = m.G5
	if dN != 0 {
		goto gf
	}
	kl = kk
	km = vg
	goto cl
bQ:
	kj = 0
	vc = m.Env.PyList_Append(m, v, al)
	a = m.M
	vd = m.G5
	if vc < kj {
		kl = kj
		km = vd
		goto cl
	}
	goto D
fm:
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kt
	ku = m.G5
	if kt == 0 {
		ea = h
		eb = ku
		ec = g
		ed = al
		goto z
	}
	S = h
	T = ku
	U = g
	goto c
cm:
	mC = 0
	bZ = mC
	b0 = 2068
	b1 = bi
	b2 = mC
	b3 = mB
	goto j
f4:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		goto gg
	}
	vk = m.G11
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.G5
	vn = m.Env.PyErr_GivenExceptionMatches(m, kx, vl)
	a = m.M
	if vn == 0 {
		mB = vm
		goto cm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	vo = m.G5
	ky = Fn7969(m, fw)
	a = m.M
	if ky == 0 {
		mB = vo
		goto cm
	}
	aG = ky
	goto cc
f5:
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kz {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = kz + 1
gh:
	kA = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kA {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = kA + 1
gi:
	kB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kB {
		goto cn
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kC
	if kC != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	cE = fx
	bH = fy
	kD = 3
	kE = b + 264
	goto f6
co:
	aO = bK
	aP = mx
	aQ = bJ
	aR = my
	aS = mz
	aT = 0
	aU = mA
	goto d
cp:
	mr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mr {
		goto cq
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ms
	if ms != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cq:
	wB = m.G5
	wC = Fn8220(m)
	a = m.M
	if wC != 0 {
		mv = wB
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mq
	mt = m.G1
	if bK != 0 {
		goto gk
	}
	mu = 24710
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mt + mu
	wD = m.G25
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, mt+49421, b+208)
	a = m.M
	wG = m.G5
	mv = wG
gj:
	mw = 0
	mx = 0
	my = mw
	mz = mw
	mA = mv
	goto co
ch:
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
	am = k3
	L = k4
	goto E
f8:
	vH = m.G5
	Q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Q == 0 {
		bV = bI
		bW = bJ
		bX = j
		bY = vH
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kY {
		goto cr
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kZ
	if kZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cr:
	vI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(vI)+112))
	bK = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if bK != 0 {
		goto gm
	}
	mq = 0
	goto cp
cf:
	*(*int32)(unsafe.Add(a, uint32(fC))) = kU + 1
	cG = fC
	cH = kV
	goto cg
gn:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kS {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kS + 1
gp:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741824 <= kT {
		cG = fB
		cH = dP
		goto cg
	}
	kU = kT
	fC = fB
	kV = dP
	goto cf
ce:
	if cF < 3 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	vx = m.G1
	vy = m.G25
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = m.Env.PyErr_Format(m, vz, vx+98363, b+176)
	a = m.M
	vB = m.G5
	bV = bI
	bW = bJ
	bX = j
	bY = vB
	goto k
f7:
	kP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kP == 2 {
		goto gn
	}
	cF = kP
	goto ce
gq:
	fA = 0
	vC = m.G5
	if cF < fA {
		bV = fA
		bW = bJ
		bX = j
		bY = vC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cF
	kQ = m.G1
	if cF == 1 {
		goto gr
	}
	kR = 24710
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kQ + kR
	vD = m.G25
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = m.Env.PyErr_Format(m, vE, kQ+49421, b+192)
	a = m.M
	vG = m.G5
	bV = fA
	bW = bJ
	bX = j
	bY = vG
	goto k
gr:
	kR = 98896
	goto gs
gm:
	cI = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cI == 0 {
		mq = 1
		goto cp
	}
	k0 = 0
	vJ = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	vK = Fn8223(m, vJ, 2)
	a = m.M
	vL = m.G5
	if !(k0 <= vK) {
		mx = cI
		my = Q
		mz = k0
		mA = vL
		goto co
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k1 {
		am = cI
		L = bK
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k2
	if k2 != 0 {
		am = cI
		L = bK
		goto E
	}
	k3 = cI
	k4 = bK
	k5 = Q
	goto ch
cs:
	ab = am
	ac = 0
	ad = mk
	ae = L
	af = ml
	ag = mm
	ah = mn
	ai = mo
	aj = mp
	goto f
ct:
	mj = 0
	mk = mf
	ml = mg
	mm = mh
	mn = mj
	mo = mj
	mp = mi
	goto cs
cu:
	mf = bI
	mg = 2071
	mh = 0
	mi = me
	goto ct
ga:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto gt
	}
	vO = m.G11
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.G5
	vR = m.Env.PyErr_GivenExceptionMatches(m, lc, vP)
	a = m.M
	if vR == 0 {
		me = vQ
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	vS = m.G5
	ld = Fn7969(m, fE)
	a = m.M
	if ld == 0 {
		me = vS
		goto cu
	}
	an = ld
	goto cj
gb:
	le = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < le {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = le + 1
gu:
	vU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(vU))) = L
	vV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vW = m.G43
	if vV == vW {
		goto gv
	}
	cK = an
	bM = 0
	lj = I
	lk = -2147483647
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM
	ao = Fn7958(m, cK, lj, lk)
	a = m.M
	if bM == 0 {
		goto aO
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ll {
		goto aO
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lm
	if lm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aO:
	ln = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ln {
		goto cv
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lo
	if lo != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cv:
	lp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lp {
		goto cw
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lq
	if lq != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cw:
	vX = m.G5
	dQ = 0
	if ao == dQ {
		mc = fF
		md = vX
		goto cx
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vZ = m.G20
	if vY != vZ {
		goto gx
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lr <= dR {
		goto cy
	}
	if dR <= lr>>1 {
		goto cy
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ls {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ls + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v0+dR<<2))) = ao
F:
	lz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lz {
		goto cz
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lA
	if lA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cz:
	v6 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[255])))
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(v7)+72))
	if lC == 0 {
		goto gz
	}
	v8 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, c, lB)
	a = m.M
	w = v8
gA:
	wa = m.G5
	cL = 2072
	if w == 0 {
		mc = cL
		md = wa
		goto cx
	}
	lD = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[249])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[256])))
	wc = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wb, fJ, wc)
	a = m.M
	if cM == 0 {
		goto gB
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lE {
		aH = cM
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lE + 1
	aH = cM
cA:
	wi = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[257])))
	wj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wj)+72))
	if lI == 0 {
		goto gC
	}
	wk = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aH, lH)
	a = m.M
	aI = wk
gD:
	wm = m.G5
	if aI == 0 {
		dV = aH
		dW = cL
		dX = dQ
		dY = w
		dZ = wm
		goto aP
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lJ {
		goto cB
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lK
	if lK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cB:
	wn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	wo = m.G43
	if wn == wo {
		goto gE
	}
	bN = 0
	cN = aI
	lP = -2147483647
	lQ = I
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = wq
	ap = Fn7958(m, cN, lQ, lP)
	a = m.M
	if bN == 0 {
		goto aQ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lR {
		goto aQ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lS
	if lS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aQ:
	lT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lT {
		goto cC
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lU
	if lU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cC:
	wr = m.G5
	if ap != 0 {
		goto gG
	}
	lV = 0
	dV = lV
	dW = cL
	dX = lV
	dY = w
	dZ = wr
aP:
	mk = dV
	ml = dW
	mm = dX
	mn = 0
	mo = dY
	mp = dZ
	goto cs
gv:
	fH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lf {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lf + 1
gH:
	lg = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < lg {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = lg + 1
gI:
	lh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lh {
		goto cD
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = li
	if li != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cD:
	cK = fH
	bM = fI
	lj = b + 264
	lk = 2
	goto gw
cx:
	mf = 0
	mg = mc
	mh = dQ
	mi = md
	goto ct
gJ:
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lx {
		goto F
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ly
	if ly != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto F
cE:
	dV = lv
	dW = fF
	dX = 0
	dY = ao
	dZ = lw
	goto aP
gx:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	lu = 0
	dS = m.Env.PyObject_VectorcallMethod(m, v4, b+264, int32(-2147483646), lu)
	a = m.M
	v5 = m.G5
	if dS != 0 {
		goto gJ
	}
	lv = lu
	lw = v5
	goto cE
cy:
	lt = 0
	v1 = m.Env.PyList_Append(m, c, ao)
	a = m.M
	v2 = m.G5
	if v1 < lt {
		lv = lt
		lw = v2
		goto cE
	}
	goto F
gz:
	v9 = m.Env.PyObject_GetAttr(m, c, lB)
	a = m.M
	w = v9
	goto gA
cF:
	dV = 0
	dW = cL
	dX = dQ
	dY = w
	dZ = mb
	goto aP
gB:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF == 0 {
		goto gK
	}
	wd = m.G11
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.G5
	wg = m.Env.PyErr_GivenExceptionMatches(m, lF, we)
	a = m.M
	if wg == 0 {
		mb = wf
		goto cF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gK:
	wh = m.G5
	lG = Fn7969(m, fJ)
	a = m.M
	if lG == 0 {
		mb = wh
		goto cF
	}
	aH = lG
	goto cA
gC:
	wl = m.Env.PyObject_GetAttr(m, aH, lH)
	a = m.M
	aI = wl
	goto gD
gE:
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < lL {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = lL + 1
gL:
	lM = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lM {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = lM + 1
gM:
	lN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lN {
		goto cG
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lO
	if lO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cG:
	bN = fL
	cN = fK
	lP = 2
	lQ = b + 264
	goto gF
gG:
	ws = *(*int32)(unsafe.Add(a, uint32(w)+4))
	wt = m.G20
	if ws != wt {
		goto gN
	}
	lW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if lW <= dT {
		goto cH
	}
	if dT <= lW>>1 {
		goto cH
	}
	lX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lX {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lX + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dT + 1
	wu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(wu+dT<<2))) = ap
G:
	l6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < l6 {
		goto cI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = l7
	if l7 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cI:
	l8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	wA = m.G5
	if l8 <= 1073741823 {
		goto gP
	}
	S = am
	T = wA
	U = L
	goto c
gQ:
	l4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < l4 {
		goto G
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = l5
	if l5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto G
cJ:
	l3 = 0
	ab = am
	ac = ap
	ad = l1
	ae = L
	af = cL
	ag = l3
	ah = l3
	ai = w
	aj = l2
	goto f
gN:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = w
	lZ = 0
	dU = m.Env.PyObject_VectorcallMethod(m, wy, b+264, int32(-2147483646), lZ)
	a = m.M
	wz = m.G5
	if dU != 0 {
		goto gQ
	}
	l1 = lZ
	l2 = wz
	goto cJ
cH:
	lY = 0
	wv = m.Env.PyList_Append(m, w, ap)
	a = m.M
	ww = m.G5
	if wv < lY {
		l1 = lY
		l2 = ww
		goto cJ
	}
	goto G
gP:
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = l9
	ma = m.G5
	if l9 != 0 {
		S = am
		T = ma
		U = L
		goto c
	}
	ea = am
	eb = ma
	ec = L
	ed = ap
	goto z
gk:
	mu = 98896
	goto gl
eZ:
	nw = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[249])))
	fT = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[253])))
	xp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, xo, fT, xp)
	a = m.M
	if cT == 0 {
		goto gR
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nx {
		aL = cT
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nx + 1
	aL = cT
cK:
	xt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	xu = m.G43
	if xt == xu {
		goto gS
	}
	bP = 0
	cU = aL
	nE = -2147483646
	nF = I
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bP
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xw
	x = Fn7958(m, cU, nF, nE)
	a = m.M
	if bP == 0 {
		goto aR
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nG {
		goto aR
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nH
	if nH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aR:
	nI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nI {
		goto cL
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nJ
	if nJ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cL:
	bj = 0
	cV = 2058
	if x == bj {
		c5 = cV
		c6 = bj
		goto n
	}
	nK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xx = m.G21
	if nK == xx {
		goto gU
	}
	xy = m.G20
	if nK != xy {
		goto gV
	}
	nL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nL != 2 {
		cW = nL
		goto cM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nN {
		nO = nM
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = nN + 1
	xz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	nO = xz
gW:
	fW = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(fW)))
	if nP <= 1073741823 {
		fZ = fW
		nV = nP
		nW = d5
		goto cN
	}
	cX = fW
	cY = d5
cO:
	nX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nX {
		ar = cX
		G = cY
		goto H
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nY
	if nY == 0 {
		n4 = cX
		n5 = cY
		n6 = x
		goto cP
	}
	ar = cX
	G = cY
H:
	if g == 0 {
		goto aS
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n7 {
		goto aS
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n8
	if n8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aS:
	n9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n9 {
		goto cQ
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oa
	if oa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cQ:
	xK = m.G5
	if f == xK {
		goto I
	}
	f3 = 2060
	a8 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if a8 != 0 {
		goto gX
	}
	em = 0
	en = f3
	eo = bj
	goto x
eT:
	mQ = 0
	wU = m.Env.PyObject_RichCompare(m, r, mK, int32(2))
	a = m.M
	mR = Fn8148(m, wU)
	a = m.M
	if mQ <= mR {
		d0 = mR
		goto aC
	}
	fN = 0
	c7 = r
	c8 = fN
	c9 = mI
	da = fN
	db = mQ
	dc = fN
	goto m
eV:
	if fM == 0 {
		goto gY
	}
	if cP&64 != 0 {
		goto gZ
	}
	mO = 28
g0:
	mP = r + mO
g1:
	wT = *(*int32)(unsafe.Add(a, uint32(mP)))
	cQ = wT
	goto A
eW:
	wQ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(wQ))))
	cQ = wR
	goto A
eU:
	if fM == 0 {
		goto g2
	}
	if cP&64 != 0 {
		goto g3
	}
	mN = 28
g4:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(r+mN))))
	cQ = wN
	goto A
eX:
	mM = 20
	goto eY
g2:
	wO = *(*int32)(unsafe.Add(a, uint32(r)+28))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(wO))))
	cQ = wP
	goto A
g3:
	mN = 20
	goto g4
gY:
	wS = *(*int32)(unsafe.Add(a, uint32(r)+28))
	mP = wS
	goto g1
gZ:
	mO = 20
	goto g0
e0:
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fO = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, w0, b+264, int32(-2147483646), fO)
	a = m.M
	if d2 == fO {
		pu = fO
		goto bz
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mX {
		goto B
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mY
	if mY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto B
bJ:
	mW = 0
	wY = m.Env.PyList_Append(m, c, f)
	a = m.M
	if mW <= wY {
		goto B
	}
	pu = mW
	goto bz
e2:
	w4 = m.Env.PyObject_GetAttr(m, c, mZ)
	a = m.M
	H = w4
	goto e3
e4:
	m1 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[249])))
	fQ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[256])))
	w6 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, w5, fQ, w6)
	a = m.M
	if cR == 0 {
		goto g5
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < m2 {
		aJ = cR
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = m2 + 1
	aJ = cR
cR:
	xa = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[261])))
	xb = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(xb)+72))
	if m6 == 0 {
		goto g6
	}
	xc = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, aJ, m5)
	a = m.M
	aK = xc
g7:
	if aK == 0 {
		gj = bh
		gk = aJ
		goto av
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m7 {
		goto cS
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m8
	if m8 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cS:
	xe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	xf = m.G43
	if xe == xf {
		goto g8
	}
	cS = aK
	bO = 0
	nd = -2147483647
	ne = I
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xh
	aq = Fn7958(m, cS, ne, nd)
	a = m.M
	if bO == 0 {
		goto aT
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nf {
		goto aT
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ng
	if ng != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aT:
	nh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nh {
		goto cT
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ni
	if ni != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cT:
	if aq != 0 {
		goto ha
	}
	nj = 0
	gj = nj
	gk = nj
	goto av
g5:
	m3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m3 == 0 {
		goto hb
	}
	w7 = m.G11
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_GivenExceptionMatches(m, m3, w8)
	a = m.M
	if w9 == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	m4 = Fn7969(m, fQ)
	a = m.M
	if m4 == 0 {
		goto bA
	}
	aJ = m4
	goto cR
g6:
	xd = m.Env.PyObject_GetAttr(m, aJ, m5)
	a = m.M
	aK = xd
	goto g7
g8:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = m9 + 1
hc:
	na = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < na {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = na + 1
hd:
	nb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nb {
		goto cU
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nc
	if nc != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cU:
	cS = fR
	bO = fS
	nd = 2
	ne = b + 264
	goto g9
ha:
	xi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	xj = m.G20
	if xi != xj {
		goto he
	}
	nk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if nk <= d3 {
		goto cV
	}
	if d3 <= nk>>1 {
		goto cV
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nl {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = nl + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d3 + 1
	xk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(xk+d3<<2))) = aq
J:
	ns = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ns {
		goto cW
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nt
	if nt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cW:
	nu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nu {
		S = l
		T = f
		U = g
		goto c
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nv
	if nv == 0 {
		ea = l
		eb = f
		ec = g
		ed = aq
		goto z
	}
	S = l
	T = f
	U = g
	goto c
hg:
	nq = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nq {
		goto J
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nr
	if nr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	goto J
cX:
	np = 0
	c7 = H
	c8 = no
	c9 = fP
	da = np
	db = np
	dc = aq
	goto m
he:
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	nn = 0
	d4 = m.Env.PyObject_VectorcallMethod(m, xn, b+264, int32(-2147483646), nn)
	a = m.M
	if d4 != 0 {
		goto hg
	}
	no = nn
	goto cX
cV:
	nm = 0
	xl = m.Env.PyList_Append(m, H, aq)
	a = m.M
	if xl < nm {
		no = nm
		goto cX
	}
	goto J
gR:
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny == 0 {
		goto hh
	}
	xq = m.G11
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = m.Env.PyErr_GivenExceptionMatches(m, ny, xr)
	a = m.M
	if xs == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hh:
	nz = Fn7969(m, fT)
	a = m.M
	if nz == 0 {
		goto bB
	}
	aL = nz
	goto cK
gS:
	fU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nA {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nA + 1
hi:
	nB = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nB {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nB + 1
hj:
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto cY
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cY:
	bP = fV
	cU = fU
	nE = 3
	nF = b + 264
	goto gT
cP:
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	ar = n4
	G = n5
	goto H
hk:
	nZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nZ {
		goto cZ
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = n0
	if n0 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cZ:
	xH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(xH)+112))
	a7 = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if a7 != 0 {
		goto hl
	}
	po = 0
	goto bC
aU:
	pw = f0
	px = cV
	py = f1
	pz = 0
	pA = x
	goto by
c0:
	f0 = 0
	f1 = bj
	goto aU
gV:
	R = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if R != 0 {
		goto hk
	}
	goto c0
cN:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nV + 1
	cX = fZ
	cY = nW
	goto cO
hm:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < nT {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = nT + 1
hn:
	fY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741824 <= nU {
		cX = fY
		cY = d6
		goto cO
	}
	fZ = fY
	nV = nU
	nW = d6
	goto cN
cM:
	if cW < 3 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	xA = m.G1
	xB = m.G25
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+98363, b+80)
	a = m.M
	goto c0
gU:
	nQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nQ == 2 {
		goto hm
	}
	cW = nQ
	goto cM
ho:
	fX = 0
	if !(fX <= cW) {
		f0 = fX
		f1 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	nR = m.G1
	if cW == 1 {
		goto hp
	}
	nS = 24710
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nR + nS
	xE = m.G25
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	xG = m.Env.PyErr_Format(m, xF, nR+49421, b+96)
	a = m.M
	f0 = fX
	f1 = 0
	goto aU
hp:
	nS = 98896
	goto hq
hl:
	cZ = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if cZ == 0 {
		po = 1
		goto bC
	}
	n1 = 0
	xI = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	xJ = Fn8223(m, xI, 2)
	a = m.M
	if !(n1 <= xJ) {
		c7 = cZ
		c8 = a7
		c9 = cV
		da = 0
		db = R
		dc = n1
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < n2 {
		ar = cZ
		G = a7
		goto H
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = n3
	if n3 != 0 {
		ar = cZ
		G = a7
		goto H
	}
	n4 = cZ
	n5 = a7
	n6 = R
	goto cP
I:
	oi = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[249])))
	f4 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[254])))
	xV = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, xU, f4, xV)
	a = m.M
	if c0 == 0 {
		goto hr
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oj {
		as = c0
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = oj + 1
	as = c0
c1:
	d7 = 2061
	bQ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bQ == 0 {
		em = as
		en = d7
		eo = bj
		goto x
	}
	om = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < om {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = om + 1
hs:
	xZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = G
	x0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	x1 = m.G43
	if x0 == x1 {
		goto ht
	}
	c1 = as
	bR = 0
	or = I
	os = -2147483647
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bR
	Z = Fn7958(m, c1, or, os)
	a = m.M
	if bR == 0 {
		goto aV
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ot {
		goto aV
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ou
	if ou != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aV:
	ov = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ov {
		goto c2
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ow
	if ow != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c2:
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ox {
		goto c3
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oy
	if oy != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
c3:
	c2 = 0
	if Z == c2 {
		pn = d7
		goto bF
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x3 = m.G20
	if x2 != x3 {
		goto hv
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oz <= d8 {
		goto c4
	}
	if d8 <= oz>>1 {
		goto c4
	}
	oA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oA {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = oA + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d8 + 1
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x4+d8<<2))) = Z
K:
	oE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oE {
		goto c5
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oF
	if oF != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c5:
	x8 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[255])))
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(x9)+72))
	if oH == 0 {
		goto hx
	}
	ya = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, c, oG)
	a = m.M
	aa = ya
hy:
	bS = 2062
	if aa == 0 {
		pn = bS
		goto bF
	}
	oI = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[249])))
	f8 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[256])))
	yd = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, yc, f8, yd)
	a = m.M
	if c3 == 0 {
		goto hz
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < oJ {
		aM = c3
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = oJ + 1
	aM = c3
c6:
	yh = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[257])))
	yi = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if oN == 0 {
		goto hA
	}
	yj = m.T0[oN].(func(*base.Module, int32, int32) int32)(m, aM, oM)
	a = m.M
	aN = yj
hB:
	if aN != 0 {
		goto hC
	}
	oO = 0
	ab = ar
	ac = aM
	ad = c2
	ae = G
	af = bS
	ag = oO
	ah = oO
	ai = aa
	aj = f
	goto f
gX:
	ob = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ob {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ob + 1
hD:
	xL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(xL))) = f
	oc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == 0 {
		goto hE
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+8))
	if oe != 0 {
		goto hF
	}
hE:
	xM = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xM
	xN = m.G1
	xO = m.G10
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	xQ = m.Env.PyErr_Format(m, xP, xN+11081, b+64)
	a = m.M
	ei = 0
	ej = f3
	ek = bj
	el = a8
	goto y
hF:
	of = 0
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[266])))
	xT = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, G, xS, a8)
	a = m.M
	if xT < of {
		ge = of
		gf = f3
		gg = a8
		goto aw
	}
	og = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < og {
		goto I
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oh
	if oh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto I
hr:
	ok = m.Env.PyErr_Occurred(m)
	a = m.M
	if ok == 0 {
		goto hG
	}
	xW = m.G11
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_GivenExceptionMatches(m, ok, xX)
	a = m.M
	if xY == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hG:
	ol = Fn7969(m, f4)
	a = m.M
	if ol == 0 {
		goto bE
	}
	as = ol
	goto c1
ht:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	on = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < on {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = on + 1
hH:
	oo = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < oo {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = oo + 1
hI:
	op = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < op {
		goto c7
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oq
	if oq != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c7:
	c1 = f5
	bR = f6
	or = b + 264
	os = 2
	goto hu
hJ:
	yp = Fn8211(m, aa, bU)
	a = m.M
	if yp != -1 {
		goto hK
	}
	ei = bU
	ej = bS
	ek = o1
	el = aa
	goto y
aW:
	ei = 0
	ej = gb
	ek = gc
	el = gd
	goto y
hv:
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	f7 = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, x7, b+264, int32(-2147483646), f7)
	a = m.M
	if d9 == f7 {
		gb = d7
		gc = f7
		gd = Z
		goto aW
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < oC {
		goto K
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = oD
	if oD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto K
c4:
	oB = 0
	x5 = m.Env.PyList_Append(m, c, Z)
	a = m.M
	if oB <= x5 {
		goto K
	}
	gb = d7
	gc = oB
	gd = Z
	goto aW
hx:
	yb = m.Env.PyObject_GetAttr(m, c, oG)
	a = m.M
	aa = yb
	goto hy
hz:
	oK = m.Env.PyErr_Occurred(m)
	a = m.M
	if oK == 0 {
		goto hL
	}
	ye = m.G11
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, oK, yf)
	a = m.M
	if yg == 0 {
		ge = c2
		gf = bS
		gg = aa
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hL:
	oL = Fn7969(m, f8)
	a = m.M
	if oL == 0 {
		ge = c2
		gf = bS
		gg = aa
		goto aw
	}
	aM = oL
	goto c6
hA:
	yk = m.Env.PyObject_GetAttr(m, aM, oM)
	a = m.M
	aN = yk
	goto hB
hC:
	oP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oP {
		goto c8
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = oQ
	if oQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c8:
	yl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ym = m.G43
	if yl == ym {
		goto hM
	}
	bT = 0
	oV = -2147483647
	c4 = aN
	oW = I
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bT
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yo
	bU = Fn7958(m, c4, oW, oV)
	a = m.M
	if bT == 0 {
		goto aX
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oX {
		goto aX
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = oY
	if oY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aX:
	oZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oZ {
		goto c9
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = o0
	if o0 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
c9:
	o1 = 0
	if bU != 0 {
		goto hJ
	}
	gb = bS
	gc = o1
	gd = aa
	goto aW
hM:
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oR {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oR + 1
hO:
	oS = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < oS {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = oS + 1
hP:
	oT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < oT {
		goto da
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = oU
	if oU != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
da:
	bT = ga
	oV = 2
	c4 = f9
	oW = b + 264
	goto hN
hK:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < o2 {
		goto db
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = o3
	if o3 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
db:
	o4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if !(o4 <= 1073741823) {
		S = ar
		T = f
		U = G
		goto c
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = o5
	if o5 != 0 {
		S = ar
		T = f
		U = G
		goto c
	}
	ea = ar
	eb = f
	ec = G
	ed = bU
	goto z
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = po
	pr = m.G1
	if a7 != 0 {
		goto hQ
	}
	ps = 24710
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pr + ps
	yr = m.G25
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, pr+49421, b+112)
	a = m.M
	ep = a7
	eq = cV
	er = gi
	goto w
hQ:
	ps = 98896
	goto hR
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pB
	pE = m.G1
	if a6 != 0 {
		goto hS
	}
	pF = 24710
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pE + pF
	yw = m.G25
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = m.Env.PyErr_Format(m, yx, pE+49421, b+160)
	a = m.M
	gn = 0
	yz = m.G5
	aO = gn
	aP = gl
	aQ = a5
	aR = gn
	aS = a6
	aT = gn
	aU = yz
	goto d
hS:
	pF = 98896
	goto hT
dc:
	zW = m.G31
	if o == zW {
		goto dd
	}
	zX = m.G30
	if o == zX {
		goto dd
	}
	zY = m.G5
	if o != zY {
		goto hU
	}
dd:
	zZ = m.G31
	rP = base.B2i32(o == zZ)
hV:
	if rP == 0 {
		e = o
		F = aX
		t = d
		goto a0
	}
	rQ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[249])))
	gL = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[267])))
	z1 = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, z0, gL, z1)
	a = m.M
	if do == 0 {
		goto hW
	}
	rR = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rR {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = rR + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = do
	aY = do
hY:
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z6 = m.G20
	if z5 != z6 {
		goto hZ
	}
	rU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rU <= eJ {
		goto de
	}
	if eJ <= rU>>1 {
		goto de
	}
	rV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rV {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = rV + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eJ + 1
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z7+eJ<<2))) = aY
L:
	rZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rZ {
		goto df
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = r0
	if r0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
df:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+56))
	if r3 == r1 {
		goto h1
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	if r4 != 0 {
		goto h2
	}
h1:
	Ab = *(*int32)(unsafe.Add(a, uint32(r2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Ab
	Ac = m.G1
	Ad = m.G10
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = m.Env.PyErr_Format(m, Ae, Ac+67404, b)
	a = m.M
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r5
	A = o
	B = r5
	C = aX
	D = 2083
	E = d
	goto a
a9:
	o = n
	aX = V
	goto dc
dg:
	bt = n
	aw = rH
	ax = rI
	bu = c
	bv = V
	bw = rJ
	ay = rK
	az = rL
	aA = rM
	bx = d
	goto h
b:
	eI = 0
	rH = eI
	rI = X
	rJ = Y
	rK = eI
	rL = eI
	rM = eI
	goto dg
dU:
	pT = 0
	pU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if pT <= pU {
		pV = pU
		goto dV
	}
	X = pT
	Y = 2074
	goto b
dW:
	yG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	yH = m.G17
	if yG != yH {
		goto h3
	}
	yI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if yI != 1 {
		goto h4
	}
	dd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gq = dd & 32
	pZ = int32(uint32(dd)>>2) & 7
	if pZ == 1 {
		goto h5
	}
	if pZ != 2 {
		goto h6
	}
	if gq == 0 {
		goto h7
	}
	if dd&64 != 0 {
		goto h8
	}
	p0 = 28
h9:
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+p0))))
	de = yJ
M:
	if de == 44 {
		df = pX
		goto t
	}
h4:
	df = 1
	goto t
h3:
	p4 = 0
	yR = m.Env.PyObject_RichCompare(m, s, pY, int32(3))
	a = m.M
	p5 = Fn8148(m, yR)
	a = m.M
	if p5 < p4 {
		X = p4
		Y = pW
		goto b
	}
	df = p5
	goto t
h6:
	if gq == 0 {
		goto ia
	}
	if dd&64 != 0 {
		goto ib
	}
	p2 = 28
ic:
	p3 = s + p2
id:
	yQ = *(*int32)(unsafe.Add(a, uint32(p3)))
	de = yQ
	goto M
h7:
	yN = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(yN))))
	de = yO
	goto M
h5:
	if gq == 0 {
		goto ie
	}
	if dd&64 != 0 {
		goto ig
	}
	p1 = 28
ih:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(s+p1))))
	de = yK
	goto M
h8:
	p0 = 20
	goto h9
ie:
	yL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(yL))))
	de = yM
	goto M
ig:
	p1 = 20
	goto ih
ia:
	yP = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = yP
	goto id
ib:
	p2 = 20
	goto ic
dX:
	qc = m.Env.PyErr_Occurred(m)
	a = m.M
	if qc == 0 {
		goto dh
	}
	yU = m.G11
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, qc, yV)
	a = m.M
	if yW != 0 {
		goto ii
	}
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qd
	X = qd
	Y = 2077
	goto b
dh:
	gs = Fn7969(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gs
	if gs != 0 {
		a9 = gs
		goto dZ
	}
	X = 0
	Y = 2077
	goto b
ii:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dh
d0:
	eu = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qe {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = qe + 1
ij:
	qf = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qf {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = qf + 1
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ev
	qg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qg {
		goto di
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qh
	if qh != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
di:
	b4 = eu
	dh = ev
	qi = 3
	qj = b + 264
	goto d1
d3:
	W = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if W == 0 {
		X = bn
		Y = ba
		goto b
	}
	qB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qB {
		goto dj
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qC
	if qC != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dj:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gx
	zb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	b5 = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	if b5 == gx {
		qE = gx
		goto il
	}
	qD = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qD
	if qD != 0 {
		goto im
	}
	qE = 1
il:
	qF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qF {
		goto dk
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qG
	if qG != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dk:
	qH = 0
	zc = Fn8220(m)
	a = m.M
	if zc != 0 {
		X = qH
		Y = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qE
	qI = m.G1
	if b5 != 0 {
		goto in
	}
	qJ = 24710
io:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qI + qJ
	zd = m.G25
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = m.Env.PyErr_Format(m, ze, qI+49421, b+48)
	a = m.M
	X = qH
	Y = ba
	goto b
ip:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dj
	qx = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qx {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = qx + 1
iq:
	gv = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gv
	qy = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < qy {
		gw = dj
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = qy + 1
	gw = dj
	goto bd
bc:
	if di < 3 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y4 = m.G1
	y5 = m.G25
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+98363, b+16)
	a = m.M
	X = bn
	Y = ba
	goto b
d2:
	qu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if qu == 2 {
		goto ip
	}
	di = qu
	goto bc
ir:
	gu = 0
	if di < gu {
		X = gu
		Y = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = di
	qv = m.G1
	if di == 1 {
		goto is
	}
	qw = 24710
it:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qv + qw
	y8 = m.G25
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = m.Env.PyErr_Format(m, y9, qv+49421, b+32)
	a = m.M
	X = gu
	Y = ba
	goto b
is:
	qw = 98896
	goto it
im:
	qK = 0
	zg = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	zh = Fn8223(m, zg, 2)
	a = m.M
	if qK <= zh {
		goto iu
	}
	gz = 0
	rH = W
	rI = gz
	rJ = ba
	rK = qK
	rL = gz
	rM = gz
	goto dg
in:
	qJ = 98896
	goto io
iu:
	qL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qL {
		z = b5
		goto ai
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qM
	if qM != 0 {
		z = b5
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = b5
	goto ai
d6:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto dl
	}
	zk = m.G11
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = m.Env.PyErr_GivenExceptionMatches(m, qU, zl)
	a = m.M
	if zm != 0 {
		goto iv
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qV
	qW = qV
iw:
	A = at
	B = qW
	C = z
	D = 2078
	E = d
	goto a
dl:
	gB = Fn7969(m, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gB
	if gB != 0 {
		bo = gB
		goto d8
	}
	qW = bn
	goto iw
iv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dl
ea:
	b7 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qY {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = qY + 1
ix:
	qZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < qZ {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = qZ + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b8
	gC = 2
	gD = b + 264
	q0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < q0 {
		bb = b7
		bp = b8
		ey = gD
		ez = gC
		goto ak
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = q1
	if q1 != 0 {
		bb = b7
		bp = b8
		ey = gD
		ez = gC
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bb = b7
	bp = b8
	ey = gD
	ez = gC
	goto ak
N:
	r9 = at
	sa = 0
	sb = z
	sc = eG
	sd = eH
	se = d
	goto em
eb:
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gE = 0
	eB = m.Env.PyObject_VectorcallMethod(m, zx, b+264, int32(-2147483646), gE)
	a = m.M
	if eB == gE {
		eG = ex
		eH = gE
		goto N
	}
	rb = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < rb {
		goto u
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = rc
	if rc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	goto u
bi:
	ra = 0
	zv = m.Env.PyList_Append(m, c, au)
	a = m.M
	if zv < ra {
		eG = ex
		eH = ra
		goto N
	}
	goto u
ed:
	zB = m.Env.PyObject_GetAttr(m, c, rf)
	a = m.M
	gF = zB
	goto ee
ef:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto dm
	}
	zE = m.G11
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_GivenExceptionMatches(m, rj, zF)
	a = m.M
	if zG != 0 {
		goto iz
	}
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rk
	A = at
	B = rk
	C = z
	D = bq
	E = d
	goto a
dm:
	gH = Fn7969(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gH
	if gH == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	br = gH
	goto eh
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dm
ei:
	zK = m.Env.PyObject_GetAttr(m, br, rl)
	a = m.M
	aV = zK
	goto ej
ek:
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	rq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rq {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = rq + 1
iA:
	rr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rr {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr + 1
iB:
	gI = 2
	gJ = b + 264
	rs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rs {
		bc = dn
		bs = dm
		eC = gI
		eD = gJ
		goto am
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rt
	if rt != 0 {
		bc = dn
		bs = dm
		eC = gI
		eD = gJ
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bc = dn
	bs = dm
	eC = gI
	eD = gJ
	goto am
el:
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	zQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	zR = m.G20
	if zQ != zR {
		goto iC
	}
	ry = *(*int32)(unsafe.Add(a, uint32(av)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if ry <= eE {
		goto dn
	}
	if eE <= ry>>1 {
		goto dn
	}
	rz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rz {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = rz + 1
iD:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eE + 1
	zS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(zS+eE<<2))) = aW
O:
	rD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rD {
		goto do
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rE
	if rE != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	rF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rF {
		goto dp
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rG
	if rG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	o = at
	aX = z
	goto dc
iC:
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
	gK = 0
	eF = m.Env.PyObject_VectorcallMethod(m, zV, b+264, int32(-2147483646), gK)
	a = m.M
	if eF == gK {
		eG = bq
		eH = gK
		goto N
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rB {
		goto O
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rC
	if rC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	goto O
dn:
	rA = 0
	zT = m.Env.PyList_Append(m, av, aW)
	a = m.M
	if zT < rA {
		eG = bq
		eH = rA
		goto N
	}
	goto O
hU:
	rN = 0
	rO = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if rN <= rO {
		rP = rO
		goto hV
	}
	A = o
	B = rN
	C = aX
	D = 2081
	E = d
	goto a
hW:
	rS = m.Env.PyErr_Occurred(m)
	a = m.M
	if rS == 0 {
		goto dq
	}
	z2 = m.G11
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = m.Env.PyErr_GivenExceptionMatches(m, rS, z3)
	a = m.M
	if z4 != 0 {
		goto iE
	}
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = rT
	A = o
	B = rT
	C = aX
	D = 2082
	E = d
	goto a
dq:
	gM = Fn7969(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gM
	if gM != 0 {
		aY = gM
		goto hY
	}
	A = o
	B = 0
	C = aX
	D = 2082
	E = d
	goto a
iE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dq
dr:
	goto eq
hZ:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gN = 0
	eK = m.Env.PyObject_VectorcallMethod(m, Aa, b+264, int32(-2147483646), gN)
	a = m.M
	if eK == gN {
		r8 = gN
		goto dr
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rX {
		goto L
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rY
	if rY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
	goto L
de:
	rW = 0
	z8 = m.Env.PyList_Append(m, c, aY)
	a = m.M
	if rW <= z8 {
		goto L
	}
	r8 = rW
	goto dr
h2:
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[268])))
	gO = m.T0[r4].(func(*base.Module, int32, int32) int32)(m, o, Ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gO
	if gO == 0 {
		A = o
		B = 0
		C = aX
		D = 2083
		E = d
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r6 {
		goto ds
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = r7
	if r7 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	e = gO
	F = aX
	t = d
	goto a0
}
