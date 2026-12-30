//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p16"
	"unsafe"
)

func Fn7792(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, e, f, o, p, g, q, c, r, h, s, i, t, u, d int32
	var v, j, w, x, k, l int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c < 1073741824 {
		goto e
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
b:
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
c:
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	v = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j {
		goto f
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = j + 1
f:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	return d
a:
	Fn7769(m, b)
	a = m.M
	k = 0
	Fn7769(m, k)
	a = m.M
	l = m.G1
	Fn7795(m, l+77596, 31, l+1337)
	a = m.M
	return k
g:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 2
	if 1073741821 < c {
		goto c
	}
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 3
	goto c
e:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 1
	if c != 1073741823 {
		goto g
	}
	goto b
	goto b
}
func Fn8604(m *base.Module, l0 int32) int32 {
	a := m.M
	var Gu, b, Gv, lO, Gw, Gx, Gy, lP, lQ, hC, jr, lR, lS, lT, lU, lV int32
	var lW, js, Gz, GA, GB, GC, jt, lX, ju, lY, GD, lZ, jv, GE, l1, GF int32
	var l2, l3, l4, l5, l6, l7, l8, jw, aA, e1, l9, ma, jx, GG, GH, dn int32
	var hD, cq, GI, GJ, mb, mc, GK, md, me, jy, e2, GL, GM, jz, hE, jA int32
	var jB, hF, hG, jC, jD, hH, jE, GN, mf, mg, hI, GO, hJ, mh, mi, GP int32
	var mj, mk, jF, hK, ml, GQ, mm, mn, jG, jH, mo, mp, mq, mr, ms, jI int32
	var mt, GR, GS, GT, mu, do, GU, mv, hL, GV, mw, GW, mx, GX, my, GY int32
	var mz, e3, mA, mB, mC, mD, GZ, G4, mE, G9, Ha, Hb, jJ, Hc, mF, Hd int32
	var He, Hf, jK, Hg, Hh, Hi, Hj, jL, Hk, Hl, mG, Hm, Hn, Ho, Hp, Hq int32
	var Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, hM, HC, HD, dp, mH int32
	var HE, HF, HG, mI, mJ, hN, HH, HI, dq, mK, HJ, HK, HL, mL, mM, mN int32
	var HM, mO, HN, cr, mP, HO, mQ, dr, mR, HP, HQ, HR, mS, mT, mU, mV int32
	var mW, HS, mX, HT, cs, mY, HU, mZ, ds, m0, HV, HW, HX, m1, m2, m3 int32
	var m4, m5, HY, m6, HZ, ct, m7, H0, m8, dt, m9, H1, H2, H3, na, nb int32
	var nc, nd, ne, H4, nf, H5, cu, ng, H6, nh, du, ni, H7, H8, H9, nj int32
	var nk, nl, nm, nn, Ia, hO, Ib, cv, no, Ic, np, dv, nq, Id, Ie, If int32
	var nr, ns, nt, nu, hP, Ig, Ih, Ii, Ij, aB, jM, nv, nw, dw, nx, dx int32
	var ny, Ik, Il, Im, nz, nA, dy, nB, In, Io, Ip, nC, nD, dz, nE, Iq int32
	var Ir, Is, nF, nG, nH, nI, W, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB int32
	var IC, ID, IE, IF, IG, IH, dA, ag, II, IJ, IK, IL, IM, IN, IO, IP int32
	var IQ, IR, IS, IT, IU, IV, jN, nJ, dB, IW, IX, IY, nK, nL, nM, nN int32
	var nO, nP, IZ, w, I0, cw, nQ, I1, nR, dC, nS, I2, I3, I4, nT, nU int32
	var nV, nW, hQ, I5, I6, I7, X, hR, nX, nY, nZ, bU, n0, dD, n1, I8 int32
	var I9, Ja, n2, n3, dE, n4, Jb, Jc, Jd, n5, n6, dF, n7, Je, Jf, Jg int32
	var n8, n9, dG, oa, Jh, Ji, Jj, ob, oc, od, oe, e4, Jk, Jl, Jm, Jn int32
	var Jo, Y, hS, of, og, oh, bV, oi, dH, oj, Jp, Jq, Jr, ok, ol, dI int32
	var om, Js, Jt, Ju, on, oo, dJ, op, Jv, Jw, Jx, oq, or, dK, os, Jy int32
	var Jz, JA, ot, ou, ov, ow, jO, JB, JC, JD, a4, ox, oy, hT, oz, dL int32
	var oA, JE, JF, JG, oB, oC, dM, oD, JH, JI, JJ, oE, oF, oG, oH, e5 int32
	var JK, JL, JM, JN, JO, Z, hU, oI, oJ, oK, bW, oL, dN, oM, JP, JQ int32
	var JR, oN, oO, dO, oP, JS, JT, JU, oQ, oR, dP, oS, JV, JW, JX, oT int32
	var oU, dQ, oV, JY, JZ, J0, oW, oX, oY, oZ, bX, J1, J2, J3, J4, J5 int32
	var J6, J7, J8, dR, cx, J9, Ka, Kb, Kc, Kd, Ke, Kf, jP, o0, dS, Kg int32
	var Kh, Ki, o1, o2, o3, o4, o5, jQ, Kj, Kk, Kl, a5, o6, o7, hV, o8 int32
	var dT, o9, Km, Kn, Ko, pa, pb, dU, pc, Kp, Kq, Kr, pd, pe, pf, pg int32
	var jR, Ks, Kt, aC, jS, ph, pi, dV, pj, dW, pk, Ku, Kv, Kw, pl, pm int32
	var dX, pn, Kx, Ky, Kz, po, pp, dY, pq, KA, KB, KC, pr, ps, pt, pu int32
	var jT, KD, KE, KF, a6, pv, pw, hW, px, dZ, py, KG, KH, KI, pz, pA int32
	var d0, pB, KJ, KK, KL, pC, pD, pE, pF, jU, KM, KN, KO, a7, pG, pH int32
	var hX, pI, d1, pJ, KP, KQ, KR, pK, pL, d2, pM, KS, KT, KU, pN, pO int32
	var pP, pQ, bp, KV, KW, KX, KY, KZ, K0, K1, K2, K3, d3, bY, K4, K5 int32
	var K6, K7, K8, K9, La, Lb, jV, pR, d4, Lc, Ld, Le, pS, pT, pU, pV int32
	var pW, am, Lf, Lg, Lh, Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, d5 int32
	var aD, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, jW, pX, d6 int32
	var LE, LF, LG, pY, pZ, p0, p1, p2, LH, LI, a8, LJ, LK, LL, LM, p3 int32
	var p4, p5, p6, p7, p8, LN, LO, cy, p9, LP, qa, d7, qb, LQ, LR, LS int32
	var qc, qd, qe, qf, qg, LT, LU, cz, qh, LV, qi, d8, qj, LW, LX, LY int32
	var qk, ql, qm, qn, qo, LZ, L0, cA, qp, L3, qq, d9, qr, L5, L7, Ma int32
	var qs, qt, qu, qv, a9, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, ea int32
	var bq, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, jX, qw, eb, Mu, Mv, Mw int32
	var qx, qy, qz, qA, qB, Mx, My, ec, qC, jY, Mz, MA, cB, qD, ed, qE int32
	var qF, qG, qH, qI, cC, qJ, qK, MB, MC, MD, qL, qM, jZ, ME, MF, MG int32
	var MH, MI, MJ, e6, qN, MK, ML, ee, qO, qP, qQ, qR, MM, MN, MO, qS int32
	var qT, aY, qU, j0, qV, MP, MQ, MR, qW, qX, MS, MT, MU, hY, e7, MV int32
	var MW, MX, MY, bZ, MZ, e8, qY, qZ, M0, M1, M2, q0, q1, br, q2, q3 int32
	var M3, M4, M5, q4, q5, M6, M7, M8, hZ, e9, M9, Na, Nb, Nc, b0, Nd int32
	var fa, q6, q7, Ne, Nf, Ng, q8, q9, Nh, j1, Ni, Nj, Nk, ef, j2, ra int32
	var Nl, Nm, Nn, rb, rc, No, Np, eg, cD, rd, re, Nq, Nr, eh, ei, j3 int32
	var rf, rg, rh, ri, rj, rk, Ns, Nt, Nu, rl, rm, rn, ro, Nv, Nw, Nx int32
	var Ny, Nz, NA, ej, P, rp, rq, rr, h0, aa, bs, rs, rt, ru, aE, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, NB, ab, cE, rG, NC, ND int32
	var h1, rH, rI, rJ, Q, h2, NE, NF, ek, rK, fb, NG, NH, NI, NJ, cF int32
	var j4, NK, NL, rL, el, rM, rN, rO, rP, rQ, NM, NN, NO, fc, rR, rS int32
	var j5, bt, rT, rU, NP, NQ, NR, rV, rW, NS, NT, NU, h3, fd, NV, NW int32
	var NX, NY, ba, NZ, N0, fe, N1, N2, N3, rX, N4, N5, rY, rZ, r0, r1 int32
	var em, N6, N7, an, j6, N8, en, N9, Oa, b1, j7, Ob, Oc, eo, r2, ep int32
	var r3, r4, Od, j8, Oe, cG, r5, ff, r6, r7, r8, r9, sa, sb, j9, ka int32
	var eq, sc, sd, se, sf, sg, sh, Of, Og, Oh, si, sj, sk, sl, sm, sn int32
	var so, sp, sq, sr, ss, st, kb, Oi, su, Oj, Ok, cH, sv, kc, sw, Ol int32
	var Om, On, sx, sy, Oo, Op, er, R, sz, sA, sB, g, cI, sC, sD, kd int32
	var sE, h, Oq, Or, i, sF, ke, sG, sH, Os, c, sI, Ot, Ou, sJ, sK int32
	var x, sL, sM, Ov, Ow, Ox, sN, sO, Oy, Oz, OA, sP, sQ, OB, OC, OD int32
	var sR, sS, OE, OF, OG, sT, sU, OH, OI, OJ, sV, sW, OK, OL, OM, sX int32
	var sY, ON, OO, OP, sZ, s0, OQ, OR, OS, s1, s2, OT, OU, OV, s3, s4 int32
	var OW, OX, OY, s5, s6, OZ, O0, O1, s7, s8, O2, O3, O4, s9, ta, O5 int32
	var O6, O7, tb, tc, O8, O9, Pa, Pb, Pc, Pd, td, Pe, Pf, te, tf, tg int32
	var th, kf, Pg, Ph, bb, fg, Pi, Pj, Pk, Pl, ti, tj, h4, tk, tl, tm int32
	var cJ, fh, Pm, Pn, Po, tn, Pp, Pq, to, tp, h5, tq, tr, Pr, Ps, Pt int32
	var ts, Pu, Pv, Pw, Px, tt, tu, Py, Pz, PA, tv, PB, PC, PD, PE, tw int32
	var kg, cK, fi, PF, PG, PH, tx, PI, PJ, ty, tz, h6, tA, tB, PK, PL int32
	var cL, es, PM, PN, PO, tC, PP, PQ, tD, tE, h7, tF, tG, kh, fj, PR int32
	var PS, PT, PU, b2, PV, PW, PX, PY, tH, PZ, P0, tI, tJ, tK, tL, cM int32
	var et, P1, P2, P3, tM, P4, P5, tN, tO, h8, tP, tQ, P6, P7, P8, tR int32
	var P9, Qa, Qb, Qc, tS, tT, tU, cN, Qd, Qe, Qf, tV, Qg, Qh, tW, tX int32
	var tY, tZ, Qi, Qj, cO, Qk, Ql, Qm, t0, Qn, Qo, t1, t2, t3, t4, Qp int32
	var Qq, t5, t6, t7, Qr, Qs, t8, t9, Qt, Qu, ua, ub, uc, Qv, Qw, ud int32
	var ki, bu, h9, ue, uf, Qx, Qy, Qz, ug, uh, QA, QB, QC, ia, fk, QD int32
	var QE, QF, QG, bv, QH, fl, QI, QJ, QK, ui, QL, QM, uj, uk, ul, um int32
	var un, QN, QO, eu, kj, fm, QP, QQ, QR, QS, ev, kk, QT, uo, cP, up int32
	var uq, ur, us, QU, QV, QW, ut, QX, QY, uu, uv, uw, ux, bw, uy, uz int32
	var QZ, Q0, Q1, fn, uA, Q2, Q3, Q4, Q5, bx, Q6, fo, Q7, Q8, Q9, uB int32
	var Ra, Rb, uC, uD, uE, uF, by, fp, uG, uH, Rc, Rd, Re, uI, uJ, Rf int32
	var Rg, Rh, ib, fq, Ri, Rj, Rk, Rl, bz, Rm, fr, Rn, Ro, Rp, uK, Rq int32
	var Rr, uL, uM, uN, uO, bA, uP, uQ, Rs, Rt, Ru, fs, uR, Rv, Rw, Rx int32
	var Ry, bB, Rz, ft, RA, RB, RC, uS, RD, RE, uT, uU, uV, uW, S, fu int32
	var uX, RF, RG, RH, RI, uY, RJ, RK, RL, RM, uZ, RN, RO, RP, RQ, u0 int32
	var RR, RS, RT, RU, u1, RV, RW, RX, RY, u2, RZ, R0, R1, R2, kl, R3 int32
	var R4, R5, R6, T, u3, u4, R7, R8, R9, u5, u6, Sa, Sb, Sc, u7, u8 int32
	var Sd, Se, Sf, u9, va, Sg, Sh, Si, vb, vc, Sj, Sk, Sl, vd, ve, Sm int32
	var Sn, So, vf, vg, Sp, Sq, Sr, vh, vi, Ss, St, Su, fv, vj, Sv, Sw int32
	var Sx, Sy, bc, Sz, vk, vl, vm, vn, vo, vp, SA, SB, SC, vq, SD, SE int32
	var vr, vs, vt, vu, z, fw, vv, SF, SG, SH, SI, vw, SJ, SK, SL, SM int32
	var vx, SN, SO, SP, SQ, vy, SR, SS, ST, SU, vz, SV, SW, SX, SY, vA int32
	var SZ, S0, S1, S2, vB, S3, S4, S5, S6, vC, S7, S8, S9, Ta, km, Tb int32
	var Tc, Td, Te, y, vD, vE, Tf, Tg, Th, vF, vG, Ti, Tj, Tk, vH, vI int32
	var Tl, Tm, Tn, vJ, vK, To, Tp, Tq, vL, vM, Tr, Ts, Tt, vN, vO, Tu int32
	var Tv, Tw, vP, vQ, Tx, Ty, Tz, vR, vS, TA, TB, TC, vT, vU, TD, TE int32
	var TF, vV, vW, TG, TH, TI, vX, vY, TJ, TK, TL, fx, vZ, TM, TN, TO int32
	var TP, bd, TQ, v0, v1, v2, v3, v4, v5, TR, TS, TT, v6, TU, TV, v7 int32
	var v8, v9, wa, bC, fy, wb, wc, TW, TX, TY, wd, we, TZ, T1, T2, kn int32
	var fz, T3, T4, T5, T6, b3, T7, fA, cQ, wf, wg, T8, T9, Ua, wh, Ub int32
	var Uc, wi, wj, wk, wl, be, fB, wm, wn, Ud, Ue, Uf, wo, wp, Ug, Uh int32
	var Ui, wq, wr, Uj, Uk, Ul, ko, fC, Um, Un, Uo, Up, b4, Uq, fD, cR int32
	var ws, wt, Ur, Us, Ut, wu, Uu, Uv, wv, ww, wx, wy, ao, fE, wz, Uw int32
	var Ux, Uy, Uz, wA, wB, UA, UB, UC, wC, UD, UE, UF, UG, kp, UH, UI int32
	var UJ, UK, ac, wD, wE, UL, UM, UN, wF, wG, UO, UP, UQ, wH, wI, UR int32
	var US, UT, wJ, wK, UU, UV, UW, wL, wM, UX, UY, UZ, wN, wO, U0, U1 int32
	var U2, wP, wQ, U3, U4, U5, fF, U6, U7, U8, U9, bD, Va, wR, wS, wT int32
	var wU, wV, wW, cS, wX, wY, Vb, Vc, Vd, wZ, Ve, Vf, w0, w1, w2, w3 int32
	var ap, w4, Vg, Vh, Vi, Vj, w5, w6, Vk, Vl, Vm, w7, Vn, Vo, Vp, Vq int32
	var kq, Vr, Vs, Vt, Vu, ad, w8, w9, Vv, Vw, Vx, xa, xb, Vy, Vz, VA int32
	var xc, xd, VB, VC, VD, xe, xf, VE, VF, VG, xg, xh, VH, VI, VJ, xi int32
	var xj, VK, VL, VM, xk, xl, VN, VO, VP, fG, VQ, VR, VS, VT, bE, kr int32
	var VU, xm, xn, xo, xp, xq, xr, cT, ic, xs, xt, VV, VW, VX, xu, VY int32
	var VZ, xv, xw, ks, xx, xy, bf, xz, xA, xB, V0, V1, V2, xC, xD, V3 int32
	var V4, V5, xE, xF, V6, V7, V8, kt, fH, V9, Wa, Wb, Wc, b5, Wd, fI int32
	var cU, xG, xH, ku, xI, xJ, We, Wf, Wg, xK, Wh, Wi, xL, xM, xN, xO int32
	var xP, aZ, xQ, xR, xS, Wj, Wk, Wl, xT, xU, Wm, Wn, Wo, xV, xW, Wp int32
	var Wq, Wr, xX, xY, Ws, Wt, Wu, kv, fJ, Wv, Ww, Wx, Wy, bF, Wz, WA int32
	var kw, xZ, fK, cV, x0, x1, kx, x2, x3, WB, WC, WD, x4, WE, WF, x5 int32
	var x6, x7, x8, x9, aF, ya, yb, yc, WG, WH, WI, ky, yd, WJ, WK, WL int32
	var ye, WM, WN, WO, yf, WP, WQ, WR, yg, WS, WT, WU, fL, kz, WV, WW int32
	var WX, WY, bG, WZ, fM, W0, W1, W2, yh, W3, W4, yi, yj, yk, aq, yl int32
	var W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk int32
	var ah, ym, Xl, Xm, Xn, yn, Xo, Xp, Xq, yo, Xr, Xs, Xt, yp, Xu, Xv int32
	var Xw, yq, Xx, Xy, Xz, yr, XA, XB, XC, fN, kA, XD, XE, XF, XG, bg int32
	var XH, ys, yt, yu, yv, yw, yx, XI, XJ, XK, yy, XL, XM, yz, yA, yB int32
	var yC, aG, yD, yE, XN, XO, XP, yF, yG, XQ, XR, XS, yH, yI, XT, XU int32
	var XV, yJ, fO, XW, XX, XY, XZ, aH, X0, kB, X1, X2, yK, X3, X4, yL int32
	var X5, X6, fP, cW, yM, yN, X7, X8, X9, yO, Ya, Yb, yP, yQ, yR, yS int32
	var ar, yT, yU, Yc, Yd, Ye, yV, yW, Yf, Yg, Yh, yX, yY, Yi, Yj, Yk int32
	var yZ, y0, Yl, Ym, Yn, y1, fQ, Yo, Yp, Yq, Yr, aI, Ys, kC, Yt, Yu int32
	var y2, Yv, Yw, y3, Yx, Yy, fR, cX, y4, y5, Yz, YA, YB, y6, YC, YD int32
	var y7, y8, y9, za, bH, zb, zc, YE, YF, YG, zd, fS, YH, YI, YJ, YK int32
	var b6, YL, fT, cY, ze, zf, YM, YN, YO, zg, YP, YQ, zh, zi, zj, zk int32
	var a0, zl, zm, YR, YS, YT, zn, zo, YU, YV, YW, zp, zq, YX, YY, YZ int32
	var zr, fU, Y0, Y1, Y2, Y3, b7, Y4, fV, cZ, zs, zt, Y5, Y6, Y7, zu int32
	var Y8, Y9, zv, zw, zx, zy, a1, zz, zA, Za, Zb, Zc, zB, zC, Zd, Ze int32
	var Zf, zD, zE, Zg, Zh, Zi, zF, fW, Zj, Zk, Zl, Zm, b8, Zn, fX, c0 int32
	var zG, zH, zI, Zo, Zp, Zq, zJ, Zr, Zs, zK, zL, zM, zN, Zt, Zu, ew int32
	var ex, ae, zO, Zv, Zw, Zx, zP, Zy, Zz, ZA, zQ, ZB, ZC, ZD, zR, ZE int32
	var ZF, ZG, zS, ZH, ZI, ZJ, zT, ZK, ZL, ZM, zU, ZN, ZO, ZP, zV, ZQ int32
	var ZR, ZS, zW, ZT, ZU, ZV, fY, ZW, zX, ZX, ZY, ZZ, c1, Z0, fZ, zY int32
	var ey, zZ, z0, z1, z2, ez, c2, z3, z4, Z1, Z2, Z3, z5, Z4, Z5, z6 int32
	var z7, z8, z9, bI, eA, Aa, Z6, Z7, Z8, Ab, Z9, aaa, aab, f0, aac, Ac int32
	var aad, aae, aaf, b9, aag, f1, c3, Ad, Ae, aah, aai, aaj, Af, aak, aal, Ag int32
	var Ah, Ai, Aj, bJ, Ak, Al, aam, aan, aao, Am, An, aap, aaq, aar, kD, f2 int32
	var aas, aat, aau, aav, ca, aaw, f3, c4, Ao, Ap, aax, aay, aaz, Aq, aaA, aaB int32
	var Ar, As, At, Au, cb, Av, Aw, aaC, aaD, aaE, id, f4, aaF, aaG, aaH, aaI int32
	var bK, aaJ, f5, aaK, aaL, aaM, Ax, aaN, aaO, Ay, Az, AA, AB, U, AC, AD int32
	var aaP, aaQ, aaR, AE, AF, aaS, aaT, aaU, AG, AH, aaV, aaW, aaX, AI, AJ, aaY int32
	var aaZ, aa0, AK, AL, aa1, aa2, aa3, AM, AN, aa4, aa5, aa6, AO, AP, aa7, aa8 int32
	var aa9, AQ, AR, aba, abb, abc, f6, AS, abd, abe, abf, abg, bh, abh, abi, kE int32
	var AT, f7, abj, abk, abl, AU, abm, abn, AV, AW, AX, AY, aK, AZ, A0, abo int32
	var abp, abq, A1, A2, abr, abs, abt, A3, A4, abu, abv, abw, A5, A6, abx, aby int32
	var abz, A7, A8, abA, abB, abC, ie, f8, abD, abE, abF, abG, bi, abH, abI, kF int32
	var A9, f9, abJ, abK, abL, Ba, abM, abN, Bb, Bc, Bd, Be, bj, Bf, Bg, abO int32
	var abP, abQ, Bh, Bi, abR, abS, abT, ga, Bj, abU, abV, abW, abX, bL, abY, gb int32
	var abZ, ab0, ab1, Bk, ab2, ab3, Bl, Bm, Bn, Bo, cc, Bp, Bq, ab4, ab5, ab6 int32
	var ig, gc, ab7, ab8, ab9, aca, bM, acb, gd, acc, acd, ace, Br, acf, acg, Bs int32
	var Bt, Bu, Bv, ach, aci, c5, Bw, Bx, acj, By, Bz, ack, acl, acm, BA, BB int32
	var BC, BD, BE, BF, BG, BH, BI, BJ, cd, BK, acn, aco, acp, acq, acr, acs int32
	var ce, af, ih, BL, act, acu, acv, BM, acw, acx, acy, BN, acz, acA, acB, BO int32
	var acC, acD, acE, BP, acF, acG, acH, BQ, acI, acJ, acK, BR, acL, acM, acN, BS int32
	var acO, acP, acQ, ge, kG, acR, acS, acT, acU, a2, acV, BT, acW, acX, BU, acY int32
	var acZ, BV, ac0, ac1, gf, BW, eB, BX, BY, BZ, B0, B1, B2, ac2, ac3, ac4 int32
	var B3, B4, ac5, ac6, bN, kH, V, B5, B6, ac7, ac8, ac9, B7, B8, ada, adb int32
	var adc, B9, Ca, add, ade, adf, Cb, Cc, adg, adh, adi, Cd, Ce, adj, adk, adl int32
	var Cf, Cg, adm, adn, ado, Ch, Ci, adp, adq, adr, Cj, Ck, ads, adt, adu, ii int32
	var gg, adv, adw, adx, ady, aL, adz, kI, adA, adB, Cl, gh, adC, adD, Cm, gi int32
	var adE, adF, gj, Cn, eC, Co, Cp, Cq, Cr, Cs, Ct, adG, adH, adI, Cu, Cv int32
	var C, Cw, Cx, adJ, adK, adL, Cy, Cz, adM, adN, adO, CA, CB, adP, adQ, adR int32
	var CC, CD, adS, adT, adU, CE, CF, adV, adW, adX, CG, CH, adY, adZ, ad0, CI int32
	var CJ, ad1, ad2, ad3, CK, CL, ad4, ad5, ad6, CM, CN, ad7, ad8, ad9, ij, gk int32
	var aea, aeb, aec, aed, aJ, aee, kJ, aef, aeg, CO, CP, CQ, aeh, aei, CR, aej int32
	var aek, gl, CS, CT, ael, aem, aen, CU, CV, CW, aeo, aep, eD, CX, aeq, aer int32
	var aes, CY, CZ, ai, C0, gm, C1, aet, aeu, aev, C2, C3, aew, aex, aey, C4 int32
	var C5, aez, aeA, aeB, C6, C7, aeC, aeD, aeE, ik, gn, aeF, aeG, aeH, aeI, bO int32
	var aeJ, aeK, kK, C8, gp, C9, Da, aeL, aeM, aeN, Db, Dc, eE, Dd, De, aeO int32
	var aeP, aeQ, Df, Dg, bk, cf, bP, il, im, in, io, Dh, Di, ip, gq, Dj int32
	var kL, Dk, eF, kM, c6, Dl, kN, kO, kP, eG, eH, iq, ir, is, it, kQ int32
	var eI, eJ, eK, eL, eM, eN, gr, Dm, iu, kR, kS, iv, iw, ix, iy, iz int32
	var Dn, kT, Do, Dp, kU, kV, kW, kX, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx int32
	var Dy, Dz, DA, DB, gs, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, iA int32
	var DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0, c7 int32
	var iB, gt, gu, gv, D1, c8, gw, kY, D2, D3, D4, D5, D6, iC, kZ, D7 int32
	var D8, D9, Ea, Eb, k0, k1, Ec, Ed, Ee, Ef, Eg, a3, bl, k2, Eh, Ei int32
	var Ej, Ek, El, bQ, bR, bS, gx, cg, k3, k4, k5, k6, iD, ch, k7, Em int32
	var En, Eo, Ep, Eq, k8, k9, Er, Es, Et, Eu, Ev, iE, iF, la, bm, bn int32
	var bo, lb, D, E, F, Ew, lc, ld, le, lf, lg, iG, iH, iI, iJ, iK int32
	var iL, Ex, gy, Ey, Ez, EA, EB, EC, lh, li, ED, EE, EF, EG, EH, EI int32
	var EJ, iM, EK, EL, iN, EM, EN, iO, aj, ci, EO, lj, lk, ll, EP, EQ int32
	var ER, ES, ET, EU, lm, EV, EW, EX, gz, ln, gA, lo, iP, EY, EZ, E0 int32
	var E1, E2, cj, ck, cl, cm, cn, co, cp, E3, E4, E5, E6, E7, E8, E9 int32
	var as, at, au, av, aw, ax, ay, gB, gC, gD, gE, gF, gG, gH, gI, lp int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, c9, lq, eO, iQ int32
	var iR, iS, eP, da, db, dc, iT, iU, iV, iW, Fm, ak, al, dd, de, df int32
	var gJ, gK, gL, gM, Fn, G, H, I, J, Fo, lr, ls, lt, lu, lv, lw int32
	var Fp, A, B, Fq, gN, gO, gP, gQ, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy int32
	var Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, FO, K, L, N, O, i7, FP int32
	var FQ, FR, FS, FT, FU, FV, FW, i8, aM, aN, aO, az, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, FX, FY, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var lG, lH, lI, j, k, l, n, o, p, q, r, s, t, u, v, FZ int32
	var F0, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, F1, F2, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, F3, F4, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, F5, F6, hv, hw, hx, dg, hy, hz, hA, hB, F7, F8, ji, jj, jk int32
	var jl, jm, jn, jo, F9, Ga, dh, di, dj, dk, dl, dm, Gb, Gc, Gd, Ge int32
	var Gf, Gg, jp, Gh, Gi, Gj, aeR, aeS, aeT, lJ, lK, Gk, Gl, Gm, Gn, Go int32
	var e, d, f, aeU, Gp, aeV, aeW, lL, Gq, jq, aeX, Gr, Gs, aeY, aeZ, ae0 int32
	var ae1, bT, ae2, ae3, Gt, lM, lN int32
	var ae4, ae5, ae6, ae7, ae8, ae9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GD, MZ, Nd, NK, NL, NZ, N0, N8, PV, QH, QT, Q6, Rm, Rz, Sz, TQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T7, Uq, Va, VU, Wd, Wz, WZ, XH, X0, Ys, YL, Y4, Zn, Z0, aag, aaw
	_, _, _, _, _, _, _, _, _, _ = aaJ, abh, abH, abY, acb, acj, acV, adz, aee, aeJ
	Gu = m.G0
	b = Gu - 256
	m.G0 = b
	Gv = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[0])))
	if lO == 0 {
		goto ew
	}
	if lO != l0 {
		goto ex
	}
	lM = 0
	lN = b
a3:
	m.G0 = lN + 256
	return lM
ew:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lP {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lP + 1
ey:
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[0]))) = l0
	hC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1]))) = hC
	jr = 0
	if hC != 0 {
		goto ez
	}
	e = jr
	d = b
	f = 1
a:
	aeU = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[0])))
	if Gp == 0 {
		goto eA
	}
	aeV = m.G1
	aeW = *(*int32)(unsafe.Add(a, uint32(aeV)+uint32(_consts[1])))
	if e^1|base.B2i32(aeW == 0) != 0 {
		jq = Gp
		goto eB
	}
	lL = m.G1
	Fn8637(m, lL+38896, f, lL+2181)
	a = m.M
	Gq = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[0])))
	if Gq == 0 {
		bT = d
		goto s
	}
	jq = Gq
eB:
	aeX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[0]))) = 0
	Gr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Gr {
		bT = d
		goto s
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Gs
	if Gs != 0 {
		bT = d
		goto s
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
	bT = d
s:
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[0])))
	if ae3 != 0 {
		goto eC
	}
	Gt = -1
eD:
	lM = Gt
	lN = bT
	goto a3
ex:
	Gw = m.G1
	Gx = m.G6
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	m.Env.PyErr_SetString(m, Gy, Gw+102835)
	a = m.M
	lM = -1
	lN = b
	goto a3
ez:
	lR = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < lR {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = lR + 1
eE:
	lS = m.G1
	lT = m.Env.PyImport_AddModuleRef(m, lS+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2]))) = lT
	if lT == 0 {
		e = jr
		d = b
		f = 1
		goto a
	}
	lU = m.G1
	lV = m.Env.PyImport_AddModuleRef(m, lU+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[3]))) = lV
	if lV == 0 {
		e = jr
		d = b
		f = 1
		goto a
	}
	lW = 0
	js = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[0])))
	GA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[2])))
	GB = m.Env.PyObject_SetAttrString(m, Gz, js+79008, GA)
	a = m.M
	if !(lW <= GB) {
		e = lW
		d = b
		f = 1
		goto a
	}
	GC = m.G7
	jt = *(*int32)(unsafe.Add(a, uint32(GC)))
	if jt&-65536 == 51314688 {
		goto eF
	}
	lX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(jt) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(jt)>>(uint(lX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ju = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ju + 38901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ju + 43003
	lY = b + 48
	GD = m.Env.PyOS_snprintf(m, lY, int32(200), ju+57353, b+lX)
	a = m.M
	lZ = 1
	jv = 0
	GE = m.Env.PyErr_WarnEx(m, jv, lY, lZ)
	a = m.M
	if GE < jv {
		e = jv
		d = b
		f = lZ
		goto a
	}
eF:
	l1 = 0
	GF = m.G1
	l2 = m.Env.PyTuple_New(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[4]))) = l2
	if l2 == 0 {
		e = l1
		d = b
		f = 1
		goto a
	}
	l3 = 0
	l4 = m.G1
	l5 = m.Env.PyBytes_FromStringAndSize(m, l4+104795, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[5]))) = l5
	if l5 == 0 {
		e = l3
		d = b
		f = 1
		goto a
	}
	l6 = 0
	l7 = m.G1
	l8 = m.Env.PyUnicode_FromStringAndSize(m, l7+104795, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[6]))) = l8
	if l8 == 0 {
		e = l6
		d = b
		f = 1
		goto a
	}
	jw = 0
	aA = m.Env.PyBytes_FromStringAndSize(m, jw, int32(13812))
	a = m.M
	if aA == jw {
		e = jw
		d = b
		f = 1
		goto a
	}
	e1 = aA + 16
	l9 = 0
	ma = l9
	jx = l9
eG:
	GG = m.G1
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(GG+602016+jx))))
	dn = ma
	hD = GH | 65280
	cq = jx + 1
eH:
	if hD&1 == 0 {
		goto eI
	}
	GI = m.G1
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(GI+602016+cq))))
	*(*uint8)(unsafe.Add(a, uint32(e1+dn))) = uint8(GJ)
	mb = 1
	hF = dn + mb
	hG = cq + mb
eJ:
	if 13812 <= uint32(hF) {
		goto eK
	}
	if hD&512 == 0 {
		ma = hF
		jx = hG
		goto eG
	}
	dn = hF
	hD = int32(uint32(hD) >> 1)
	cq = hG
	goto eH
eK:
	if hG != 9292 {
		goto eL
	}
	jC = 0
	jD = jC
	hH = jC
	jE = jC
eM:
	GN = m.G1
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(GN+599744+hH))))
	mg = 0
	hI = m.Env.PyUnicode_DecodeUTF8(m, e1+jD, mf, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hI
	if hI == mg {
		hJ = hI
		goto a4
	}
	if uint32(jE) < 73 {
		hJ = hI
		goto a4
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	GO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hJ = GO
a4:
	if hJ != 0 {
		goto eN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mh {
		goto a5
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mi
	if mi != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	Go = 1
eO:
	e = 0
	d = b
	f = Go
	goto a
eI:
	mc = cq + 2
	GK = m.G1
	md = GK + 602016 + cq
	me = int32(*(*int8)(unsafe.Add(a, uint32(md))))
	jy = me & 255
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(md+1))))
	if me <= -1 {
		goto eP
	}
	jz = mc
	hE = e2
	jA = jy
a6:
	jB = hE + 3
	if jB == 0 {
		goto eQ
	}
	base.MemoryCopy(m, e1+dn, e1+(dn-(jA+hE))+-3, jB)
eQ:
	hF = jB + dn
	hG = jz
	goto eJ
eP:
	if !(base.I32_extend8_s(e2) < 0) {
		jz = mc
		hE = e2 & 31
		jA = e2<<2&384 + jy
		goto a6
	}
	GL = m.G1
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(GL+602016+cq+2))))
	jz = cq + 3
	hE = GM
	jA = e2<<7&16256 + jy
	goto a6
a7:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = Gm
	d = b
	f = Gn
	goto a
eL:
	aeR = m.G1
	aeS = m.G6
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)))
	m.Env.PyErr_SetString(m, aeT, aeR+56996)
	a = m.M
	lJ = 1
	lK = 0
	Gk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Gk {
		e = lK
		d = b
		f = lJ
		goto a
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Gl
	if Gl != 0 {
		e = lK
		d = b
		f = lJ
		goto a
	}
	Gm = lK
	Gn = lJ
	goto a7
eR:
	jF = mj
	hK = -176
eS:
	ml = m.G1
	GQ = int32(*(*uint16)(unsafe.Add(a, uint32(ml+601840+hK+176))))
	mm = GQ & 2047
	mn = m.Env.PyBytes_FromStringAndSize(m, e1+jF, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml+873060+hK+2780))) = mn
	if mn != 0 {
		goto eT
	}
	jG = 1
	jH = 0
	mo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mo {
		e = jH
		d = b
		f = jG
		goto a
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mp
	if mp == 0 {
		Gm = jH
		Gn = jG
		goto a7
	}
	e = jH
	d = b
	f = jG
	goto a
eN:
	GP = m.G1
	*(*int32)(unsafe.Add(a, uint32(GP+873060+hH+508))) = hJ
	mj = jD + mf
	mk = jE + 1
	if mk != 524 {
		jD = mj
		hH = hH + 4
		jE = mk
		goto eM
	}
	goto eR
eU:
	mr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mr {
		goto a8
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ms
	if ms != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a8:
	jI = 508
eV:
	mt = 1
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR+873060+jI)))
	GT = m.Env.PyObject_Hash(m, GS)
	a = m.M
	if GT == -1 {
		Go = mt
		goto eO
	}
	mu = jI + 4
	if mu != 2780 {
		jI = mu
		goto eV
	}
	do = 0
	GU = m.G1
	mv = m.Env.PyLong_FromLong(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[7]))) = mv
	if mv == do {
		e = do
		d = b
		f = mt
		goto a
	}
	hL = 1
	GV = m.G1
	mw = m.Env.PyLong_FromLong(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[8]))) = mw
	if mw == 0 {
		e = do
		d = b
		f = hL
		goto a
	}
	GW = m.G1
	mx = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[9]))) = mx
	if mx == 0 {
		e = do
		d = b
		f = hL
		goto a
	}
	GX = m.G1
	my = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[10]))) = my
	if my == 0 {
		e = do
		d = b
		f = hL
		goto a
	}
	GY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = GY
	mz = 1
	e3 = m.Env.PyTuple_Pack(m, mz, b)
	a = m.M
	if e3 == 0 {
		goto eW
	}
	mA = m.G1
	mB = Fn8605(m, 0, mA+769520, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[11]))) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mC {
		mE = mB
		goto eX
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mD
	if mD != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
eY:
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[11])))
	mE = G4
eX:
	if mE != 0 {
		goto a9
	}
eW:
	G9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if G9 == 0 {
		goto a9
	}
	e = mz
	d = b
	f = 1
	goto a
eT:
	mq = hK + 4
	if mq != 0 {
		jF = jF + mm
		hK = mq
		goto eS
	}
	goto eU
a9:
	Ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ha != 0 {
		goto c
	}
	Hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hb != 0 {
		goto c
	}
	jJ = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[11])))
	mF = Fn8605(m, Hc, jJ+769608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[12]))) = mF
	if mF != 0 {
		goto eZ
	}
	Hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hd != 0 {
		goto c
	}
eZ:
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[13])))
	if Hf == 0 {
		goto e0
	}
	jK = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[0])))
	Hh = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[14])))
	Hi = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[15])))
	Hj = m.Env.PyObject_SetAttr(m, Hg, Hh, Hi)
	a = m.M
	if Hj < 0 {
		goto c
	}
e0:
	jL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if jL == 0 {
		goto c
	}
	Hk = m.G1
	Hl = m.Env.PyDict_GetItemString(m, jL, Hk+38901)
	a = m.M
	if Hl != 0 {
		goto e1
	}
	mG = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[0])))
	Hn = m.Env.PyDict_SetItemString(m, jL, mG+38901, Hm)
	a = m.M
	if Hn < 0 {
		goto c
	}
e1:
	Ho = Fn8606(m)
	a = m.M
	if Ho < 0 {
		goto c
	}
	Hp = Fn8607(m)
	a = m.M
	if Hp < 0 {
		goto c
	}
	Hq = Fn8608(m)
	a = m.M
	if Hq < 0 {
		goto c
	}
	Hr = Fn8609(m)
	a = m.M
	if Hr < 0 {
		goto c
	}
	Hs = Fn8610(m)
	a = m.M
	if Hs < 0 {
		goto c
	}
	Ht = Fn8611(m)
	a = m.M
	if Ht < 0 {
		goto c
	}
	Hu = Fn8612(m)
	a = m.M
	if Hu < 0 {
		goto c
	}
	Hv = Fn8613(m)
	a = m.M
	if Hv < 0 {
		goto c
	}
	Hw = Fn8614(m)
	a = m.M
	if Hw < 0 {
		goto c
	}
	Hx = Fn8615(m)
	a = m.M
	if Hx < 0 {
		goto c
	}
	Hy = Fn8616(m)
	a = m.M
	if Hy < 0 {
		goto c
	}
	Hz = Fn8617(m)
	a = m.M
	if Hz < 0 {
		goto c
	}
	HA = Fn8618(m)
	a = m.M
	if HA < 0 {
		goto c
	}
	HB = Fn8619(m)
	a = m.M
	if HB < 0 {
		goto c
	}
	hM = 0
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[16])))
	dp = Fn8620(m, HD, hM, hM)
	a = m.M
	if dp == hM {
		goto c
	}
	mH = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	HF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[16])))
	HG = m.Env.PyDict_SetItem(m, HE, HF, dp)
	a = m.M
	if 0 <= HG {
		goto e2
	}
	gN = 1
	gO = dp
	gP = hM
	gQ = 0
O:
	Fr = gN
	Fs = gO
	Ft = gP
	Fu = 0
	Fv = gQ
e3:
	Fw = 0
	Fx = Fw
	Fy = Fr
	Fz = Fs
	FA = Fw
	FB = Ft
	FC = Fu
	FD = Fv
e4:
	FE = 0
	FF = Fx
	FG = Fy
	FH = Fz
	FI = FE
	FJ = FE
	FK = FA
	FL = FB
	FM = FC
	FN = FD
e5:
	iX = FF
	iY = FG
	iZ = FH
	i0 = FI
	i1 = FJ
	i2 = FK
	i3 = FL
	i4 = FM
	i5 = FN
	i6 = 0
Z:
	FO = 0
	aM = iX
	aN = b
	aO = iY
	az = iZ
	aP = i0
	aQ = FO
	aR = i1
	aS = i2
	aT = i3
	aU = i4
	aV = i5
	aW = i6
	aX = FO
k:
	FX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < FX {
		goto ba
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = FY
	if FY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ba:
	lx = aM
	ly = aN
	lz = aO
	lA = aP
	lB = aQ
	lC = aR
	lD = aS
	lE = aV
	lF = aU
	lG = aW
	lH = aX
	lI = aT
e6:
	if lB == 0 {
		eQ = lx
		eR = ly
		eS = lz
		eT = lA
		eU = lC
		eV = lD
		eW = lE
		eX = lF
		eY = lG
		eZ = lH
		e0 = lI
		goto P
	}
	j = lx
	k = ly
	l = lz
	n = lA
	o = lB
	p = lC
	q = lD
	r = lE
	s = lF
	t = lG
	u = lH
	v = lI
b:
	FZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < FZ {
		eQ = j
		eR = k
		eS = l
		eT = n
		eU = p
		eV = q
		eW = r
		eX = s
		eY = t
		eZ = u
		e0 = v
		goto P
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F0
	if F0 != 0 {
		eQ = j
		eR = k
		eS = l
		eT = n
		eU = p
		eV = q
		eW = r
		eX = s
		eY = t
		eZ = u
		e0 = v
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eQ = j
	eR = k
	eS = l
	eT = n
	eU = p
	eV = q
	eW = r
	eX = s
	eY = t
	eZ = u
	e0 = v
P:
	if eZ == 0 {
		g2 = eQ
		g3 = eR
		g4 = eS
		g5 = eT
		g6 = eU
		g7 = eV
		g8 = eW
		g9 = eX
		ha = eY
		hb = e0
		goto aa
	}
	gR = eQ
	gS = eR
	gT = eS
	gU = eT
	gV = eU
	gW = eV
	gX = eW
	gY = eX
	gZ = eY
	g0 = eZ
	g1 = e0
bb:
	F1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < F1 {
		g2 = gR
		g3 = gS
		g4 = gT
		g5 = gU
		g6 = gV
		g7 = gW
		g8 = gX
		g9 = gY
		ha = gZ
		hb = g1
		goto aa
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = F2
	if F2 != 0 {
		g2 = gR
		g3 = gS
		g4 = gT
		g5 = gU
		g6 = gV
		g7 = gW
		g8 = gX
		g9 = gY
		ha = gZ
		hb = g1
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	g2 = gR
	g3 = gS
	g4 = gT
	g5 = gU
	g6 = gV
	g7 = gW
	g8 = gX
	g9 = gY
	ha = gZ
	hb = g1
aa:
	if ha == 0 {
		hm = g2
		hn = g3
		ho = g4
		hp = g5
		hq = g6
		hr = g7
		hs = g8
		ht = g9
		hu = hb
		goto ab
	}
	hc = g2
	hd = g3
	he = g4
	hf = g5
	hg = g6
	hh = g7
	hi = g8
	hj = g9
	hk = ha
	hl = hb
bc:
	F3 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < F3 {
		hm = hc
		hn = hd
		ho = he
		hp = hf
		hq = hg
		hr = hh
		hs = hi
		ht = hj
		hu = hl
		goto ab
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = F4
	if F4 != 0 {
		hm = hc
		hn = hd
		ho = he
		hp = hf
		hq = hg
		hr = hh
		hs = hi
		ht = hj
		hu = hl
		goto ab
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	hm = hc
	hn = hd
	ho = he
	hp = hf
	hq = hg
	hr = hh
	hs = hi
	ht = hj
	hu = hl
ab:
	if hp == 0 {
		hv = hm
		hw = hn
		hx = ho
		dg = hq
		hy = hr
		hz = hs
		hA = ht
		hB = hu
		goto ac
	}
	i9 = hm
	ja = hn
	jb = ho
	jc = hp
	jd = hq
	je = hr
	jf = hs
	jg = ht
	jh = hu
e7:
	F5 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < F5 {
		hv = i9
		hw = ja
		hx = jb
		dg = jd
		hy = je
		hz = jf
		hA = jg
		hB = jh
		goto ac
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = F6
	if F6 != 0 {
		hv = i9
		hw = ja
		hx = jb
		dg = jd
		hy = je
		hz = jf
		hA = jg
		hB = jh
		goto ac
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
	hv = i9
	hw = ja
	hx = jb
	dg = jd
	hy = je
	hz = jf
	hA = jg
	hB = jh
ac:
	if dg == 0 {
		goto ad
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < F7 {
		goto ad
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = F8
	if F8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ad:
	if hy == 0 {
		dh = hv
		di = hw
		dj = hx
		dk = hz
		dl = hA
		dm = hB
		goto ae
	}
	ji = hv
	jj = hw
	jk = hx
	jl = hy
	jm = hz
	jn = hA
	jo = hB
e8:
	F9 = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < F9 {
		dh = ji
		di = jj
		dj = jk
		dk = jm
		dl = jn
		dm = jo
		goto ae
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Ga
	if Ga != 0 {
		dh = ji
		di = jj
		dj = jk
		dk = jm
		dl = jn
		dm = jo
		goto ae
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	dh = ji
	di = jj
	dj = jk
	dk = jm
	dl = jn
	dm = jo
ae:
	if dh == 0 {
		goto af
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Gb {
		goto af
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Gc
	if Gc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
af:
	if dl == 0 {
		goto ag
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Gd {
		goto ag
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Ge
	if Ge != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ag:
	if dk == 0 {
		goto ah
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Gf {
		goto ah
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Gg
	if Gg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ah:
	jp = 1
	if dm == 0 {
		e = jp
		d = di
		f = dj
		goto a
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Gh {
		e = jp
		d = di
		f = dj
		goto a
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Gi
	if Gi != 0 {
		e = jp
		d = di
		f = dj
		goto a
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	e = jp
	d = di
	f = dj
	goto a
c:
	Gj = 1
	e = Gj
	d = b
	f = Gj
	goto a
bd:
	i8 = 0
	aM = FP
	aN = b
	aO = FQ
	az = FR
	aP = i8
	aQ = FS
	aR = i8
	aS = FT
	aT = FU
	aU = FV
	aV = FW
	aW = i8
	aX = i8
	goto k
e:
	i7 = 0
	FP = i7
	FQ = K
	FR = L
	FS = N
	FT = O
	FU = i7
	FV = i7
	FW = i7
	goto bd
e2:
	mI = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mI {
		goto be
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mJ
	if mJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
be:
	hN = 0
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[17])))
	dq = Fn8620(m, HI, hN, hN)
	a = m.M
	if dq == 0 {
		e = 1
		d = b
		f = 2
		goto a
	}
	mK = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	HK = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[17])))
	HL = m.Env.PyDict_SetItem(m, HJ, HK, dq)
	a = m.M
	if !(0 <= HL) {
		gN = 2
		gO = dq
		gP = hN
		gQ = 0
		goto O
	}
	mL = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mL {
		goto bf
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mM
	if mM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bf:
	mN = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HM
	mO = 1
	HN = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[19])))
	cr = Fn8620(m, HN, b+48, mO)
	a = m.M
	if cr == 0 {
		e = mO
		d = b
		f = 3
		goto a
	}
	mP = 3
	HO = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[18])))
	dr = Fn8621(m, cr, mQ)
	a = m.M
	if dr == 0 {
		gN = mP
		gO = cr
		gP = hN
		gQ = 0
		goto O
	}
	mR = 0
	HP = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[1])))
	HR = m.Env.PyDict_SetItem(m, HQ, mQ, dr)
	a = m.M
	if HR < mR {
		K = mP
		L = cr
		N = dr
		O = mR
		goto e
	}
	mS = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mS {
		goto bg
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mT
	if mT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bg:
	mU = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mU {
		goto bh
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mV
	if mV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bh:
	mW = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HS
	mX = 1
	HT = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[21])))
	cs = Fn8620(m, HT, b+48, mX)
	a = m.M
	if cs == 0 {
		e = mX
		d = b
		f = 4
		goto a
	}
	mY = 4
	HU = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[20])))
	ds = Fn8621(m, cs, mZ)
	a = m.M
	if ds == 0 {
		A = mY
		B = cs
		goto d
	}
	m0 = 0
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[1])))
	HX = m.Env.PyDict_SetItem(m, HW, mZ, ds)
	a = m.M
	if HX < m0 {
		K = mY
		L = cs
		N = ds
		O = m0
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < m1 {
		goto bi
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = m2
	if m2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bi:
	m3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m3 {
		goto bj
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = m4
	if m4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bj:
	m5 = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HY
	m6 = 1
	HZ = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[23])))
	ct = Fn8620(m, HZ, b+48, m6)
	a = m.M
	if ct != 0 {
		goto e9
	}
	e = m6
	d = b
	f = 5
	goto a
d:
	Fq = 0
	gN = A
	gO = B
	gP = Fq
	gQ = Fq
	goto O
e9:
	m7 = 5
	H0 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[22])))
	dt = Fn8621(m, ct, m8)
	a = m.M
	if dt == 0 {
		A = m7
		B = ct
		goto d
	}
	m9 = 0
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[1])))
	H3 = m.Env.PyDict_SetItem(m, H2, m8, dt)
	a = m.M
	if H3 < m9 {
		K = m7
		L = ct
		N = dt
		O = m9
		goto e
	}
	na = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < na {
		goto bk
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nb
	if nb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bk:
	nc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nc {
		goto bl
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nd
	if nd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bl:
	ne = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H4
	nf = 1
	H5 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[25])))
	cu = Fn8620(m, H5, b+48, nf)
	a = m.M
	if cu == 0 {
		e = nf
		d = b
		f = 6
		goto a
	}
	ng = 6
	H6 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[24])))
	du = Fn8621(m, cu, nh)
	a = m.M
	if du == 0 {
		A = ng
		B = cu
		goto d
	}
	ni = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[1])))
	H9 = m.Env.PyDict_SetItem(m, H8, nh, du)
	a = m.M
	if H9 < ni {
		K = ng
		L = cu
		N = du
		O = ni
		goto e
	}
	nj = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nj {
		goto bm
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nk
	if nk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bm:
	nl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nl {
		goto bn
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nm
	if nm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bn:
	nn = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ia
	hO = 1
	Ib = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[27])))
	cv = Fn8620(m, Ib, b+48, hO)
	a = m.M
	if cv == 0 {
		e = hO
		d = b
		f = 7
		goto a
	}
	no = 7
	Ic = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[26])))
	dv = Fn8621(m, cv, np)
	a = m.M
	if dv == 0 {
		A = no
		B = cv
		goto d
	}
	nq = 0
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[1])))
	If = m.Env.PyDict_SetItem(m, Ie, np, dv)
	a = m.M
	if If < nq {
		K = no
		L = cv
		N = dv
		O = nq
		goto e
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nr {
		goto bo
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = ns
	if ns != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bo:
	nt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nt {
		goto bp
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nu
	if nu != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bp:
	hP = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ig
	Ih = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ih
	Ii = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ii
	Ij = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[31])))
	aB = Fn8620(m, Ij, b+48, 3)
	a = m.M
	if aB == 0 {
		e = hO
		d = b
		f = 8
		goto a
	}
	jM = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[30])))
	nw = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[29])))
	dw = 8
	nx = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[28])))
	dx = Fn8621(m, aB, nx)
	a = m.M
	if dx == 0 {
		A = dw
		B = aB
		goto d
	}
	ny = 0
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[1])))
	Im = m.Env.PyDict_SetItem(m, Il, nx, dx)
	a = m.M
	if Im < ny {
		G = dw
		H = aB
		I = dx
		J = ny
		goto f
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nz {
		goto bq
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = nA
	if nA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bq:
	dy = Fn8621(m, aB, nw)
	a = m.M
	if dy == 0 {
		A = dw
		B = aB
		goto d
	}
	nB = 0
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[1])))
	Ip = m.Env.PyDict_SetItem(m, Io, nw, dy)
	a = m.M
	if Ip < nB {
		G = dw
		H = aB
		I = dy
		J = nB
		goto f
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nC {
		goto br
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nD
	if nD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
br:
	dz = Fn8621(m, aB, nv)
	a = m.M
	if dz == 0 {
		A = dw
		B = aB
		goto d
	}
	nE = 0
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[1])))
	Is = m.Env.PyDict_SetItem(m, Ir, nv, dz)
	a = m.M
	if Is < nE {
		K = dw
		L = aB
		N = dz
		O = nE
		goto e
	}
	nF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nF {
		goto bs
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = nG
	if nG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bs:
	nH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nH {
		goto bt
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nI
	if nI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bt:
	W = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = It
	Iu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Iv
	Iw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Iw
	Ix = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ix
	Iy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Iy
	Iz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Iz
	IA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = IC
	ae4 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae4
	ID = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ID
	IE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IE
	IF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = IG
	IH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	dA = Fn8620(m, IH, b+48, 16)
	a = m.M
	if dA != 0 {
		goto fa
	}
	e = hO
	d = b
	f = 9
	goto a
ai:
	Fp = 0
	FP = Fp
	FQ = lr
	FR = ls
	FS = lt
	FT = Fp
	FU = lu
	FV = lv
	FW = lw
	goto bd
f:
	Fo = 0
	lr = G
	ls = H
	lt = I
	lu = Fo
	lv = J
	lw = Fo
	goto ai
fa:
	ag = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = II
	IJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IJ
	IK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IK
	IL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = IN
	IO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = IO
	IP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = IP
	IQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = IQ
	IR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = IR
	ae5 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae5
	IS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = IS
	IT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IT
	IU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = IU
	IV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = IV
	jN = 0
fb:
	nJ = *(*int32)(unsafe.Add(a, uint32(b+48+jN)))
	dB = Fn8621(m, dA, nJ)
	a = m.M
	if dB == 0 {
		goto bu
	}
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[1])))
	IY = m.Env.PyDict_SetItem(m, IX, nJ, dB)
	a = m.M
	if IY < 0 {
		goto bu
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nK {
		goto bv
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nL
	if nL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bv:
	nM = jN + 4
	if nM != 64 {
		jN = nM
		goto fb
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nN {
		goto bw
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nO
	if nO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bw:
	nP = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IZ
	w = 1
	I0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[49])))
	cw = Fn8620(m, I0, b+48, w)
	a = m.M
	if cw != 0 {
		goto fc
	}
	e = w
	d = b
	f = 28
	goto a
H:
	Fn = 0
	lr = gJ
	ls = gK
	lt = gL
	lu = gM
	lv = Fn
	lw = Fn
	goto ai
fc:
	nQ = 28
	I1 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[48])))
	dC = Fn8621(m, cw, nR)
	a = m.M
	if dC == 0 {
		A = nQ
		B = cw
		goto d
	}
	nS = 0
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[1])))
	I4 = m.Env.PyDict_SetItem(m, I3, nR, dC)
	a = m.M
	if I4 < nS {
		K = nQ
		L = cw
		N = dC
		O = nS
		goto e
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nT {
		goto bx
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nU
	if nU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bx:
	nV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nV {
		goto by
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nW
	if nW != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
by:
	hQ = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I5
	ae6 = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae6
	I6 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I6
	I7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[53])))
	X = Fn8620(m, I7, b+48, 4)
	a = m.M
	if X != 0 {
		goto fd
	}
	e = w
	d = b
	f = 30
	goto a
bu:
	gJ = 9
	gK = dA
	gL = dB
	gM = 0
	goto H
fd:
	hR = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[52])))
	nY = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[54])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[51])))
	bU = 30
	n0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[50])))
	dD = Fn8621(m, X, n0)
	a = m.M
	if dD == 0 {
		A = bU
		B = X
		goto d
	}
	n1 = 0
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[1])))
	Ja = m.Env.PyDict_SetItem(m, I9, n0, dD)
	a = m.M
	if Ja < n1 {
		G = bU
		H = X
		I = dD
		J = n1
		goto f
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n2 {
		goto bz
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n3
	if n3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bz:
	dE = Fn8621(m, X, nZ)
	a = m.M
	if dE == 0 {
		A = bU
		B = X
		goto d
	}
	n4 = 0
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[1])))
	Jd = m.Env.PyDict_SetItem(m, Jc, nZ, dE)
	a = m.M
	if Jd < n4 {
		G = bU
		H = X
		I = dE
		J = n4
		goto f
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < n5 {
		goto bA
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = n6
	if n6 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bA:
	dF = Fn8621(m, X, nY)
	a = m.M
	if dF == 0 {
		A = bU
		B = X
		goto d
	}
	n7 = 0
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[1])))
	Jg = m.Env.PyDict_SetItem(m, Jf, nY, dF)
	a = m.M
	if Jg < n7 {
		G = bU
		H = X
		I = dF
		J = n7
		goto f
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < n8 {
		goto bB
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = n9
	if n9 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bB:
	dG = Fn8621(m, X, nX)
	a = m.M
	if dG == 0 {
		A = bU
		B = X
		goto d
	}
	oa = 0
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[1])))
	Jj = m.Env.PyDict_SetItem(m, Ji, nX, dG)
	a = m.M
	if Jj < oa {
		K = bU
		L = X
		N = dG
		O = oa
		goto e
	}
	ob = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ob {
		goto bC
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oc
	if oc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bC:
	od = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < od {
		goto bD
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oe
	if oe != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	e4 = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Jn
	Jo = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[59])))
	Y = Fn8620(m, Jo, b+48, 4)
	a = m.M
	if Y == 0 {
		e = w
		d = b
		f = 31
		goto a
	}
	hS = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[58])))
	og = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[57])))
	oh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[56])))
	bV = 31
	oi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[55])))
	dH = Fn8621(m, Y, oi)
	a = m.M
	if dH == 0 {
		A = bV
		B = Y
		goto d
	}
	oj = 0
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[1])))
	Jr = m.Env.PyDict_SetItem(m, Jq, oi, dH)
	a = m.M
	if Jr < oj {
		G = bV
		H = Y
		I = dH
		J = oj
		goto f
	}
	ok = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ok {
		goto bE
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ol
	if ol != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bE:
	dI = Fn8621(m, Y, oh)
	a = m.M
	if dI == 0 {
		A = bV
		B = Y
		goto d
	}
	om = 0
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[1])))
	Ju = m.Env.PyDict_SetItem(m, Jt, oh, dI)
	a = m.M
	if Ju < om {
		G = bV
		H = Y
		I = dI
		J = om
		goto f
	}
	on = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < on {
		goto bF
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oo
	if oo != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bF:
	dJ = Fn8621(m, Y, og)
	a = m.M
	if dJ == 0 {
		A = bV
		B = Y
		goto d
	}
	op = 0
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[1])))
	Jx = m.Env.PyDict_SetItem(m, Jw, og, dJ)
	a = m.M
	if Jx < op {
		G = bV
		H = Y
		I = dJ
		J = op
		goto f
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < oq {
		goto bG
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = or
	if or != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bG:
	dK = Fn8621(m, Y, of)
	a = m.M
	if dK == 0 {
		A = bV
		B = Y
		goto d
	}
	os = 0
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[1])))
	JA = m.Env.PyDict_SetItem(m, Jz, of, dK)
	a = m.M
	if JA < os {
		K = bV
		L = Y
		N = dK
		O = os
		goto e
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ot {
		goto bH
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = ou
	if ou != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ov {
		goto bI
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ow
	if ow != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	jO = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JB
	JC = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JC
	JD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[62])))
	a4 = Fn8620(m, JD, b+48, 2)
	a = m.M
	if a4 == 0 {
		e = w
		d = b
		f = 32
		goto a
	}
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[61])))
	hT = 32
	oz = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[60])))
	dL = Fn8621(m, a4, oz)
	a = m.M
	if dL == 0 {
		A = hT
		B = a4
		goto d
	}
	oA = 0
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[1])))
	JG = m.Env.PyDict_SetItem(m, JF, oz, dL)
	a = m.M
	if JG < oA {
		G = hT
		H = a4
		I = dL
		J = oA
		goto f
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < oB {
		goto bJ
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = oC
	if oC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bJ:
	dM = Fn8621(m, a4, oy)
	a = m.M
	if dM == 0 {
		A = hT
		B = a4
		goto d
	}
	oD = 0
	JH = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[1])))
	JJ = m.Env.PyDict_SetItem(m, JI, oy, dM)
	a = m.M
	if JJ < oD {
		K = hT
		L = a4
		N = dM
		O = oD
		goto e
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < oE {
		goto bK
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = oF
	if oF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bK:
	oG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oG {
		goto bL
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oH
	if oH != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bL:
	e5 = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JK
	JL = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JL
	JM = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JM
	JN = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = JN
	JO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[67])))
	Z = Fn8620(m, JO, b+48, 4)
	a = m.M
	if Z == 0 {
		e = w
		d = b
		f = 33
		goto a
	}
	hU = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[66])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[65])))
	oK = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[64])))
	bW = 33
	oL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[63])))
	dN = Fn8621(m, Z, oL)
	a = m.M
	if dN == 0 {
		A = bW
		B = Z
		goto d
	}
	oM = 0
	JP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[1])))
	JR = m.Env.PyDict_SetItem(m, JQ, oL, dN)
	a = m.M
	if JR < oM {
		G = bW
		H = Z
		I = dN
		J = oM
		goto f
	}
	oN = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oN {
		goto bM
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oO
	if oO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bM:
	dO = Fn8621(m, Z, oK)
	a = m.M
	if dO == 0 {
		ak = bW
		al = Z
		goto h
	}
	oP = 0
	JS = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[1])))
	JU = m.Env.PyDict_SetItem(m, JT, oK, dO)
	a = m.M
	if JU < oP {
		G = bW
		H = Z
		I = dO
		J = oP
		goto f
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < oQ {
		goto bN
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = oR
	if oR != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bN:
	dP = Fn8621(m, Z, oJ)
	a = m.M
	if dP == 0 {
		ak = bW
		al = Z
		goto h
	}
	oS = 0
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[1])))
	JX = m.Env.PyDict_SetItem(m, JW, oJ, dP)
	a = m.M
	if JX < oS {
		G = bW
		H = Z
		I = dP
		J = oS
		goto f
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oT {
		goto bO
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oU
	if oU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bO:
	dQ = Fn8621(m, Z, oI)
	a = m.M
	if dQ == 0 {
		ak = bW
		al = Z
		goto h
	}
	oV = 0
	JY = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[1])))
	J0 = m.Env.PyDict_SetItem(m, JZ, oI, dQ)
	a = m.M
	if J0 < oV {
		K = bW
		L = Z
		N = dQ
		O = oV
		goto e
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oW {
		goto bP
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oX
	if oX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bP:
	oY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oY {
		goto bQ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oZ
	if oZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bQ:
	bX = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J1
	J2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J2
	J3 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J6
	J7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	dR = Fn8620(m, J8, b+48, 7)
	a = m.M
	if dR != 0 {
		goto fe
	}
	e = w
	d = b
	f = 34
	goto a
y:
	gN = dd
	gO = de
	gP = 0
	gQ = df
	goto O
h:
	dd = ak
	de = al
	df = 0
	goto y
fe:
	cx = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kf
	jP = 0
ff:
	o0 = *(*int32)(unsafe.Add(a, uint32(b+48+jP)))
	dS = Fn8621(m, dR, o0)
	a = m.M
	if dS == 0 {
		goto bR
	}
	Kg = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[1])))
	Ki = m.Env.PyDict_SetItem(m, Kh, o0, dS)
	a = m.M
	if Ki < 0 {
		goto bR
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < o1 {
		goto bS
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = o2
	if o2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bS:
	o3 = jP + 4
	if o3 != 28 {
		jP = o3
		goto ff
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o4 {
		goto bT
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = o5
	if o5 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bT:
	jQ = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kj
	Kk = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[78])))
	a5 = Fn8620(m, Kl, b+48, 2)
	a = m.M
	if a5 != 0 {
		goto fg
	}
	e = w
	d = b
	f = 43
	goto a
bU:
	p6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < p6 {
		goto bV
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = p7
	if p7 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bV:
	if p5 == 0 {
		goto Q
	}
	p8 = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LN
	LO = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[80])))
	cy = Fn8620(m, LO, b+48, 1)
	a = m.M
	if cy != 0 {
		goto fh
	}
	e = 1
	d = b
	f = 75
	goto a
bW:
	gJ = 57
	gK = d5
	gL = d6
	gM = 0
	goto H
bX:
	gJ = 47
	gK = d3
	gL = d4
	gM = 0
	goto H
bR:
	gJ = 34
	gK = dR
	gL = dS
	gM = 0
	goto H
fg:
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[77])))
	hV = 43
	o8 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[76])))
	dT = Fn8621(m, a5, o8)
	a = m.M
	if dT == 0 {
		ak = hV
		al = a5
		goto h
	}
	o9 = 0
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[1])))
	Ko = m.Env.PyDict_SetItem(m, Kn, o8, dT)
	a = m.M
	if Ko < o9 {
		G = hV
		H = a5
		I = dT
		J = o9
		goto f
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < pa {
		goto bY
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pb
	if pb != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bY:
	dU = Fn8621(m, a5, o7)
	a = m.M
	if dU == 0 {
		ak = hV
		al = a5
		goto h
	}
	pc = 0
	Kp = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[1])))
	Kr = m.Env.PyDict_SetItem(m, Kq, o7, dU)
	a = m.M
	if Kr < pc {
		K = hV
		L = a5
		N = dU
		O = pc
		goto e
	}
	pd = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < pd {
		goto bZ
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = pe
	if pe != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bZ:
	pf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pf {
		goto b0
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pg
	if pg != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b0:
	jR = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ks
	ae7 = *(*int64)(unsafe.Add(a, uint32(jR)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae7
	Kt = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[83])))
	aC = Fn8620(m, Kt, b+48, 3)
	a = m.M
	if aC == 0 {
		e = w
		d = b
		f = 44
		goto a
	}
	jS = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[84])))
	pi = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[82])))
	dV = 44
	pj = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[81])))
	dW = Fn8621(m, aC, pj)
	a = m.M
	if dW == 0 {
		ak = dV
		al = aC
		goto h
	}
	pk = 0
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[1])))
	Kw = m.Env.PyDict_SetItem(m, Kv, pj, dW)
	a = m.M
	if Kw < pk {
		G = dV
		H = aC
		I = dW
		J = pk
		goto f
	}
	pl = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pl {
		goto b1
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pm
	if pm != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
b1:
	dX = Fn8621(m, aC, pi)
	a = m.M
	if dX == 0 {
		ak = dV
		al = aC
		goto h
	}
	pn = 0
	Kx = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[1])))
	Kz = m.Env.PyDict_SetItem(m, Ky, pi, dX)
	a = m.M
	if Kz < pn {
		G = dV
		H = aC
		I = dX
		J = pn
		goto f
	}
	po = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < po {
		goto b2
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = pp
	if pp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
b2:
	dY = Fn8621(m, aC, ph)
	a = m.M
	if dY == 0 {
		ak = dV
		al = aC
		goto h
	}
	pq = 0
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[1])))
	KC = m.Env.PyDict_SetItem(m, KB, ph, dY)
	a = m.M
	if KC < pq {
		K = dV
		L = aC
		N = dY
		O = pq
		goto e
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pr {
		goto b3
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ps
	if ps != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
b3:
	pt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < pt {
		goto b4
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pu
	if pu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b4:
	jT = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KD
	KE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KE
	KF = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[87])))
	a6 = Fn8620(m, KF, b+48, 2)
	a = m.M
	if a6 == 0 {
		e = w
		d = b
		f = 45
		goto a
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[86])))
	hW = 45
	px = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[85])))
	dZ = Fn8621(m, a6, px)
	a = m.M
	if dZ == 0 {
		ak = hW
		al = a6
		goto h
	}
	py = 0
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[1])))
	KI = m.Env.PyDict_SetItem(m, KH, px, dZ)
	a = m.M
	if KI < py {
		G = hW
		H = a6
		I = dZ
		J = py
		goto f
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pz {
		goto b5
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pA
	if pA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b5:
	d0 = Fn8621(m, a6, pw)
	a = m.M
	if d0 == 0 {
		ak = hW
		al = a6
		goto h
	}
	pB = 0
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[1])))
	KL = m.Env.PyDict_SetItem(m, KK, pw, d0)
	a = m.M
	if KL < pB {
		K = hW
		L = a6
		N = d0
		O = pB
		goto e
	}
	pC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pC {
		goto b6
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pD
	if pD != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
b6:
	pE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pE {
		goto b7
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pF
	if pF != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b7:
	jU = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KM
	KN = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KN
	KO = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[90])))
	a7 = Fn8620(m, KO, b+48, 2)
	a = m.M
	if a7 == 0 {
		e = w
		d = b
		f = 46
		goto a
	}
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[89])))
	hX = 46
	pI = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[88])))
	d1 = Fn8621(m, a7, pI)
	a = m.M
	if d1 == 0 {
		ak = hX
		al = a7
		goto h
	}
	pJ = 0
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[1])))
	KR = m.Env.PyDict_SetItem(m, KQ, pI, d1)
	a = m.M
	if KR < pJ {
		G = hX
		H = a7
		I = d1
		J = pJ
		goto f
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pK {
		goto b8
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pL
	if pL != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
b8:
	d2 = Fn8621(m, a7, pH)
	a = m.M
	if d2 == 0 {
		ak = hX
		al = a7
		goto h
	}
	pM = 0
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[1])))
	KU = m.Env.PyDict_SetItem(m, KT, pH, d2)
	a = m.M
	if KU < pM {
		K = hX
		L = a7
		N = d2
		O = pM
		goto e
	}
	pN = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pN {
		goto b9
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pO
	if pO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
b9:
	pP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pP {
		goto ca
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pQ
	if pQ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ca:
	bp = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KV
	KW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KW
	KX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KX
	KY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = KY
	KZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KZ
	K0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K0
	K1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K1
	K2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K2
	K3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	d3 = Fn8620(m, K3, b+48, 8)
	a = m.M
	if d3 == 0 {
		e = w
		d = b
		f = 47
		goto a
	}
	bY = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K4
	K5 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K5
	K6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K7
	K8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K8
	K9 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K9
	La = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = La
	Lb = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Lb
	jV = 0
fi:
	pR = *(*int32)(unsafe.Add(a, uint32(b+48+jV)))
	d4 = Fn8621(m, d3, pR)
	a = m.M
	if d4 == 0 {
		goto bX
	}
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[1])))
	Le = m.Env.PyDict_SetItem(m, Ld, pR, d4)
	a = m.M
	if Le < 0 {
		goto bX
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pS {
		goto cb
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pT
	if pT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cb:
	pU = jV + 4
	if pU != 32 {
		jV = pU
		goto fi
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pV {
		goto cc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pW
	if pW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cc:
	am = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lf
	Lg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lg
	Lh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lh
	Li = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Li
	Lj = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lj
	Lk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Lk
	Ll = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ll
	ae8 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ae8
	Lm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Lm
	Ln = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ln
	Lo = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Lo
	Lp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lp
	Lq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lq
	Lr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[113])))
	d5 = Fn8620(m, Lr, b+48, 14)
	a = m.M
	if d5 == 0 {
		e = w
		d = b
		f = 57
		goto a
	}
	aD = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ls
	Lt = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lt
	Lu = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lu
	Lv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Lv
	Lw = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lw
	Lx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Lx
	Ly = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ly
	ae9 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ae9
	Lz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Lz
	LA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = LA
	LB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = LB
	LC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = LC
	LD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LD
	jW = 0
fj:
	pX = *(*int32)(unsafe.Add(a, uint32(b+48+jW)))
	d6 = Fn8621(m, d5, pX)
	a = m.M
	if d6 == 0 {
		goto bW
	}
	LE = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[1])))
	LG = m.Env.PyDict_SetItem(m, LF, pX, d6)
	a = m.M
	if LG < 0 {
		goto bW
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pY {
		goto cd
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pZ
	if pZ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cd:
	p0 = jW + 4
	if p0 != 56 {
		jW = p0
		goto fj
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < p1 {
		goto ce
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = p2
	if p2 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ce:
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[32])))
	a8 = Fn8622(m, LI)
	a = m.M
	if a8 == 0 {
		e = w
		d = b
		f = 74
		goto a
	}
	LJ = m.G12
	if a8 == LJ {
		goto cf
	}
	LK = m.G11
	if a8 == LK {
		goto cf
	}
	LL = m.G5
	if a8 != LL {
		goto fk
	}
cf:
	LM = m.G12
	p5 = base.B2i32(a8 == LM)
	goto bU
fk:
	p3 = 0
	p4 = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	if p3 <= p4 {
		p5 = p4
		goto bU
	}
	dd = 74
	de = a8
	df = p3
	goto y
R:
	Fm = 0
	Fr = iU
	Fs = iV
	Ft = Fm
	Fu = iW
	Fv = Fm
	goto e3
z:
	iT = 0
	Fx = iT
	Fy = da
	Fz = db
	FA = dc
	FB = iT
	FC = iT
	FD = iT
	goto e4
S:
	eP = 0
	hc = eP
	hd = b
	he = iQ
	hf = iR
	hg = eP
	hh = eP
	hi = eP
	hj = eP
	hk = iS
	hl = eP
	goto bc
aj:
	eO = 0
	hc = eO
	hd = b
	he = 103
	hf = lq
	hg = eO
	hh = eO
	hi = eO
	hj = eO
	hk = br
	hl = eO
	goto bc
cg:
	c9 = 0
	gR = c9
	gS = b
	gT = Fj
	gU = c9
	gV = c9
	gW = c9
	gX = c9
	gY = c9
	gZ = c9
	g0 = Fk
	g1 = Fl
	goto bb
ch:
	Fi = 0
	iX = Fa
	iY = Fb
	iZ = Fc
	i0 = Fi
	i1 = Fi
	i2 = Fd
	i3 = Fe
	i4 = Ff
	i5 = Fg
	i6 = Fh
	goto Z
I:
	lp = 0
	j = gB
	k = b
	l = gC
	n = gD
	o = gE
	p = gF
	q = gG
	r = lp
	s = lp
	t = gH
	u = gI
	v = lp
	goto b
j:
	gB = 0
	gC = as
	gD = at
	gE = au
	gF = av
	gG = aw
	gH = ax
	gI = ay
	goto I
ci:
	E9 = 0
	as = E4
	at = E5
	au = E6
	av = E9
	aw = E9
	ax = E7
	ay = E8
	goto j
t:
	E3 = 0
	aM = cj
	aN = b
	aO = ck
	az = cl
	aP = E3
	aQ = ab
	aR = E3
	aS = cm
	aT = cn
	aU = co
	aV = cp
	aW = aa
	aX = aE
	goto k
cj:
	cj = EY
	ck = EZ
	cl = Q
	cm = 0
	cn = E0
	co = E1
	cp = E2
	goto t
ak:
	iP = 0
	EY = iP
	EZ = lo
	E0 = iP
	E1 = iP
	E2 = iP
	goto cj
al:
	gA = 0
	aM = gA
	aN = b
	aO = j5
	az = Q
	aP = bt
	aQ = ab
	aR = gA
	aS = gA
	aT = gA
	aU = ln
	aV = gA
	aW = aa
	aX = aE
	goto k
ck:
	gz = 0
	aM = gz
	aN = b
	aO = EV
	az = Q
	aP = gz
	aQ = ab
	aR = EW
	aS = EX
	aT = gz
	aU = gz
	aV = gz
	aW = aa
	aX = aE
	goto k
cl:
	lm = 0
	j = lm
	k = b
	l = kd
	n = EP
	o = g
	p = EQ
	q = ER
	r = ES
	s = lm
	t = ET
	u = EU
	v = lm
	goto b
am:
	EP = lj
	EQ = 0
	ER = i
	ES = lk
	ET = h
	EU = ll
	goto cl
u:
	EO = 0
	as = ci
	at = c
	au = g
	av = EO
	aw = i
	ax = h
	ay = EO
	goto j
i:
	lj = c
	lk = aj
	ll = x
	goto am
cm:
	tl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < tl {
		goto cn
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = tm
	if tm != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cn:
	if tk == 0 {
		goto T
	}
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ != 0 {
		goto fl
	}
	fh = 0
	j = fh
	k = b
	l = 336
	n = c
	o = g
	p = fh
	q = i
	r = kf
	s = fh
	t = h
	u = fh
	v = fh
	goto b
co:
	gJ = 79
	gK = ea
	gL = eb
	gM = 0
	goto H
Q:
	jZ = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	MF = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[114])))
	MG = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[115])))
	MH = m.Env.PyDict_SetItem(m, ME, MF, MG)
	a = m.M
	if 0 <= MH {
		goto fm
	}
	e = w
	d = b
	f = 93
	goto a
fh:
	p9 = 75
	LP = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[79])))
	d7 = Fn8621(m, cy, qa)
	a = m.M
	if d7 == 0 {
		ak = p9
		al = cy
		goto h
	}
	qb = 0
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[1])))
	LS = m.Env.PyDict_SetItem(m, LR, qa, d7)
	a = m.M
	if LS < qb {
		K = p9
		L = cy
		N = d7
		O = qb
		goto e
	}
	qc = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qc {
		goto cp
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qd
	if qd != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cp:
	qe = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qe {
		goto cq
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qf
	if qf != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cq:
	qg = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LT
	LU = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[53])))
	cz = Fn8620(m, LU, b+48, 1)
	a = m.M
	if cz == 0 {
		e = 1
		d = b
		f = 77
		goto a
	}
	qh = 77
	LV = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[116])))
	d8 = Fn8621(m, cz, qi)
	a = m.M
	if d8 == 0 {
		ak = qh
		al = cz
		goto h
	}
	qj = 0
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[1])))
	LY = m.Env.PyDict_SetItem(m, LX, qi, d8)
	a = m.M
	if LY < qj {
		K = qh
		L = cz
		N = d8
		O = qj
		goto e
	}
	qk = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < qk {
		goto cr
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ql
	if ql != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
cr:
	qm = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qm {
		goto cs
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qn
	if qn != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cs:
	qo = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LZ
	L0 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[90])))
	cA = Fn8620(m, L0, b+48, 1)
	a = m.M
	if cA == 0 {
		e = 1
		d = b
		f = 78
		goto a
	}
	qp = 78
	L3 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[117])))
	d9 = Fn8621(m, cA, qq)
	a = m.M
	if d9 == 0 {
		ak = qp
		al = cA
		goto h
	}
	qr = 0
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[1])))
	Ma = m.Env.PyDict_SetItem(m, L7, qq, d9)
	a = m.M
	if Ma < qr {
		K = qp
		L = cA
		N = d9
		O = qr
		goto e
	}
	qs = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qs {
		goto ct
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = qt
	if qt != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ct:
	qu = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qu {
		goto cu
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qv
	if qv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cu:
	a9 = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Mb
	Mc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mc
	Md = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Me
	Mf = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Mf
	Mg = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Mg
	Mh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Mh
	Mi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Mi
	Mj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Mj
	Mk = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[99])))
	ea = Fn8620(m, Mk, b+48, 9)
	a = m.M
	if ea == 0 {
		e = 1
		d = b
		f = 79
		goto a
	}
	bq = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ml
	Mm = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mm
	Mn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mn
	Mo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Mo
	Mp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Mp
	Mq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Mq
	Mr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Mr
	Ms = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ms
	Mt = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Mt
	jX = 0
fn:
	qw = *(*int32)(unsafe.Add(a, uint32(b+48+jX)))
	eb = Fn8621(m, ea, qw)
	a = m.M
	if eb == 0 {
		goto co
	}
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[1])))
	Mw = m.Env.PyDict_SetItem(m, Mv, qw, eb)
	a = m.M
	if Mw < 0 {
		goto co
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qx {
		goto cv
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qy
	if qy != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cv:
	qz = jX + 4
	if qz != 36 {
		jX = qz
		goto fn
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qA {
		goto cw
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qB
	if qB != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cw:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[127])))
	ec = Fn8622(m, My)
	a = m.M
	if ec == 0 {
		e = 1
		d = b
		f = 91
		goto a
	}
	qC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qC
	jY = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mz
	MA = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = MA
	cB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[130])))
	if cB != 0 {
		goto fo
	}
	qI = ec
fp:
	cC = 0
	eQ = cC
	eR = b
	eS = 91
	eT = cC
	eU = cC
	eV = cC
	eW = cC
	eX = cC
	eY = qC
	eZ = qI
	e0 = cC
	goto P
fq:
	qJ = 0
	qK = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[1])))
	MC = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[128])))
	MD = m.Env.PyDict_SetItem(m, MB, MC, ed)
	a = m.M
	if qJ <= MD {
		goto fr
	}
	dd = 91
	de = ed
	df = qJ
	goto y
fo:
	qD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qD {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = qD + 1
fs:
	ed = m.Env.PyObject_Vectorcall(m, ec, b+52, int32(-2147483647), cB)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qE {
		goto cx
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qF
	if qF != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cx:
	qG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qG {
		goto cy
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qH
	if qH != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
cy:
	if ed != 0 {
		goto fq
	}
	qI = 0
	goto fp
fr:
	qL = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qL {
		goto Q
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qM
	if qM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	goto Q
fm:
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[127])))
	e6 = Fn8622(m, MJ)
	a = m.M
	if e6 == 0 {
		e = w
		d = b
		f = 95
		goto a
	}
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qN
	MK = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ML
	ee = Fn8623(m, e6, b+52, -2147483647, qN)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qO {
		goto cz
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = qP
	if qP != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cz:
	if ee == 0 {
		e = w
		d = b
		f = 95
		goto a
	}
	qQ = 0
	qR = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[1])))
	MN = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[131])))
	MO = m.Env.PyDict_SetItem(m, MM, MN, ee)
	a = m.M
	if !(qQ <= MO) {
		dd = 95
		de = ee
		df = qQ
		goto y
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qS {
		goto cA
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qT
	if qT != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cA:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		e = w
		d = b
		f = 98
		goto a
	}
	qU = 0
	j0 = 98
	qV = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[132])))
	MQ = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[133])))
	MR = m.Env.PyDict_SetItem(m, aY, MP, MQ)
	a = m.M
	if MR < qU {
		iU = j0
		iV = aY
		iW = qU
		goto R
	}
	qW = 0
	qX = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[134])))
	MT = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[135])))
	MU = m.Env.PyDict_SetItem(m, aY, MS, MT)
	a = m.M
	if MU < qW {
		iU = j0
		iV = aY
		iW = qW
		goto R
	}
	hY = 0
	e7 = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[136])))
	MW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[137])))
	MX = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	MY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[138])))
	bZ = Fn8624(m, e7+768928, hY, MV, hY, MW, MX, MY)
	a = m.M
	if bZ == hY {
		da = j0
		db = aY
		dc = hY
		goto z
	}
	MZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aY
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8 + 1
	if e8 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	qY = 0
	qZ = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[1])))
	M1 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[136])))
	M2 = m.Env.PyDict_SetItem(m, M0, M1, bZ)
	a = m.M
	if !(qY <= M2) {
		iQ = 98
		iR = qY
		iS = bZ
		goto S
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < q0 {
		goto cB
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = q1
	if q1 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cB:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		e = w
		d = b
		f = 103
		goto a
	}
	q2 = 0
	q3 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[139])))
	M4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[140])))
	M5 = m.Env.PyDict_SetItem(m, br, M3, M4)
	a = m.M
	if M5 < q2 {
		lq = q2
		goto aj
	}
	q4 = 0
	q5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[134])))
	M7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[141])))
	M8 = m.Env.PyDict_SetItem(m, br, M6, M7)
	a = m.M
	if M8 < q4 {
		lq = q4
		goto aj
	}
	hZ = 0
	e9 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[142])))
	Na = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[137])))
	Nb = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	Nc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[143])))
	b0 = Fn8624(m, e9+768944, hZ, M9, hZ, Na, Nb, Nc)
	a = m.M
	if b0 == hZ {
		lq = hZ
		goto aj
	}
	Nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = br
	fa = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fa {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fa + 1
	if fa == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fa
	if fa != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	q6 = 0
	q7 = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[1])))
	Nf = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[142])))
	Ng = m.Env.PyDict_SetItem(m, Ne, Nf, b0)
	a = m.M
	if !(q6 <= Ng) {
		dd = 103
		de = b0
		df = q6
		goto y
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < q8 {
		goto cC
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = q9
	if q9 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cC:
	Nh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Nh
	j1 = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ni
	Nj = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nj
	Nk = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Nk
	ef = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if ef == 0 {
		e = w
		d = b
		f = 111
		goto a
	}
	j2 = 0
	ra = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	Nm = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[147])))
	Nn = m.Env.PyDict_SetItem(m, Nl, Nm, ef)
	a = m.M
	if !(j2 <= Nn) {
		dd = 111
		de = ef
		df = j2
		goto y
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rb {
		goto cD
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rc
	if rc != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cD:
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[28])))
	eg = Fn8622(m, Np)
	a = m.M
	if eg == 0 {
		e = w
		d = b
		f = 113
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	cD = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cD == 0 {
		dd = 113
		de = eg
		df = j2
		goto y
	}
	rd = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rd {
		goto cE
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = re
	if re != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
cE:
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[147])))
	eh = Fn8622(m, Nr)
	a = m.M
	if eh == 0 {
		iQ = 113
		iR = 0
		iS = cD
		goto S
	}
	ei = m.Env.PyNumber_Add(m, cD, eh)
	a = m.M
	if ei != 0 {
		goto ft
	}
	j3 = 0
	rw = 113
	rx = eh
	ry = j3
	rz = j3
	rA = j3
	rB = cD
fu:
	rC = 0
	Fa = rC
	Fb = rw
	Fc = rx
	Fd = rC
	Fe = ry
	Ff = rz
	Fg = rA
	Fh = rB
	goto ch
fv:
	rD = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[148])))
	NB = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[137])))
	ab = Fn8627(m, aE, aa, rF, rF, rD, NB)
	a = m.M
	if ab != 0 {
		goto fw
	}
	cE = 0
	aM = cE
	aN = b
	aO = h0
	az = P
	aP = cE
	aQ = cE
	aR = cE
	aS = cE
	aT = cE
	aU = rD
	aV = cE
	aW = aa
	aX = aE
	goto k
ft:
	rf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rf {
		goto cF
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rg
	if rg != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cF:
	rh = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rh {
		goto cG
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ri
	if ri != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cG:
	rj = 0
	rk = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[1])))
	Nt = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[149])))
	Nu = m.Env.PyDict_SetItem(m, Ns, Nt, ei)
	a = m.M
	if !(rj <= Nu) {
		Fj = 113
		Fk = ei
		Fl = rj
		goto cg
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rl {
		goto cH
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = rm
	if rm != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cH:
	rn = 1
	ro = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[1])))
	Nw = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[150])))
	Nx = m.G11
	Ny = m.Env.PyDict_SetItem(m, Nv, Nw, Nx)
	a = m.M
	if !(0 <= Ny) {
		e = rn
		d = b
		f = 118
		goto a
	}
	Nz = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[18])))
	ej = Fn8622(m, NA)
	a = m.M
	if ej == 0 {
		e = rn
		d = b
		f = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == 0 {
		Fj = 122
		Fk = ej
		Fl = 0
		goto cg
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rp {
		goto cI
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rq
	if rq != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cI:
	rr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rr {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = rr + 1
fx:
	h0 = 122
	aa = Fn8625(m, P)
	a = m.M
	if aa == 0 {
		bs = 0
		aM = bs
		aN = b
		aO = h0
		az = P
		aP = bs
		aQ = bs
		aR = bs
		aS = bs
		aT = bs
		aU = bs
		aV = bs
		aW = bs
		aX = P
		goto k
	}
	rs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rs {
		goto cJ
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rt
	if rt != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cJ:
	ru = 0
	aE = Fn8626(m, ru, aa)
	a = m.M
	if aE != 0 {
		goto fv
	}
	rv = 0
	rw = h0
	rx = P
	ry = rv
	rz = ru
	rA = rv
	rB = aa
	goto fu
fw:
	if aa == P {
		goto fy
	}
	rG = 0
	NC = m.G1
	ND = m.Env.PyDict_SetItemString(m, ab, NC+79956, P)
	a = m.M
	if !(rG <= ND) {
		h1 = 0
		cj = h1
		ck = h0
		cl = P
		cm = rG
		cn = h1
		co = h1
		cp = h1
		goto t
	}
fy:
	rH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rH {
		goto cK
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rI
	if rI != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cK:
	rJ = 0
	Q = m.Env.PyList_New(m, rJ)
	a = m.M
	if Q == 0 {
		E4 = 122
		E5 = rJ
		E6 = ab
		E7 = aa
		E8 = aE
		goto ci
	}
	h2 = 123
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[45])))
	ek = Fn8622(m, NF)
	a = m.M
	if ek == 0 {
		lo = h2
		goto ak
	}
	rK = 0
	fb = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[151])))
	NH = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[137])))
	NI = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[152])))
	cF = Fn8624(m, fb+768960, 1, NG, rK, NH, NI, NJ)
	a = m.M
	if cF == 0 {
		j4 = 0
		cj = j4
		ck = h2
		cl = Q
		cm = ek
		cn = j4
		co = rK
		cp = j4
		goto t
	}
	NK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	NL = m.Env.PyList_Append(m, Q, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rL
	el = Fn8623(m, ek, b+52, -2147483647, rL)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rM {
		goto cL
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rN
	if rN != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cL:
	rO = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rO {
		goto cM
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = rP
	if rP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cM:
	if el == 0 {
		lo = h2
		goto ak
	}
	rQ = 0
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[153])))
	NO = Fn8628(m, ab, NN, el)
	a = m.M
	if !(rQ <= NO) {
		fc = 0
		aM = fc
		aN = b
		aO = h2
		az = Q
		aP = el
		aQ = ab
		aR = fc
		aS = rQ
		aT = fc
		aU = fc
		aV = fc
		aW = aa
		aX = aE
		goto k
	}
	rR = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < rR {
		goto cN
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = rS
	if rS != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cN:
	j5 = 321
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		lo = j5
		goto ak
	}
	rT = 0
	rU = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[154])))
	NQ = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[34])))
	NR = m.Env.PyDict_SetItem(m, bt, NP, NQ)
	a = m.M
	if NR < rT {
		ln = rT
		goto al
	}
	rV = 0
	rW = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[134])))
	NT = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[140])))
	NU = m.Env.PyDict_SetItem(m, bt, NS, NT)
	a = m.M
	if NU < rV {
		ln = rV
		goto al
	}
	h3 = 0
	fd = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[155])))
	NW = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[137])))
	NX = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	NY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[156])))
	ba = Fn8624(m, fd+768976, h3, NV, h3, NW, NX, NY)
	a = m.M
	if ba == h3 {
		ln = h3
		goto al
	}
	NZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	N0 = m.Env.PyList_Append(m, Q, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = bt
	fe = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fe {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fe + 1
	if fe == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fe
	if fe != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ap:
	N1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	N2 = m.G10
	N3 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[157])))
	if N1 != N2 {
		goto fz
	}
	N4 = m.Env.PyDict_SetItem(m, ab, rX, ba)
	a = m.M
	rY = N4
fA:
	rZ = 0
	if rY < rZ {
		EV = j5
		EW = rZ
		EX = ba
		goto ck
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < r0 {
		goto cO
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = r1
	if r1 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cO:
	em = 0
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[148])))
	an = Fn8629(m, aE, N7, aa, ab, em, em)
	a = m.M
	if an != 0 {
		goto fB
	}
	j6 = 0
	EY = em
	EZ = 122
	E0 = j6
	E1 = j6
	E2 = j6
	goto cj
fz:
	N5 = m.Env.PyObject_SetItem(m, ab, rX, ba)
	a = m.M
	rY = N5
	goto fA
fB:
	N8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	en = 121
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[48])))
	b1 = Fn8622(m, Oa)
	a = m.M
	if b1 == 0 {
		j7 = 0
		cj = em
		ck = en
		cl = Q
		cm = an
		cn = j7
		co = j7
		cp = j7
		goto t
	}
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[69])))
	eo = Fn8622(m, Oc)
	a = m.M
	if eo == 0 {
		r2 = 0
		cj = em
		ck = en
		cl = Q
		cm = an
		cn = r2
		co = b1
		cp = r2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eo
	ep = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ep == 0 {
		cj = em
		ck = en
		cl = Q
		cm = an
		cn = 0
		co = b1
		cp = eo
		goto t
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < r3 {
		goto cP
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = r4
	if r4 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	Od = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Od
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j8
	Oe = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[158])))
	if cG == 0 {
		cj = 0
		ck = en
		cl = Q
		cm = an
		cn = ep
		co = b1
		cp = j8
		goto t
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < r5 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = r5 + 1
fC:
	ff = m.Env.PyObject_Vectorcall(m, b1, b+52, int32(-2147483648), cG)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < r6 {
		goto cQ
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = r7
	if r7 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cQ:
	r8 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < r8 {
		goto cR
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = r9
	if r9 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cR:
	sa = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sa {
		goto cS
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = sb
	if sb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cS:
	if ff == 0 {
		j9 = 0
		cj = j9
		ck = en
		cl = Q
		cm = an
		cn = j9
		co = j9
		cp = j8
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ka
	eq = Fn8623(m, ff, b+52, -2147483647, ka)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < sc {
		goto cT
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sd
	if sd != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
cT:
	if eq == 0 {
		EV = en
		EW = ka
		EX = an
		goto ck
	}
	Fn8630(m, Q, an)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < se {
		goto cU
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sf
	if sf != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cU:
	sg = 0
	sh = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[1])))
	Og = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[148])))
	Oh = m.Env.PyDict_SetItem(m, Of, Og, eq)
	a = m.M
	if !(sg <= Oh) {
		as = 122
		at = eq
		au = ab
		av = sg
		aw = an
		ax = aa
		ay = aE
		goto j
	}
	si = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < si {
		goto cV
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sj
	if sj != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cV:
	sk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < sk {
		goto cW
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = sl
	if sl != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cW:
	sm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sm {
		goto cX
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sn
	if sn != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cX:
	so = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < so {
		goto cY
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = sp
	if sp != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cY:
	sq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < sq {
		goto cZ
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = sr
	if sr != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cZ:
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[159])))
	kb = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[160])))
	Oi = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Oi)+72))
	if su == 0 {
		goto fD
	}
	Oj = m.T0[su].(func(*base.Module, int32, int32) int32)(m, kb, st)
	a = m.M
	cH = Oj
fE:
	sv = 1
	if cH != 0 {
		goto fF
	}
	e = sv
	d = b
	f = 330
	goto a
fD:
	Ok = m.Env.PyObject_GetAttr(m, kb, st)
	a = m.M
	cH = Ok
	goto fE
fF:
	kc = 0
	sw = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[1])))
	Om = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[161])))
	On = m.Env.PyDict_SetItem(m, Ol, Om, cH)
	a = m.M
	if !(kc <= On) {
		iQ = 330
		iR = kc
		iS = cH
		goto S
	}
	sx = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < sx {
		goto c0
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = sy
	if sy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
c0:
	Oo = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[104])))
	er = Fn8622(m, Op)
	a = m.M
	if er == 0 {
		e = sv
		d = b
		f = 333
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		iQ = 333
		iR = kc
		iS = er
		goto S
	}
	sz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < sz {
		goto c1
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = sA
	if sA != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
c1:
	sB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sB {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = sB + 1
fG:
	g = Fn8625(m, R)
	a = m.M
	if g == 0 {
		cI = 0
		gR = cI
		gS = b
		gT = 333
		gU = cI
		gV = cI
		gW = cI
		gX = cI
		gY = cI
		gZ = R
		g0 = R
		g1 = cI
		goto bb
	}
	sC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sC {
		goto c2
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sD
	if sD != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c2:
	kd = 333
	sE = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto fH
	}
	sF = 0
fI:
	ke = 0
	EP = ke
	EQ = ke
	ER = ke
	ES = sE
	ET = sF
	EU = R
	goto cl
fJ:
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[129])))
	Os = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[137])))
	c = Fn8627(m, i, g, sH, sH, h, Os)
	a = m.M
	if c != 0 {
		goto fK
	}
	lj = 0
	lk = sE
	ll = R
	goto am
fH:
	Oq = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[148])))
	i = Fn8622(m, Or)
	a = m.M
	if i != 0 {
		goto fJ
	}
	sF = h
	goto fI
fK:
	if g == R {
		goto fL
	}
	sI = 0
	Ot = m.G1
	Ou = m.Env.PyDict_SetItemString(m, c, Ot+79956, R)
	a = m.M
	if Ou < sI {
		lj = c
		lk = sI
		ll = R
		goto am
	}
fL:
	sJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sJ {
		goto c3
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sK
	if sK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c3:
	x = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if x == 0 {
		ci = kd
		goto u
	}
	sL = 0
	sM = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[162])))
	Ow = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[163])))
	Ox = m.Env.PyDict_SetItem(m, x, Ov, Ow)
	a = m.M
	if Ox < sL {
		aj = sL
		goto i
	}
	sN = 0
	sO = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[164])))
	Oz = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[165])))
	OA = m.Env.PyDict_SetItem(m, x, Oy, Oz)
	a = m.M
	if OA < sN {
		aj = sN
		goto i
	}
	sP = 0
	sQ = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[166])))
	OC = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[165])))
	OD = m.Env.PyDict_SetItem(m, x, OB, OC)
	a = m.M
	if OD < sP {
		aj = sP
		goto i
	}
	sR = 0
	sS = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[167])))
	OF = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[168])))
	OG = m.Env.PyDict_SetItem(m, x, OE, OF)
	a = m.M
	if OG < sR {
		aj = sR
		goto i
	}
	sT = 0
	sU = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[169])))
	OI = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[170])))
	OJ = m.Env.PyDict_SetItem(m, x, OH, OI)
	a = m.M
	if OJ < sT {
		aj = sT
		goto i
	}
	sV = 0
	sW = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[171])))
	OL = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[172])))
	OM = m.Env.PyDict_SetItem(m, x, OK, OL)
	a = m.M
	if OM < sV {
		aj = sV
		goto i
	}
	sX = 0
	sY = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[173])))
	OO = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[174])))
	OP = m.Env.PyDict_SetItem(m, x, ON, OO)
	a = m.M
	if OP < sX {
		aj = sX
		goto i
	}
	sZ = 0
	s0 = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[175])))
	OR = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[176])))
	OS = m.Env.PyDict_SetItem(m, x, OQ, OR)
	a = m.M
	if OS < sZ {
		aj = sZ
		goto i
	}
	s1 = 0
	s2 = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[177])))
	OU = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[178])))
	OV = m.Env.PyDict_SetItem(m, x, OT, OU)
	a = m.M
	if OV < s1 {
		aj = s1
		goto i
	}
	s3 = 0
	s4 = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[179])))
	OX = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[180])))
	OY = m.Env.PyDict_SetItem(m, x, OW, OX)
	a = m.M
	if OY < s3 {
		aj = s3
		goto i
	}
	s5 = 0
	s6 = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[181])))
	O0 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[182])))
	O1 = m.Env.PyDict_SetItem(m, x, OZ, O0)
	a = m.M
	if O1 < s5 {
		aj = s5
		goto i
	}
	s7 = 0
	s8 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[183])))
	O3 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[184])))
	O4 = m.Env.PyDict_SetItem(m, x, O2, O3)
	a = m.M
	if O4 < s7 {
		aj = s7
		goto i
	}
	s9 = 0
	ta = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[185])))
	O6 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[186])))
	O7 = m.Env.PyDict_SetItem(m, x, O5, O6)
	a = m.M
	if O7 < s9 {
		aj = s9
		goto i
	}
	tb = 0
	tc = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[187])))
	O9 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[186])))
	Pa = m.Env.PyDict_SetItem(m, x, O8, O9)
	a = m.M
	if Pa < tb {
		aj = tb
		goto i
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pc = m.G10
	Pd = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[188])))
	if Pb != Pc {
		goto fM
	}
	Pe = m.Env.PyDict_SetItem(m, c, td, x)
	a = m.M
	te = Pe
fN:
	tf = 0
	if te < tf {
		aj = tf
		goto i
	}
	tg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tg {
		goto c4
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = th
	if th != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c4:
	kf = 0
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[32])))
	bb = Fn8622(m, Ph)
	a = m.M
	if bb != 0 {
		goto fO
	}
	fg = 0
	j = fg
	k = b
	l = 334
	n = c
	o = g
	p = fg
	q = i
	r = kf
	s = fg
	t = h
	u = fg
	v = fg
	goto b
fM:
	Pf = m.Env.PyObject_SetItem(m, c, td, x)
	a = m.M
	te = Pf
	goto fN
fO:
	Pi = m.G12
	if bb == Pi {
		goto c5
	}
	Pj = m.G11
	if bb == Pj {
		goto c5
	}
	Pk = m.G5
	if bb != Pk {
		goto fP
	}
c5:
	Pl = m.G12
	tk = base.B2i32(bb == Pl)
	goto cm
fP:
	ti = 0
	tj = m.Env.PyObject_IsTrue(m, bb)
	a = m.M
	if ti <= tj {
		tk = tj
		goto cm
	}
	h4 = 0
	j = h4
	k = b
	l = 334
	n = c
	o = g
	p = h4
	q = i
	r = h4
	s = h4
	t = h
	u = bb
	v = ti
	goto b
c6:
	iO = 0
	j = iO
	k = b
	l = 343
	n = c
	o = g
	p = iO
	q = i
	r = iO
	s = iO
	t = h
	u = EM
	v = EN
	goto b
c7:
	iN = 0
	j = iN
	k = b
	l = 349
	n = c
	o = g
	p = iN
	q = i
	r = iN
	s = iN
	t = h
	u = EK
	v = EL
	goto b
T:
	Qi = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[55])))
	cO = Fn8622(m, Qj)
	a = m.M
	if cO != 0 {
		goto fQ
	}
	EI = kf
	EJ = 0
fR:
	iM = 0
	j = iM
	k = b
	l = 351
	n = c
	o = g
	p = iM
	q = i
	r = EI
	s = iM
	t = h
	u = EJ
	v = iM
	goto b
fl:
	Pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pn = m.G10
	Po = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[162])))
	if Pm != Pn {
		goto fS
	}
	Pp = m.Env.PyDict_SetItem(m, c, tn, cJ)
	a = m.M
	to = Pp
fT:
	tp = 0
	if tp <= to {
		goto fU
	}
	h5 = 0
	j = h5
	k = b
	l = 336
	n = c
	o = g
	p = h5
	q = i
	r = h5
	s = h5
	t = h
	u = cJ
	v = tp
	goto b
fS:
	Pq = m.Env.PyObject_SetItem(m, c, tn, cJ)
	a = m.M
	to = Pq
	goto fT
fU:
	tq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < tq {
		goto c8
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = tr
	if tr != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
c8:
	Pr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ps = m.G10
	Pt = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[164])))
	if Pr != Ps {
		goto fV
	}
	Pu = m.G5
	Pv = m.Env.PyDict_SetItem(m, c, ts, Pu)
	a = m.M
	tt = Pv
fW:
	tu = 0
	if tu <= tt {
		goto fX
	}
	as = 337
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = tu
	goto j
fV:
	Pw = m.G5
	Px = m.Env.PyObject_SetItem(m, c, ts, Pw)
	a = m.M
	tt = Px
	goto fW
fX:
	Py = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pz = m.G10
	PA = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[166])))
	if Py != Pz {
		goto fY
	}
	PB = m.G5
	PC = m.Env.PyDict_SetItem(m, c, tv, PB)
	a = m.M
	tw = PC
fZ:
	kg = 0
	if kg <= tw {
		goto f0
	}
	as = 338
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = kg
	goto j
fY:
	PD = m.G5
	PE = m.Env.PyObject_SetItem(m, c, tv, PD)
	a = m.M
	tw = PE
	goto fZ
f0:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		fi = 0
		j = fi
		k = b
		l = 339
		n = c
		o = g
		p = fi
		q = i
		r = fi
		s = fi
		t = h
		u = kg
		v = fi
		goto b
	}
	PF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PG = m.G10
	PH = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[167])))
	if PF != PG {
		goto f1
	}
	PI = m.Env.PyDict_SetItem(m, c, tx, cK)
	a = m.M
	ty = PI
f2:
	tz = 0
	if tz <= ty {
		goto f3
	}
	h6 = 0
	j = h6
	k = b
	l = 339
	n = c
	o = g
	p = h6
	q = i
	r = h6
	s = h6
	t = h
	u = cK
	v = tz
	goto b
f1:
	PJ = m.Env.PyObject_SetItem(m, c, tx, cK)
	a = m.M
	ty = PJ
	goto f2
f3:
	tA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < tA {
		goto c9
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = tB
	if tB != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
c9:
	PK = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[55])))
	cL = Fn8622(m, PL)
	a = m.M
	if cL == 0 {
		es = 0
		j = es
		k = b
		l = 342
		n = c
		o = g
		p = es
		q = i
		r = es
		s = es
		t = h
		u = es
		v = es
		goto b
	}
	PM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PN = m.G10
	PO = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[173])))
	if PM != PN {
		goto f4
	}
	PP = m.Env.PyDict_SetItem(m, c, tC, cL)
	a = m.M
	tD = PP
f5:
	tE = 0
	if tE <= tD {
		goto f6
	}
	h7 = 0
	j = h7
	k = b
	l = 342
	n = c
	o = g
	p = h7
	q = i
	r = h7
	s = h7
	t = h
	u = cL
	v = tE
	goto b
f4:
	PQ = m.Env.PyObject_SetItem(m, c, tC, cL)
	a = m.M
	tD = PQ
	goto f5
f6:
	tF = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < tF {
		goto da
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = tG
	if tG != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
da:
	kh = 0
	fj = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[189])))
	PS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[137])))
	PT = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	PU = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[190])))
	b2 = Fn8624(m, fj+768992, kh, PR, kh, PS, PT, PU)
	a = m.M
	if b2 == 0 {
		EM = 0
		EN = kh
		goto c6
	}
	PV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	PW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PX = m.G10
	PY = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[175])))
	if PW != PX {
		goto f7
	}
	PZ = m.Env.PyDict_SetItem(m, c, tH, b2)
	a = m.M
	tI = PZ
f8:
	tJ = 0
	if tJ <= tI {
		goto f9
	}
	EM = b2
	EN = tJ
	goto c6
f7:
	P0 = m.Env.PyObject_SetItem(m, c, tH, b2)
	a = m.M
	tI = P0
	goto f8
f9:
	tK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < tK {
		goto db
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = tL
	if tL != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
db:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		et = 0
		j = et
		k = b
		l = 344
		n = c
		o = g
		p = et
		q = i
		r = et
		s = et
		t = h
		u = et
		v = et
		goto b
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P2 = m.G10
	P3 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[177])))
	if P1 != P2 {
		goto ga
	}
	P4 = m.Env.PyDict_SetItem(m, c, tM, cM)
	a = m.M
	tN = P4
gb:
	tO = 0
	if tO <= tN {
		goto gc
	}
	h8 = 0
	j = h8
	k = b
	l = 344
	n = c
	o = g
	p = h8
	q = i
	r = h8
	s = h8
	t = h
	u = cM
	v = tO
	goto b
ga:
	P5 = m.Env.PyObject_SetItem(m, c, tM, cM)
	a = m.M
	tN = P5
	goto gb
gc:
	tP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < tP {
		goto dc
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = tQ
	if tQ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dc:
	P6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P7 = m.G10
	P8 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[179])))
	if P6 != P7 {
		goto gd
	}
	P9 = m.G11
	Qa = m.Env.PyDict_SetItem(m, c, tR, P9)
	a = m.M
	tS = Qa
ge:
	tT = 0
	if tT <= tS {
		goto gf
	}
	as = 345
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = tT
	goto j
gd:
	Qb = m.G11
	Qc = m.Env.PyObject_SetItem(m, c, tR, Qb)
	a = m.M
	tS = Qc
	goto ge
gf:
	tU = 0
	cN = m.Env.PySet_New(m, tU)
	a = m.M
	if cN == 0 {
		EK = 0
		EL = tU
		goto c7
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qe = m.G10
	Qf = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[187])))
	if Qd != Qe {
		goto gg
	}
	Qg = m.Env.PyDict_SetItem(m, c, tV, cN)
	a = m.M
	tW = Qg
gh:
	tX = 0
	if tX <= tW {
		goto gi
	}
	EK = cN
	EL = tX
	goto c7
gg:
	Qh = m.Env.PyObject_SetItem(m, c, tV, cN)
	a = m.M
	tW = Qh
	goto gh
gi:
	tY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < tY {
		goto T
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = tZ
	if tZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto T
fQ:
	Qk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ql = m.G10
	Qm = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[191])))
	if Qk != Ql {
		goto gj
	}
	Qn = m.Env.PyDict_SetItem(m, c, t0, cO)
	a = m.M
	t1 = Qn
gk:
	t2 = 0
	if t2 <= t1 {
		goto gl
	}
	EI = t2
	EJ = cO
	goto fR
gj:
	Qo = m.Env.PyObject_SetItem(m, c, t0, cO)
	a = m.M
	t1 = Qo
	goto gk
gl:
	t3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < t3 {
		goto dd
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = t4
	if t4 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dd:
	Qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qq = m.G10
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[192])))
	t7 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[193])))
	if Qp != Qq {
		goto gm
	}
	Qr = m.Env.PyDict_SetItem(m, c, t7, t6)
	a = m.M
	t8 = Qr
gn:
	t9 = 0
	if t9 <= t8 {
		goto gp
	}
	as = 352
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = t9
	goto j
gm:
	Qs = m.Env.PyObject_SetItem(m, c, t7, t6)
	a = m.M
	t8 = Qs
	goto gn
gp:
	Qt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qu = m.G10
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[194])))
	uc = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[195])))
	if Qt != Qu {
		goto gq
	}
	Qv = m.Env.PyDict_SetItem(m, c, uc, ub)
	a = m.M
	ud = Qv
gr:
	ki = 0
	if ki <= ud {
		goto gs
	}
	as = 353
	at = c
	au = g
	av = 0
	aw = i
	ax = h
	ay = ki
	goto j
gq:
	Qw = m.Env.PyObject_SetItem(m, c, uc, ub)
	a = m.M
	ud = Qw
	goto gr
gs:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu != 0 {
		goto gt
	}
	h9 = 0
	ED = h9
	EE = h9
	EF = h9
	EG = h9
	EH = ki
gu:
	j = ED
	k = b
	l = 355
	n = c
	o = g
	p = EE
	q = i
	r = EF
	s = EG
	t = h
	u = EH
	v = 0
	goto b
gt:
	ue = 0
	uf = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[196])))
	Qy = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[34])))
	Qz = m.Env.PyDict_SetItem(m, bu, Qx, Qy)
	a = m.M
	if Qz < ue {
		lh = ue
		goto aq
	}
	ug = 0
	uh = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[134])))
	QB = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[135])))
	QC = m.Env.PyDict_SetItem(m, bu, QA, QB)
	a = m.M
	if QC < ug {
		lh = ug
		goto aq
	}
	ia = 0
	fk = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[197])))
	QE = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[137])))
	QF = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	QG = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[198])))
	bv = Fn8624(m, fk+769008, ia, QD, ia, QE, QF, QG)
	a = m.M
	if bv == ia {
		lh = ia
		goto aq
	}
	QH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = bu
	fl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl + 1
	if fl == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl
	if fl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ar:
	QI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QJ = m.G10
	QK = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[199])))
	if QI != QJ {
		goto gv
	}
	QL = m.Env.PyDict_SetItem(m, c, ui, bv)
	a = m.M
	uj = QL
gw:
	uk = 0
	if uk <= uj {
		goto gx
	}
	ul = 0
	lc = 355
	ld = bv
	le = ul
	lf = ul
	lg = uk
de:
	iG = 0
	iH = lc
	iI = ld
	iJ = le
	iK = lf
	iL = lg
as:
	Ex = 0
	aM = iG
	aN = b
	aO = iH
	az = iI
	aP = c
	aQ = g
	aR = Ex
	aS = i
	aT = iJ
	aU = iK
	aV = iL
	aW = h
	aX = Ex
	goto k
aq:
	li = 0
	ED = li
	EE = li
	EF = lh
	EG = li
	EH = bu
	goto gu
gv:
	QM = m.Env.PyObject_SetItem(m, c, ui, bv)
	a = m.M
	uj = QM
	goto gw
df:
	j = Ey
	k = b
	l = 374
	n = c
	o = g
	p = Ez
	q = i
	r = EA
	s = EB
	t = h
	u = EC
	v = 0
	goto b
dg:
	gy = 0
	Ey = gy
	Ez = gy
	EA = gy
	EB = gy
	EC = gy
	goto df
gx:
	um = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < um {
		goto dh
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = un
	if un != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dh:
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[45])))
	eu = Fn8622(m, QO)
	a = m.M
	if eu == 0 {
		goto dg
	}
	kj = 0
	fm = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[200])))
	QQ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[137])))
	QR = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	QS = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[201])))
	ev = Fn8624(m, fm+769024, kj, QP, kj, QQ, QR, QS)
	a = m.M
	if ev == 0 {
		kk = 0
		Ey = kk
		Ez = eu
		EA = kj
		EB = kk
		EC = kk
		goto df
	}
	QT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ev
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	cP = Fn8623(m, eu, b+52, -2147483647, uo)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < up {
		goto di
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = uq
	if uq != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
di:
	ur = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ur {
		goto dj
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = us
	if us != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dj:
	if cP == 0 {
		goto dg
	}
	QU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QV = m.G10
	QW = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[159])))
	if QU != QV {
		goto gy
	}
	QX = m.Env.PyDict_SetItem(m, c, ut, cP)
	a = m.M
	uu = QX
gz:
	uv = 0
	if uv <= uu {
		goto gA
	}
	D = 374
	E = cP
	F = uv
g:
	Ew = 0
	lc = D
	ld = E
	le = Ew
	lf = F
	lg = Ew
	goto de
gy:
	QY = m.Env.PyObject_SetItem(m, c, ut, cP)
	a = m.M
	uu = QY
	goto gz
gA:
	uw = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < uw {
		goto dk
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ux
	if ux != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dk:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		ci = 430
		goto u
	}
	uy = 0
	uz = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[134])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[202])))
	Q1 = m.Env.PyDict_SetItem(m, bw, QZ, Q0)
	a = m.M
	if uy <= Q1 {
		goto gB
	}
	bm = uy
	bn = 430
	bo = bw
p:
	lb = 0
	iG = bm
	iH = bn
	iI = bo
	iJ = lb
	iK = lb
	iL = lb
	goto as
gB:
	fn = m.G1
	uA = 0
	Q2 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[203])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[137])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[204])))
	bx = Fn8624(m, fn+769040, uA, Q2, uA, Q3, Q4, Q5)
	a = m.M
	if bx != 0 {
		goto gC
	}
	iE = 430
	iF = bw
at:
	la = 0
	lc = iE
	ld = iF
	le = la
	lf = la
	lg = la
	goto de
gC:
	Q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bw
	fo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fo + 1
	if fo == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
au:
	Q7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q8 = m.G10
	Q9 = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[205])))
	if Q7 != Q8 {
		goto gD
	}
	Ra = m.Env.PyDict_SetItem(m, c, uB, bx)
	a = m.M
	uC = Ra
gE:
	uD = 0
	if uD <= uC {
		goto gF
	}
	as = 430
	at = c
	au = g
	av = bx
	aw = i
	ax = h
	ay = uD
	goto j
gD:
	Rb = m.Env.PyObject_SetItem(m, c, uB, bx)
	a = m.M
	uC = Rb
	goto gE
gF:
	uE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uE {
		goto dl
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uF
	if uF != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dl:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by != 0 {
		goto gG
	}
	fp = 0
	Er = fp
	Es = fp
	Et = fp
	Eu = fp
	Ev = fp
gH:
	j = Er
	k = b
	l = 438
	n = c
	o = g
	p = Es
	q = i
	r = Et
	s = Eu
	t = h
	u = Ev
	v = 0
	goto b
gG:
	uG = 0
	uH = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[206])))
	Rd = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[202])))
	Re = m.Env.PyDict_SetItem(m, by, Rc, Rd)
	a = m.M
	if Re < uG {
		k8 = uG
		goto av
	}
	uI = 0
	uJ = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[134])))
	Rg = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[135])))
	Rh = m.Env.PyDict_SetItem(m, by, Rf, Rg)
	a = m.M
	if Rh < uI {
		k8 = uI
		goto av
	}
	ib = 0
	fq = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[207])))
	Rj = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[137])))
	Rk = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[1])))
	Rl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[208])))
	bz = Fn8624(m, fq+769056, ib, Ri, ib, Rj, Rk, Rl)
	a = m.M
	if bz == ib {
		k8 = ib
		goto av
	}
	Rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = by
	fr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fr {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fr + 1
	if fr == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fr
	if fr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aw:
	Rn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ro = m.G10
	Rp = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[209])))
	if Rn != Ro {
		goto gI
	}
	Rq = m.Env.PyDict_SetItem(m, c, uK, bz)
	a = m.M
	uL = Rq
gJ:
	uM = 0
	if uM <= uL {
		goto gK
	}
	D = 438
	E = bz
	F = uM
	goto g
av:
	k9 = 0
	Er = k9
	Es = by
	Et = k8
	Eu = k9
	Ev = k9
	goto gH
gI:
	Rr = m.Env.PyObject_SetItem(m, c, uK, bz)
	a = m.M
	uL = Rr
	goto gJ
gK:
	uN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uN {
		goto dm
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uO
	if uO != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dm:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		ci = 444
		goto u
	}
	uP = 0
	uQ = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[134])))
	Rt = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[135])))
	Ru = m.Env.PyDict_SetItem(m, bA, Rs, Rt)
	a = m.M
	if !(uP <= Ru) {
		bm = uP
		bn = 444
		bo = bA
		goto p
	}
	fs = m.G1
	uR = 0
	Rv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[210])))
	Rw = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[137])))
	Rx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	Ry = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[211])))
	bB = Fn8624(m, fs+769072, uR, Rv, uR, Rw, Rx, Ry)
	a = m.M
	if bB == 0 {
		iE = 444
		iF = bA
		goto at
	}
	Rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = bA
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ft {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ft + 1
	if ft == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ax:
	RA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RB = m.G10
	RC = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[212])))
	if RA != RB {
		goto gL
	}
	RD = m.Env.PyDict_SetItem(m, c, uS, bB)
	a = m.M
	uT = RD
gM:
	uU = 0
	if uU <= uT {
		goto gN
	}
	as = 444
	at = c
	au = g
	av = bB
	aw = i
	ax = h
	ay = uU
	goto j
gL:
	RE = m.Env.PyObject_SetItem(m, c, uS, bB)
	a = m.M
	uT = RE
	goto gM
gN:
	uV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < uV {
		goto dn
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = uW
	if uW != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dn:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S != 0 {
		goto gO
	}
	fu = 0
	Em = fu
	En = fu
	Eo = fu
	Ep = fu
	Eq = fu
gP:
	j = Em
	k = b
	l = 450
	n = c
	o = g
	p = En
	q = i
	r = Eo
	s = Ep
	t = h
	u = Eq
	v = 0
	goto b
gO:
	uX = 0
	RF = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[213])))
	RH = m.G5
	RI = m.Env.PyDict_SetItem(m, S, RG, RH)
	a = m.M
	if RI < uX {
		ch = uX
		goto v
	}
	uY = 0
	RJ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[214])))
	RL = m.G5
	RM = m.Env.PyDict_SetItem(m, S, RK, RL)
	a = m.M
	if RM < uY {
		ch = uY
		goto v
	}
	uZ = 0
	RN = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[215])))
	RP = m.G11
	RQ = m.Env.PyDict_SetItem(m, S, RO, RP)
	a = m.M
	if RQ < uZ {
		ch = uZ
		goto v
	}
	u0 = 0
	RR = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[216])))
	RT = m.G5
	RU = m.Env.PyDict_SetItem(m, S, RS, RT)
	a = m.M
	if RU < u0 {
		ch = u0
		goto v
	}
	u1 = 0
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[217])))
	RX = m.G11
	RY = m.Env.PyDict_SetItem(m, S, RW, RX)
	a = m.M
	if RY < u1 {
		ch = u1
		goto v
	}
	u2 = 0
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[218])))
	R1 = m.G11
	R2 = m.Env.PyDict_SetItem(m, S, R0, R1)
	a = m.M
	if R2 < u2 {
		ch = u2
		goto v
	}
	kl = 0
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[219])))
	R5 = m.G11
	R6 = m.Env.PyDict_SetItem(m, S, R4, R5)
	a = m.M
	if R6 < kl {
		ch = kl
		goto v
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		ch = kl
		goto v
	}
	u3 = 0
	u4 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[213])))
	R8 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[220])))
	R9 = m.Env.PyDict_SetItem(m, T, R7, R8)
	a = m.M
	if R9 < u3 {
		cg = u3
		goto w
	}
	u5 = 0
	u6 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[214])))
	Sb = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[220])))
	Sc = m.Env.PyDict_SetItem(m, T, Sa, Sb)
	a = m.M
	if Sc < u5 {
		cg = u5
		goto w
	}
	u7 = 0
	u8 = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[215])))
	Se = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[140])))
	Sf = m.Env.PyDict_SetItem(m, T, Sd, Se)
	a = m.M
	if Sf < u7 {
		cg = u7
		goto w
	}
	u9 = 0
	va = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[216])))
	Sh = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[221])))
	Si = m.Env.PyDict_SetItem(m, T, Sg, Sh)
	a = m.M
	if Si < u9 {
		cg = u9
		goto w
	}
	vb = 0
	vc = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[217])))
	Sk = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[140])))
	Sl = m.Env.PyDict_SetItem(m, T, Sj, Sk)
	a = m.M
	if Sl < vb {
		cg = vb
		goto w
	}
	vd = 0
	ve = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[218])))
	Sn = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[140])))
	So = m.Env.PyDict_SetItem(m, T, Sm, Sn)
	a = m.M
	if So < vd {
		cg = vd
		goto w
	}
	vf = 0
	vg = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[219])))
	Sq = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[140])))
	Sr = m.Env.PyDict_SetItem(m, T, Sp, Sq)
	a = m.M
	if Sr < vf {
		cg = vf
		goto w
	}
	vh = 0
	vi = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[134])))
	St = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[222])))
	Su = m.Env.PyDict_SetItem(m, T, Ss, St)
	a = m.M
	if Su < vh {
		cg = vh
		goto w
	}
	fv = m.G1
	vj = 0
	Sv = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[223])))
	Sw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[137])))
	Sx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	Sy = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[224])))
	bc = Fn8624(m, fv+769088, vj, Sv, vj, Sw, Sx, Sy)
	a = m.M
	if bc != 0 {
		goto gQ
	}
	bQ = 450
	bR = T
	bS = S
x:
	gx = 0
	aM = gx
	aN = b
	aO = bQ
	az = bR
	aP = c
	aQ = g
	aR = bS
	aS = i
	aT = gx
	aU = gx
	aV = gx
	aW = h
	aX = gx
	goto k
v:
	k7 = 0
	Em = k7
	En = S
	Eo = ch
	Ep = k7
	Eq = k7
	goto gP
ay:
	iD = 0
	aM = k3
	aN = b
	aO = k4
	az = k5
	aP = c
	aQ = g
	aR = k6
	aS = i
	aT = iD
	aU = iD
	aV = iD
	aW = h
	aX = iD
	goto k
w:
	k3 = cg
	k4 = 450
	k5 = T
	k6 = S
	goto ay
gQ:
	Sz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+68)) = S
	vk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vk {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = vk + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = T
	vl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vl {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = vl + 1
gS:
	vm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vm {
		goto do
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vn
	if vn != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
do:
	vo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vo {
		goto dp
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = vp
	if vp != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dp:
	SA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SB = m.G10
	SC = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[225])))
	if SA != SB {
		goto gT
	}
	SD = m.Env.PyDict_SetItem(m, c, vq, bc)
	a = m.M
	vr = SD
gU:
	vs = 0
	if vs <= vr {
		goto gV
	}
	gB = bc
	gC = 450
	gD = c
	gE = g
	gF = 0
	gG = i
	gH = h
	gI = vs
	goto I
gT:
	SE = m.Env.PyObject_SetItem(m, c, vq, bc)
	a = m.M
	vr = SE
	goto gU
gV:
	vt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < vt {
		goto dq
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = vu
	if vu != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
dq:
	z = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if z != 0 {
		goto gW
	}
	fw = 0
	Eh = fw
	Ei = fw
	Ej = fw
	Ek = fw
	El = fw
gX:
	j = Eh
	k = b
	l = 484
	n = c
	o = g
	p = Ei
	q = i
	r = Ej
	s = Ek
	t = h
	u = El
	v = 0
	goto b
gW:
	vv = 0
	SF = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[213])))
	SH = m.G5
	SI = m.Env.PyDict_SetItem(m, z, SG, SH)
	a = m.M
	if SI < vv {
		bl = vv
		goto m
	}
	vw = 0
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[214])))
	SL = m.G5
	SM = m.Env.PyDict_SetItem(m, z, SK, SL)
	a = m.M
	if SM < vw {
		bl = vw
		goto m
	}
	vx = 0
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[215])))
	SP = m.G11
	SQ = m.Env.PyDict_SetItem(m, z, SO, SP)
	a = m.M
	if SQ < vx {
		bl = vx
		goto m
	}
	vy = 0
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[216])))
	ST = m.G5
	SU = m.Env.PyDict_SetItem(m, z, SS, ST)
	a = m.M
	if SU < vy {
		bl = vy
		goto m
	}
	vz = 0
	SV = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[217])))
	SX = m.G11
	SY = m.Env.PyDict_SetItem(m, z, SW, SX)
	a = m.M
	if SY < vz {
		bl = vz
		goto m
	}
	vA = 0
	SZ = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[218])))
	S1 = m.G11
	S2 = m.Env.PyDict_SetItem(m, z, S0, S1)
	a = m.M
	if S2 < vA {
		bl = vA
		goto m
	}
	vB = 0
	S3 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[219])))
	S5 = m.G11
	S6 = m.Env.PyDict_SetItem(m, z, S4, S5)
	a = m.M
	if S6 < vB {
		bl = vB
		goto m
	}
	vC = 0
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[226])))
	S9 = m.G5
	Ta = m.Env.PyDict_SetItem(m, z, S8, S9)
	a = m.M
	if Ta < vC {
		bl = vC
		goto m
	}
	km = 0
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[227])))
	Td = m.G12
	Te = m.Env.PyDict_SetItem(m, z, Tc, Td)
	a = m.M
	if Te < km {
		bl = km
		goto m
	}
	y = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if y == 0 {
		bl = km
		goto m
	}
	vD = 0
	vE = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[213])))
	Tg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[220])))
	Th = m.Env.PyDict_SetItem(m, y, Tf, Tg)
	a = m.M
	if Th < vD {
		a3 = vD
		goto l
	}
	vF = 0
	vG = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[214])))
	Tj = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[220])))
	Tk = m.Env.PyDict_SetItem(m, y, Ti, Tj)
	a = m.M
	if Tk < vF {
		a3 = vF
		goto l
	}
	vH = 0
	vI = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[215])))
	Tm = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[140])))
	Tn = m.Env.PyDict_SetItem(m, y, Tl, Tm)
	a = m.M
	if Tn < vH {
		a3 = vH
		goto l
	}
	vJ = 0
	vK = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[216])))
	Tp = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[221])))
	Tq = m.Env.PyDict_SetItem(m, y, To, Tp)
	a = m.M
	if Tq < vJ {
		a3 = vJ
		goto l
	}
	vL = 0
	vM = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[217])))
	Ts = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[140])))
	Tt = m.Env.PyDict_SetItem(m, y, Tr, Ts)
	a = m.M
	if Tt < vL {
		a3 = vL
		goto l
	}
	vN = 0
	vO = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[218])))
	Tv = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[140])))
	Tw = m.Env.PyDict_SetItem(m, y, Tu, Tv)
	a = m.M
	if Tw < vN {
		a3 = vN
		goto l
	}
	vP = 0
	vQ = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[219])))
	Ty = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[140])))
	Tz = m.Env.PyDict_SetItem(m, y, Tx, Ty)
	a = m.M
	if Tz < vP {
		a3 = vP
		goto l
	}
	vR = 0
	vS = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[226])))
	TB = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[228])))
	TC = m.Env.PyDict_SetItem(m, y, TA, TB)
	a = m.M
	if TC < vR {
		a3 = vR
		goto l
	}
	vT = 0
	vU = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[227])))
	TE = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[140])))
	TF = m.Env.PyDict_SetItem(m, y, TD, TE)
	a = m.M
	if TF < vT {
		a3 = vT
		goto l
	}
	vV = 0
	vW = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[229])))
	TH = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[34])))
	TI = m.Env.PyDict_SetItem(m, y, TG, TH)
	a = m.M
	if TI < vV {
		a3 = vV
		goto l
	}
	vX = 0
	vY = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[134])))
	TK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[230])))
	TL = m.Env.PyDict_SetItem(m, y, TJ, TK)
	a = m.M
	if TL < vX {
		a3 = vX
		goto l
	}
	fx = m.G1
	vZ = 0
	TM = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[231])))
	TN = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[137])))
	TO = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	TP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[232])))
	bd = Fn8624(m, fx+769104, vZ, TM, vZ, TN, TO, TP)
	a = m.M
	if bd != 0 {
		goto gY
	}
	bm = z
	bn = 484
	bo = y
	goto p
m:
	k2 = 0
	Eh = z
	Ei = k2
	Ej = bl
	Ek = k2
	El = k2
	goto gX
l:
	k3 = z
	k4 = 484
	k5 = y
	k6 = a3
	goto ay
gY:
	TQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+68)) = z
	v0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < v0 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = v0 + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = y
	v1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < v1 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = v1 + 1
g0:
	v2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < v2 {
		goto dr
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = v3
	if v3 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
dr:
	v4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < v4 {
		goto ds
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = v5
	if v5 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ds:
	TR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TS = m.G10
	TT = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[233])))
	if TR != TS {
		goto g1
	}
	TU = m.Env.PyDict_SetItem(m, c, v6, bd)
	a = m.M
	v7 = TU
g2:
	v8 = 0
	if v8 <= v7 {
		goto g3
	}
	as = 484
	at = c
	au = g
	av = bd
	aw = i
	ax = h
	ay = v8
	goto j
g1:
	TV = m.Env.PyObject_SetItem(m, c, v6, bd)
	a = m.M
	v7 = TV
	goto g2
g3:
	v9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < v9 {
		goto dt
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = wa
	if wa != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dt:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC != 0 {
		goto g4
	}
	fy = 0
	Ec = fy
	Ed = fy
	Ee = fy
	Ef = fy
	Eg = fy
g5:
	j = Ec
	k = b
	l = 529
	n = c
	o = g
	p = Ed
	q = i
	r = Ee
	s = Ef
	t = h
	u = Eg
	v = 0
	goto b
g4:
	wb = 0
	wc = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[234])))
	TX = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[34])))
	TY = m.Env.PyDict_SetItem(m, bC, TW, TX)
	a = m.M
	if TY < wb {
		k0 = wb
		goto az
	}
	wd = 0
	we = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[134])))
	T1 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[34])))
	T2 = m.Env.PyDict_SetItem(m, bC, TZ, T1)
	a = m.M
	if T2 < wd {
		k0 = wd
		goto az
	}
	kn = 0
	fz = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[235])))
	T4 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[137])))
	T5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	T6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[236])))
	b3 = Fn8624(m, fz+769120, 2, T3, kn, T4, T5, T6)
	a = m.M
	if b3 == kn {
		k0 = kn
		goto az
	}
	T7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = bC
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fA + 1
	if fA == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fA
	if fA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aA:
	cQ = Fn8631(m, b3)
	a = m.M
	if cQ != 0 {
		goto g6
	}
	D = 529
	E = b3
	F = 0
	goto g
az:
	k1 = 0
	Ec = k1
	Ed = bC
	Ee = k0
	Ef = k1
	Eg = k1
	goto g5
g6:
	wf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < wf {
		goto du
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = wg
	if wg != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
du:
	T8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T9 = m.G10
	Ua = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[237])))
	if T8 != T9 {
		goto g7
	}
	Ub = m.Env.PyDict_SetItem(m, c, wh, cQ)
	a = m.M
	wi = Ub
g8:
	wj = 0
	if wj <= wi {
		goto g9
	}
	as = 529
	at = c
	au = g
	av = cQ
	aw = i
	ax = h
	ay = wj
	goto j
g7:
	Uc = m.Env.PyObject_SetItem(m, c, wh, cQ)
	a = m.M
	wi = Uc
	goto g8
g9:
	wk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < wk {
		goto dv
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = wl
	if wl != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dv:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto ha
	}
	fB = 0
	D7 = fB
	D8 = fB
	D9 = fB
	Ea = fB
	Eb = fB
hb:
	j = D7
	k = b
	l = 540
	n = c
	o = g
	p = D8
	q = i
	r = D9
	s = Ea
	t = h
	u = Eb
	v = 0
	goto b
ha:
	wm = 0
	wn = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[238])))
	Ue = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[239])))
	Uf = m.Env.PyDict_SetItem(m, be, Ud, Ue)
	a = m.M
	if Uf < wm {
		iC = wm
		goto U
	}
	wo = 0
	wp = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[234])))
	Uh = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[34])))
	Ui = m.Env.PyDict_SetItem(m, be, Ug, Uh)
	a = m.M
	if Ui < wo {
		iC = wo
		goto U
	}
	wq = 0
	wr = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[134])))
	Uk = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[240])))
	Ul = m.Env.PyDict_SetItem(m, be, Uj, Uk)
	a = m.M
	if Ul < wq {
		iC = wq
		goto U
	}
	ko = 0
	fC = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[241])))
	Un = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[137])))
	Uo = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	Up = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[242])))
	b4 = Fn8624(m, fC+769136, 2, Um, ko, Un, Uo, Up)
	a = m.M
	if b4 == ko {
		iC = ko
		goto U
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = be
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fD + 1
	if fD == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aB:
	cR = Fn8631(m, b4)
	a = m.M
	if cR != 0 {
		goto hc
	}
	D = 540
	E = b4
	F = 0
	goto g
U:
	kZ = 0
	D7 = kZ
	D8 = be
	D9 = iC
	Ea = kZ
	Eb = kZ
	goto hb
hc:
	ws = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ws {
		goto dw
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = wt
	if wt != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dw:
	Ur = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Us = m.G10
	Ut = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[243])))
	if Ur != Us {
		goto hd
	}
	Uu = m.Env.PyDict_SetItem(m, c, wu, cR)
	a = m.M
	wv = Uu
he:
	ww = 0
	if ww <= wv {
		goto hf
	}
	as = 540
	at = c
	au = g
	av = cR
	aw = i
	ax = h
	ay = ww
	goto j
hd:
	Uv = m.Env.PyObject_SetItem(m, c, wu, cR)
	a = m.M
	wv = Uv
	goto he
hf:
	wx = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wx {
		goto dx
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wy
	if wy != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dx:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto hg
	}
	fE = 0
	D2 = fE
	D3 = fE
	D4 = fE
	D5 = fE
	D6 = fE
hh:
	j = D2
	k = b
	l = 551
	n = c
	o = g
	p = D3
	q = i
	r = D4
	s = D5
	t = h
	u = D6
	v = 0
	goto b
hg:
	wz = 0
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[244])))
	Uy = m.G5
	Uz = m.Env.PyDict_SetItem(m, ao, Ux, Uy)
	a = m.M
	if Uz < wz {
		gw = wz
		goto J
	}
	wA = 0
	wB = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[245])))
	UB = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[246])))
	UC = m.Env.PyDict_SetItem(m, ao, UA, UB)
	a = m.M
	if UC < wA {
		gw = wA
		goto J
	}
	wC = 0
	UD = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[247])))
	UF = m.G5
	UG = m.Env.PyDict_SetItem(m, ao, UE, UF)
	a = m.M
	if UG < wC {
		gw = wC
		goto J
	}
	kp = 0
	UH = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[248])))
	UJ = m.G11
	UK = m.Env.PyDict_SetItem(m, ao, UI, UJ)
	a = m.M
	if UK < kp {
		gw = kp
		goto J
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		gw = kp
		goto J
	}
	wD = 0
	wE = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[238])))
	UM = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[239])))
	UN = m.Env.PyDict_SetItem(m, ac, UL, UM)
	a = m.M
	if UN < wD {
		c8 = wD
		goto A
	}
	wF = 0
	wG = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[249])))
	UP = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[89])))
	UQ = m.Env.PyDict_SetItem(m, ac, UO, UP)
	a = m.M
	if UQ < wF {
		c8 = wF
		goto A
	}
	wH = 0
	wI = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[244])))
	US = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[230])))
	UT = m.Env.PyDict_SetItem(m, ac, UR, US)
	a = m.M
	if UT < wH {
		c8 = wH
		goto A
	}
	wJ = 0
	wK = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[245])))
	UV = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[230])))
	UW = m.Env.PyDict_SetItem(m, ac, UU, UV)
	a = m.M
	if UW < wJ {
		c8 = wJ
		goto A
	}
	wL = 0
	wM = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[247])))
	UY = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[81])))
	UZ = m.Env.PyDict_SetItem(m, ac, UX, UY)
	a = m.M
	if UZ < wL {
		c8 = wL
		goto A
	}
	wN = 0
	wO = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[248])))
	U1 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[140])))
	U2 = m.Env.PyDict_SetItem(m, ac, U0, U1)
	a = m.M
	if U2 < wN {
		c8 = wN
		goto A
	}
	wP = 0
	wQ = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[134])))
	U4 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[240])))
	U5 = m.Env.PyDict_SetItem(m, ac, U3, U4)
	a = m.M
	if U5 < wP {
		c8 = wP
		goto A
	}
	fF = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[250])))
	U7 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[137])))
	U8 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	U9 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[251])))
	bD = Fn8624(m, fF+769152, 2, U6, 0, U7, U8, U9)
	a = m.M
	if bD != 0 {
		goto hi
	}
	bQ = 551
	bR = ac
	bS = ao
	goto x
J:
	kY = 0
	D2 = kY
	D3 = ao
	D4 = gw
	D5 = kY
	D6 = kY
	goto hh
A:
	k3 = c8
	k4 = 551
	k5 = ac
	k6 = ao
	goto ay
hi:
	Va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+68)) = ao
	wR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < wR {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = wR + 1
hj:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = ac
	wS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wS {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = wS + 1
hk:
	wT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < wT {
		goto dy
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = wU
	if wU != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dy:
	wV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wV {
		goto dz
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wW
	if wW != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dz:
	cS = Fn8631(m, bD)
	a = m.M
	if cS != 0 {
		goto hl
	}
	gu = bD
	gv = 551
V:
	D1 = 0
	gB = gu
	gC = gv
	gD = c
	gE = g
	gF = D1
	gG = i
	gH = h
	gI = D1
	goto I
hl:
	wX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wX {
		goto dA
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wY
	if wY != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dA:
	Vb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vc = m.G10
	Vd = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[252])))
	if Vb != Vc {
		goto hm
	}
	Ve = m.Env.PyDict_SetItem(m, c, wZ, cS)
	a = m.M
	w0 = Ve
hn:
	w1 = 0
	if w1 <= w0 {
		goto ho
	}
	D = 551
	E = cS
	F = w1
	goto g
hm:
	Vf = m.Env.PyObject_SetItem(m, c, wZ, cS)
	a = m.M
	w0 = Vf
	goto hn
ho:
	w2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < w2 {
		goto dB
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = w3
	if w3 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dB:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		ci = 574
		goto u
	}
	w4 = 0
	Vg = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[244])))
	Vi = m.G5
	Vj = m.Env.PyDict_SetItem(m, ap, Vh, Vi)
	a = m.M
	if Vj < w4 {
		gt = w4
		goto K
	}
	w5 = 0
	w6 = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[245])))
	Vl = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[246])))
	Vm = m.Env.PyDict_SetItem(m, ap, Vk, Vl)
	a = m.M
	if Vm < w5 {
		gt = w5
		goto K
	}
	w7 = 0
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[247])))
	Vp = m.G5
	Vq = m.Env.PyDict_SetItem(m, ap, Vo, Vp)
	a = m.M
	if Vq < w7 {
		gt = w7
		goto K
	}
	kq = 0
	Vr = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[248])))
	Vt = m.G11
	Vu = m.Env.PyDict_SetItem(m, ap, Vs, Vt)
	a = m.M
	if Vu < kq {
		gt = kq
		goto K
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		gt = kq
		goto K
	}
	w8 = 0
	w9 = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[238])))
	Vw = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[239])))
	Vx = m.Env.PyDict_SetItem(m, ad, Vv, Vw)
	a = m.M
	if Vx < w8 {
		c7 = w8
		goto B
	}
	xa = 0
	xb = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[253])))
	Vz = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[254])))
	VA = m.Env.PyDict_SetItem(m, ad, Vy, Vz)
	a = m.M
	if VA < xa {
		c7 = xa
		goto B
	}
	xc = 0
	xd = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[244])))
	VC = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[230])))
	VD = m.Env.PyDict_SetItem(m, ad, VB, VC)
	a = m.M
	if VD < xc {
		c7 = xc
		goto B
	}
	xe = 0
	xf = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[245])))
	VF = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[230])))
	VG = m.Env.PyDict_SetItem(m, ad, VE, VF)
	a = m.M
	if VG < xe {
		c7 = xe
		goto B
	}
	xg = 0
	xh = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[247])))
	VI = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[81])))
	VJ = m.Env.PyDict_SetItem(m, ad, VH, VI)
	a = m.M
	if VJ < xg {
		c7 = xg
		goto B
	}
	xi = 0
	xj = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[248])))
	VL = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[140])))
	VM = m.Env.PyDict_SetItem(m, ad, VK, VL)
	a = m.M
	if VM < xi {
		c7 = xi
		goto B
	}
	xk = 0
	xl = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[134])))
	VO = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[240])))
	VP = m.Env.PyDict_SetItem(m, ad, VN, VO)
	a = m.M
	if VP < xk {
		c7 = xk
		goto B
	}
	fG = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[255])))
	VR = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[137])))
	VS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	VT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[256])))
	bE = Fn8624(m, fG+769168, 2, VQ, 0, VR, VS, VT)
	a = m.M
	if bE != 0 {
		goto hp
	}
	kr = 0
	iG = ad
	iH = 574
	iI = ap
	iJ = kr
	iK = kr
	iL = kr
	goto as
K:
	bm = gt
	bn = 574
	bo = ap
	goto p
B:
	iB = 0
	aM = ad
	aN = b
	aO = 574
	az = ap
	aP = c
	aQ = g
	aR = c7
	aS = i
	aT = iB
	aU = iB
	aV = iB
	aW = h
	aX = iB
	goto k
hp:
	VU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = ap
	xm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < xm {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = xm + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = ad
	xn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xn {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = xn + 1
hr:
	xo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < xo {
		goto dC
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = xp
	if xp != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
dC:
	xq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xq {
		goto dD
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xr
	if xr != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dD:
	cT = Fn8631(m, bE)
	a = m.M
	if cT != 0 {
		goto hs
	}
	ic = 0
	DW = ic
	DX = bE
	DY = ic
	DZ = ic
	D0 = ic
ht:
	j = DW
	k = b
	l = 574
	n = c
	o = g
	p = DX
	q = i
	r = DY
	s = DZ
	t = h
	u = D0
	v = 0
	goto b
hs:
	xs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < xs {
		goto dE
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = xt
	if xt != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dE:
	VV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VW = m.G10
	VX = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[257])))
	if VV != VW {
		goto hu
	}
	VY = m.Env.PyDict_SetItem(m, c, xu, cT)
	a = m.M
	xv = VY
hv:
	xw = 0
	if xw <= xv {
		goto hw
	}
	ks = 0
	DW = cT
	DX = ks
	DY = xw
	DZ = ks
	D0 = ks
	goto ht
hu:
	VZ = m.Env.PyObject_SetItem(m, c, xu, cT)
	a = m.M
	xv = VZ
	goto hv
hw:
	xx = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < xx {
		goto dF
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = xy
	if xy != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dF:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf != 0 {
		goto hx
	}
	xz = 0
	xG = xz
	xH = xz
hy:
	ku = 0
	DR = ku
	DS = xG
	DT = ku
	DU = ku
	DV = xH
hz:
	j = DR
	k = b
	l = 594
	n = c
	o = g
	p = DS
	q = i
	r = DT
	s = DU
	t = h
	u = DV
	v = 0
	goto b
dG:
	DR = DN
	DS = DO
	DT = DP
	DU = 0
	DV = DQ
	goto hz
W:
	DM = 0
	DN = bf
	DO = DM
	DP = iA
	DQ = DM
	goto dG
hA:
	xI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < xI {
		goto dH
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = xJ
	if xJ != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dH:
	We = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Wf = m.G10
	Wg = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[258])))
	if We != Wf {
		goto hB
	}
	Wh = m.Env.PyDict_SetItem(m, c, xK, cU)
	a = m.M
	xL = Wh
hC:
	xM = 0
	if xM <= xL {
		goto hD
	}
	xN = 0
	DN = cU
	DO = xN
	DP = xM
	DQ = xN
	goto dG
hx:
	xA = 0
	xB = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[238])))
	V1 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[239])))
	V2 = m.Env.PyDict_SetItem(m, bf, V0, V1)
	a = m.M
	if V2 < xA {
		iA = xA
		goto W
	}
	xC = 0
	xD = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[234])))
	V4 = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[34])))
	V5 = m.Env.PyDict_SetItem(m, bf, V3, V4)
	a = m.M
	if V5 < xC {
		iA = xC
		goto W
	}
	xE = 0
	xF = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[134])))
	V7 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[240])))
	V8 = m.Env.PyDict_SetItem(m, bf, V6, V7)
	a = m.M
	if V8 < xE {
		iA = xE
		goto W
	}
	kt = 0
	fH = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[259])))
	Wa = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[137])))
	Wb = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	Wc = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[260])))
	b5 = Fn8624(m, fH+769184, 2, V9, kt, Wa, Wb, Wc)
	a = m.M
	if b5 == kt {
		iA = kt
		goto W
	}
	Wd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = bf
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fI + 1
	if fI == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fI
	if fI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aC:
	cU = Fn8631(m, b5)
	a = m.M
	if cU != 0 {
		goto hA
	}
	xG = b5
	xH = 0
	goto hy
hB:
	Wi = m.Env.PyObject_SetItem(m, c, xK, cU)
	a = m.M
	xL = Wi
	goto hC
hD:
	xO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xO {
		goto dI
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = xP
	if xP != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dI:
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ != 0 {
		goto hE
	}
	xQ = 0
	x0 = xQ
	x1 = xQ
hF:
	kx = 0
	DH = kx
	DI = x0
	DJ = kx
	DK = kx
	DL = x1
hG:
	j = DH
	k = b
	l = 608
	n = c
	o = g
	p = DI
	q = i
	r = DJ
	s = DK
	t = h
	u = DL
	v = 0
	goto b
dJ:
	DH = DD
	DI = DE
	DJ = DF
	DK = 0
	DL = DG
	goto hG
L:
	DC = 0
	DD = aZ
	DE = DC
	DF = gs
	DG = DC
	goto dJ
hH:
	x2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < x2 {
		goto dK
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = x3
	if x3 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dK:
	WB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	WC = m.G10
	WD = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[261])))
	if WB != WC {
		goto hI
	}
	WE = m.Env.PyDict_SetItem(m, c, x4, cV)
	a = m.M
	x5 = WE
hJ:
	x6 = 0
	if x6 <= x5 {
		goto hK
	}
	x7 = 0
	DD = cV
	DE = x7
	DF = x6
	DG = x7
	goto dJ
hE:
	xR = 0
	xS = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[238])))
	Wk = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[239])))
	Wl = m.Env.PyDict_SetItem(m, aZ, Wj, Wk)
	a = m.M
	if Wl < xR {
		gs = xR
		goto L
	}
	xT = 0
	xU = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[262])))
	Wn = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[263])))
	Wo = m.Env.PyDict_SetItem(m, aZ, Wm, Wn)
	a = m.M
	if Wo < xT {
		gs = xT
		goto L
	}
	xV = 0
	xW = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[264])))
	Wq = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[34])))
	Wr = m.Env.PyDict_SetItem(m, aZ, Wp, Wq)
	a = m.M
	if Wr < xV {
		gs = xV
		goto L
	}
	xX = 0
	xY = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[134])))
	Wt = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[240])))
	Wu = m.Env.PyDict_SetItem(m, aZ, Ws, Wt)
	a = m.M
	if Wu < xX {
		gs = xX
		goto L
	}
	kv = 0
	fJ = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[265])))
	Ww = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[137])))
	Wx = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Wy = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[266])))
	bF = Fn8624(m, fJ+769200, 2, Wv, kv, Ww, Wx, Wy)
	a = m.M
	if bF == kv {
		gs = kv
		goto L
	}
	Wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	WA = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(bF)+64)) = kw
	xZ = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xZ {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = xZ + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aZ
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK + 1
	if fK == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK
	if fK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aD:
	cV = Fn8631(m, bF)
	a = m.M
	if cV != 0 {
		goto hH
	}
	x0 = bF
	x1 = 0
	goto hF
hI:
	WF = m.Env.PyObject_SetItem(m, c, x4, cV)
	a = m.M
	x5 = WF
	goto hJ
hK:
	x8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < x8 {
		goto dL
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = x9
	if x9 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dL:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF != 0 {
		goto hM
	}
	ya = 0
	Dr = ya
	Ds = ya
hN:
	Dt = 0
	Du = Dr
	Dv = Ds
hO:
	Dw = 0
	Dx = Dt
	Dy = Du
	Dz = Dw
	DA = Dw
	DB = Dv
hP:
	j = Dx
	k = b
	l = 632
	n = c
	o = g
	p = Dy
	q = i
	r = Dz
	s = DA
	t = h
	u = DB
	v = 0
	goto b
hM:
	yb = 0
	yc = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[268])))
	WH = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[240])))
	WI = m.Env.PyDict_SetItem(m, aF, WG, WH)
	a = m.M
	if !(yb <= WI) {
		ky = 0
		Dx = aF
		Dy = ky
		Dz = yb
		DA = ky
		DB = ky
		goto hP
	}
	yd = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[264])))
	WK = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[222])))
	WL = m.Env.PyDict_SetItem(m, aF, WJ, WK)
	a = m.M
	if WL < 0 {
		goto M
	}
	ye = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[269])))
	WN = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[270])))
	WO = m.Env.PyDict_SetItem(m, aF, WM, WN)
	a = m.M
	if WO < 0 {
		goto M
	}
	yf = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[271])))
	WQ = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[140])))
	WR = m.Env.PyDict_SetItem(m, aF, WP, WQ)
	a = m.M
	if WR < 0 {
		goto M
	}
	yg = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[134])))
	WT = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[240])))
	WU = m.Env.PyDict_SetItem(m, aF, WS, WT)
	a = m.M
	if WU < 0 {
		goto M
	}
	fL = m.G1
	kz = 0
	WV = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[272])))
	WW = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[137])))
	WX = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	WY = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[273])))
	bG = Fn8624(m, fL+769216, kz, WV, kz, WW, WX, WY)
	a = m.M
	if bG == kz {
		goto M
	}
	WZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = aF
	fM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fM + 1
	if fM == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aE:
	W0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W1 = m.G10
	W2 = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[274])))
	if W0 != W1 {
		goto hQ
	}
	W3 = m.Env.PyDict_SetItem(m, c, yh, bG)
	a = m.M
	yi = W3
hR:
	if 0 <= yi {
		goto hS
	}
	Dr = bG
	Ds = 0
	goto hN
M:
	Dq = 0
	Dt = aF
	Du = Dq
	Dv = Dq
	goto hO
hQ:
	W4 = m.Env.PyObject_SetItem(m, c, yh, bG)
	a = m.M
	yi = W4
	goto hR
hS:
	yj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yj {
		goto dM
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yk
	if yk != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dM:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq != 0 {
		goto hT
	}
	yl = 0
	Do = yl
	Dp = yl
hU:
	kU = 0
	kV = Do
	kW = Dp
dN:
	kX = 0
	j = kU
	k = b
	l = 650
	n = c
	o = g
	p = kV
	q = i
	r = kX
	s = kX
	t = h
	u = kW
	v = kX
	goto b
hT:
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[213])))
	W7 = m.G5
	W8 = m.Env.PyDict_SetItem(m, aq, W6, W7)
	a = m.M
	if W8 < 0 {
		goto N
	}
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[214])))
	Xb = m.G5
	Xc = m.Env.PyDict_SetItem(m, aq, Xa, Xb)
	a = m.M
	if Xc < 0 {
		goto N
	}
	Xd = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[275])))
	Xf = m.G5
	Xg = m.Env.PyDict_SetItem(m, aq, Xe, Xf)
	a = m.M
	if Xg < 0 {
		goto N
	}
	Xh = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[271])))
	Xj = m.G11
	Xk = m.Env.PyDict_SetItem(m, aq, Xi, Xj)
	a = m.M
	if Xk < 0 {
		goto N
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto N
	}
	ym = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[268])))
	Xm = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[240])))
	Xn = m.Env.PyDict_SetItem(m, ah, Xl, Xm)
	a = m.M
	if 0 <= Xn {
		goto hV
	}
	kU = ah
	kV = aq
	kW = 0
	goto dN
N:
	Do = aq
	Dp = 0
	goto hU
hV:
	yn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[213])))
	Xp = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[220])))
	Xq = m.Env.PyDict_SetItem(m, ah, Xo, Xp)
	a = m.M
	if Xq < 0 {
		goto D
	}
	yo = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[214])))
	Xs = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[220])))
	Xt = m.Env.PyDict_SetItem(m, ah, Xr, Xs)
	a = m.M
	if Xt < 0 {
		goto D
	}
	yp = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[275])))
	Xv = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[276])))
	Xw = m.Env.PyDict_SetItem(m, ah, Xu, Xv)
	a = m.M
	if Xw < 0 {
		goto D
	}
	yq = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[271])))
	Xy = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[140])))
	Xz = m.Env.PyDict_SetItem(m, ah, Xx, Xy)
	a = m.M
	if Xz < 0 {
		goto D
	}
	yr = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[134])))
	XB = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[240])))
	XC = m.Env.PyDict_SetItem(m, ah, XA, XB)
	a = m.M
	if XC < 0 {
		goto D
	}
	fN = m.G1
	kA = 0
	XD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[277])))
	XE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[137])))
	XF = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	XG = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[278])))
	bg = Fn8624(m, fN+769232, kA, XD, kA, XE, XF, XG)
	a = m.M
	if bg == kA {
		goto D
	}
	XH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+68)) = aq
	ys = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ys {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ys + 1
hW:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = ah
	yt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yt {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = yt + 1
hX:
	yu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < yu {
		goto dO
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = yv
	if yv != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dO:
	yw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yw {
		goto dP
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yx
	if yx != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dP:
	XI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XJ = m.G10
	XK = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[21])))
	if XI != XJ {
		goto hY
	}
	XL = m.Env.PyDict_SetItem(m, c, yy, bg)
	a = m.M
	yz = XL
hZ:
	yA = 0
	if yA <= yz {
		goto h0
	}
	D = 650
	E = bg
	F = yA
	goto g
D:
	kU = ah
	kV = aq
	kW = 0
	goto dN
hY:
	XM = m.Env.PyObject_SetItem(m, c, yy, bg)
	a = m.M
	yz = XM
	goto hZ
h0:
	yB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < yB {
		goto dQ
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = yC
	if yC != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dQ:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		ci = 682
		goto u
	}
	yD = 0
	yE = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[215])))
	XO = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[140])))
	XP = m.Env.PyDict_SetItem(m, aG, XN, XO)
	a = m.M
	if XP < yD {
		kT = yD
		goto aF
	}
	yF = 0
	yG = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[279])))
	XR = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[230])))
	XS = m.Env.PyDict_SetItem(m, aG, XQ, XR)
	a = m.M
	if XS < yF {
		kT = yF
		goto aF
	}
	yH = 0
	yI = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[134])))
	XU = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[222])))
	XV = m.Env.PyDict_SetItem(m, aG, XT, XU)
	a = m.M
	if XV < yH {
		kT = yH
		goto aF
	}
	yJ = 0
	fO = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[280])))
	XX = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[137])))
	XY = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	XZ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[281])))
	aH = Fn8624(m, fO+769248, 2, XW, yJ, XX, XY, XZ)
	a = m.M
	if aH != 0 {
		goto h1
	}
	bQ = 682
	bR = aG
	bS = yJ
	goto x
aF:
	bm = kT
	bn = 682
	bo = aG
	goto p
h1:
	X0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	kB = 0
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[282])))
	yK = m.Env.PyObject_CallObject(m, X2, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+56)) = yK
	if yK != 0 {
		goto h2
	}
	iw = aH
	ix = 682
	iy = aG
	iz = kB
aG:
	Dn = 0
	iG = iw
	iH = ix
	iI = iy
	iJ = Dn
	iK = iz
	iL = Dn
	goto as
h2:
	X3 = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[85])))
	yL = Fn8622(m, X4)
	a = m.M
	if yL == 0 {
		iw = aH
		ix = 683
		iy = aG
		iz = kB
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = aG
	X5 = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	*(*int32)(unsafe.Add(a, uint32(X5)+8)) = yL
	X6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aH)+72)) = X6 + 4690
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fP + 1
	if fP == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fP
	if fP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aH:
	cW = Fn8631(m, aH)
	a = m.M
	if cW == 0 {
		gu = aH
		gv = 682
		goto V
	}
	yM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yM {
		goto dR
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yN
	if yN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dR:
	X7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X8 = m.G10
	X9 = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[283])))
	if X7 != X8 {
		goto h3
	}
	Ya = m.Env.PyDict_SetItem(m, c, yO, cW)
	a = m.M
	yP = Ya
h4:
	yQ = 0
	if yQ <= yP {
		goto h5
	}
	D = 682
	E = cW
	F = yQ
	goto g
h3:
	Yb = m.Env.PyObject_SetItem(m, c, yO, cW)
	a = m.M
	yP = Yb
	goto h4
h5:
	yR = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < yR {
		goto dS
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = yS
	if yS != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dS:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		ci = 691
		goto u
	}
	yT = 0
	yU = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[215])))
	Yd = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[140])))
	Ye = m.Env.PyDict_SetItem(m, ar, Yc, Yd)
	a = m.M
	if Ye < yT {
		iv = yT
		goto X
	}
	yV = 0
	yW = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[279])))
	Yg = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[230])))
	Yh = m.Env.PyDict_SetItem(m, ar, Yf, Yg)
	a = m.M
	if Yh < yV {
		iv = yV
		goto X
	}
	yX = 0
	yY = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[229])))
	Yj = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[34])))
	Yk = m.Env.PyDict_SetItem(m, ar, Yi, Yj)
	a = m.M
	if Yk < yX {
		iv = yX
		goto X
	}
	yZ = 0
	y0 = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[134])))
	Ym = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[230])))
	Yn = m.Env.PyDict_SetItem(m, ar, Yl, Ym)
	a = m.M
	if Yn < yZ {
		iv = yZ
		goto X
	}
	y1 = 0
	fQ = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[284])))
	Yp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[137])))
	Yq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	Yr = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[285])))
	aI = Fn8624(m, fQ+769264, 2, Yo, y1, Yp, Yq, Yr)
	a = m.M
	if aI != 0 {
		goto h6
	}
	bQ = 691
	bR = ar
	bS = y1
	goto x
X:
	bm = iv
	bn = 691
	bo = ar
	goto p
h6:
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	kC = 0
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[282])))
	y2 = m.Env.PyObject_CallObject(m, Yu, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+56)) = y2
	if y2 == 0 {
		iw = aI
		ix = 691
		iy = ar
		iz = kC
		goto aG
	}
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[85])))
	y3 = Fn8622(m, Yw)
	a = m.M
	if y3 == 0 {
		iw = aI
		ix = 693
		iy = ar
		iz = kC
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = ar
	Yx = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	*(*int32)(unsafe.Add(a, uint32(Yx)+8)) = y3
	Yy = m.G2
	*(*int32)(unsafe.Add(a, uint32(aI)+72)) = Yy + 4691
	fR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR + 1
	if fR == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR
	if fR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	cX = Fn8631(m, aI)
	a = m.M
	if cX == 0 {
		gu = aI
		gv = 691
		goto V
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < y4 {
		goto dT
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = y5
	if y5 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dT:
	Yz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	YA = m.G10
	YB = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[286])))
	if Yz != YA {
		goto h7
	}
	YC = m.Env.PyDict_SetItem(m, c, y6, cX)
	a = m.M
	y7 = YC
h8:
	y8 = 0
	if y8 <= y7 {
		goto h9
	}
	D = 691
	E = cX
	F = y8
	goto g
h7:
	YD = m.Env.PyObject_SetItem(m, c, y6, cX)
	a = m.M
	y7 = YD
	goto h8
h9:
	y9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < y9 {
		goto dU
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = za
	if za != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dU:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		ci = 701
		goto u
	}
	zb = 0
	zc = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[134])))
	YF = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[287])))
	YG = m.Env.PyDict_SetItem(m, bH, YE, YF)
	a = m.M
	if !(zb <= YG) {
		bm = zb
		bn = 701
		bo = bH
		goto p
	}
	zd = 0
	fS = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[288])))
	YI = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[137])))
	YJ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	YK = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[289])))
	b6 = Fn8624(m, fS+769280, 2, YH, zd, YI, YJ, YK)
	a = m.M
	if b6 == 0 {
		bQ = 701
		bR = bH
		bS = zd
		goto x
	}
	YL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = bH
	fT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fT + 1
	if fT == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fT
	if fT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aJ:
	cY = Fn8631(m, b6)
	a = m.M
	if cY == 0 {
		gu = b6
		gv = 701
		goto V
	}
	ze = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ze {
		goto dV
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = zf
	if zf != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dV:
	YM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	YN = m.G10
	YO = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[290])))
	if YM != YN {
		goto ia
	}
	YP = m.Env.PyDict_SetItem(m, c, zg, cY)
	a = m.M
	zh = YP
ib:
	zi = 0
	if zi <= zh {
		goto ic
	}
	D = 701
	E = cY
	F = zi
	goto g
ia:
	YQ = m.Env.PyObject_SetItem(m, c, zg, cY)
	a = m.M
	zh = YQ
	goto ib
ic:
	zj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < zj {
		goto dW
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = zk
	if zk != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dW:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		ci = 705
		goto u
	}
	zl = 0
	zm = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[238])))
	YS = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[239])))
	YT = m.Env.PyDict_SetItem(m, a0, YR, YS)
	a = m.M
	if YT < zl {
		kS = zl
		goto aK
	}
	zn = 0
	zo = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[291])))
	YV = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[34])))
	YW = m.Env.PyDict_SetItem(m, a0, YU, YV)
	a = m.M
	if YW < zn {
		kS = zn
		goto aK
	}
	zp = 0
	zq = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[134])))
	YY = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[240])))
	YZ = m.Env.PyDict_SetItem(m, a0, YX, YY)
	a = m.M
	if YZ < zp {
		kS = zp
		goto aK
	}
	zr = 0
	fU = m.G1
	Y0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[292])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[137])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[293])))
	b7 = Fn8624(m, fU+769296, 2, Y0, zr, Y1, Y2, Y3)
	a = m.M
	if b7 != 0 {
		goto id
	}
	bQ = 705
	bR = a0
	bS = zr
	goto x
aK:
	bm = kS
	bn = 705
	bo = a0
	goto p
id:
	Y4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = a0
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV + 1
	if fV == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aL:
	cZ = Fn8631(m, b7)
	a = m.M
	if cZ == 0 {
		gu = b7
		gv = 705
		goto V
	}
	zs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < zs {
		goto dX
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = zt
	if zt != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dX:
	Y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y6 = m.G10
	Y7 = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[294])))
	if Y5 != Y6 {
		goto ie
	}
	Y8 = m.Env.PyDict_SetItem(m, c, zu, cZ)
	a = m.M
	zv = Y8
ig:
	zw = 0
	if zw <= zv {
		goto ih
	}
	D = 705
	E = cZ
	F = zw
	goto g
ie:
	Y9 = m.Env.PyObject_SetItem(m, c, zu, cZ)
	a = m.M
	zv = Y9
	goto ig
ih:
	zx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < zx {
		goto dY
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = zy
	if zy != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dY:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 != 0 {
		goto ii
	}
	Bw = 744
ij:
	Bx = 0
	as = Bw
	at = c
	au = g
	av = Bx
	aw = i
	ax = h
	ay = Bx
	goto j
aM:
	bm = kR
	bn = 744
	bo = a1
	goto p
dZ:
	iu = 0
	j = iu
	k = b
	l = 750
	n = c
	o = g
	p = ew
	q = i
	r = iu
	s = iu
	t = h
	u = Dm
	v = iu
	goto b
n:
	Dm = ae
	goto dZ
aN:
	gr = 0
	j = gr
	k = b
	l = 824
	n = c
	o = g
	p = bI
	q = i
	r = gr
	s = gr
	t = h
	u = gr
	v = gr
	goto b
E:
	lx = eI
	ly = b
	lz = eJ
	lA = c
	lB = g
	lC = eK
	lD = i
	lE = eL
	lF = eM
	lG = h
	lH = 0
	lI = eN
	goto e6
Y:
	kQ = 0
	eI = kQ
	eJ = ir
	eK = is
	eL = kQ
	eM = kQ
	eN = it
	goto E
F:
	iq = 0
	eI = iq
	eJ = eG
	eK = iq
	eL = iq
	eM = iq
	eN = eH
	goto E
aO:
	kP = 0
	eI = kP
	eJ = 832
	eK = bJ
	eL = kP
	eM = kP
	eN = kO
	goto E
d0:
	kN = 0
	eI = kN
	eJ = 839
	eK = cb
	eL = kN
	eM = kN
	eN = Dl
	goto E
C:
	bQ = 845
	bR = U
	bS = c6
	goto x
G:
	kM = 0
	eI = kM
	eJ = 901
	eK = aK
	eL = kM
	eM = kM
	eN = eF
	goto E
d1:
	bQ = 928
	bR = bj
	bS = Dk
	goto x
d2:
	kL = 0
	eI = kL
	eJ = 934
	eK = cc
	eL = kL
	eM = kL
	eN = Dj
	goto E
ik:
	acj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	By = 0
	Bz = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[1])))
	acl = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[129])))
	acm = m.Env.PyDict_SetItem(m, ack, acl, c5)
	a = m.M
	if By <= acm {
		goto il
	}
	D = 333
	E = c5
	F = By
	goto g
ii:
	zz = 0
	zA = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[238])))
	Zb = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[239])))
	Zc = m.Env.PyDict_SetItem(m, a1, Za, Zb)
	a = m.M
	if Zc < zz {
		kR = zz
		goto aM
	}
	zB = 0
	zC = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[234])))
	Ze = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[34])))
	Zf = m.Env.PyDict_SetItem(m, a1, Zd, Ze)
	a = m.M
	if Zf < zB {
		kR = zB
		goto aM
	}
	zD = 0
	zE = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[134])))
	Zh = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[103])))
	Zi = m.Env.PyDict_SetItem(m, a1, Zg, Zh)
	a = m.M
	if Zi < zD {
		kR = zD
		goto aM
	}
	zF = 0
	fW = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[295])))
	Zk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[137])))
	Zl = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	Zm = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[296])))
	b8 = Fn8624(m, fW+769312, 2, Zj, zF, Zk, Zl, Zm)
	a = m.M
	if b8 == 0 {
		bQ = 744
		bR = a1
		bS = zF
		goto x
	}
	Zn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = a1
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fX + 1
	if fX == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aP:
	c0 = Fn8631(m, b8)
	a = m.M
	if c0 == 0 {
		zG = 0
		gB = b8
		gC = 744
		gD = c
		gE = g
		gF = zG
		gG = i
		gH = h
		gI = zG
		goto I
	}
	zH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < zH {
		goto d3
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = zI
	if zI != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
d3:
	Zo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zp = m.G10
	Zq = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[297])))
	if Zo != Zp {
		goto im
	}
	Zr = m.Env.PyDict_SetItem(m, c, zJ, c0)
	a = m.M
	zK = Zr
in:
	zL = 0
	if zL <= zK {
		goto io
	}
	D = 744
	E = c0
	F = zL
	goto g
im:
	Zs = m.Env.PyObject_SetItem(m, c, zJ, c0)
	a = m.M
	zK = Zs
	goto in
io:
	zM = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < zM {
		goto d4
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = zN
	if zN != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
d4:
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[45])))
	ew = Fn8622(m, Zu)
	a = m.M
	if ew == 0 {
		ex = 0
		j = ex
		k = b
		l = 751
		n = c
		o = g
		p = ex
		q = i
		r = ex
		s = ex
		t = h
		u = ex
		v = ex
		goto b
	}
	ae = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ae == 0 {
		Dm = 0
		goto dZ
	}
	zO = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[298])))
	Zw = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[34])))
	Zx = m.Env.PyDict_SetItem(m, ae, Zv, Zw)
	a = m.M
	if Zx < 0 {
		goto n
	}
	zP = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[299])))
	Zz = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[140])))
	ZA = m.Env.PyDict_SetItem(m, ae, Zy, Zz)
	a = m.M
	if ZA < 0 {
		goto n
	}
	zQ = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[215])))
	ZC = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[140])))
	ZD = m.Env.PyDict_SetItem(m, ae, ZB, ZC)
	a = m.M
	if ZD < 0 {
		goto n
	}
	zR = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[213])))
	ZF = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[220])))
	ZG = m.Env.PyDict_SetItem(m, ae, ZE, ZF)
	a = m.M
	if ZG < 0 {
		goto n
	}
	zS = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[214])))
	ZI = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[220])))
	ZJ = m.Env.PyDict_SetItem(m, ae, ZH, ZI)
	a = m.M
	if ZJ < 0 {
		goto n
	}
	zT = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[217])))
	ZL = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[140])))
	ZM = m.Env.PyDict_SetItem(m, ae, ZK, ZL)
	a = m.M
	if ZM < 0 {
		goto n
	}
	zU = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[218])))
	ZO = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[140])))
	ZP = m.Env.PyDict_SetItem(m, ae, ZN, ZO)
	a = m.M
	if ZP < 0 {
		goto n
	}
	zV = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[219])))
	ZR = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[140])))
	ZS = m.Env.PyDict_SetItem(m, ae, ZQ, ZR)
	a = m.M
	if ZS < 0 {
		goto n
	}
	zW = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[134])))
	ZU = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[34])))
	ZV = m.Env.PyDict_SetItem(m, ae, ZT, ZU)
	a = m.M
	if ZV < 0 {
		goto n
	}
	fY = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[300])))
	zX = 0
	ZX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[137])))
	ZY = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[301])))
	c1 = Fn8624(m, fY+769328, 2, ZW, zX, ZX, ZY, ZZ)
	a = m.M
	if c1 == zX {
		goto n
	}
	Z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = ae
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ + 1
	if fZ == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	zY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	ey = Fn8623(m, ew, b+52, -2147483647, zY)
	a = m.M
	zZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zZ {
		goto d5
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = z0
	if z0 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
d5:
	z1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < z1 {
		goto d6
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = z2
	if z2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
d6:
	if ey == 0 {
		ez = 0
		j = ez
		k = b
		l = 751
		n = c
		o = g
		p = ez
		q = i
		r = ez
		s = ez
		t = h
		u = ez
		v = ez
		goto b
	}
	c2 = Fn8631(m, ey)
	a = m.M
	if c2 == 0 {
		D = 750
		E = ey
		F = 0
		goto g
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < z3 {
		goto d7
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = z4
	if z4 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
d7:
	Z1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z2 = m.G10
	Z3 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[302])))
	if Z1 != Z2 {
		goto ip
	}
	Z4 = m.Env.PyDict_SetItem(m, c, z5, c2)
	a = m.M
	z6 = Z4
iq:
	z7 = 0
	if z7 <= z6 {
		goto ir
	}
	gB = z7
	gC = 750
	gD = c
	gE = g
	gF = c2
	gG = i
	gH = h
	gI = 0
	goto I
ip:
	Z5 = m.Env.PyObject_SetItem(m, c, z5, c2)
	a = m.M
	z6 = Z5
	goto iq
ir:
	z8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < z8 {
		goto d8
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = z9
	if z9 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
d8:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		eA = 0
		j = eA
		k = b
		l = 824
		n = c
		o = g
		p = eA
		q = i
		r = eA
		s = eA
		t = h
		u = eA
		v = eA
		goto b
	}
	Aa = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[303])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[34])))
	Z8 = m.Env.PyDict_SetItem(m, bI, Z6, Z7)
	a = m.M
	if Z8 < 0 {
		goto aN
	}
	Ab = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[134])))
	aaa = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[135])))
	aab = m.Env.PyDict_SetItem(m, bI, Z9, aaa)
	a = m.M
	if aab < 0 {
		goto aN
	}
	f0 = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[304])))
	Ac = 0
	aad = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[137])))
	aae = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	aaf = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[305])))
	b9 = Fn8624(m, f0+769344, 2, aac, Ac, aad, aae, aaf)
	a = m.M
	if b9 == Ac {
		goto aN
	}
	aag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = bI
	f1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1 + 1
	if f1 == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1
	if f1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aR:
	c3 = Fn8631(m, b9)
	a = m.M
	if c3 == 0 {
		D = 824
		E = b9
		F = 0
		goto g
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Ad {
		goto d9
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Ae
	if Ae != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
d9:
	aah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aai = m.G10
	aaj = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[306])))
	if aah != aai {
		goto is
	}
	aak = m.Env.PyDict_SetItem(m, c, Af, c3)
	a = m.M
	Ag = aak
it:
	Ah = 0
	if Ah <= Ag {
		goto iu
	}
	ir = 824
	is = c3
	it = Ah
	goto Y
is:
	aal = m.Env.PyObject_SetItem(m, c, Af, c3)
	a = m.M
	Ag = aal
	goto it
iu:
	Ai = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Ai {
		goto ea
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Aj
	if Aj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ea:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		eG = 832
		eH = 0
		goto F
	}
	Ak = 0
	Al = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[303])))
	aan = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[34])))
	aao = m.Env.PyDict_SetItem(m, bJ, aam, aan)
	a = m.M
	if aao < Ak {
		kO = Ak
		goto aO
	}
	Am = 0
	An = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[134])))
	aaq = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[135])))
	aar = m.Env.PyDict_SetItem(m, bJ, aap, aaq)
	a = m.M
	if aar < Am {
		kO = Am
		goto aO
	}
	kD = 0
	f2 = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[307])))
	aat = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[137])))
	aau = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	aav = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[308])))
	ca = Fn8624(m, f2+769360, 2, aas, kD, aat, aau, aav)
	a = m.M
	if ca == kD {
		kO = kD
		goto aO
	}
	aaw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = bJ
	f3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f3 + 1
	if f3 == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f3
	if f3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aS:
	c4 = Fn8631(m, ca)
	a = m.M
	if c4 == 0 {
		D = 832
		E = ca
		F = 0
		goto g
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Ao {
		goto eb
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Ap
	if Ap != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
eb:
	aax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aay = m.G10
	aaz = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[309])))
	if aax != aay {
		goto iv
	}
	aaA = m.Env.PyDict_SetItem(m, c, Aq, c4)
	a = m.M
	Ar = aaA
iw:
	As = 0
	if As <= Ar {
		goto ix
	}
	ir = 832
	is = c4
	it = As
	goto Y
iv:
	aaB = m.Env.PyObject_SetItem(m, c, Aq, c4)
	a = m.M
	Ar = aaB
	goto iw
ix:
	At = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < At {
		goto ec
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Au
	if Au != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ec:
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		eG = 839
		eH = 0
		goto F
	}
	Av = 0
	Aw = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[134])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[310])))
	aaE = m.Env.PyDict_SetItem(m, cb, aaC, aaD)
	a = m.M
	if aaE < Av {
		Dl = Av
		goto d0
	}
	id = 0
	f4 = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[311])))
	aaG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[137])))
	aaH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	aaI = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[312])))
	bK = Fn8624(m, f4+769376, id, aaF, id, aaG, aaH, aaI)
	a = m.M
	if bK == id {
		Dl = id
		goto d0
	}
	aaJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = cb
	f5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < f5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = f5 + 1
	if f5 == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = f5
	if f5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aT:
	aaK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaL = m.G10
	aaM = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[313])))
	if aaK != aaL {
		goto iy
	}
	aaN = m.Env.PyDict_SetItem(m, c, Ax, bK)
	a = m.M
	Ay = aaN
iz:
	Az = 0
	if Az <= Ay {
		goto iA
	}
	D = 839
	E = bK
	F = Az
	goto g
iy:
	aaO = m.Env.PyObject_SetItem(m, c, Ax, bK)
	a = m.M
	Ay = aaO
	goto iz
iA:
	AA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < AA {
		goto ed
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = AB
	if AB != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ed:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		eG = 845
		eH = 0
		goto F
	}
	AC = 0
	AD = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[299])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[140])))
	aaR = m.Env.PyDict_SetItem(m, U, aaP, aaQ)
	a = m.M
	if !(AC <= aaR) {
		bm = AC
		bn = 845
		bo = U
		goto p
	}
	AE = 0
	AF = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[215])))
	aaT = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[140])))
	aaU = m.Env.PyDict_SetItem(m, U, aaS, aaT)
	a = m.M
	if aaU < AE {
		c6 = AE
		goto C
	}
	AG = 0
	AH = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[213])))
	aaW = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[220])))
	aaX = m.Env.PyDict_SetItem(m, U, aaV, aaW)
	a = m.M
	if aaX < AG {
		c6 = AG
		goto C
	}
	AI = 0
	AJ = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[214])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[220])))
	aa0 = m.Env.PyDict_SetItem(m, U, aaY, aaZ)
	a = m.M
	if aa0 < AI {
		c6 = AI
		goto C
	}
	AK = 0
	AL = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[217])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[140])))
	aa3 = m.Env.PyDict_SetItem(m, U, aa1, aa2)
	a = m.M
	if aa3 < AK {
		c6 = AK
		goto C
	}
	AM = 0
	AN = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[218])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[140])))
	aa6 = m.Env.PyDict_SetItem(m, U, aa4, aa5)
	a = m.M
	if aa6 < AM {
		c6 = AM
		goto C
	}
	AO = 0
	AP = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[219])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[140])))
	aa9 = m.Env.PyDict_SetItem(m, U, aa7, aa8)
	a = m.M
	if aa9 < AO {
		c6 = AO
		goto C
	}
	AQ = 0
	AR = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[134])))
	abb = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[310])))
	abc = m.Env.PyDict_SetItem(m, U, aba, abb)
	a = m.M
	if abc < AQ {
		c6 = AQ
		goto C
	}
	f6 = m.G1
	AS = 0
	abd = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[314])))
	abe = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[137])))
	abf = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	abg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[315])))
	bh = Fn8624(m, f6+769392, AS, abd, AS, abe, abf, abg)
	a = m.M
	if bh == 0 {
		iE = 845
		iF = U
		goto at
	}
	abh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	abi = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = kE
	AT = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < AT {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = AT + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = U
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = f7 + 1
	if f7 == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = f7
	if f7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	abj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abk = m.G10
	abl = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[317])))
	if abj != abk {
		goto iC
	}
	abm = m.Env.PyDict_SetItem(m, c, AU, bh)
	a = m.M
	AV = abm
iD:
	AW = 0
	if AW <= AV {
		goto iE
	}
	ir = 845
	is = bh
	it = AW
	goto Y
iC:
	abn = m.Env.PyObject_SetItem(m, c, AU, bh)
	a = m.M
	AV = abn
	goto iD
iE:
	AX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < AX {
		goto ee
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = AY
	if AY != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ee:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		eG = 901
		eH = 0
		goto F
	}
	AZ = 0
	A0 = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[213])))
	abp = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[318])))
	abq = m.Env.PyDict_SetItem(m, aK, abo, abp)
	a = m.M
	if abq < AZ {
		eF = AZ
		goto G
	}
	A1 = 0
	A2 = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[214])))
	abs = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[318])))
	abt = m.Env.PyDict_SetItem(m, aK, abr, abs)
	a = m.M
	if abt < A1 {
		eF = A1
		goto G
	}
	A3 = 0
	A4 = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[217])))
	abv = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[140])))
	abw = m.Env.PyDict_SetItem(m, aK, abu, abv)
	a = m.M
	if abw < A3 {
		eF = A3
		goto G
	}
	A5 = 0
	A6 = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[275])))
	aby = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[276])))
	abz = m.Env.PyDict_SetItem(m, aK, abx, aby)
	a = m.M
	if abz < A5 {
		eF = A5
		goto G
	}
	A7 = 0
	A8 = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[134])))
	abB = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[319])))
	abC = m.Env.PyDict_SetItem(m, aK, abA, abB)
	a = m.M
	if abC < A7 {
		eF = A7
		goto G
	}
	ie = 0
	f8 = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[320])))
	abE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[137])))
	abF = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	abG = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[321])))
	bi = Fn8624(m, f8+769408, ie, abD, ie, abE, abF, abG)
	a = m.M
	if bi == ie {
		eF = ie
		goto G
	}
	abH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	abI = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = kF
	A9 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < A9 {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = A9 + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = aK
	f9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f9 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = f9 + 1
	if f9 == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aV:
	abJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abK = m.G10
	abL = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(abL)+uint32(_consts[322])))
	if abJ != abK {
		goto iG
	}
	abM = m.Env.PyDict_SetItem(m, c, Ba, bi)
	a = m.M
	Bb = abM
iH:
	Bc = 0
	if Bc <= Bb {
		goto iI
	}
	D = 901
	E = bi
	F = Bc
	goto g
iG:
	abN = m.Env.PyObject_SetItem(m, c, Ba, bi)
	a = m.M
	Bb = abN
	goto iH
iI:
	Bd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Bd {
		goto ef
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Be
	if Be != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ef:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		eG = 928
		eH = 0
		goto F
	}
	Bf = 0
	Bg = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[323])))
	abP = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[34])))
	abQ = m.Env.PyDict_SetItem(m, bj, abO, abP)
	a = m.M
	if abQ < Bf {
		Dk = Bf
		goto d1
	}
	Bh = 0
	Bi = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[134])))
	abS = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[140])))
	abT = m.Env.PyDict_SetItem(m, bj, abR, abS)
	a = m.M
	if abT < Bh {
		Dk = Bh
		goto d1
	}
	ga = m.G1
	Bj = 0
	abU = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[324])))
	abV = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[137])))
	abW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[1])))
	abX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[325])))
	bL = Fn8624(m, ga+769424, Bj, abU, Bj, abV, abW, abX)
	a = m.M
	if bL == 0 {
		iE = 928
		iF = bj
		goto at
	}
	abY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = bj
	gb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gb + 1
	if gb == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gb
	if gb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aW:
	abZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab0 = m.G10
	ab1 = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[326])))
	if abZ != ab0 {
		goto iJ
	}
	ab2 = m.Env.PyDict_SetItem(m, c, Bk, bL)
	a = m.M
	Bl = ab2
iK:
	Bm = 0
	if Bm <= Bl {
		goto iL
	}
	ir = 928
	is = bL
	it = Bm
	goto Y
iJ:
	ab3 = m.Env.PyObject_SetItem(m, c, Bk, bL)
	a = m.M
	Bl = ab3
	goto iK
iL:
	Bn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Bn {
		goto eg
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Bo
	if Bo != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eg:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		eG = 934
		eH = 0
		goto F
	}
	Bp = 0
	Bq = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[134])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[327])))
	ab6 = m.Env.PyDict_SetItem(m, cc, ab4, ab5)
	a = m.M
	if ab6 < Bp {
		Dj = Bp
		goto d2
	}
	ig = 0
	gc = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[328])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[137])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[1])))
	aca = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[329])))
	bM = Fn8624(m, gc+769440, ig, ab7, ig, ab8, ab9, aca)
	a = m.M
	if bM == ig {
		Dj = ig
		goto d2
	}
	acb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = cc
	gd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gd + 1
	if gd == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gd
	if gd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aX:
	acc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acd = m.G10
	ace = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[330])))
	if acc != acd {
		goto iM
	}
	acf = m.Env.PyDict_SetItem(m, c, Br, bM)
	a = m.M
	Bs = acf
iN:
	Bt = 0
	if Bt <= Bs {
		goto iO
	}
	D = 934
	E = bM
	F = Bt
	goto g
iM:
	acg = m.Env.PyObject_SetItem(m, c, Br, bM)
	a = m.M
	Bs = acg
	goto iN
iO:
	Bu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Bu {
		goto eh
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Bv
	if Bv != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eh:
	ach = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[129])))
	c5 = Fn8629(m, i, aci, g, c, h, 1)
	a = m.M
	if c5 != 0 {
		goto ik
	}
	Bw = kd
	goto ij
il:
	BA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < BA {
		goto ei
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = BB
	if BB != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ei:
	BC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < BC {
		goto ej
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = BD
	if BD != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ej:
	BE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < BE {
		goto ek
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = BF
	if BF != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ek:
	BG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < BG {
		goto el
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = BH
	if BH != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
el:
	BI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < BI {
		goto em
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = BJ
	if BJ != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
em:
	cd = 1
	BK = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[1])))
	aco = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[150])))
	acp = m.G12
	acq = m.Env.PyDict_SetItem(m, acn, aco, acp)
	a = m.M
	if !(0 <= acq) {
		e = cd
		d = b
		f = 942
		goto a
	}
	acr = m.G1
	acs = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[46])))
	ce = Fn8622(m, acs)
	a = m.M
	if ce == 0 {
		e = cd
		d = b
		f = 945
		goto a
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		ih = 0
		ji = ih
		jj = b
		jk = 945
		jl = ce
		jm = ih
		jn = ih
		jo = ih
		goto e8
	}
	BL = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[331])))
	acu = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[230])))
	acv = m.Env.PyDict_SetItem(m, af, act, acu)
	a = m.M
	if acv < 0 {
		goto q
	}
	BM = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[173])))
	acx = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[332])))
	acy = m.Env.PyDict_SetItem(m, af, acw, acx)
	a = m.M
	if acy < 0 {
		goto q
	}
	BN = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[333])))
	acA = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[135])))
	acB = m.Env.PyDict_SetItem(m, af, acz, acA)
	a = m.M
	if acB < 0 {
		goto q
	}
	BO = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[334])))
	acD = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[230])))
	acE = m.Env.PyDict_SetItem(m, af, acC, acD)
	a = m.M
	if acE < 0 {
		goto q
	}
	BP = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[167])))
	acG = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[335])))
	acH = m.Env.PyDict_SetItem(m, af, acF, acG)
	a = m.M
	if acH < 0 {
		goto q
	}
	BQ = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[336])))
	acJ = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[337])))
	acK = m.Env.PyDict_SetItem(m, af, acI, acJ)
	a = m.M
	if acK < 0 {
		goto q
	}
	BR = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[338])))
	acM = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[34])))
	acN = m.Env.PyDict_SetItem(m, af, acL, acM)
	a = m.M
	if acN < 0 {
		goto q
	}
	BS = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[134])))
	acP = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[339])))
	acQ = m.Env.PyDict_SetItem(m, af, acO, acP)
	a = m.M
	if acQ < 0 {
		goto q
	}
	ge = m.G1
	kG = 0
	acR = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[340])))
	acS = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[137])))
	acT = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	acU = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[341])))
	a2 = Fn8624(m, ge+769456, kG, acR, kG, acS, acT, acU)
	a = m.M
	if a2 == kG {
		goto q
	}
	acV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	BT = 0
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[282])))
	BU = m.Env.PyObject_CallObject(m, acX, BT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = BU
	if BU != 0 {
		goto iP
	}
	Di = 945
iQ:
	ip = 0
	FF = ip
	FG = Di
	FH = a2
	FI = af
	FJ = ip
	FK = ce
	FL = ip
	FM = BT
	FN = ip
	goto e5
q:
	gq = 0
	i9 = gq
	ja = b
	jb = 945
	jc = af
	jd = gq
	je = ce
	jf = gq
	jg = gq
	jh = gq
	goto e7
iP:
	acY = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[14])))
	BV = Fn8622(m, acZ)
	a = m.M
	if BV == 0 {
		Di = 951
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = af
	ac0 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(ac0)+8)) = BV
	ac1 = m.G2
	*(*int32)(unsafe.Add(a, uint32(a2)+72)) = ac1 + 4692
	gf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gf + 1
	if gf == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	eB = Fn8623(m, ce, b+52, -2147483647, BW)
	a = m.M
	BX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < BX {
		goto en
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = BY
	if BY != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
en:
	BZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < BZ {
		goto eo
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = B0
	if B0 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eo:
	if eB == 0 {
		e = cd
		d = b
		f = 945
		goto a
	}
	B1 = 0
	B2 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[1])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[340])))
	ac4 = m.Env.PyDict_SetItem(m, ac2, ac3, eB)
	a = m.M
	if B1 <= ac4 {
		goto iR
	}
	im = 945
	in = eB
	io = B1
aZ:
	Dh = 0
	E4 = im
	E5 = Dh
	E6 = in
	E7 = io
	E8 = Dh
	goto ci
iR:
	B3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < B3 {
		goto ep
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = B4
	if B4 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ep:
	ac5 = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[46])))
	bN = Fn8622(m, ac6)
	a = m.M
	if bN == 0 {
		e = cd
		d = b
		f = 959
		goto a
	}
	kH = 959
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		iU = kH
		iV = bN
		iW = 0
		goto R
	}
	B5 = 0
	B6 = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[331])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[230])))
	ac9 = m.Env.PyDict_SetItem(m, V, ac7, ac8)
	a = m.M
	if ac9 < B5 {
		bP = B5
		goto r
	}
	B7 = 0
	B8 = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[173])))
	adb = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[332])))
	adc = m.Env.PyDict_SetItem(m, V, ada, adb)
	a = m.M
	if adc < B7 {
		bP = B7
		goto r
	}
	B9 = 0
	Ca = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[333])))
	ade = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[342])))
	adf = m.Env.PyDict_SetItem(m, V, add, ade)
	a = m.M
	if adf < B9 {
		bP = B9
		goto r
	}
	Cb = 0
	Cc = m.G1
	adg = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[334])))
	adh = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[230])))
	adi = m.Env.PyDict_SetItem(m, V, adg, adh)
	a = m.M
	if adi < Cb {
		bP = Cb
		goto r
	}
	Cd = 0
	Ce = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[167])))
	adk = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[335])))
	adl = m.Env.PyDict_SetItem(m, V, adj, adk)
	a = m.M
	if adl < Cd {
		bP = Cd
		goto r
	}
	Cf = 0
	Cg = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[336])))
	adn = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[337])))
	ado = m.Env.PyDict_SetItem(m, V, adm, adn)
	a = m.M
	if ado < Cf {
		bP = Cf
		goto r
	}
	Ch = 0
	Ci = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[338])))
	adq = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[34])))
	adr = m.Env.PyDict_SetItem(m, V, adp, adq)
	a = m.M
	if adr < Ch {
		bP = Ch
		goto r
	}
	Cj = 0
	Ck = m.G1
	ads = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[134])))
	adt = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[239])))
	adu = m.Env.PyDict_SetItem(m, V, ads, adt)
	a = m.M
	if adu < Cj {
		bP = Cj
		goto r
	}
	ii = 0
	gg = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[340])))
	adw = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[137])))
	adx = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	ady = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[343])))
	aL = Fn8624(m, gg+769472, ii, adv, ii, adw, adx, ady)
	a = m.M
	if aL == ii {
		bP = ii
		goto r
	}
	adz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	kI = 0
	adA = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[282])))
	Cl = m.Env.PyObject_CallObject(m, adB, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = Cl
	if Cl != 0 {
		goto iS
	}
	gh = 0
	iX = gh
	iY = kH
	iZ = bN
	i0 = aL
	i1 = gh
	i2 = gh
	i3 = gh
	i4 = kI
	i5 = gh
	i6 = V
	goto Z
r:
	il = 0
	Fa = il
	Fb = kH
	Fc = bN
	Fd = bP
	Fe = il
	Ff = il
	Fg = il
	Fh = V
	goto ch
iS:
	adC = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[14])))
	Cm = Fn8622(m, adD)
	a = m.M
	if Cm == 0 {
		gi = 0
		iX = gi
		iY = 965
		iZ = bN
		i0 = aL
		i1 = gi
		i2 = gi
		i3 = gi
		i4 = kI
		i5 = gi
		i6 = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = V
	adE = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, uint32(adE)+8)) = Cm
	adF = m.G2
	*(*int32)(unsafe.Add(a, uint32(aL)+72)) = adF + 4693
	gj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gj + 1
	if gj == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	Cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	eC = Fn8623(m, bN, b+52, -2147483647, Cn)
	a = m.M
	Co = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Co {
		goto eq
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Cp
	if Cp != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
eq:
	Cq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Cq {
		goto er
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Cr
	if Cr != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
er:
	if eC == 0 {
		e = cd
		d = b
		f = 959
		goto a
	}
	Cs = 0
	Ct = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[1])))
	adH = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[340])))
	adI = m.Env.PyDict_SetItem(m, adG, adH, eC)
	a = m.M
	if !(Cs <= adI) {
		im = 959
		in = eC
		io = Cs
		goto aZ
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Cu {
		goto es
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Cv
	if Cv != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
es:
	C = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if C == 0 {
		e = cd
		d = b
		f = 973
		goto a
	}
	Cw = 0
	Cx = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[331])))
	adK = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[230])))
	adL = m.Env.PyDict_SetItem(m, C, adJ, adK)
	a = m.M
	if adL < Cw {
		bk = Cw
		goto o
	}
	Cy = 0
	Cz = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[173])))
	adN = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[332])))
	adO = m.Env.PyDict_SetItem(m, C, adM, adN)
	a = m.M
	if adO < Cy {
		bk = Cy
		goto o
	}
	CA = 0
	CB = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[333])))
	adQ = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[344])))
	adR = m.Env.PyDict_SetItem(m, C, adP, adQ)
	a = m.M
	if adR < CA {
		bk = CA
		goto o
	}
	CC = 0
	CD = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[334])))
	adT = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[230])))
	adU = m.Env.PyDict_SetItem(m, C, adS, adT)
	a = m.M
	if adU < CC {
		bk = CC
		goto o
	}
	CE = 0
	CF = m.G1
	adV = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[167])))
	adW = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[335])))
	adX = m.Env.PyDict_SetItem(m, C, adV, adW)
	a = m.M
	if adX < CE {
		bk = CE
		goto o
	}
	CG = 0
	CH = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[336])))
	adZ = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[337])))
	ad0 = m.Env.PyDict_SetItem(m, C, adY, adZ)
	a = m.M
	if ad0 < CG {
		bk = CG
		goto o
	}
	CI = 0
	CJ = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[193])))
	ad2 = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[345])))
	ad3 = m.Env.PyDict_SetItem(m, C, ad1, ad2)
	a = m.M
	if ad3 < CI {
		bk = CI
		goto o
	}
	CK = 0
	CL = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[338])))
	ad5 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[34])))
	ad6 = m.Env.PyDict_SetItem(m, C, ad4, ad5)
	a = m.M
	if ad6 < CK {
		bk = CK
		goto o
	}
	CM = 0
	CN = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[134])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[239])))
	ad9 = m.Env.PyDict_SetItem(m, C, ad7, ad8)
	a = m.M
	if ad9 < CM {
		bk = CM
		goto o
	}
	ij = 0
	gk = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[340])))
	aeb = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[137])))
	aec = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	aed = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[346])))
	aJ = Fn8624(m, gk+769488, ij, aea, ij, aeb, aec, aed)
	a = m.M
	if aJ == ij {
		bk = ij
		goto o
	}
	aee = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	kJ = 0
	aef = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[282])))
	CO = m.Env.PyObject_CallObject(m, aeg, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = CO
	CP = 973
	if CO != 0 {
		goto iT
	}
	CQ = 0
	lr = CP
	ls = aJ
	lt = C
	lu = CQ
	lv = kJ
	lw = CQ
	goto ai
o:
	cf = 0
	j = cf
	k = b
	l = 973
	n = cf
	o = C
	p = cf
	q = cf
	r = cf
	s = cf
	t = bk
	u = cf
	v = cf
	goto b
iT:
	aeh = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[14])))
	CR = Fn8622(m, aei)
	a = m.M
	if CR == 0 {
		G = 978
		H = aJ
		I = C
		J = kJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = C
	aej = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	*(*int32)(unsafe.Add(a, uint32(aej)+8)) = CR
	aek = m.G2
	*(*int32)(unsafe.Add(a, uint32(aJ)+72)) = aek + 4694
	gl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gl + 1
	if gl == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a1:
	CS = 0
	CT = m.G1
	ael = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[1])))
	aem = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[340])))
	aen = m.Env.PyDict_SetItem(m, ael, aem, aJ)
	a = m.M
	if aen < CS {
		da = CP
		db = aJ
		dc = CS
		goto z
	}
	CU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < CU {
		goto et
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = CV
	if CV != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
et:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	CW = 0
	aeo = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[160])))
	eD = Fn8623(m, aep, b+52, -2147483648, CW)
	a = m.M
	if eD == 0 {
		e = cd
		d = b
		f = 1050
		goto a
	}
	CX = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[1])))
	aer = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[347])))
	aes = m.Env.PyDict_SetItem(m, aeq, aer, eD)
	a = m.M
	if !(0 <= aes) {
		iU = 1050
		iV = eD
		iW = CW
		goto R
	}
	CY = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < CY {
		goto eu
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = CZ
	if CZ != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
eu:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		e = cd
		d = b
		f = 1053
		goto a
	}
	C0 = 0
	gm = 1053
	C1 = m.G1
	aet = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[348])))
	aeu = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[349])))
	aev = m.Env.PyDict_SetItem(m, ai, aet, aeu)
	a = m.M
	if aev < C0 {
		da = gm
		db = ai
		dc = C0
		goto z
	}
	C2 = 0
	C3 = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[350])))
	aex = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[222])))
	aey = m.Env.PyDict_SetItem(m, ai, aew, aex)
	a = m.M
	if aey < C2 {
		da = gm
		db = ai
		dc = C2
		goto z
	}
	C4 = 0
	C5 = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[238])))
	aeA = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[351])))
	aeB = m.Env.PyDict_SetItem(m, ai, aez, aeA)
	a = m.M
	if aeB < C4 {
		da = gm
		db = ai
		dc = C4
		goto z
	}
	C6 = 0
	C7 = m.G1
	aeC = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[134])))
	aeD = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[352])))
	aeE = m.Env.PyDict_SetItem(m, ai, aeC, aeD)
	a = m.M
	if aeE < C6 {
		da = gm
		db = ai
		dc = C6
		goto z
	}
	ik = 0
	gn = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[353])))
	aeG = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[137])))
	aeH = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	aeI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[354])))
	bO = Fn8624(m, gn+769504, ik, aeF, ik, aeG, aeH, aeI)
	a = m.M
	if bO == ik {
		da = gm
		db = ai
		dc = ik
		goto z
	}
	aeJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	aeK = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = kK
	C8 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < C8 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = C8 + 1
iU:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = ai
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp + 1
	if gp == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a2:
	C9 = 0
	Da = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[1])))
	aeM = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[353])))
	aeN = m.Env.PyDict_SetItem(m, aeL, aeM, bO)
	a = m.M
	if !(C9 <= aeN) {
		im = 1053
		in = bO
		io = C9
		goto aZ
	}
	Db = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Db {
		goto ev
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Dc
	if Dc != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ev:
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		goto c
	}
	Dd = 0
	De = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[1])))
	aeP = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[355])))
	aeQ = m.Env.PyDict_SetItem(m, aeO, aeP, eE)
	a = m.M
	if !(Dd <= aeQ) {
		im = 1
		in = eE
		io = Dd
		goto aZ
	}
	Df = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Df {
		bT = b
		goto s
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Dg
	if Dg != 0 {
		bT = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	bT = b
	goto s
eA:
	aeY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aeY != 0 {
		bT = d
		goto s
	}
	aeZ = m.G1
	ae0 = m.G3
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)))
	m.Env.PyErr_SetString(m, ae1, aeZ+38896)
	a = m.M
	bT = d
	goto s
eC:
	Gt = 0
	goto eD
}
func Fn8877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, tF, b, ic, g, Q, id, d, S, ie, h, U, b3, E, X, tG int32
	var ig, tH, ih, tI, tJ, e, ab, tK, ii, tL, ij, tM, tN, aF, ik, tO int32
	var fs, tP, cC, il, im, tQ, tR, tS, in, ft, br, tT, io, tU, ip, tV int32
	var tW, aG, iq, ir, is, it, iu, iv, tX, tY, tZ, P, iw, t0, t1, t2 int32
	var t3, ix, iy, aq, iz, iA, iB, fu, iC, i, t4, iD, t5, iE, t6, t7 int32
	var af, iF, iG, iH, t8, t9, iI, iJ, dR, ua, iK, b4, fv, iL, iM, at int32
	var iN, c, F, ub, uc, iO, dS, ud, fw, iP, fx, iQ, iR, fy, fz, ue int32
	var iS, bs, iT, uf, ug, uh, cD, fA, iU, iV, fB, ui, iW, uj, iX, uk int32
	var ul, ag, dT, cE, um, iY, un, uo, up, iZ, uq, ur, i0, us, i1, i2 int32
	var i3, i4, bt, i5, i6, ut, uu, fC, fD, i7, i8, uv, dU, dV, cF, fE int32
	var fF, fG, i9, ja, fH, jb, jc, ar, G, H, I, bu, J, K, dW, uw int32
	var au, jd, je, f, jf, jg, jh, ux, ji, uy, jj, uz, uA, bv, jk, uB int32
	var fI, uC, cG, jl, jm, uD, uE, uF, jn, b5, uG, uH, uI, jo, jp, jq int32
	var jr, js, jt, aH, ju, jv, jw, jx, uJ, fJ, uK, cH, jy, jz, uL, uM int32
	var uN, jA, fK, jB, jC, jD, uO, uP, b6, uQ, jE, jF, dX, jG, uR, dY int32
	var jH, jI, jJ, uS, fL, cI, uT, uU, b7, uV, jK, dZ, cJ, uW, d0, jL int32
	var jM, jN, jO, jP, cK, uX, uY, uZ, jQ, u0, jR, d1, cL, u1, d2, fM int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, cM, L, cN, j0, u2, u3, u4, u5 int32
	var j1, j2, u6, fN, j3, ah, u7, d3, fO, j4, j5, u8, j6, u9, j7, va int32
	var vb, bw, vc, fP, fQ, vd, ve, cO, vf, fR, vg, j8, vh, j9, vi, vj int32
	var b8, vk, fS, fT, ka, kb, kc, kd, ke, kf, kg, vl, vm, kh, ki, kj int32
	var vn, kk, kl, d4, fU, vo, km, vp, kn, vq, ko, Y, d5, kp, vr, vs int32
	var kq, cP, kr, ks, vt, vu, fV, kt, fW, ku, fX, kv, vv, bx, kw, kx int32
	var vw, vx, aI, vy, vz, a1, vA, vB, fY, fZ, ky, kz, kA, kB, f0, cQ int32
	var kC, kD, kE, b9, kF, kG, vC, vD, f1, cR, kH, kI, f2, f3, kJ, kK int32
	var d6, d7, a2, vE, vF, by, kL, ca, vG, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, f4, vH, f5, kV, kW, cS, kX, vI, d8, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, la, ai, f6, d9, bz, cb, vJ, vK, lb int32
	var vL, f7, lc, f8, ld, f9, le, ea, ga, lf, vM, vN, vO, lg, lh, li int32
	var cT, gb, cc, lj, vP, lk, ll, lm, ln, cU, bA, bB, ac, vQ, lo, vR int32
	var lp, vS, vT, aj, gc, aJ, lq, vU, vV, lr, ls, lt, eb, vW, lu, vX int32
	var ec, gd, ed, ee, lv, cV, O, ef, lw, lx, Z, ly, lz, lA, lB, lC int32
	var eg, bC, eh, vY, vZ, lD, v0, ge, lE, gf, lF, gg, lG, ei, gh, lH int32
	var v1, v2, v3, lI, lJ, v4, gi, v5, v6, aK, lK, v7, v8, cd, cW, lL int32
	var lM, gj, gk, lN, lO, ej, bD, cX, ek, lP, gl, lQ, lR, el, gm, lS int32
	var v9, em, lT, gn, lU, lV, wa, cY, lW, lX, lY, lZ, gp, en, l3, l4 int32
	var V, eo, l5, wb, wc, l6, l7, gq, l8, wd, l9, gr, ma, mb, cZ, we int32
	var wf, wg, wh, gs, mc, md, wi, wj, wk, gt, me, gu, mf, mg, mh, wl int32
	var ak, mi, mj, gv, wm, gw, ep, mk, ml, mm, mn, gx, wn, mo, mp, wo int32
	var wp, wq, mq, wr, ws, mr, ms, av, mt, ad, wt, wu, wv, ww, mu, mv int32
	var mw, wx, bE, mx, wy, wz, ce, cf, my, mz, gy, gz, mA, mB, bF, c0 int32
	var eq, er, mC, gA, mD, mE, mF, mG, mH, es, wA, wB, wC, W, wD, wE int32
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, mI, aw, mJ, mK, wO, wP, aL int32
	var wQ, wR, cg, wS, wT, gB, c1, mL, mM, gC, gD, mN, mO, et, a3, eu int32
	var wU, wV, bG, mP, ch, wW, mQ, mR, mS, mT, mU, mV, wX, mW, mX, mY int32
	var ev, aM, wY, wZ, mZ, m0, w0, w1, w2, w3, w4, w5, ci, m1, w6, w7 int32
	var w8, m2, m3, m4, m5, w9, gE, xa, xb, xc, xd, m6, m7, ax, ay, az int32
	var m8, gF, gG, gH, gI, m9, c2, na, nb, gJ, xe, nc, xf, nd, xg, xh int32
	var aN, xi, xj, xk, xl, ne, nf, xm, ng, ew, nh, ni, nj, xn, nk, xo int32
	var nl, xp, xq, aO, xr, xs, xt, xu, nm, nn, xv, no, ex, np, nq, nr int32
	var ns, xw, nt, xx, nu, xy, xz, bH, nv, xA, gK, xB, c3, nw, nx, xC int32
	var xD, xE, gL, gM, c4, xF, xG, xH, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, ey, N, nJ, xI, gN, xJ, c5, nK, nL, xK, xL, xM, gO int32
	var gP, c6, nM, nN, xN, nO, xO, nP, xP, xQ, aP, xR, xS, xT, xU, nQ int32
	var nR, xV, nS, ez, nT, nU, nV, nW, xW, gQ, xX, c7, nX, nY, xY, xZ int32
	var x0, nZ, gR, n0, n1, x1, x2, n2, n3, n4, x3, bI, eA, n5, n6, n7 int32
	var x4, n8, x5, n9, x6, x7, aQ, x8, x9, ya, yb, oa, ob, yc, oc, eB int32
	var od, oe, yd, of, ye, og, yf, yg, aR, yh, yi, yj, yk, oh, oi, yl int32
	var oj, eC, ok, ol, om, ym, yn, on, yo, yp, oo, op, oq, yq, c8, eD int32
	var or, os, yr, eE, ys, ot, yt, yu, eF, yv, eG, yw, ou, yx, yy, eH int32
	var yz, eI, gS, ov, yA, yB, eJ, gT, ow, ox, aA, oy, yC, oz, yD, oA int32
	var yE, yF, bJ, yG, a4, oB, yH, yI, yJ, oC, oD, oE, oF, oG, oH, oI int32
	var aS, oJ, oK, yK, yL, oL, oM, c9, oN, yM, oO, gU, oP, oQ, da, yN int32
	var yO, yP, yQ, gV, oR, oS, yR, yS, yT, db, oT, gW, oU, oV, gX, oW int32
	var dc, dd, gY, oX, al, gZ, oY, oZ, g0, yU, g1, cj, de, o0, o1, o2 int32
	var eK, yV, o3, yW, yX, o4, o5, o6, o7, o8, yY, yZ, y0, o9, pa, pb int32
	var pc, pd, pe, df, ae, bK, pf, pg, ph, pi, pj, pk, pl, y1, g2, y2 int32
	var dg, pm, pn, y3, y4, y5, po, g3, pp, g4, pq, g5, pr, ps, pt, pu int32
	var eL, pv, y6, g6, y7, y8, y9, za, pw, zb, zc, eM, eN, eO, ck, g7 int32
	var px, py, pz, pA, pB, g8, bL, pC, zd, g9, ze, dh, pD, pE, zf, zg int32
	var zh, pF, ha, a5, zi, zj, eP, hb, pG, pH, pI, pJ, pK, cl, pL, di int32
	var hc, bM, pM, pN, pO, pP, hd, zk, pQ, zl, pR, zm, zn, bN, zo, zp int32
	var zq, cm, he, pS, pT, hf, hg, pU, pV, a6, eQ, eR, zr, bO, pW, eS int32
	var zs, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, dj, hh, p8, eT int32
	var p9, zt, zu, hi, hj, qa, qb, zv, aT, aU, aV, aW, hk, qc, qd, qe int32
	var qf, qg, hl, hm, hn, ho, qh, dk, dl, qi, hp, hq, hr, hs, ht, qj int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, dm, dn, aX, R, qk, ql, bP int32
	var zw, hu, bQ, zx, qm, hv, qn, hw, qo, zy, am, an, ao, qp, zz, zA int32
	var hx, do, qq, qr, hy, hz, qs, qt, bR, e3, e4, zB, qu, dp, e5, qv int32
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, e6, qI, qJ, hA int32
	var qK, zC, cn, bS, a7, zD, qL, zE, zF, zG, zH, zI, hB, qM, hC, qN int32
	var zJ, qO, hD, qP, zK, zL, hE, zM, qQ, bT, a8, zN, qR, zO, zP, zQ int32
	var zR, zS, hF, qS, hG, qT, zT, qU, hH, qV, zU, zV, hI, zW, qW, bU int32
	var a9, zX, qX, zY, zZ, z0, z1, z2, hJ, qY, hK, qZ, z3, q0, hL, q1 int32
	var z4, z5, hM, q2, aY, q3, bV, co, dq, q4, q5, z6, hN, z7, dr, q6 int32
	var q7, z8, z9, Aa, q8, as, q9, Ab, hO, Ac, ds, ra, rb, Ad, Ae, Af int32
	var rc, aB, rd, Ag, hP, Ah, dt, re, rf, Ai, Aj, Ak, rg, bW, Al, Am int32
	var hQ, hR, rh, ri, rj, rk, cp, bX, rl, rm, An, bY, rn, hS, ro, rp int32
	var rq, rr, rs, rt, ru, rv, hT, cq, hU, Ao, Ap, Aq, du, dv, rw, rx int32
	var hV, hW, ry, rz, bZ, e7, e8, ba, rA, hX, rB, rC, rD, rE, rF, rG int32
	var rH, rI, cr, e9, Ar, hY, rJ, rK, hZ, rL, rM, h0, rN, rO, h1, rP int32
	var rQ, rR, rS, rT, fa, As, rU, fb, fc, rV, rW, rX, rY, h2, rZ, r0 int32
	var aa, r1, fd, fe, ff, r2, r3, r4, r5, r6, h3, h4, h5, h6, h7, cs int32
	var ct, cu, cv, cw, cx, dw, b0, r7, r8, fg, r9, sa, sb, sc, sd, se int32
	var sf, sg, sh, si, sj, sk, sl, sm, sn, so, aZ, At, Au, sp, sq, sr int32
	var h8, ss, dx, st, h9, su, ia, cy, cz, sv, sw, sx, fh, sy, sz, sA int32
	var sB, sC, sD, cA, fi, fj, Av, Aw, fk, sE, sF, sG, sH, sI, sJ, cB int32
	var Ax, Ay, Az, aC, b1, b2, aD, sK, fl, sL, sM, sN, sO, sP, sQ, sR int32
	var a0, aE, fm, ap, l, n, j, o, p, D, k, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, fn, sS, sT, fo, sU, sV, fp, sW int32
	var sX, fq, sY, sZ, fr, s0, s1, s2, s3, s4, s5, s6, ib, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, s7 int32
	var s8, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, dQ, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm int32
	var tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC int32
	var tD, tE int32
	_, _, _, _, _, _, _, _ = up, wh, wk, wq, yQ, yT, y0, Aw
	T = 0
	tF = m.G0
	b = tF - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ic {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ic + 1
dw:
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	if g != 0 {
		goto dx
	}
	Q = 0
	l = l1
	n = Q
	j = T
	o = Q
	p = Q
	D = 1059
	k = Q
	q = Q
	r = Q
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = Q
	z = Q
	A = Q
	B = Q
	C = Q
a:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fn == 0 {
		goto x
	}
	sS = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < sS {
		goto x
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = sT
	if sT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
x:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fo == 0 {
		goto y
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < sU {
		goto y
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = sV
	if sV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
y:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fp == 0 {
		goto z
	}
	sW = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < sW {
		goto z
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = sX
	if sX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
z:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fq == 0 {
		goto A
	}
	sY = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < sY {
		goto A
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = sZ
	if sZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
A:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fr == 0 {
		goto B
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < s0 {
		goto B
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = s1
	if s1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s2 {
		goto C
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s3
	if s3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s4 {
		goto D
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s5
	if s5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	s6 = m.G1
	Fn8637(m, s6+40672, D, s6+2181)
	a = m.M
	ib = 0
	if p == ib {
		bb = l
		bc = n
		bd = o
		be = q
		bf = r
		bg = s
		bh = t
		bi = u
		bj = v
		bk = w
		bl = x
		bm = y
		bn = z
		bo = A
		bp = B
		bq = C
		dQ = ib
		goto j
	}
	dy = l
	dz = n
	dA = o
	dB = p
	dC = q
	dD = r
	dE = s
	dF = t
	dG = u
	dH = v
	dI = w
	dJ = x
	dK = y
	dL = z
	dM = A
	dN = B
	dO = C
	dP = ib
a3:
	s7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s7 {
		bb = dy
		bc = dz
		bd = dA
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		bo = dM
		bp = dN
		bq = dO
		dQ = dP
		goto j
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s8
	if s8 != 0 {
		bb = dy
		bc = dz
		bd = dA
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		bo = dM
		bp = dN
		bq = dO
		dQ = dP
		goto j
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	bb = dy
	bc = dz
	bd = dA
	be = dC
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	bo = dM
	bp = dN
	bq = dO
	dQ = dP
j:
	if bq == 0 {
		goto E
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < s9 {
		goto E
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ta
	if ta != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bp == 0 {
		goto F
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tb {
		goto F
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tc
	if tc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
F:
	if bo == 0 {
		goto G
	}
	td = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < td {
		goto G
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = te
	if te != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	if bn == 0 {
		goto H
	}
	tf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < tf {
		goto H
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = tg
	if tg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
H:
	if bm == 0 {
		goto I
	}
	th = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < th {
		goto I
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ti
	if ti != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
I:
	if bc == 0 {
		goto J
	}
	tj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < tj {
		goto J
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = tk
	if tk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
J:
	if bd == 0 {
		goto K
	}
	tl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < tl {
		goto K
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = tm
	if tm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
K:
	if bl == 0 {
		goto L
	}
	tn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < tn {
		goto L
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = to
	if to != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	if bk == 0 {
		goto M
	}
	tp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < tp {
		goto M
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = tq
	if tq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
M:
	if bj == 0 {
		goto N
	}
	tr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tr {
		goto N
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ts
	if ts != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
N:
	if bi == 0 {
		goto O
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tt {
		goto O
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tu
	if tu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
O:
	if bh == 0 {
		goto P
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < tv {
		goto P
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = tw
	if tw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	if bg == 0 {
		goto Q
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < tx {
		goto Q
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ty
	if ty != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < tz {
		goto R
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = tA
	if tA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if be == 0 {
		goto S
	}
	tB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < tB {
		goto S
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = tC
	if tC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
S:
	if bb == 0 {
		goto T
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < tD {
		goto T
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = tE
	if tE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
T:
	m.G0 = b + 192
	return dQ
dx:
	id = 0
	d = m.Env.PyList_New(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if d == 0 {
		S = 0
		l = l1
		n = S
		j = id
		o = S
		p = g
		D = 1060
		k = S
		q = S
		r = S
		s = S
		t = S
		u = S
		v = S
		w = S
		x = S
		y = S
		z = S
		A = S
		B = S
		C = S
		goto a
	}
	ie = 0
	h = m.Env.PySet_New(m, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	if h == 0 {
		U = 0
		l = l1
		n = U
		j = ie
		o = U
		p = g
		D = 1062
		k = U
		q = U
		r = U
		s = U
		t = U
		u = U
		v = U
		w = U
		x = U
		y = U
		z = U
		A = U
		B = U
		C = d
		goto a
	}
	b3 = 0
	E = m.Env.PySet_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	if E == 0 {
		X = 0
		l = l1
		n = X
		j = b3
		o = X
		p = g
		D = 1064
		k = X
		q = X
		r = X
		s = X
		t = X
		u = X
		v = X
		w = X
		x = X
		y = X
		z = X
		A = X
		B = h
		C = d
		goto a
	}
	tG = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[173])))
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(tH)+72))
	if ih == 0 {
		goto dy
	}
	tI = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, l0, ig)
	a = m.M
	e = tI
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto dA
	}
	ab = 0
	l = l1
	n = ab
	j = b3
	o = ab
	p = g
	D = 1065
	k = ab
	q = ab
	r = ab
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = ab
	z = ab
	A = E
	B = h
	C = d
	goto a
dy:
	tJ = m.Env.PyObject_GetAttr(m, l0, ig)
	a = m.M
	e = tJ
	goto dz
dA:
	tK = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[356])))
	tL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(tL)+72))
	if ij == 0 {
		goto dB
	}
	tM = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, e, ii)
	a = m.M
	aF = tM
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	if aF == 0 {
		fm = b3
		goto k
	}
	ik = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	fs = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[56])))
	tP = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, tO, fs, tP)
	a = m.M
	if cC == 0 {
		goto dD
	}
	il = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < il {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = il + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	br = cC
dF:
	tT = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[357])))
	tU = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(tU)+72))
	if ip == 0 {
		goto dG
	}
	tV = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, br, io)
	a = m.M
	aG = tV
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	if aG == 0 {
		fm = b3
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iq {
		goto a4
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ir
	if ir != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < is {
		goto a5
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = it
	if it != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iu {
		goto a6
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iv
	if iv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	tX = m.G12
	tY = m.G11
	tZ = base.B2i32(aF == aG)
	if aF == aG {
		goto dI
	}
	P = tX
dJ:
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iw + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	t0 = m.G12
	if l2 == t0 {
		goto a7
	}
	t1 = m.G11
	if l2 == t1 {
		goto a7
	}
	t2 = m.G5
	if l2 != t2 {
		goto dL
	}
a7:
	t3 = m.G12
	iz = base.B2i32(l2 == t3)
dM:
	if iz == 0 {
		goto dN
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iA < 1073741824 {
		fu = l2
		iC = iA
		goto a8
	}
	i = l2
a9:
	t4 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[169])))
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if iE == 0 {
		goto dO
	}
	t6 = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, l0, iD)
	a = m.M
	af = t6
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = af
	iF = 0
	iG = 1069
	if af == iF {
		goto U
	}
	iH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t8 = m.G37
	if iH == t8 {
		goto dQ
	}
	t9 = m.G32
	if iH != t9 {
		goto dR
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = af
	iI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iI {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = iI + 1
dS:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iJ
	b4 = af
	fv = iJ
dT:
	iL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iL {
		goto ba
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iM
	if iM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	at = b + 116
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iN
	c = l1
	F = iN
l:
	if fv != 0 {
		goto dU
	}
	ub = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	uc = m.G37
	iO = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ub != uc {
		goto dV
	}
	if iO <= dS {
		goto bb
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ud+dS<<2)))
	iP = *(*int32)(unsafe.Add(a, uint32(fw)))
	if iP < 1073741824 {
		iR = iP
		fy = fw
		goto bc
	}
	fz = fw
bd:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ue + 1
	R = fz
dW:
	if F == 0 {
		goto V
	}
	qk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qk {
		goto V
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ql
	if ql != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	bP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	zw = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	hu = zw
dX:
	bQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	if bQ == 0 {
		goto dY
	}
	zx = m.G5
	if bQ != zx {
		goto dZ
	}
dY:
	qm = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	if qm != 0 {
		hu = qm
		goto dX
	}
	hv = 0
	am = hv
	an = hv
	ao = hv
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qp {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = qp + 1
d1:
	zz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	zA = m.G22
	if zz != zA {
		bR = R
		e3 = -2147483646
		e4 = at
		goto W
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hx
	do = *(*int32)(unsafe.Add(a, uint32(R)+8))
	qq = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qq {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = qq + 1
d2:
	qr = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qr {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = qr + 1
d3:
	hy = 3
	hz = b + 112
	qs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qs {
		bR = do
		e3 = hy
		e4 = hz
		goto W
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = qt
	if qt != 0 {
		bR = do
		e3 = hy
		e4 = hz
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bR = do
	e3 = hy
	e4 = hz
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	zB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zB
	qu = 0
	dp = Fn8623(m, bR, e4, e3, qu)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e5 == qu {
		goto X
	}
	qv = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < qv {
		goto X
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = qw
	if qw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qx {
		goto be
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qy
	if qy != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
be:
	if dp == 0 {
		goto d4
	}
	qz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qz {
		goto bf
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qA
	if qA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bf:
	if am == 0 {
		goto Y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qB {
		goto Y
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qC
	if qC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	if an == 0 {
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qD {
		goto Z
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qE
	if qE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	if ao == 0 {
		c = dp
		F = R
		goto l
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		c = dp
		F = R
		goto l
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qG
	if qG != 0 {
		c = dp
		F = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	c = dp
	F = R
	goto l
dB:
	tN = m.Env.PyObject_GetAttr(m, e, ii)
	a = m.M
	aF = tN
	goto dC
k:
	ap = 0
	l = l1
	n = ap
	j = fm
	o = ap
	p = g
	D = 1066
	k = ap
	q = ap
	r = ap
	s = ap
	t = ap
	u = ap
	v = ap
	w = ap
	x = ap
	y = ap
	z = e
	A = E
	B = h
	C = d
	goto a
dD:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto bg
	}
	tQ = m.G17
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = m.Env.PyErr_GivenExceptionMatches(m, im, tR)
	a = m.M
	if tS != 0 {
		goto d5
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = in
	fm = in
	goto k
bg:
	ft = Fn8640(m, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	if ft == 0 {
		fm = b3
		goto k
	}
	br = ft
	goto dF
d5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dG:
	tW = m.Env.PyObject_GetAttr(m, br, io)
	a = m.M
	aG = tW
	goto dH
dI:
	P = tY
	goto dJ
dL:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if ix <= iy {
		iz = iy
		goto dM
	}
	aq = 0
	l = l1
	n = aq
	j = ix
	o = aq
	p = g
	D = 1067
	k = aq
	q = aq
	r = aq
	s = aq
	t = aq
	u = aq
	v = aq
	w = aq
	x = aq
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(fu))) = iC + 1
	i = fu
	goto a9
dN:
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iB {
		i = l0
		goto a9
	}
	fu = l0
	iC = iB
	goto a8
dO:
	t7 = m.Env.PyObject_GetAttr(m, l0, iD)
	a = m.M
	af = t7
	goto dP
U:
	aE = 0
	l = l1
	n = i
	j = iF
	o = aE
	p = g
	D = iG
	k = aE
	q = aE
	r = aE
	s = aE
	t = aE
	u = aE
	v = aE
	w = aE
	x = aE
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -1
	dR = m.Env.PyObject_GetIter(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dR
	if dR == 0 {
		goto U
	}
	ua = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(ua)+112))
	if iK == 0 {
		goto U
	}
	b4 = dR
	fv = iK
	goto dT
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ao
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qH
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e6 == qH {
		goto aa
	}
	qI = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qI {
		goto aa
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = qJ
	if qJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aa:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hA
	qK = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	zC = m.G26
	cn = 1071
	if qK == hA {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(qK)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(zC)))
	if bS == a7 {
		goto b
	}
	zD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qL = *(*int32)(unsafe.Add(a, uint32(zD)+84))
	if qL&67108864 == 0 {
		goto d6
	}
	zE = Fn8819(m, bS, a7)
	a = m.M
	hE = zE
bh:
	if hE != 0 {
		goto b
	}
bi:
	zM = m.G13
	qQ = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	if qQ == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(qQ)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(zM)))
	if bT == a8 {
		goto b
	}
	zN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(zN)+84))
	if qR&67108864 == 0 {
		goto d7
	}
	zO = Fn8819(m, bT, a8)
	a = m.M
	hI = zO
bj:
	if hI != 0 {
		goto b
	}
bk:
	zW = m.G52
	qW = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	if qW == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(qW)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(zW)))
	if bU == a9 {
		goto b
	}
	zX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(zX)+84))
	if qX&67108864 == 0 {
		goto d8
	}
	zY = Fn8819(m, bU, a9)
	a = m.M
	hM = zY
bl:
	if hM == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
b:
	q2 = m.G1
	Fn8637(m, q2+40672, 1071, q2+2181)
	a = m.M
	Fn8809(m, bP, b+180, b+160, b+184)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < q3 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = q3 + 1
d9:
	bV = 0
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == bV {
		cs = bV
		ct = bV
		cu = bV
		cv = bV
		cw = bV
		cx = bV
		goto bm
	}
	dq = 0
	q4 = m.Env.PySet_New(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q4
	if q4 == dq {
		goto ab
	}
	q5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[1])))
	hN = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[61])))
	z7 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, z6, hN, z7)
	a = m.M
	if dr == 0 {
		goto ea
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < q6 {
		as = dr
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = q6 + 1
	as = dr
bn:
	q9 = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[1])))
	hO = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[60])))
	Ac = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	ds = m.Env.X_PyDict_GetItem_KnownHash(m, Ab, hO, Ac)
	a = m.M
	if ds == 0 {
		goto eb
	}
	ra = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ra {
		aB = ds
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ra + 1
	aB = ds
bo:
	rd = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[1])))
	hP = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[101])))
	Ah = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, Ag, hP, Ah)
	a = m.M
	if dt == 0 {
		goto ec
	}
	re = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < re {
		bW = dt
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = re + 1
	bW = dt
bp:
	Al = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Am = m.G22
	if Al == Am {
		goto ed
	}
	cp = aB
	bX = 0
	rl = at
	rm = -2147483647
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	An = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[358])))
	if bY == 0 {
		fd = cp
		fe = bX
		ff = bW
		goto ac
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rn {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = rn + 1
ef:
	hS = m.Env.PyObject_Vectorcall(m, cp, rl, rm, bY)
	a = m.M
	if bX == 0 {
		goto ad
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ro {
		goto ad
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rp
	if rp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ad:
	rq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rq {
		goto bq
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rr
	if rr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bq:
	rs = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rs {
		goto br
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rt
	if rt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
br:
	ru = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ru {
		goto bs
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rv
	if rv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bs:
	if hS != 0 {
		goto eg
	}
	hT = 0
	fd = hT
	fe = hT
	ff = hT
ac:
	h3 = as
	h4 = fd
	h5 = fe
	h6 = ff
	h7 = 0
bt:
	cs = h3
	ct = h4
	cu = h5
	cv = 0
	cw = h6
	cx = h7
bm:
	dw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	if co == b0 {
		goto ae
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < r7 {
		goto ae
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = r8
	if r8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ae:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fg == 0 {
		goto af
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < r9 {
		goto af
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = sa
	if sa != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
af:
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sb
	if cv == sb {
		goto ag
	}
	sc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sc {
		goto ag
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sd
	if sd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ag:
	if cs == 0 {
		goto ah
	}
	se = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < se {
		goto ah
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = sf
	if sf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ah:
	if cx == 0 {
		goto ai
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < sg {
		goto ai
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = sh
	if sh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ai:
	if cu == 0 {
		goto aj
	}
	si = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < si {
		goto aj
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = sj
	if sj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aj:
	if ct == 0 {
		goto ak
	}
	sk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < sk {
		goto ak
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = sl
	if sl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ak:
	if cw == 0 {
		goto al
	}
	sm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sm {
		goto al
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sn
	if sn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
al:
	so = *(*int32)(unsafe.Add(a, uint32(dw)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(so)))
	At = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(so))) = At
	if aZ == 0 {
		goto eh
	}
	Au = m.G5
	if aZ != Au {
		goto ei
	}
eh:
	sp = 0
	if aZ == sp {
		goto am
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < sq {
		goto am
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = sr
	if sr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	su = 0
	ia = sp
	cy = su
	cz = su
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	Fn8809(m, dw, b+152, b+148, b+144)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sv {
		goto bu
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sw
	if sw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bu:
	sx = *(*int32)(unsafe.Add(a, uint32(dw)+92))
	fh = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = ia
	if fh == 0 {
		goto an
	}
	sy = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < sy {
		goto an
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = sz
	if sz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
an:
	if cy == 0 {
		goto ao
	}
	sA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sA {
		goto ao
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = sB
	if sB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ao:
	if cz == 0 {
		goto ap
	}
	sC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < sC {
		goto ap
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = sD
	if sD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fj == 0 {
		goto bv
	}
	Av = *(*int32)(unsafe.Add(a, uint32(fj)+20))
	if Av == cA {
		goto bv
	}
	Aw = m.Env.PyException_SetTraceback(m, fj, cA)
	a = m.M
bv:
	fk = *(*int32)(unsafe.Add(a, uint32(dw)+88))
	*(*int32)(unsafe.Add(a, uint32(dw)+88)) = fj
	if fk == 0 {
		goto aq
	}
	sE = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < sE {
		goto aq
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = sF
	if sF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
aq:
	if fi == 0 {
		goto ar
	}
	sG = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < sG {
		goto ar
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = sH
	if sH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ar:
	if cA == 0 {
		goto as
	}
	sI = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sI {
		goto as
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = sJ
	if sJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
as:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cB
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Az = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aC = Az
	b1 = 1073
	b2 = Ay
	aD = Ax
e:
	sK = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = b2
	if fl == 0 {
		goto at
	}
	sL = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < sL {
		goto at
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = sM
	if sM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
at:
	if aC == 0 {
		goto au
	}
	sN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < sN {
		goto au
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = sO
	if sO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	sP = 0
	if aD == sP {
		goto av
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < sQ {
		goto av
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = sR
	if sR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	a0 = 0
	l = c
	n = i
	j = sP
	o = R
	p = g
	D = b1
	k = a0
	q = a0
	r = a0
	s = a0
	t = a0
	u = a0
	v = a0
	w = a0
	x = a0
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
g:
	aX = 0
	l = c
	n = i
	j = dm
	o = F
	p = g
	D = dn
	k = aX
	q = aX
	r = aX
	s = aX
	t = aX
	u = aX
	v = aX
	w = aX
	x = aX
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
aw:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iU = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < iU {
		goto bw
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = iV
	if iV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bw:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fB
	ui = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[162])))
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if iX == fB {
		goto ek
	}
	uk = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	ag = uk
el:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	dT = 0
	cE = 1075
	if ag == dT {
		dm = dT
		dn = cE
		goto g
	}
	um = m.G5
	if ag != um {
		goto em
	}
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iY + 14935
	un = m.G4
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, iY+104551, b)
	a = m.M
	dm = dT
	dn = cE
	goto g
bb:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cD
	goto aw
dU:
	iS = m.T0[fv].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	if iS != 0 {
		R = iS
		goto dW
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == bs {
		goto aw
	}
	uf = m.G27
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = Fn8661(m, iT, ug)
	a = m.M
	if uh == 0 {
		dm = bs
		dn = iG
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bc:
	*(*int32)(unsafe.Add(a, uint32(fy))) = iR + 1
	fz = fy
	goto bd
dV:
	if iO <= dS {
		goto bb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b4+16+dS<<2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < iQ {
		fz = fx
		goto bd
	}
	iR = iQ
	fy = fx
	goto bc
ek:
	ul = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	ag = ul
	goto el
em:
	iZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	uq = m.G10
	ur = m.G1
	if iZ == uq {
		goto en
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[359])))
	us = m.G38
	if iZ != us {
		goto eo
	}
en:
	i1 = m.Env.PyDict_Size(m, ag)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i2 {
		cF = ag
		fE = i1
		fF = 1
		goto bx
	}
	i3 = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i2 + i3
	cF = ag
	fE = i1
	fF = i3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	if cF == 0 {
		dm = dT
		dn = cE
		goto g
	}
	fG = cF
	i9 = fE
	ja = fF
ep:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jb = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jb {
		goto by
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jc
	if jc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fG
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ar
	G = ar
	H = ar
	I = ar
	bu = fG
	J = ar
	K = ar
ax:
	dW = 0
	uw = Fn8780(m, bu, i9, b+176, b+160, b+184, ja)
	a = m.M
	switch uw + 1 {
	case 0:
		l = c
		n = i
		j = dW
		o = F
		p = g
		D = cE
		k = dW
		q = ar
		r = dW
		s = dW
		t = G
		u = H
		v = I
		w = J
		x = K
		y = P
		z = e
		A = E
		B = h
		C = d
		goto a
	case 1:
		goto eq
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if K == 0 {
		goto ay
	}
	jd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jd {
		goto ay
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = je
	if je != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	f = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if J == 0 {
		goto az
	}
	jf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jh {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jh + 1
er:
	ux = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[360])))
	uy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(uy)+72))
	if jj == 0 {
		goto es
	}
	uz = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, f, ji)
	a = m.M
	bv = uz
et:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	if bv == 0 {
		goto m
	}
	jk = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	fI = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[347])))
	uC = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, uB, fI, uC)
	a = m.M
	if cG == 0 {
		goto eu
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jl {
		b5 = cG
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jl + 1
	b5 = cG
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	uI = m.Env.PyObject_VectorcallMethod(m, uH, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uI
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jo {
		goto bA
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jp
	if jp != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jq {
		goto bB
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jr
	if jr != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < js {
		goto bC
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jt
	if jt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bC:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aH == 0 {
		goto m
	}
	if I == 0 {
		goto aA
	}
	ju = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ju {
		goto aA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jv
	if jv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jw
	jx = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	fJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[347])))
	uK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, uJ, fJ, uK)
	a = m.M
	if cH == jw {
		goto ev
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jy {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = jy + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cH
	c2 = cH
ex:
	na = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < na {
		goto bD
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nb
	if nb != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gJ = 1
	if aH == c2 {
		goto ey
	}
	ey = gJ
	N = aH
aB:
	nJ = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	gN = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[347])))
	xJ = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, xI, gN, xJ)
	a = m.M
	if c5 == 0 {
		goto ez
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nK {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = nK + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = c5
eB:
	nM = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nM {
		goto bE
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nN
	if nN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if N != c6 {
		goto eC
	}
	xN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[362])))
	xO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(xO)+72))
	if nP == 0 {
		goto eD
	}
	xP = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, f, nO)
	a = m.M
	aP = xP
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	if aP != 0 {
		goto eF
	}
	dk = 1083
	dl = N
n:
	qi = 0
	hp = qi
	hq = dk
	hr = qi
	hs = ar
	ht = dl
bF:
	qj = 0
	eU = hp
	eV = hq
	eW = hr
	eX = hs
	eY = qj
	eZ = qj
	e0 = G
	e1 = H
	e2 = ht
aC:
	l = c
	n = i
	j = eU
	o = F
	p = g
	D = eV
	k = eW
	q = eX
	r = eY
	s = eZ
	t = e0
	u = e1
	v = e2
	w = f
	x = au
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
bG:
	fG = bt
	i9 = i4
	ja = 0
	goto ep
eo:
	if i0 == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	i4 = 0
	bt = m.Env.PyObject_VectorcallMethod(m, i0, b+112, int32(-2147483647), i4)
	a = m.M
	if bt != 0 {
		goto eH
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i5
	dm = i5
	dn = cE
	goto g
o:
	cF = dU
	fE = 0
	fF = dV
	goto bx
eG:
	uv = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	dU = uv
	dV = 0
	goto o
eH:
	i6 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ut = m.G32
	if i6 == ut {
		goto bG
	}
	uu = m.G37
	if i6 == uu {
		goto bG
	}
	fC = m.Env.PyObject_GetIter(m, bt)
	a = m.M
	fD = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i7 {
		dU = fC
		dV = fD
		goto o
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i8
	if i8 != 0 {
		dU = fC
		dV = fD
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	dU = fC
	dV = fD
	goto o
m:
	dk = 1076
	dl = I
	goto n
aD:
	qh = 0
	eU = hl
	eV = hm
	eW = hn
	eX = ho
	eY = qh
	eZ = qh
	e0 = G
	e1 = H
	e2 = aH
	goto aC
bH:
	hl = qf
	hm = qg
	hn = 0
	ho = ar
	goto aD
aE:
	qf = 0
	qg = 1078
	goto bH
bI:
	qe = 0
	hl = qc
	hm = qd
	hn = qe
	ho = qe
	goto aD
aF:
	qc = hk
	qd = 1078
	goto bI
bJ:
	qf = c
	qg = 1079
	goto bH
bK:
	dk = 1084
	dl = N
	goto n
eI:
	hp = aT
	hq = aU
	hr = aV
	hs = 0
	ht = aW
	goto bF
eq:
	jB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jB {
		goto bL
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jC
	if jC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bL:
	if tZ == 0 {
		goto eJ
	}
	jD = 0
	bA = jD
	bB = jD
	ac = E
bM:
	vQ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[171])))
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(vR)+72))
	if lp == 0 {
		goto eK
	}
	vS = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, l0, lo)
	a = m.M
	aj = vS
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	gc = 0
	aJ = 1119
	if aj == gc {
		goto bN
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	vU = m.G37
	if lq == vU {
		goto eM
	}
	vV = m.G32
	if lq != vV {
		goto eN
	}
eM:
	lr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lr <= 1073741823 {
		goto eO
	}
	cV = 0
	O = aj
	ef = 0
aG:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lw
	lx = F
	Z = g
	ly = lw
	lz = ef
eP:
	lA = lx
	lB = ly
	lC = lz
eQ:
	eg = lB
	bC = lC
	eh = lA
eR:
	if cV != 0 {
		goto eS
	}
	vY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vZ = m.G37
	lD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if vY != vZ {
		goto eT
	}
	if lD <= bC {
		goto p
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(v0+bC<<2)))
	lE = *(*int32)(unsafe.Add(a, uint32(ge)))
	if lE < 1073741824 {
		gg = ge
		lG = lE
		goto bO
	}
	ei = ge
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ei
	V = ei
	eo = bC + 1
eU:
	l5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	wb = m.G32
	if l5 == wb {
		goto eV
	}
	wc = m.G37
	if l5 != wc {
		goto eW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if l6 != 2 {
		cZ = l6
		goto bQ
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < l8 {
		l9 = l7
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = l8 + 1
	wd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l9 = wd
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ma {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = ma + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gr
bR:
	mg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mg {
		goto bS
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mh
	if mh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	wl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	av = wl
eZ:
	Fn8603(m, eg)
	a = m.M
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mt
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8603(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mt
	wt = m.G12
	if av == wt {
		goto bT
	}
	wu = m.G11
	if av == wu {
		goto bT
	}
	wv = m.G5
	if av != wv {
		goto e0
	}
bT:
	ww = m.G12
	mw = base.B2i32(av == ww)
e1:
	if mw == 0 {
		goto e2
	}
	wx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if wx != 0 {
		eg = av
		bC = eo
		eh = ad
		goto eR
	}
e2:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8820(m, bE, b+164, b+168, b+172)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mx {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = mx + 1
e3:
	wy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wz = m.G22
	if wy == wz {
		goto e4
	}
	bF = ad
	c0 = 0
	eq = at
	er = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	mC = 0
	gA = Fn8623(m, bF, eq, er, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gA
	Fn8603(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mD {
		goto bU
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mE
	if mE != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bU:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mF
	if gA == mF {
		goto e5
	}
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mG {
		goto bV
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mH
	if mH != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = es
	wA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8603(m, wA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = es
	wB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn8603(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	wC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	lx = ad
	Z = gA
	ly = av
	lz = eo
	goto eP
es:
	uA = m.Env.PyObject_GetAttr(m, f, ji)
	a = m.M
	bv = uA
	goto et
eu:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto e6
	}
	uD = m.G17
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_GivenExceptionMatches(m, jm, uE)
	a = m.M
	if uF == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e6:
	jn = Fn8640(m, fI)
	a = m.M
	if jn == 0 {
		goto m
	}
	b5 = jn
	goto bz
ev:
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz == 0 {
		goto bW
	}
	uL = m.G17
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_GivenExceptionMatches(m, jz, uM)
	a = m.M
	if uN != 0 {
		goto e7
	}
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jA
	hk = jA
	goto aF
bW:
	fK = Fn8640(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fK
	if fK != 0 {
		c2 = fK
		goto ex
	}
	goto aE
e7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
bX:
	l = c
	n = i
	j = m9
	o = F
	p = g
	D = 1114
	k = ai
	q = 0
	r = cT
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ah
	B = h
	C = d
	goto a
aI:
	l = c
	n = i
	j = gF
	o = F
	p = g
	D = gG
	k = gH
	q = 0
	r = gI
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ah
	B = h
	C = d
	goto a
eJ:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[103])))
	b6 = Fn8622(m, uP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6
	uQ = m.G12
	jE = 0
	jF = 1106
	if b6 == 0 {
		dX = 0
		l = c
		n = i
		j = jE
		o = F
		p = g
		D = jF
		k = dX
		q = dX
		r = dX
		s = dX
		t = G
		u = H
		v = I
		w = J
		x = K
		y = uQ
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	jG = m.Env.PyObject_IsInstance(m, c, b6)
	a = m.M
	uR = m.G12
	if jG == -1 {
		dY = 0
		l = c
		n = i
		j = jE
		o = F
		p = g
		D = jF
		k = dY
		q = dY
		r = dY
		s = dY
		t = G
		u = H
		v = I
		w = J
		x = K
		y = uR
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jH {
		goto bY
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI
	if jI != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bY:
	if jG == 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		fL = c
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jJ + 1
	uS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fL = uS
e9:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[363])))
	b7 = m.Env.PyObject_VectorcallMethod(m, uU, b+112, int32(-2147483647), cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	Fn8603(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cI
	uV = m.G12
	jK = 1107
	if b7 != 0 {
		goto fa
	}
	dZ = 0
	l = c
	n = i
	j = cI
	o = F
	p = g
	D = jK
	k = dZ
	q = dZ
	r = dZ
	s = dZ
	t = G
	u = H
	v = I
	w = J
	x = K
	y = uV
	z = e
	A = E
	B = h
	C = d
	goto a
h:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = j0
	*(*int32)(unsafe.Add(a, uint32(cM))) = j0
	u2 = m.G12
	if L == u2 {
		goto bZ
	}
	u3 = m.G11
	if L == u3 {
		goto bZ
	}
	u4 = m.G5
	if L != u4 {
		goto fb
	}
bZ:
	u5 = m.G12
	j3 = base.B2i32(L == u5)
fc:
	if j3 != 0 {
		goto fd
	}
	bA = 0
	bB = L
	ac = E
	goto bM
b0:
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	cM = jW
	L = jX
	cN = jZ
	goto h
e8:
	jP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jP {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jP + 1
fe:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[364])))
	uZ = m.Env.PyObject_VectorcallMethod(m, uY, b+112, int32(-2147483647), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uZ
	Fn8603(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	u0 = m.G12
	jR = 1109
	if jQ != 0 {
		goto ff
	}
	d1 = 0
	l = c
	n = i
	j = cK
	o = F
	p = g
	D = jR
	k = d1
	q = d1
	r = d1
	s = d1
	t = G
	u = H
	v = I
	w = J
	x = K
	y = u0
	z = e
	A = E
	B = h
	C = d
	goto a
fa:
	cJ = m.Env.PyNumber_Subtract(m, b7, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	uW = m.G12
	if cJ == 0 {
		d0 = 0
		l = c
		n = i
		j = cI
		o = F
		p = g
		D = jK
		k = d0
		q = d0
		r = d0
		s = d0
		t = G
		u = H
		v = I
		w = J
		x = K
		y = uW
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if !(jL <= 1073741823) {
		cM = b + 188
		L = cJ
		cN = b + 184
		goto h
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jM
	jN = b + 184
	jO = b + 188
	if jM == 0 {
		jW = jO
		jX = cJ
		jY = b7
		jZ = jN
		goto b0
	}
	cM = jO
	L = cJ
	cN = jN
	goto h
ff:
	cL = m.Env.PyNumber_Subtract(m, jQ, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	u1 = m.G12
	if cL == 0 {
		d2 = 0
		l = c
		n = i
		j = cK
		o = F
		p = g
		D = jR
		k = d2
		q = d2
		r = d2
		s = d2
		t = G
		u = H
		v = I
		w = J
		x = K
		y = u1
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jS = *(*int32)(unsafe.Add(a, uint32(fM)))
	if !(jS <= 1073741823) {
		cM = b + 184
		L = cL
		cN = b + 188
		goto h
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = jT
	jU = b + 188
	jV = b + 184
	if jT != 0 {
		cM = jV
		L = cL
		cN = jU
		goto h
	}
	jW = jV
	jX = cL
	jY = fM
	jZ = jU
	goto b0
fb:
	j1 = 0
	j2 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	u6 = m.G12
	if j1 <= j2 {
		j3 = j2
		goto fc
	}
	fN = 0
	l = c
	n = i
	j = j1
	o = F
	p = g
	D = 1110
	k = fN
	q = fN
	r = fN
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = u6
	z = e
	A = E
	B = h
	C = d
	goto a
fd:
	ah = m.Env.PyNumber_InPlaceOr(m, E, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ah
	u7 = m.G12
	d3 = 0
	if ah == 0 {
		fO = 0
		l = c
		n = i
		j = d3
		o = F
		p = g
		D = 1111
		k = fO
		q = fO
		r = fO
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = u7
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < j4 {
		goto b1
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = j5
	if j5 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b1:
	u8 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[356])))
	u9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if j7 == 0 {
		goto fg
	}
	va = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, e, j6)
	a = m.M
	bw = va
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
	vc = m.G12
	fP = 1112
	if bw != 0 {
		goto fi
	}
	fQ = 0
	l = c
	n = i
	j = d3
	o = F
	p = g
	D = fP
	k = fQ
	q = fQ
	r = fQ
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vc
	z = e
	A = ah
	B = h
	C = d
	goto a
fg:
	vb = m.Env.PyObject_GetAttr(m, e, j6)
	a = m.M
	bw = vb
	goto fh
fi:
	vd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[56])))
	cO = Fn8622(m, ve)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	vf = m.G12
	if cO == 0 {
		fR = 0
		l = c
		n = i
		j = d3
		o = F
		p = g
		D = fP
		k = fR
		q = fR
		r = fR
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = vf
		z = e
		A = ah
		B = h
		C = d
		goto a
	}
	vg = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[365])))
	vh = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if j9 == 0 {
		goto fj
	}
	vi = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, cO, j8)
	a = m.M
	b8 = vi
fk:
	vk = m.G12
	if b8 != 0 {
		goto fl
	}
	fS = 0
	l = c
	n = i
	j = d3
	o = F
	p = g
	D = fP
	k = fS
	q = fS
	r = fS
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vk
	z = e
	A = ah
	B = h
	C = d
	goto a
fj:
	vj = m.Env.PyObject_GetAttr(m, cO, j8)
	a = m.M
	b8 = vj
	goto fk
fl:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ka = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ka {
		goto b2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = kb
	if kb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kc {
		goto b3
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kd
	if kd != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ke {
		goto b4
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kf
	if kf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b4:
	if bw != b8 {
		goto fm
	}
	kg = *(*int32)(unsafe.Add(a, uint32(L)+4))
	vl = m.G37
	if kg == vl {
		goto fn
	}
	vm = m.G32
	if kg != vm {
		goto fo
	}
fn:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ki {
		ai = L
		f6 = kh
		d9 = kh
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ki + 1
	kj = 0
	ai = L
	f6 = kj
	d9 = kj
b5:
	bz = f6
	cb = 0
fp:
	if d9 != 0 {
		goto fq
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	vK = m.G37
	lb = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if vJ != vK {
		goto fr
	}
	if lb <= bz {
		goto q
	}
	vL = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(vL+bz<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if lc < 1073741824 {
		f9 = f7
		le = lc
		goto b6
	}
	ea = f7
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ea
	li = bz + 1
	cT = ea
fs:
	Fn8603(m, cb)
	a = m.M
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gb
	cc = Fn8829(m, c, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cc
	if cc == gb {
		m9 = gb
		goto bX
	}
	lj = 0
	vP = m.Env.PyObject_SetItem(m, g, cT, cc)
	a = m.M
	if vP < lj {
		m9 = lj
		goto bX
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lk {
		goto b8
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ll
	if ll != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bz = li
	cb = cT
	goto fp
i:
	bA = cU
	bB = L
	ac = ah
	goto bM
b9:
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
	cU = ln
	goto i
fm:
	vq = m.G12
	ko = 1116
	Y = m.Env.PySequence_List(m, L)
	a = m.M
	if Y != 0 {
		goto ft
	}
	d5 = 0
	l = c
	n = i
	j = d5
	o = F
	p = g
	D = ko
	k = d5
	q = d5
	r = d5
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vq
	z = e
	A = ah
	B = h
	C = d
	goto a
fo:
	vn = m.G12
	kk = 0
	kl = 1113
	d4 = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if d4 == 0 {
		fU = 0
		l = c
		n = i
		j = kk
		o = F
		p = g
		D = kl
		k = fU
		q = fU
		r = fU
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = vn
		z = e
		A = ah
		B = h
		C = d
		goto a
	}
	vo = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vo)+112))
	vp = m.G12
	if km != 0 {
		ai = d4
		f6 = -1
		d9 = km
		goto b5
	}
	kn = 0
	l = c
	n = i
	j = kk
	o = F
	p = g
	D = kl
	k = d4
	q = kn
	r = kn
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vp
	z = e
	A = ah
	B = h
	C = d
	goto a
ft:
	kp = 0
	vr = m.Env.PyList_Sort(m, Y)
	a = m.M
	vs = m.G12
	if !(kp <= vr) {
		kq = 0
		l = c
		n = i
		j = kp
		o = F
		p = g
		D = ko
		k = Y
		q = kq
		r = kq
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = vs
		z = e
		A = ah
		B = h
		C = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Y
	cP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP + 1
	if cP == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 1 <= vt {
		goto fu
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d8 = 0
	kY = ks
	kZ = vu
	k0 = kr
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k1 {
		cU = d8
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k2
	if k2 != 0 {
		cU = d8
		goto i
	}
	lm = Y
	ln = d8
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k8
	gF = kx
	gG = 1117
	gH = k7
	gI = bx
	goto aI
cb:
	k7 = 0
	k8 = k4
	k9 = k5
	la = k6
	goto ca
cc:
	k4 = k3
	k5 = aI
	k6 = 0
	goto cb
fu:
	fV = 0
	kt = fV
	fW = kr
	ku = fV
	fX = fV
	kv = ks
fw:
	vv = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(vv+fX)))
	kw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kw {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = kw + 1
fx:
	Fn8603(m, kt)
	a = m.M
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kx
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[60])))
	aI = Fn8622(m, vx)
	a = m.M
	if aI != 0 {
		goto fy
	}
	k4 = fW
	k5 = 0
	k6 = kv
	goto cb
fz:
	d8 = bx
	kY = cS
	kZ = cS
	k0 = cS
	goto fv
fy:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[65])))
	a1 = Fn8622(m, vz)
	a = m.M
	if a1 == 0 {
		k3 = fW
		goto cc
	}
	vA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	vB = m.G22
	if vA == vB {
		goto fA
	}
	f0 = 0
	cQ = a1
	kC = -2147483648
	kD = at
fB:
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f0
	b9 = Fn8623(m, cQ, kD, kC, kE)
	a = m.M
	Fn8603(m, f0)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < kF {
		goto cd
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kG
	if kG != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cd:
	if b9 != 0 {
		goto fC
	}
	k3 = 0
	goto cc
fA:
	fY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ky {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ky + 1
fD:
	kz = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kz {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = kz + 1
fE:
	kA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kA {
		goto ce
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kB
	if kB != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ce:
	f0 = fZ
	cQ = fY
	kC = 1
	kD = b + 112
	goto fB
fC:
	vC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	vD = m.G22
	if vC == vD {
		goto fF
	}
	d6 = -2147483647
	d7 = at
	a2 = aI
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	vE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vE
	vF = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[358])))
	if by == 0 {
		kT = b9
		kU = a2
		goto fG
	}
	kL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kL {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = kL + 1
fH:
	ca = m.Env.PyObject_Vectorcall(m, a2, d7, d6, by)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8603(m, vG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kM {
		goto cf
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kN
	if kN != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cf:
	kO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kO {
		goto cg
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kP
	if kP != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cg:
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kQ {
		goto ch
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kR
	if kR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ch:
	if ca != 0 {
		goto fI
	}
	kS = 0
	kT = kS
	kU = kS
fG:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kT
	gF = f4
	gG = 1117
	gH = f4
	gI = bx
	goto aI
fF:
	f1 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f1
	cR = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < kH {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = kH + 1
fJ:
	kI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kI {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = kI + 1
fK:
	f2 = 2
	f3 = b + 112
	kJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kJ {
		d6 = f2
		d7 = f3
		a2 = cR
		goto aK
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kK
	if kK != 0 {
		d6 = f2
		d7 = f3
		a2 = cR
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	d6 = f2
	d7 = f3
	a2 = cR
	goto aK
fI:
	vH = Fn8828(m, d, ca)
	a = m.M
	if vH == -1 {
		f5 = 0
		k7 = ca
		k8 = f5
		k9 = f5
		la = f5
		goto ca
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kV {
		goto ci
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kW
	if kW != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ci:
	cS = 0
	kX = ku + 1
	vI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if kX < vI {
		kt = bx
		fW = cS
		ku = kX
		fX = fX + 4
		kv = cS
		goto fw
	}
	goto fz
q:
	lg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lg {
		cU = cb
		goto i
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lh
	if lh == 0 {
		lm = ai
		ln = cb
		goto b9
	}
	cU = cb
	goto i
fq:
	ga = m.T0[d9].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ga
	if ga != 0 {
		li = bz
		cT = ga
		goto fs
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == 0 {
		goto q
	}
	vM = m.G27
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	vO = Fn8661(m, lf, vN)
	a = m.M
	if vO != 0 {
		goto fL
	}
	gF = 0
	gG = 1113
	gH = ai
	gI = cb
	goto aI
b6:
	*(*int32)(unsafe.Add(a, uint32(f9))) = le + 1
	ea = f9
	goto b7
fr:
	if lb <= bz {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ai+16+bz<<2)))
	ld = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ld {
		ea = f8
		goto b7
	}
	f9 = f8
	le = ld
	goto b6
fL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
eK:
	vT = m.Env.PyObject_GetAttr(m, l0, lo)
	a = m.M
	aj = vT
	goto eL
bN:
	m8 = 0
	l = c
	n = i
	j = gc
	o = F
	p = g
	D = aJ
	k = m8
	q = m8
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
cj:
	if 1073741823 < gd {
		cV = ec
		O = ed
		ef = ee
		goto aG
	}
	lv = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lv
	if lv != 0 {
		cV = ec
		O = ed
		ef = ee
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	cV = ec
	O = ed
	ef = ee
	goto aG
eN:
	eb = m.Env.PyObject_GetIter(m, aj)
	a = m.M
	if eb == 0 {
		goto bN
	}
	vW = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(vW)+112))
	if lu != 0 {
		goto fM
	}
	l = c
	n = i
	j = gc
	o = F
	p = g
	D = aJ
	k = eb
	q = 0
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
eO:
	ls = lr + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ls
	lt = 0
	ec = lt
	gd = ls
	ed = aj
	ee = lt
	goto cj
fM:
	vX = *(*int32)(unsafe.Add(a, uint32(aj)))
	ec = lu
	gd = vX
	ed = eb
	ee = -1
	goto cj
c:
	l = c
	n = i
	j = ax
	o = eh
	p = Z
	D = ay
	k = az
	q = eg
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
ck:
	ax = 0
	ay = aJ
	az = O
	goto c
fN:
	l = c
	n = i
	j = m6
	o = ad
	p = Z
	D = m7
	k = O
	q = av
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
cl:
	goto fN
p:
	lI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lI {
		goto cm
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lJ
	if lJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cm:
	v4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v4 == 0 {
		goto fO
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gi
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[61])))
	aK = Fn8622(m, v6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	lK = 1128
	if aK == gi {
		l4 = gi
		goto cn
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	v8 = m.G22
	if v7 == v8 {
		goto fP
	}
	ej = -2147483646
	bD = aK
	cX = 0
	ek = at
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cX
	lP = 0
	gl = Fn8623(m, bD, ek, ej, lP)
	a = m.M
	Fn8603(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lQ {
		goto co
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lR
	if lR != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
co:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = el
	if gl == el {
		l4 = el
		goto cn
	}
	gm = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gm
	if gm == 0 {
		ax = el
		ay = lK
		az = gl
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lS {
		em = gm
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lS + 1
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	em = v9
fQ:
	*(*int32)(unsafe.Add(a, uint32(em)+16)) = Z
	lT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lT {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = lT + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(em)+20)) = ac
	gp = gl
	en = em
cp:
	*(*int32)(unsafe.Add(a, uint32(en)+24)) = gp
	l3 = 0
	Fn8603(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l3
	dy = c
	dz = i
	dA = eh
	dB = Z
	dC = eg
	dD = bA
	dE = bB
	dF = G
	dG = H
	dH = I
	dI = J
	dJ = K
	dK = P
	dL = e
	dM = ac
	dN = h
	dO = d
	dP = en
	goto a3
eS:
	gh = m.T0[cV].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	if gh != 0 {
		V = gh
		eo = bC
		goto eU
	}
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto p
	}
	v1 = m.G27
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = Fn8661(m, lH, v2)
	a = m.M
	if v3 == 0 {
		goto ck
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bO:
	*(*int32)(unsafe.Add(a, uint32(gg))) = lG + 1
	ei = gg
	goto bP
eT:
	if lD <= bC {
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(O+16+bC<<2)))
	lF = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lF {
		ei = gf
		goto bP
	}
	gg = gf
	lG = lF
	goto bO
cn:
	ax = l4
	ay = lK
	az = 0
	goto c
fO:
	gn = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gn
	if gn != 0 {
		goto fS
	}
	lU = 0
	ax = lU
	ay = 1130
	az = lU
	goto c
fP:
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lL {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = lL + 1
fT:
	lM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lM {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = lM + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	gj = 3
	gk = b + 112
	lN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lN {
		ej = gj
		bD = cd
		cX = cW
		ek = gk
		goto aL
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lO
	if lO != 0 {
		ej = gj
		bD = cd
		cX = cW
		ek = gk
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ej = gj
	bD = cd
	cX = cW
	ek = gk
	goto aL
fS:
	lV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lV {
		cY = gn
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lV + 1
	wa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cY = wa
fV:
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = Z
	lW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lW {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = lW + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(cY)+20)) = ac
	lX = m.G5
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < lY {
		gp = lX
		en = cY
		goto cp
	}
	lZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(lZ))) = lY + 1
	gp = lZ
	en = cY
	goto cp
eW:
	ak = m.Env.PyObject_GetIter(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	if ak == 0 {
		goto ck
	}
	mi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mi {
		goto cq
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mj
	if mj != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cq:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gv
	wm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(wm)+112))
	ep = m.T0[gw].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ep
	if ep == gv {
		ml = gv
		goto fX
	}
	mk = m.T0[gw].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mk
	if mk != 0 {
		goto fY
	}
	ml = 1
fX:
	mm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mm {
		goto cr
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mn
	if mn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cr:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gx
	wn = Fn8791(m)
	a = m.M
	if wn != 0 {
		ax = gx
		ay = aJ
		az = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ml
	mo = m.G1
	if ep != 0 {
		goto fZ
	}
	mp = 21106
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mo + mp
	wo = m.G26
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_Format(m, wp, mo+41674, b+96)
	a = m.M
	ax = gx
	ay = aJ
	az = O
	goto c
f1:
	gt = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gt
	me = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < me {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = me + 1
f2:
	gu = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gu
	mf = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < mf {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = mf + 1
	goto bR
bQ:
	if cZ < 3 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	we = m.G1
	wf = m.G26
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_Format(m, wg, we+104471, b+64)
	a = m.M
	ax = 0
	ay = aJ
	az = O
	goto c
eV:
	mb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if mb == 2 {
		goto f1
	}
	cZ = mb
	goto bQ
f3:
	gs = 0
	if cZ < gs {
		ax = gs
		ay = aJ
		az = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	mc = m.G1
	if cZ == 1 {
		goto f4
	}
	md = 21106
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mc + md
	wi = m.G26
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_Format(m, wj, mc+41674, b+80)
	a = m.M
	ax = gs
	ay = aJ
	az = O
	goto c
f4:
	md = 104795
	goto f5
fY:
	mq = 0
	wr = m.T0[gw].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	ws = Fn8792(m, wr, 2)
	a = m.M
	if ws < mq {
		ax = mq
		ay = aJ
		az = O
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mr {
		goto cs
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ms
	if ms != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	av = ep
	goto eZ
fZ:
	mp = 104795
	goto f0
e0:
	mu = 0
	mv = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if mu <= mv {
		mw = mv
		goto e1
	}
	m6 = mu
	m7 = 1120
	goto cl
e4:
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	my = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < my {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = my + 1
f6:
	mz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mz {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mz + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	gy = 3
	gz = b + 112
	mA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mA {
		bF = cf
		c0 = ce
		eq = gz
		er = gy
		goto aH
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mB
	if mB != 0 {
		bF = cf
		c0 = ce
		eq = gz
		er = gy
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bF = cf
	c0 = ce
	eq = gz
	er = gy
	goto aH
e5:
	W = 0
	Fn8603(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = W
	Fn8603(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	Fn8603(m, W)
	a = m.M
	Fn8603(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	Fn8603(m, W)
	a = m.M
	Fn8603(m, W)
	a = m.M
	Fn8603(m, W)
	a = m.M
	wD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8603(m, wD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	Fn8603(m, W)
	a = m.M
	Fn8603(m, W)
	a = m.M
	Fn8603(m, W)
	a = m.M
	wE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8603(m, wE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	wF = m.G26
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = Fn8821(m, bE, wG)
	a = m.M
	if wH != 0 {
		goto aM
	}
	wI = m.G13
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	wK = Fn8821(m, bE, wJ)
	a = m.M
	if wK != 0 {
		goto aM
	}
	wL = m.G52
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = Fn8821(m, bE, wM)
	a = m.M
	if wN != 0 {
		goto aM
	}
	m1 = 1123
f8:
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8823(m, bE, w6, w7, w8)
	a = m.M
	m6 = 0
	m7 = m1
	goto cl
f9:
	m2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < m2 {
		goto ct
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = m3
	if m3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < m4 {
		goto cu
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m5
	if m5 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cu:
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, w9)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gE
	Fn8603(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gE
	xa = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8603(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gE
	xb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	xd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8823(m, bE, xb, xc, xd)
	a = m.M
	lA = ad
	lB = av
	lC = eo
	goto eQ
aM:
	mI = m.G1
	Fn8637(m, mI+40672, 1123, mI+2181)
	a = m.M
	Fn8809(m, bE, b+188, b+156, b+160)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mJ {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = mJ + 1
ga:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mK
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[60])))
	aL = Fn8622(m, wP)
	a = m.M
	if aL == mK {
		goto aN
	}
	wQ = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[101])))
	cg = Fn8622(m, wR)
	a = m.M
	if cg != 0 {
		goto gb
	}
	mW = aL
gc:
	mX = mW
	mY = 0
gd:
	ev = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn8603(m, mY)
	a = m.M
	Fn8603(m, mX)
	a = m.M
	wY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8603(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn8603(m, aM)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8603(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aM
	Fn8822(m, ev, b+144, b+148, b+152)
	a = m.M
	Fn8809(m, ev, b+132, b+136, b+140)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mZ {
		goto cv
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m0
	if m0 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cv:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8823(m, ev, w0, w1, w2)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8662(m, ev, w3, w4, w5)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	m1 = 1125
	goto f8
aN:
	mW = 0
	goto gc
gb:
	wS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	wT = m.G22
	if wS == wT {
		goto ge
	}
	et = at
	a3 = aL
	eu = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	wU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = wU
	wV = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[358])))
	if bG == 0 {
		mX = a3
		mY = cg
		goto gd
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mP {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = mP + 1
gf:
	ch = m.Env.PyObject_Vectorcall(m, a3, et, eu, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	wW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8603(m, wW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mQ {
		goto cw
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mR
	if mR != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cw:
	mS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mS {
		goto cx
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = mT
	if mT != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cx:
	mU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mU {
		goto cy
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mV
	if mV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cy:
	if ch == 0 {
		goto aN
	}
	wX = Fn8828(m, d, ch)
	a = m.M
	if wX != -1 {
		goto f9
	}
	goto aN
ge:
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gB
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < mL {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = mL + 1
gg:
	mM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mM {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mM + 1
gh:
	gC = 2
	gD = b + 112
	mN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mN {
		et = gD
		a3 = c1
		eu = gC
		goto aO
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mO
	if mO != 0 {
		et = gD
		a3 = c1
		eu = gC
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	et = gD
	a3 = c1
	eu = gC
	goto aO
ey:
	xe = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[366])))
	xf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if nd == 0 {
		goto gi
	}
	xg = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, e, nc)
	a = m.M
	aN = xg
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	if aN == 0 {
		goto aE
	}
	xi = m.G12
	if aN == xi {
		goto cz
	}
	xj = m.G11
	if aN == xj {
		goto cz
	}
	xk = m.G5
	if aN != xk {
		goto gk
	}
cz:
	xl = m.G12
	ng = base.B2i32(aN != xl)
	ew = aN
gl:
	nh = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nh {
		goto cA
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ni
	if ni != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
cA:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nj
	if ng == nj {
		goto gm
	}
	ey = gJ
	N = aH
	goto aB
gi:
	xh = m.Env.PyObject_GetAttr(m, e, nc)
	a = m.M
	aN = xh
	goto gj
gk:
	ne = 0
	nf = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if nf < ne {
		hk = ne
		goto aF
	}
	xm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ng = base.B2i32(nf == 0)
	ew = xm
	goto gl
gm:
	xn = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[367])))
	xo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(xo)+72))
	if nl == 0 {
		goto gn
	}
	xp = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, f, nk)
	a = m.M
	aO = xp
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	if aO == 0 {
		goto aE
	}
	xr = m.G12
	if aO == xr {
		goto cB
	}
	xs = m.G11
	if aO == xs {
		goto cB
	}
	xt = m.G5
	if aO != xt {
		goto gq
	}
cB:
	xu = m.G12
	no = base.B2i32(aO != xu)
	ex = aO
gr:
	np = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < np {
		goto cC
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = nq
	if nq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cC:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nr
	if no == nr {
		goto gs
	}
	ey = gJ
	N = aH
	goto aB
gn:
	xq = m.Env.PyObject_GetAttr(m, f, nk)
	a = m.M
	aO = xq
	goto gp
gq:
	nm = 0
	nn = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if nn < nm {
		hk = nm
		goto aF
	}
	xv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	no = base.B2i32(nn == 0)
	ex = xv
	goto gr
gs:
	ns = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ns {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ns + 1
gt:
	xw = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[368])))
	xx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(xx)+72))
	if nu == 0 {
		goto gu
	}
	xy = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, f, nt)
	a = m.M
	bH = xy
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	if bH == 0 {
		goto bJ
	}
	nv = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	gK = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[347])))
	xB = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, xA, gK, xB)
	a = m.M
	if c3 == 0 {
		goto gw
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nw {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = nw + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = c3
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	xH = m.Env.PyObject_VectorcallMethod(m, xG, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xH
	ny = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ny {
		goto cD
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nz
	if nz != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cD:
	nA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nA {
		goto cE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nB
	if nB != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	nC = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nC {
		goto cF
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nD
	if nD != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cF:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if nF != 0 {
		goto gz
	}
	qc = nE
	qd = 1079
	goto bI
gu:
	xz = m.Env.PyObject_GetAttr(m, f, nt)
	a = m.M
	bH = xz
	goto gv
gw:
	nx = m.Env.PyErr_Occurred(m)
	a = m.M
	if nx == 0 {
		goto cG
	}
	xC = m.G17
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_GivenExceptionMatches(m, nx, xD)
	a = m.M
	if xE != 0 {
		goto gA
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gL
	hl = c
	hm = 1079
	hn = gL
	ho = gL
	goto aD
cG:
	gM = Fn8640(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gM
	if gM == 0 {
		goto bJ
	}
	c4 = gM
	goto gy
gA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cG
gz:
	nG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nG {
		goto cH
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nH
	if nH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cH:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nI
	ey = nI
	N = nF
	goto aB
d:
	goto eI
ez:
	nL = m.Env.PyErr_Occurred(m)
	a = m.M
	if nL == 0 {
		goto cI
	}
	xK = m.G17
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, nL, xL)
	a = m.M
	if xM != 0 {
		goto gB
	}
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gO
	aT = gO
	aU = 1082
	aV = gO
	aW = N
	goto d
cI:
	gP = Fn8640(m, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gP
	if gP != 0 {
		c6 = gP
		goto eB
	}
	dk = 1082
	dl = N
	goto n
gB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cI
cJ:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qa = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < qa {
		goto cK
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = qb
	if qb != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	zv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = N
	bu = zv
	J = f
	K = au
	goto ax
aP:
	aT = hi
	aU = 1084
	aV = 0
	aW = N
	goto d
cL:
	pC = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[1])))
	g9 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[66])))
	ze = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	dh = m.Env.X_PyDict_GetItem_KnownHash(m, zd, g9, ze)
	a = m.M
	if dh == 0 {
		goto gC
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < pD {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = pD + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	a5 = dh
gE:
	zi = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zj = m.G22
	if zi == zj {
		goto gF
	}
	pK = -2147483648
	cl = 0
	pL = at
	di = a5
gG:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	bM = Fn8623(m, di, pL, pK, hc)
	a = m.M
	if cl == hc {
		goto aQ
	}
	pM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pM {
		goto aQ
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pN
	if pN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aQ:
	pO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < pO {
		goto cM
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = pP
	if pP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cM:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hd
	if bM != 0 {
		goto gH
	}
	aT = 0
	aU = 1084
	aV = hd
	aW = N
	goto d
cN:
	g8 = 0
	eU = pz
	eV = pA
	eW = pB
	eX = g8
	eY = g8
	eZ = g8
	e0 = G
	e1 = H
	e2 = bI
	goto aC
cO:
	pz = px
	pA = py
	pB = 0
	goto cN
aR:
	px = g7
	py = 1089
	goto cO
r:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	oy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oy {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oy + 1
gI:
	yC = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[360])))
	yD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if oA == 0 {
		goto gJ
	}
	yE = m.T0[oA].(func(*base.Module, int32, int32) int32)(m, f, oz)
	a = m.M
	bJ = yE
gK:
	if bJ != 0 {
		goto gL
	}
	dk = 1097
	dl = aA
	goto n
eC:
	on = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < on {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = on + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	oo = m.Env.PyObject_VectorcallMethod(m, yp, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < op {
		c8 = oo
		goto gN
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oq
	if oq != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
gO:
	yq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c8 = yq
gN:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eD
	if c8 != 0 {
		goto gP
	}
	aT = eD
	aU = 1093
	aV = 0
	aW = N
	goto d
eD:
	xQ = m.Env.PyObject_GetAttr(m, f, nO)
	a = m.M
	aP = xQ
	goto eE
eF:
	xR = m.G12
	if aP == xR {
		goto cP
	}
	xS = m.G11
	if aP == xS {
		goto cP
	}
	xT = m.G5
	if aP != xT {
		goto gQ
	}
cP:
	xU = m.G12
	nS = base.B2i32(aP != xU)
	ez = aP
gR:
	nT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < nT {
		goto cQ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = nU
	if nU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if nS != 0 {
		goto gS
	}
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nV
	nW = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	gQ = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[60])))
	xX = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, xW, gQ, xX)
	a = m.M
	if c7 == nV {
		goto gT
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nX {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = nX + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c7
	bL = c7
	goto cL
gQ:
	nQ = 0
	nR = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if !(nQ <= nR) {
		aT = nQ
		aU = 1083
		aV = 0
		aW = N
		goto d
	}
	xV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nS = base.B2i32(nR == 0)
	ez = xV
	goto gR
gS:
	n0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n0 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n0 + 1
gV:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n1
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n2 = m.Env.PyObject_VectorcallMethod(m, x2, b+112, int32(-2147483647), n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n3 {
		bI = n2
		goto gW
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n4
	if n4 != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
gX:
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bI = x3
gW:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eA
	if bI != 0 {
		goto gY
	}
	aT = eA
	aU = 1087
	aV = 0
	aW = N
	goto d
gT:
	nY = m.Env.PyErr_Occurred(m)
	a = m.M
	if nY == 0 {
		goto cR
	}
	xY = m.G17
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_GivenExceptionMatches(m, nY, xZ)
	a = m.M
	if x0 != 0 {
		goto gZ
	}
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nZ
	hi = nZ
	goto aP
cR:
	gR = Fn8640(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gR
	if gR != 0 {
		bL = gR
		goto cL
	}
	goto bK
gZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
gY:
	n5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n5 {
		goto cS
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n6
	if n6 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cS:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n7
	x4 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[371])))
	x5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(x5)+72))
	if n9 == n7 {
		goto g0
	}
	x6 = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, e, n8)
	a = m.M
	aQ = x6
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	if aQ == 0 {
		g7 = eA
		goto aR
	}
	x8 = m.G12
	if aQ == x8 {
		goto cT
	}
	x9 = m.G11
	if aQ == x9 {
		goto cT
	}
	ya = m.G5
	if aQ != ya {
		goto g2
	}
cT:
	yb = m.G12
	oc = base.B2i32(aQ != yb)
	eB = aQ
g3:
	od = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < od {
		goto cU
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = oe
	if oe != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if oc != 0 {
		goto g4
	}
	aA = bI
	goto r
g0:
	x7 = m.Env.PyObject_GetAttr(m, e, n8)
	a = m.M
	aQ = x7
	goto g1
g2:
	oa = 0
	ob = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if !(oa <= ob) {
		pz = 0
		pA = 1089
		pB = oa
		goto cN
	}
	yc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oc = base.B2i32(ob == 0)
	eB = yc
	goto g3
g4:
	yd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[372])))
	ye = *(*int32)(unsafe.Add(a, uint32(f)+4))
	og = *(*int32)(unsafe.Add(a, uint32(ye)+72))
	if og == 0 {
		goto g5
	}
	yf = m.T0[og].(func(*base.Module, int32, int32) int32)(m, f, of)
	a = m.M
	aR = yf
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	if aR == 0 {
		g7 = eA
		goto aR
	}
	yh = m.G12
	if aR == yh {
		goto cV
	}
	yi = m.G11
	if aR == yi {
		goto cV
	}
	yj = m.G5
	if aR != yj {
		goto g7
	}
cV:
	yk = m.G12
	oj = base.B2i32(aR != yk)
	eC = aR
g8:
	ok = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ok {
		goto cW
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ol
	if ol != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if oj != 0 {
		goto g9
	}
	aA = bI
	goto r
g5:
	yg = m.Env.PyObject_GetAttr(m, f, of)
	a = m.M
	aR = yg
	goto g6
g7:
	oh = 0
	oi = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if oi < oh {
		g7 = oh
		goto aR
	}
	yl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oj = base.B2i32(oi == 0)
	eC = yl
	goto g8
g9:
	om = 0
	ym = m.Env.PyObject_SetItem(m, g, au, bI)
	a = m.M
	if !(ym < om) {
		yn = *(*int32)(unsafe.Add(a, uint32(b)+188))
		I = bI
		bu = yn
		J = f
		K = au
		goto ax
	}
	px = om
	py = 1090
	goto cO
gP:
	or = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < or {
		goto cX
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = os
	if os != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if aF == aG {
		aA = N
		goto r
	}
	yr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(yr)+72))
	if ey != 0 {
		goto ha
	}
	ys = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[368])))
	if eE == 0 {
		goto hb
	}
	yt = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, f, ot)
	a = m.M
	eF = yt
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eF
	yv = m.G12
	if eF != 0 {
		gS = eF
		goto cY
	}
	eG = 0
	l = c
	n = i
	j = eD
	o = F
	p = g
	D = 1095
	k = eG
	q = eG
	r = eG
	s = eG
	t = G
	u = H
	v = N
	w = f
	x = au
	y = yv
	z = e
	A = E
	B = h
	C = d
	goto a
cY:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ov
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gS
	yA = m.Env.PySet_Add(m, h, gS)
	a = m.M
	yB = m.G12
	if yA != -1 {
		goto hd
	}
	eJ = 0
	l = c
	n = i
	j = ov
	o = F
	p = g
	D = 1095
	k = eJ
	q = eJ
	r = eJ
	s = eJ
	t = G
	u = H
	v = N
	w = f
	x = au
	y = yB
	z = e
	A = E
	B = h
	C = d
	goto a
ha:
	yw = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[360])))
	if eE == 0 {
		goto he
	}
	yx = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, f, ou)
	a = m.M
	eH = yx
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eH
	yz = m.G12
	if eH != 0 {
		gS = eH
		goto cY
	}
	eI = 0
	l = c
	n = i
	j = eD
	o = F
	p = g
	D = 1095
	k = eI
	q = eI
	r = eI
	s = eI
	t = G
	u = H
	v = N
	w = f
	x = au
	y = yz
	z = e
	A = E
	B = h
	C = d
	goto a
hb:
	yu = m.Env.PyObject_GetAttr(m, f, ot)
	a = m.M
	eF = yu
	goto hc
he:
	yy = m.Env.PyObject_GetAttr(m, f, ou)
	a = m.M
	eH = yy
	goto hf
hd:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ow = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < ow {
		goto cZ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = ox
	if ox != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	aA = N
	goto r
gJ:
	yF = m.Env.PyObject_GetAttr(m, f, oz)
	a = m.M
	bJ = yF
	goto gK
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	yG = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	if a4 == 0 {
		oJ = bJ
		goto hg
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = oB + 1
hh:
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[294])))
	yJ = m.Env.PyObject_VectorcallMethod(m, yI, b+112, int32(-2147483645), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = yJ
	oC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oC {
		goto c0
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oD
	if oD != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oE {
		goto c1
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oF
	if oF != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c1:
	oG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oG {
		goto c2
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oH
	if oH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c2:
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oI
	aS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aS != 0 {
		goto hi
	}
	oJ = oI
hg:
	hp = 0
	hq = 1097
	hr = oJ
	hs = ar
	ht = aA
	goto bF
hi:
	oK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	yK = m.G32
	if oK == yK {
		goto hj
	}
	yL = m.G37
	if oK != yL {
		goto hk
	}
	oL = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if oL != 2 {
		da = oL
		goto c3
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oN {
		oO = oM
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = oN + 1
	yM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	oO = yM
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	gU = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	oP = *(*int32)(unsafe.Add(a, uint32(gU)))
	if oP <= 1073741823 {
		oV = oP
		gX = gU
		oW = c9
		goto c4
	}
	dc = gU
	dd = c9
c5:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oX = *(*int32)(unsafe.Add(a, uint32(gY)))
	if oX <= 1073741823 {
		goto hm
	}
	df = b + 184
	ae = dc
	bK = dd
s:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(df))) = pf
	if H == pf {
		goto aS
	}
	pg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pg {
		goto aS
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ph
	if ph != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pi
	if G == pi {
		goto aT
	}
	pj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pj {
		goto aT
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = pk
	if pk != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	pl = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	g2 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[60])))
	y2 = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, y1, g2, y2)
	a = m.M
	if dg == 0 {
		goto hn
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pm {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pm + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	pp = dg
hp:
	g4 = 0
	pq = m.Env.PyObject_IsInstance(m, ae, pp)
	a = m.M
	if pq == -1 {
		g6 = g4
		goto aU
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pr = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pr {
		goto c6
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = ps
	if ps != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
c6:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = pt
	if pq == pt {
		goto hq
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pu <= eL {
		goto c7
	}
	if eL <= pu>>1 {
		goto c7
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pv {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = pv + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eL + 1
	y6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(y6+eL<<2))) = ae
aV:
	zc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	G = ae
	H = bK
	I = aA
	bu = zc
	J = f
	K = au
	goto ax
f:
	aT = ck
	aU = 1097
	aV = 0
	aW = aA
	goto d
c8:
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
	df = pb
	ae = pd
	bK = pe
	goto s
hm:
	o9 = oX + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = o9
	pa = b + 184
	if o9 != 0 {
		df = pa
		ae = dc
		bK = dd
		goto s
	}
	pb = pa
	pc = gY
	pd = dc
	pe = dd
	goto c8
hk:
	al = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = al
	if al != 0 {
		goto hs
	}
	ck = 0
	goto f
c4:
	*(*int32)(unsafe.Add(a, uint32(gX))) = oV + 1
	dc = gX
	dd = oW
	goto c5
ht:
	db = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	oT = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oT {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = oT + 1
hu:
	gW = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	oU = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741824 <= oU {
		dc = gW
		dd = db
		goto c5
	}
	oV = oU
	gX = gW
	oW = db
	goto c4
c3:
	if da < 3 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	yN = m.G1
	yO = m.G26
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	yQ = m.Env.PyErr_Format(m, yP, yN+104471, b+16)
	a = m.M
	ck = 0
	goto f
hj:
	oQ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if oQ == 2 {
		goto ht
	}
	da = oQ
	goto c3
hv:
	gV = 0
	if da < gV {
		ck = gV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	oR = m.G1
	if da == 1 {
		goto hw
	}
	oS = 21106
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oR + oS
	yR = m.G26
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_Format(m, yS, oR+41674, b+32)
	a = m.M
	ck = gV
	goto f
hw:
	oS = 104795
	goto hx
hs:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oY = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < oY {
		goto c9
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = oZ
	if oZ != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
c9:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	yU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(yU)+112))
	cj = m.T0[g1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	if cj == g0 {
		o0 = g0
		goto hy
	}
	de = m.T0[g1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	if de != 0 {
		goto hz
	}
	o0 = 1
hy:
	o1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < o1 {
		goto da
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o2
	if o2 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
da:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eK
	yV = Fn8791(m)
	a = m.M
	if yV != eK {
		ck = eK
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o0
	o7 = m.G1
	if cj != 0 {
		goto hA
	}
	o8 = 21106
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o7 + o8
	yY = m.G26
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, o7+41674, b+48)
	a = m.M
	ck = eK
	goto f
hz:
	o3 = 0
	yW = m.T0[g1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	yX = Fn8792(m, yW, 2)
	a = m.M
	if !(o3 <= yX) {
		aT = o3
		aU = 1097
		aV = de
		aW = aA
		goto d
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(o4 <= 1073741823) {
		df = b + 180
		ae = de
		bK = cj
		goto s
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o5
	o6 = b + 180
	if o5 == 0 {
		pb = o6
		pc = al
		pd = de
		pe = cj
		goto c8
	}
	df = o6
	ae = de
	bK = cj
	goto s
hA:
	o8 = 104795
	goto hB
t:
	eO = 0
	eU = eM
	eV = eN
	eW = eO
	eX = eO
	eY = eO
	eZ = eO
	e0 = ae
	e1 = bK
	e2 = aA
	goto aC
hq:
	y8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(y8)+87)))
	if y9&2 == 0 {
		goto hC
	}
	za = m.Env.PyList_Extend(m, d, ae)
	a = m.M
	if za != -1 {
		goto aV
	}
	eM = g4
	eN = 1101
	goto t
c7:
	y7 = m.Env.PyList_Append(m, d, ae)
	a = m.M
	if y7 != -1 {
		goto aV
	}
	eM = g4
	eN = 1099
	goto t
aU:
	eM = g6
	eN = 1098
	goto t
hn:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto db
	}
	y3 = m.G17
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	y5 = m.Env.PyErr_GivenExceptionMatches(m, pn, y4)
	a = m.M
	if y5 != 0 {
		goto hD
	}
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = po
	g6 = po
	goto aU
db:
	g3 = Fn8640(m, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g3
	if g3 != 0 {
		pp = g3
		goto hp
	}
	g6 = 0
	goto aU
hD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto db
hC:
	pw = 0
	zb = m.Env.PyObject_SetItem(m, g, au, bK)
	a = m.M
	if pw <= zb {
		goto aV
	}
	eM = pw
	eN = 1103
	goto t
gC:
	pE = m.Env.PyErr_Occurred(m)
	a = m.M
	if pE == 0 {
		goto dc
	}
	zf = m.G17
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_GivenExceptionMatches(m, pE, zg)
	a = m.M
	if zh != 0 {
		goto hE
	}
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pF
	hi = pF
	goto aP
dc:
	ha = Fn8640(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ha
	if ha == 0 {
		goto bK
	}
	a5 = ha
	goto gE
hE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dc
gF:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	pG = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < pG {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = pG + 1
hF:
	pH = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < pH {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = pH + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	pI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pI {
		goto dd
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pJ
	if pJ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dd:
	pK = 1
	cl = hb
	pL = b + 112
	di = eP
	goto gG
gH:
	zk = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[360])))
	zl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(zl)+72))
	if pR == 0 {
		goto hH
	}
	zm = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, f, pQ)
	a = m.M
	bN = zm
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bN
	if bN == 0 {
		hh = bM
		goto de
	}
	zo = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	zp = m.G22
	if zo == zp {
		goto hJ
	}
	zq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a6 = zq
	eQ = at
	eR = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	zr = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[358])))
	if bO == 0 {
		hh = bM
		goto de
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pW {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = pW + 1
hK:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	zs = m.Env.PyObject_Vectorcall(m, eS, eQ, eR, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = zs
	if a6 == 0 {
		goto aX
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pX {
		goto aX
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pY
	if pY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pZ {
		goto df
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p0
	if p0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
df:
	p1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p1 {
		goto dg
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = p2
	if p2 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p3 {
		goto dh
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = p4
	if p4 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dh:
	p5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < p5 {
		goto di
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = p6
	if p6 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
di:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p7
	dj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dj != 0 {
		goto hL
	}
	hh = p7
de:
	aT = hh
	aU = 1084
	aV = hd
	aW = N
	goto d
hH:
	zn = m.Env.PyObject_GetAttr(m, f, pQ)
	a = m.M
	bN = zn
	goto hI
hL:
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p8 <= eT {
		goto dj
	}
	if eT <= p8>>1 {
		goto dj
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < p9 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = p9 + 1
hM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eT + 1
	zt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(zt+eT<<2))) = dj
	goto cJ
hJ:
	cm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	he = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < pS {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = pS + 1
hN:
	pT = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < pT {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = pT + 1
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = he
	hf = 2
	hg = b + 112
	pU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pU {
		a6 = cm
		eQ = hg
		eR = hf
		goto aW
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pV
	if pV != 0 {
		a6 = cm
		eQ = hg
		eR = hf
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	a6 = cm
	eQ = hg
	eR = hf
	goto aW
dj:
	zu = m.Env.PyList_Append(m, d, dj)
	a = m.M
	if zu != -1 {
		goto cJ
	}
	hi = 0
	goto aP
dZ:
	qn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qn {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qn + 1
hP:
	hw = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < qo {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = qo + 1
hQ:
	zy = m.Env.PyException_GetTraceback(m, bQ)
	a = m.M
	am = hw
	an = bQ
	ao = zy
	goto d0
d6:
	zF = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+84))
	if -1 < zG {
		goto u
	}
	if -1 < qL {
		goto u
	}
	zH = *(*int32)(unsafe.Add(a, uint32(bS)+84))
	if zH&1073741824 == 0 {
		goto u
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if zI&64 == 0 {
		goto u
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bS)+172))
	if hB == 0 {
		goto hR
	}
	qM = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	if qM < 1 {
		goto bi
	}
	hC = hB + 16
	qN = qM
hS:
	zJ = *(*int32)(unsafe.Add(a, uint32(hC)))
	if zJ == a7 {
		goto b
	}
	qO = qN + -1
	if qO == 0 {
		goto bi
	}
	hC = hC + 4
	qN = qO
	goto hS
u:
	zL = m.Env.PyErr_GivenExceptionMatches(m, bS, a7)
	a = m.M
	hE = zL
	goto bh
hR:
	hD = bS
hT:
	if hD == 0 {
		goto hU
	}
	qP = *(*int32)(unsafe.Add(a, uint32(hD)+128))
	if qP != a7 {
		hD = qP
		goto hT
	}
	goto b
hU:
	zK = m.G19
	hE = base.B2i32(a7 == zK)
	goto bh
d7:
	zP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+84))
	if -1 < zQ {
		goto v
	}
	if -1 < qR {
		goto v
	}
	zR = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if zR&1073741824 == 0 {
		goto v
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if zS&64 == 0 {
		goto v
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bT)+172))
	if hF == 0 {
		goto hV
	}
	qS = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if qS < 1 {
		goto bk
	}
	hG = hF + 16
	qT = qS
hW:
	zT = *(*int32)(unsafe.Add(a, uint32(hG)))
	if zT == a8 {
		goto b
	}
	qU = qT + -1
	if qU == 0 {
		goto bk
	}
	hG = hG + 4
	qT = qU
	goto hW
v:
	zV = m.Env.PyErr_GivenExceptionMatches(m, bT, a8)
	a = m.M
	hI = zV
	goto bj
hV:
	hH = bT
hX:
	if hH == 0 {
		goto hY
	}
	qV = *(*int32)(unsafe.Add(a, uint32(hH)+128))
	if qV != a8 {
		hH = qV
		goto hX
	}
	goto b
hY:
	zU = m.G19
	hI = base.B2i32(a8 == zU)
	goto bj
d8:
	zZ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+84))
	if -1 < z0 {
		goto w
	}
	if -1 < qX {
		goto w
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if z1&1073741824 == 0 {
		goto w
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if z2&64 == 0 {
		goto w
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)+172))
	if hJ == 0 {
		goto hZ
	}
	qY = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	if qY < 1 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	hK = hJ + 16
	qZ = qY
h0:
	z3 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if z3 == a9 {
		goto b
	}
	q0 = qZ + -1
	if q0 == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	hK = hK + 4
	qZ = q0
	goto h0
w:
	z5 = m.Env.PyErr_GivenExceptionMatches(m, bU, a9)
	a = m.M
	hM = z5
	goto bl
hZ:
	hL = bU
h1:
	if hL == 0 {
		goto h2
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(hL)+128))
	if q1 != a9 {
		hL = q1
		goto h1
	}
	goto b
h2:
	z4 = m.G19
	hM = base.B2i32(a9 == z4)
	goto bl
dk:
	r6 = 0
	h3 = r6
	h4 = r3
	h5 = r4
	h6 = r5
	h7 = r6
	goto bt
ab:
	r2 = 0
	r3 = r2
	r4 = dq
	r5 = r2
	goto dk
ea:
	q7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q7 == 0 {
		goto h3
	}
	z8 = m.G17
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = m.Env.PyErr_GivenExceptionMatches(m, q7, z9)
	a = m.M
	if Aa == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h3:
	q8 = Fn8640(m, hN)
	a = m.M
	if q8 == 0 {
		goto ab
	}
	as = q8
	goto bn
dl:
	r1 = 0
	fd = r1
	fe = dq
	ff = r1
	goto ac
eb:
	rb = m.Env.PyErr_Occurred(m)
	a = m.M
	if rb == 0 {
		goto h4
	}
	Ad = m.G17
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = m.Env.PyErr_GivenExceptionMatches(m, rb, Ae)
	a = m.M
	if Af == 0 {
		goto dl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h4:
	rc = Fn8640(m, hO)
	a = m.M
	if rc == 0 {
		goto dl
	}
	aB = rc
	goto bo
dm:
	fd = aB
	fe = dq
	ff = 0
	goto ac
ec:
	rf = m.Env.PyErr_Occurred(m)
	a = m.M
	if rf == 0 {
		goto h5
	}
	Ai = m.G17
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = m.Env.PyErr_GivenExceptionMatches(m, rf, Aj)
	a = m.M
	if Ak == 0 {
		goto dm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h5:
	rg = Fn8640(m, hP)
	a = m.M
	if rg == 0 {
		goto dm
	}
	bW = rg
	goto bp
ed:
	hQ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < rh {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = rh + 1
h6:
	ri = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ri {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ri + 1
h7:
	rj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rj {
		goto dn
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rk
	if rk != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dn:
	cp = hQ
	bX = hR
	rl = b + 112
	rm = 2
	goto ee
eg:
	cq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cq == 0 {
		hU = 0
		h3 = as
		h4 = hU
		h5 = hU
		h6 = hU
		h7 = hS
		goto bt
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = hS
	Ap = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Aq = m.G22
	if Ap == Aq {
		goto h8
	}
	bZ = as
	e7 = -2147483646
	e8 = at
	ba = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	rA = 0
	hX = Fn8623(m, bZ, e8, e7, rA)
	a = m.M
	if ba == rA {
		goto aZ
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rB {
		goto aZ
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rC
	if rC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	rD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < rD {
		goto do
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = rE
	if rE != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
do:
	rF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rF {
		goto dp
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rG
	if rG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dp:
	rH = 0
	if hX != 0 {
		goto h9
	}
	rI = 0
	r3 = rI
	r4 = rI
	r5 = rH
	goto dk
h8:
	du = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	rw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < rw {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = rw + 1
ia:
	rx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < rx {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = rx + 1
ib:
	hV = 3
	hW = b + 112
	ry = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ry {
		bZ = du
		e7 = hV
		e8 = hW
		ba = dv
		goto aY
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = rz
	if rz != 0 {
		bZ = du
		e7 = hV
		e8 = hW
		ba = dv
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bZ = du
	e7 = hV
	e8 = hW
	ba = dv
	goto aY
h9:
	cr = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if cr == 0 {
		e9 = 0
		cs = e9
		ct = e9
		cu = e9
		cv = hX
		cw = rH
		cx = e9
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+24)) = hX
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(cr)+20)) = Ar
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	rJ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < rJ {
		goto dq
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = rK
	if rK != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	rL = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < rL {
		goto dr
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = rM
	if rM != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	rN = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rN {
		goto ds
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = rO
	if rO != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rP = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < rP {
		goto dt
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = rQ
	if rQ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rR {
		goto du
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rS
	if rS != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
du:
	rT = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	fa = *(*int32)(unsafe.Add(a, uint32(rT)))
	As = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(rT))) = As
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rU
	fb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fa == rU {
		goto a0
	}
	rV = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < rV {
		goto a0
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = rW
	if rW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
a0:
	if fc == 0 {
		goto a1
	}
	rX = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < rX {
		goto a1
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = rY
	if rY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
a1:
	h2 = 0
	if fb == h2 {
		goto a2
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < rZ {
		goto a2
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = r0
	if r0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
a2:
	aa = 0
	if g != 0 {
		dy = c
		dz = i
		dA = R
		dB = g
		dC = h2
		dD = aa
		dE = aa
		dF = aa
		dG = aa
		dH = aa
		dI = aa
		dJ = aa
		dK = P
		dL = e
		dM = E
		dN = h
		dO = d
		dP = cr
		goto a3
	}
	bb = c
	bc = i
	bd = R
	be = h2
	bf = aa
	bg = aa
	bh = aa
	bi = aa
	bj = aa
	bk = aa
	bl = aa
	bm = P
	bn = e
	bo = E
	bp = h
	bq = d
	dQ = cr
	goto j
ei:
	h8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < ss {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = ss + 1
ic:
	dx = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if dx != 0 {
		goto id
	}
	h9 = 0
dv:
	ia = aZ
	cy = h8
	cz = h9
	goto ej
id:
	st = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < st {
		h9 = dx
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = st + 1
	h9 = dx
	goto dv
}
