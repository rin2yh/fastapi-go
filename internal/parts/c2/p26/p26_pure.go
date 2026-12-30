//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p25"
	"unsafe"
)

func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+12492)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn1323(m *base.Module, l0 int32) int32 {
	a := m.M
	var FS, b, FT, mo, FU, FV, FW, mp, mq, hL, jg, mr, ms, mt, mu, mv int32
	var mw, jh, FX, FY, FZ, F0, ji, mx, jj, my, F1, mz, jk, F2, mA, F3 int32
	var mB, mC, mD, mE, mF, mG, mH, jl, at, fi, mI, mJ, jm, F4, F5, dA int32
	var hM, b6, F6, F7, mK, mL, F8, mM, mN, jn, fj, F9, Ga, jo, hN, jp int32
	var jq, hO, hP, jr, js, hQ, jt, Gb, mO, mP, hR, Gc, hS, mQ, mR, Gd int32
	var mS, mT, ju, hT, mU, mV, mW, jv, jw, mX, mY, mZ, m0, m1, jx, m2 int32
	var Ge, Gf, Gg, m3, b7, Gh, m4, fk, Gi, m5, Gj, m6, Gk, m7, Gl, m8 int32
	var Gm, m9, fl, na, nb, nc, nd, Gn, Go, ne, Gp, Gq, Gr, jy, Gs, nf int32
	var Gt, Gu, Gv, jz, Gw, Gx, Gy, Gz, jA, GA, GB, ng, GC, GD, GE, GF int32
	var GG, GH, GI, GJ, GK, GL, x, GM, GN, GO, nh, dB, jB, ni, GP, GQ int32
	var GR, nj, nk, jC, GS, GT, GU, a9, nl, nm, hU, nn, dC, no, GV, GW int32
	var GX, np, nq, dD, nr, GY, GZ, G4, ns, nt, nu, nv, jD, Ha, Hb, Hc int32
	var ba, nw, nx, hV, ny, dE, nz, Hd, He, Hf, nA, nB, dF, nC, Hg, Hh int32
	var Hi, nD, nE, nF, nG, nH, Hj, Hk, b8, nI, Hl, nJ, dG, nK, Hm, Hn int32
	var Ho, nL, nM, nN, nO, nP, Hp, Hq, b9, nQ, Hr, nR, dH, nS, Hs, Ht int32
	var Hu, nT, nU, nV, nW, nX, Hv, Hw, ca, nY, Hx, nZ, dI, n0, Hy, Hz int32
	var HA, n1, n2, n3, n4, jE, HB, HC, HD, bb, n5, n6, hW, n7, dJ, n8 int32
	var HE, HF, HG, n9, oa, dK, ob, HH, HI, HJ, oc, od, oe, of, og, HK int32
	var HL, cb, oh, HM, HN, dL, oi, oj, HO, HP, HQ, ok, ol, om, on, oo int32
	var HR, HS, cc, op, HT, oq, dM, or, HU, HV, HW, os, ot, ou, ov, ow int32
	var HX, HY, cd, ox, HZ, oy, dN, oz, H0, H1, H2, oA, oB, oC, oD, oE int32
	var H3, H4, ce, oF, H5, oG, dO, oH, H6, H7, H8, oI, oJ, oK, oL, hX int32
	var H9, Ia, Ib, Ic, aG, jF, oM, oN, dP, oO, dQ, oP, Id, Ie, If, oQ int32
	var oR, dR, oS, Ig, Ih, Ii, oT, oU, dS, oV, Ij, Ik, Il, oW, oX, oY int32
	var oZ, br, Im, In, dT, cf, Io, jG, o0, dU, Ip, Iq, Ir, o1, o2, o3 int32
	var o4, o5, o6, Is, bc, o7, o8, hY, o9, dV, pa, It, Iu, Iv, pb, pc int32
	var dW, pd, Iw, Ix, Iy, pe, pf, pg, ph, pi, Iz, IA, cg, pj, IB, pk int32
	var dX, pl, IC, ID, IE, pm, pn, po, pp, pq, IF, IG, ch, pr, IH, ps int32
	var dY, pt, II, IJ, IK, pu, pv, pw, px, py, IL, IM, ci, pz, IN, pA int32
	var dZ, pB, IO, IP, IQ, pC, pD, pE, pF, pG, IR, IS, cj, pH, IT, pI int32
	var d0, pJ, IU, IV, IW, pK, pL, pM, pN, pO, IX, IY, ck, pP, IZ, pQ int32
	var d1, pR, I0, I1, I2, pS, pT, pU, pV, I3, I4, d2, I5, I6, fm, bk int32
	var d3, pW, pX, pY, pZ, hZ, p0, I7, I8, I9, p1, p2, Ja, Jb, d4, p3 int32
	var V, p4, p5, p6, j, bs, p7, p8, p, bt, p9, qa, qb, Jc, g, cl int32
	var qc, Jd, Je, qd, qe, fn, aW, qf, qg, Jf, Jg, Jh, qh, qi, Ji, Jj int32
	var Jk, jH, fo, Jl, Jm, Jn, Jo, bl, Jp, fp, Jq, Jr, Js, qj, Jt, Ju int32
	var qk, ql, qm, qn, h0, bu, qo, qp, Jv, Jw, Jx, jI, fq, Jy, Jz, JA int32
	var JB, cm, JC, fr, qq, JD, JE, cn, qr, qs, JF, JG, JH, qt, JI, JJ int32
	var qu, qv, qw, qx, jJ, qy, JK, JL, co, bv, qz, qA, qB, JM, JN, JO int32
	var jK, fs, JP, JQ, JR, JS, cp, JT, ft, fu, qC, qD, qE, qF, qG, JU int32
	var JV, cq, qH, qI, JW, JX, JY, qJ, JZ, J0, qK, qL, qM, qN, J1, J2 int32
	var cr, J3, qO, qP, J4, J5, J6, qQ, qR, qS, qT, qU, qV, qW, qX, J7 int32
	var J8, d5, W, qY, qZ, q0, h1, S, cs, q1, q2, jL, ao, jM, q3, J9 int32
	var Ka, n, q4, Kb, Kc, q5, q6, q7, aX, jN, bd, q8, q9, Kd, Ke, Kf int32
	var ra, rb, Kg, Kh, Ki, rc, rd, Kj, Kk, Kl, jO, fv, Km, Kn, Ko, Kp int32
	var aY, Kq, Kr, Ks, jP, re, fw, Kt, Ku, Kv, rf, Kw, Kx, rg, rh, fx int32
	var ri, rj, h2, bw, rk, rl, Ky, Kz, KA, jQ, fy, KB, KC, KD, KE, ct int32
	var KF, fz, rm, KG, KH, cu, rn, ro, KI, KJ, KK, rp, KL, KM, rq, rr int32
	var rs, rt, h3, bx, ru, rv, KN, KO, KP, jR, fA, KQ, KR, KS, KT, cv int32
	var KU, fB, rw, KV, KW, cw, rx, ry, KX, KY, KZ, rz, K0, K1, rA, rB int32
	var rC, rD, K2, K3, by, K4, rE, rF, rG, rH, K5, K6, K7, rI, rJ, rK int32
	var rL, rM, rN, rO, rP, K8, K9, cx, rQ, rR, La, Lb, d6, jS, d7, rS int32
	var rT, rU, rV, rW, d8, fC, rX, rY, h4, rZ, Lc, Ld, Le, r0, r1, Lf int32
	var Lg, d9, r2, X, r3, r4, r5, T, r6, r7, fD, jT, ap, jU, r8, Lh int32
	var Li, h, r9, Lj, Lk, sa, sb, Ll, Lm, sc, sd, se, Ln, Lo, sf, sg int32
	var Lp, Lq, sh, si, sj, Lr, Ls, sk, sl, Lt, Lu, sm, sn, so, Lv, Lw int32
	var sp, sq, Lx, Ly, sr, ss, st, Lz, LA, su, sv, LB, LC, sw, sx, sy int32
	var LD, LE, sz, jV, LF, LG, cy, LH, sA, sB, LI, LJ, LK, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, LL, LM, ea, sK, sL, Y, sM, sN, sO, sP, ak int32
	var sQ, sR, aH, sS, sT, sU, sV, LN, al, sW, sX, LO, LP, sY, sZ, fE int32
	var s0, LQ, LR, cz, s1, aI, s2, s3, s4, LS, LT, LU, s5, s6, LV, LW int32
	var LX, s7, s8, LY, LZ, L0, s9, ta, L3, L5, L7, tb, tc, Ma, Mb, Mc int32
	var td, te, Md, Me, Mf, jW, fF, Mg, Mh, Mi, Mj, bz, Mk, Ml, jX, tf int32
	var fG, cA, tg, th, ti, tj, jY, Mm, Mn, Mo, tk, Mp, Mq, tl, tm, tn int32
	var to, Mr, Ms, cB, bA, Mt, tp, tq, Mu, Mv, Mw, tr, ts, tt, tu, tv int32
	var tw, tx, ty, Mx, My, eb, Z, fH, tz, tA, tB, h5, q, h6, tC, tD int32
	var jZ, B, j0, tE, Mz, MA, v, tF, tG, MB, MC, tH, tI, C, tJ, cC int32
	var tK, MD, ME, MF, tL, tM, MG, MH, MI, tN, tO, MJ, MK, ML, tP, tQ int32
	var MM, MN, MO, tR, tS, MP, MQ, MR, tT, tU, MS, MT, MU, j1, fI, MV int32
	var MW, MX, MY, be, MZ, M0, j2, tV, fJ, M1, M2, M3, tW, M4, M5, tX int32
	var tY, tZ, t0, t1, M6, M7, cD, M8, t2, t3, M9, Na, Nb, t4, t5, t6 int32
	var t7, t8, t9, ua, ub, Nc, Nd, ec, uc, ud, am, ed, ue, uf, ug, aq int32
	var fK, uh, ui, j3, aJ, j4, uj, Ne, Nf, aR, uk, ul, Ng, Nh, um, un int32
	var j5, Ni, Nj, bf, Nk, j6, Nl, Nm, fL, uo, Nn, No, fM, up, uq, ur int32
	var ee, us, ut, uu, uv, Np, Nq, Nr, uw, ux, uy, uz, uA, uB, uC, uD int32
	var uE, uF, Ns, Nt, ef, uG, j7, aa, uH, uI, uJ, an, uK, uL, aK, h7 int32
	var uM, uN, uO, uP, uQ, uR, uS, uT, uU, j8, uV, uW, Nu, ar, uX, Nv int32
	var Nw, uY, uZ, u0, aL, u1, u2, u3, Nx, Ny, Nz, u4, u5, NA, NB, NC int32
	var u6, u7, ND, NE, NF, u8, u9, NG, NH, NI, va, vb, NJ, NK, NL, vc int32
	var vd, NM, NN, NO, j9, fN, NP, NQ, NR, NS, bg, NT, NU, ka, ve, fO int32
	var NV, NW, NX, vf, NY, NZ, vg, vh, vi, vj, N0, N1, cE, eg, N2, vk int32
	var vl, N3, N4, N5, vm, vn, vo, vp, vq, vr, vs, vt, N6, N7, eh, ab int32
	var vu, vv, vw, kb, r, kc, vx, vy, vz, D, vA, kd, vB, N8, N9, k int32
	var vC, vD, Oa, Ob, vE, vF, Oc, Od, cF, ke, U, kf, vG, vH, Oe, Of int32
	var Og, vI, vJ, Oh, Oi, Oj, vK, vL, Ok, Ol, Om, vM, vN, On, Oo, Op int32
	var vO, vP, Oq, Or, Os, vQ, vR, Ot, Ou, Ov, vS, vT, Ow, Ox, Oy, vU int32
	var vV, Oz, OA, OB, vW, vX, OC, OD, OE, vY, vZ, OF, OG, OH, v0, v1 int32
	var OI, OJ, OK, kg, fP, OL, OM, ON, OO, aZ, OP, kh, OQ, OR, v2, v3 int32
	var OS, OT, bB, v4, v5, OU, v6, OV, v7, OW, OX, ki, v8, v9, OY, OZ int32
	var fQ, cG, wa, wb, wc, wd, we, O0, O1, O2, wf, O3, O4, wg, wh, wi int32
	var wj, kj, O5, O6, aS, wk, O7, O8, bh, wl, s, wm, wn, wo, O9, Pa int32
	var Pb, wp, wq, Pc, Pd, Pe, wr, ws, Pf, Pg, Ph, wt, wu, Pi, Pj, Pk int32
	var wv, ww, Pl, Pm, Pn, wx, wy, Po, Pp, Pq, wz, wA, Pr, Ps, Pt, wB int32
	var wC, Pu, Pv, Pw, wD, wE, Px, Py, Pz, wF, wG, PA, PB, PC, wH, wI int32
	var PD, PE, PF, wJ, wK, PG, PH, PI, kk, fR, PJ, PK, PL, PM, aM, PN int32
	var h8, PO, PP, wL, wM, PQ, PR, bC, kl, PS, wN, PT, wO, PU, PV, km int32
	var wP, wQ, wR, PW, PX, fS, fT, wS, wT, wU, wV, kn, cH, wW, wX, wY int32
	var wZ, w0, PY, PZ, P0, w1, P1, P2, w2, w3, ei, w4, w5, w6, P3, P4 int32
	var cI, P5, w7, w8, P6, P7, P8, w9, xa, xb, xc, xd, xe, xf, xg, P9 int32
	var Qa, ej, xh, xi, ac, h9, xj, xk, xl, o, ko, xm, xn, ia, y, xo int32
	var xp, xq, xr, Qb, f, xs, xt, Qc, Qd, xu, xv, a0, bD, xw, xx, Qe int32
	var Qf, Qg, xy, xz, Qh, Qi, Qj, xA, xB, Qk, Ql, Qm, xC, xD, Qn, Qo int32
	var Qp, kp, fU, Qq, Qr, Qs, Qt, bi, Qu, Qv, kq, xE, fV, Qw, Qx, Qy int32
	var xF, Qz, QA, xG, xH, kr, xI, xJ, bE, bF, xK, xL, QB, QC, QD, ks int32
	var fW, QE, QF, QG, QH, cJ, QI, fX, xM, QJ, QK, cK, xN, xO, xP, QL int32
	var QM, QN, xQ, QO, QP, xR, xS, xT, xU, xV, bG, bH, xW, xX, QQ, QR int32
	var QS, kt, fY, QT, QU, QV, QW, bm, QX, fZ, QY, QZ, Q0, xY, Q1, Q2 int32
	var xZ, x0, x1, x2, x3, Q3, Q4, ek, ib, bI, x4, x5, x6, Q5, Q6, Q7 int32
	var ku, f0, Q8, Q9, Ra, Rb, cL, Rc, f1, cM, x7, x8, x9, ya, bJ, Rd int32
	var Re, Rf, yb, Rg, Rh, yc, yd, ye, yf, Ri, Rj, cN, Rk, yg, yh, Rl int32
	var Rm, Rn, yi, yj, yk, yl, ym, yn, yo, yp, Ro, Rp, el, yq, yr, ad int32
	var kv, ys, yt, yu, l, kw, yv, yw, w, yx, kx, yy, Rq, Rr, i, yz int32
	var Rs, Rt, yA, yB, ic, z, yC, yD, Ru, Rv, Rw, yE, yF, Rx, Ry, Rz int32
	var yG, yH, RA, RB, RC, yI, yJ, RD, RE, RF, yK, yL, RG, RH, RI, yM int32
	var yN, RJ, RK, RL, yO, yP, RM, RN, RO, yQ, yR, RP, RQ, RR, yS, yT int32
	var RS, RT, RU, yU, yV, RV, RW, RX, yW, yX, RY, RZ, R0, ky, f2, R1 int32
	var R2, R3, R4, au, R5, id, R6, R7, yY, R8, R9, bK, Sa, yZ, Sb, y0 int32
	var Sc, Sd, kz, y1, y2, y3, Se, Sf, f3, Sg, Sh, Si, y4, Sj, Sk, y5 int32
	var y6, kA, y7, y8, kB, em, Sl, Sm, bL, A, ie, y9, za, Sn, So, Sp int32
	var zb, zc, Sq, Sr, Ss, zd, ze, St, Su, Sv, zf, zg, Sw, Sx, Sy, zh int32
	var zi, Sz, SA, SB, zj, zk, SC, SD, SE, zl, zm, SF, SG, SH, zn, zo int32
	var SI, SJ, SK, zp, zq, SL, SM, SN, zr, zs, SO, SP, SQ, zt, zu, SR int32
	var SS, ST, zv, zw, SU, SV, SW, kC, f4, SX, SY, SZ, S0, a1, S1, kD int32
	var S2, S3, zx, S4, S5, bM, S6, zy, S7, zz, S8, S9, kE, zA, zB, Ta int32
	var Tb, f5, cO, zC, zD, zE, zF, Tc, Td, Te, zG, Tf, Tg, zH, zI, kF int32
	var zJ, zK, zL, Th, Ti, cP, Tj, zM, zN, Tk, Tl, Tm, kG, zO, zP, zQ int32
	var zR, zS, zT, zU, zV, Tn, To, en, ae, zW, zX, zY, aN, zZ, z0, z1 int32
	var z2, f6, bj, kH, kI, z3, Tp, Tq, bn, z4, Tr, Ts, z5, z6, z7, Tt int32
	var Tu, bN, f7, Tv, Tw, Tx, f8, z8, Ty, Tz, f9, z9, Aa, Ab, eo, Ac int32
	var Ad, Ae, Af, TA, TB, TC, kJ, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao int32
	var Ap, Aq, TD, TE, ga, ep, Ar, As, At, Au, TF, TG, TH, Av, Aw, Ax int32
	var TI, TJ, TK, TL, Ay, TM, TN, gb, eq, Az, AA, AB, AC, TO, TP, TQ int32
	var AD, AE, E, AF, cQ, AG, TR, TS, TT, AH, AI, TU, TV, TW, AJ, AK int32
	var TX, TY, TZ, AL, AM, T1, T2, T3, AN, AO, T4, T5, T6, AP, AQ, T7 int32
	var T8, T9, kK, gc, Ua, Ub, Uc, Ud, bo, Ue, Uf, kL, AR, gd, AS, AT int32
	var Ug, Uh, Ui, AU, AV, aO, AW, ig, AX, Uj, Uk, Ul, AY, AZ, Um, Un int32
	var Uo, A0, A1, Up, Uq, Ur, kM, ge, Us, Ut, Uu, Uv, bO, Uw, gf, A2 int32
	var A3, Ux, Uy, Uz, A4, A5, a2, A6, kN, A7, UA, UB, UC, A8, A9, UD int32
	var UE, UF, ih, kO, gg, UG, UH, UI, UJ, bP, UK, gh, Ba, Bb, UL, UM int32
	var UN, Bc, Bd, bp, Be, Bf, Bg, UO, UP, UQ, kP, gi, UR, US, UT, UU int32
	var bQ, UV, gj, Bh, Bi, UW, UX, UY, Bj, Bk, UZ, U0, cR, aT, Bl, Bm int32
	var U1, U2, U3, Bn, Bo, U4, U5, U6, Bp, Bq, U7, U8, U9, Br, Bs, Va int32
	var Vb, Vc, Bt, Bu, Vd, Ve, Vf, kQ, gk, Vg, Vh, Vi, Vj, bR, Vk, Vl int32
	var kR, Bv, gl, er, Bw, Bx, By, Bz, BA, BB, Vm, Vn, Vo, BC, BD, af int32
	var Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, es, BE, BF, Vy, Vz, VA, BG int32
	var BH, et, BI, BJ, VB, VC, VD, BK, BL, BM, eu, BN, BO, BP, BQ, BR int32
	var kS, BS, BT, BU, ii, cS, cT, cU, kT, cV, cW, cX, kU, BV, BW, BX int32
	var kV, BY, BZ, B0, kW, aP, kX, B1, B2, B3, B4, B5, kY, B6, kZ, aU int32
	var k0, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, k1, ij, ik, il, im, in int32
	var io, k2, Cg, ev, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, ip, gm, k3, Cp int32
	var Cq, Cr, Cs, Ct, k4, aQ, Cu, Cv, Cw, k5, Cx, Cy, Cz, CA, CB, CC int32
	var CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO, k6, k7, k8, k9 int32
	var la, lb, CP, CQ, CR, CS, CT, CU, CV, CW, lc, CX, CY, CZ, C0, aV int32
	var iq, C1, C2, C3, C4, C5, C6, C7, C8, ir, is, it, iu, iv, iw, ix int32
	var C9, cY, cZ, c0, c1, Da, Db, Dc, Dd, De, iy, iz, iA, iB, iC, iD int32
	var Df, Dg, Dh, Di, Dj, Dk, ld, le, lf, lg, lh, li, c2, c3, c4, c5 int32
	var c6, c7, c8, lj, c9, lk, Dl, Dm, Dn, Do, Dp, Dq, gn, bS, bT, bU int32
	var bV, bW, Dr, a3, a4, a5, a6, a7, a8, ll, lm, ln, lo, lp, lq, lr int32
	var Ds, Dt, Du, Dv, Dw, ls, lt, lu, lv, lw, lx, Dx, Dy, Dz, DA, DB int32
	var DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, ly, DP, gp int32
	var DQ, DR, DS, gq, DT, DU, DV, DW, DX, iE, gr, lz, DY, DZ, D0, D1 int32
	var D2, D3, D4, D5, D6, D7, D8, D9, iF, iG, iH, iI, iJ, lA, lB, lC int32
	var lD, lE, lF, ew, ex, ey, ez, eA, eB, eC, da, db, dc, dd, de, df int32
	var dg, dh, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En int32
	var lG, lH, lI, iK, iL, iM, iN, gs, gt, gu, gv, gw, iO, iP, iQ, iR int32
	var iS, iT, iU, Eo, Ep, iV, iW, iX, iY, iZ, Eq, Er, i0, gx, gy, gz int32
	var gA, gB, gC, i1, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, i2 int32
	var i3, i4, eD, eE, eF, eG, eH, ED, EE, EF, EG, EH, EI, EJ, EK, EL int32
	var EM, EN, EO, EP, lJ, lK, lL, lM, lN, lO, lP, lQ, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, di, dj, dk, dl, dm, dn, do, dp, dq, dr, EQ int32
	var eI, eJ, eK, eL, ER, ag, ah, ai, aj, i5, t, u, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, lR int32
	var lS, lT, lU, lV, lW, lX, lY, i6, Fb, Fc, Fd, gD, gE, gF, gG, Fe int32
	var Ff, Fg, Fh, Fi, Fj, Fk, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, mf, mg, mh, Fl, av, as, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, Fm, Fn, mi, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, Fo, Fp, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var Fq, Fr, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, Fs, Ft, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, Fu, Fv, hu, hv, hw, hx, hy, hz, hA, hB, hC, ds, Fw, Fx int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, Fy, Fz, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, i7, i8, i9, ja, jb, jc, jd, je, FA, FB, dt, du, dv int32
	var dw, dx, dy, dz, FC, FD, FE, FF, FG, FH, FI, FJ, FK, VE, VF, VG int32
	var mj, mk, FL, FM, d, c, e, VH, FN, VI, VJ, ml, FO, jf, VK, FP int32
	var FQ, VL, VM, VN, VO, bq, VP, VQ, FR, mm, mn int32
	var VR, VS, VT, VU, VV, VW, VX, VY, VZ, V0, V1, V2, V3, V4, V5, V6 int64
	var V7, V8, V9, Wa, Wb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F1, Jp, JC, JT, J3, Kq, Kr, KF, KU, K4, LH, Mk, Mt, MZ, M8, Nk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NT, N2, OP, PN, P5, Qu, QI, QX, Rc, Rk, R5, S1, Tj, Tv, Ue, Uw
	_, _, _ = UK, UV, Vk
	FS = m.G0
	b = FS - 256
	m.G0 = b
	FT = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[1])))
	if mo == 0 {
		goto eJ
	}
	if mo != l0 {
		goto eK
	}
	mm = 0
	mn = b
aK:
	m.G0 = mn + 256
	return mm
eJ:
	mp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mp {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mp + 1
eL:
	mq = m.G1
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[1]))) = l0
	hL = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[2]))) = hL
	jg = 0
	if hL != 0 {
		goto eM
	}
	d = jg
	c = b
	e = 1
a:
	VH = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[1])))
	if FN == 0 {
		goto eN
	}
	VI = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[2])))
	if d^1|base.B2i32(VJ == 0) != 0 {
		jf = FN
		goto eO
	}
	ml = m.G1
	Fn1351(m, ml+67053, e, ml+4081)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[1])))
	if FO == 0 {
		bq = c
		goto l
	}
	jf = FO
eO:
	VK = m.G1
	*(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[1]))) = 0
	FP = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < FP {
		bq = c
		goto l
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = FQ
	if FQ != 0 {
		bq = c
		goto l
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	bq = c
l:
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[1])))
	if VQ != 0 {
		goto eP
	}
	FR = -1
eQ:
	mm = FR
	mn = bq
	goto aK
eK:
	FU = m.G1
	FV = m.G6
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	m.Env.PyErr_SetString(m, FW, FU+121342)
	a = m.M
	mm = -1
	mn = b
	goto aK
eM:
	mr = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < mr {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = mr + 1
eR:
	ms = m.G1
	mt = m.Env.PyImport_AddModuleRef(m, ms+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[3]))) = mt
	if mt == 0 {
		d = jg
		c = b
		e = 1
		goto a
	}
	mu = m.G1
	mv = m.Env.PyImport_AddModuleRef(m, mu+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[4]))) = mv
	if mv == 0 {
		d = jg
		c = b
		e = 1
		goto a
	}
	mw = 0
	jh = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1])))
	FY = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[3])))
	FZ = m.Env.PyObject_SetAttrString(m, FX, jh+93996, FY)
	a = m.M
	if !(mw <= FZ) {
		d = mw
		c = b
		e = 1
		goto a
	}
	F0 = m.G7
	ji = *(*int32)(unsafe.Add(a, uint32(F0)))
	if ji&-65536 == 51314688 {
		goto eS
	}
	mx = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ji) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ji)>>(uint(mx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jj + 67058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jj + 53884
	my = b + 48
	F1 = m.Env.PyOS_snprintf(m, my, int32(200), jj+71310, b+mx)
	a = m.M
	mz = 1
	jk = 0
	F2 = m.Env.PyErr_WarnEx(m, jk, my, mz)
	a = m.M
	if F2 < jk {
		d = jk
		c = b
		e = mz
		goto a
	}
eS:
	mA = 0
	F3 = m.G1
	mB = m.Env.PyTuple_New(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[5]))) = mB
	if mB == 0 {
		d = mA
		c = b
		e = 1
		goto a
	}
	mC = 0
	mD = m.G1
	mE = m.Env.PyBytes_FromStringAndSize(m, mD+122704, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[6]))) = mE
	if mE == 0 {
		d = mC
		c = b
		e = 1
		goto a
	}
	mF = 0
	mG = m.G1
	mH = m.Env.PyUnicode_FromStringAndSize(m, mG+122704, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[7]))) = mH
	if mH == 0 {
		d = mF
		c = b
		e = 1
		goto a
	}
	jl = 0
	at = m.Env.PyBytes_FromStringAndSize(m, jl, int32(4541))
	a = m.M
	if at == jl {
		d = jl
		c = b
		e = 1
		goto a
	}
	fi = at + 16
	mI = 0
	mJ = mI
	jm = mI
eT:
	F4 = m.G1
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(F4+181712+jm))))
	dA = mJ
	hM = F5 | 65280
	b6 = jm + 1
eU:
	if hM&1 == 0 {
		goto eV
	}
	F6 = m.G1
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(F6+181712+b6))))
	*(*uint8)(unsafe.Add(a, uint32(fi+dA))) = uint8(F7)
	mK = 1
	hO = dA + mK
	hP = b6 + mK
eW:
	if 4541 <= uint32(hO) {
		goto eX
	}
	if hM&512 == 0 {
		mJ = hO
		jm = hP
		goto eT
	}
	dA = hO
	hM = int32(uint32(hM) >> 1)
	b6 = hP
	goto eU
eX:
	if hP != 2737 {
		goto eY
	}
	jr = 0
	js = jr
	hQ = jr
	jt = jr
eZ:
	Gb = m.G1
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(Gb+180752+hQ))))
	mP = 0
	hR = m.Env.PyUnicode_DecodeUTF8(m, fi+js, mO, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hR
	if hR == mP {
		hS = hR
		goto aL
	}
	if uint32(jt) < 27 {
		hS = hR
		goto aL
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hS = Gc
aL:
	if hS != 0 {
		goto e0
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mQ {
		goto aM
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mR
	if mR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	d = 0
	c = b
	e = 1
	goto a
eV:
	mL = b6 + 2
	F8 = m.G1
	mM = F8 + 181712 + b6
	mN = int32(*(*int8)(unsafe.Add(a, uint32(mM))))
	jn = mN & 255
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(mM+1))))
	if mN <= -1 {
		goto e1
	}
	jo = mL
	hN = fj
	jp = jn
aN:
	jq = hN + 3
	if jq == 0 {
		goto e2
	}
	base.MemoryCopy(m, fi+dA, fi+(dA-(jp+hN))+-3, jq)
e2:
	hO = jq + dA
	hP = jo
	goto eW
e1:
	if !(base.I32_extend8_s(fj) < 0) {
		jo = mL
		hN = fj & 31
		jp = fj<<2&384 + jn
		goto aN
	}
	F9 = m.G1
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(F9+181712+b6+2))))
	jo = b6 + 3
	hN = Ga
	jp = fj<<7&16256 + jn
	goto aN
eY:
	VE = m.G1
	VF = m.G6
	VG = *(*int32)(unsafe.Add(a, uint32(VF)))
	m.Env.PyErr_SetString(m, VG, VE+70322)
	a = m.M
	mj = 0
	mk = 1
	FL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < FL {
		d = mj
		c = b
		e = mk
		goto a
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = FM
	if FM != 0 {
		d = mj
		c = b
		e = mk
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = mj
	c = b
	e = mk
	goto a
e3:
	ju = mS
	hT = -92
e4:
	mU = m.G1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+181616+hT+92))))
	mW = m.Env.PyBytes_FromStringAndSize(m, fi+ju, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mU+908596+hT+1200))) = mW
	if mW != 0 {
		goto e5
	}
	jv = 0
	jw = 1
	mX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mX {
		d = jv
		c = b
		e = jw
		goto a
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mY
	if mY != 0 {
		d = jv
		c = b
		e = jw
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = jv
	c = b
	e = jw
	goto a
e0:
	Gd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Gd+908596+hQ+252))) = hS
	mS = js + mO
	mT = jt + 1
	if mT != 214 {
		js = mS
		hQ = hQ + 4
		jt = mT
		goto eZ
	}
	goto e3
e6:
	m0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m0 {
		goto aO
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = m1
	if m1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aO:
	jx = 252
e7:
	m2 = 1
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge+908596+jx)))
	Gg = m.Env.PyObject_Hash(m, Gf)
	a = m.M
	if Gg == -1 {
		goto e8
	}
	m3 = jx + 4
	if m3 != 1200 {
		jx = m3
		goto e7
	}
	b7 = 0
	Gh = m.G1
	m4 = m.Env.PyLong_FromLong(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[8]))) = m4
	if m4 == b7 {
		d = b7
		c = b
		e = m2
		goto a
	}
	fk = 1
	Gi = m.G1
	m5 = m.Env.PyLong_FromLong(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[9]))) = m5
	if m5 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gj = m.G1
	m6 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[10]))) = m6
	if m6 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gk = m.G1
	m7 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[11]))) = m7
	if m7 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gl = m.G1
	m8 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[12]))) = m8
	if m8 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gm = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Gm
	m9 = 1
	fl = m.Env.PyTuple_Pack(m, m9, b)
	a = m.M
	if fl == 0 {
		goto e9
	}
	na = m.G1
	nb = Fn1324(m, 0, na+749520, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[13]))) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < nc {
		ne = nb
		goto fa
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = nd
	if nd != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fb:
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[13])))
	ne = Go
fa:
	if ne != 0 {
		goto aP
	}
e9:
	Gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gp == 0 {
		goto aP
	}
	d = 1
	c = b
	e = m9
	goto a
e5:
	mZ = hT + 4
	if mZ != 0 {
		ju = ju + mV
		hT = mZ
		goto e4
	}
	goto e6
e:
	FK = 1
	d = FK
	c = b
	e = FK
	goto a
E:
	if dw == 0 {
		goto W
	}
	FC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < FC {
		goto W
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = FD
	if FD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
W:
	if dy == 0 {
		goto X
	}
	FE = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < FE {
		goto X
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = FF
	if FF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
X:
	if dx == 0 {
		goto Y
	}
	FG = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < FG {
		goto Y
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = FH
	if FH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
Y:
	if dz == 0 {
		d = dt
		c = du
		e = dv
		goto a
	}
	FI = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < FI {
		d = dt
		c = du
		e = dv
		goto a
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = FJ
	if FJ != 0 {
		d = dt
		c = du
		e = dv
		goto a
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	d = dt
	c = du
	e = dv
	goto a
aQ:
	FA = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < FA {
		dt = i7
		du = i8
		dv = i9
		dw = jb
		dx = jc
		dy = jd
		dz = je
		goto E
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = FB
	if FB != 0 {
		dt = i7
		du = i8
		dv = i9
		dw = jb
		dx = jc
		dy = jd
		dz = je
		goto E
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
	dt = i7
	du = i8
	dv = i9
	dw = jb
	dx = jc
	dy = jd
	dz = je
	goto E
F:
	if hG == 0 {
		dt = hD
		du = hE
		dv = hF
		dw = hH
		dx = hI
		dy = hJ
		dz = hK
		goto E
	}
	i7 = hD
	i8 = hE
	i9 = hF
	ja = hG
	jb = hH
	jc = hI
	jd = hJ
	je = hK
	goto aQ
G:
	Fy = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Fy {
		hD = e9
		hE = fa
		hF = fb
		hG = fc
		hH = fd
		hI = fe
		hJ = ff
		hK = fh
		goto F
	}
	Fz = Fy + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Fz
	if Fz != 0 {
		hD = e9
		hE = fa
		hF = fb
		hG = fc
		hH = fd
		hI = fe
		hJ = ff
		hK = fh
		goto F
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	hD = e9
	hE = fa
	hF = fb
	hG = fc
	hH = fd
	hI = fe
	hJ = ff
	hK = fh
	goto F
H:
	if ds == 0 {
		goto Z
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Fw {
		goto Z
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Fx
	if Fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
Z:
	if hB == 0 {
		hD = hu
		hE = hv
		hF = hw
		hG = hx
		hH = hy
		hI = hz
		hJ = hA
		hK = hC
		goto F
	}
	e9 = hu
	fa = hv
	fb = hw
	fc = hx
	fd = hy
	fe = hz
	ff = hA
	fg = hB
	fh = hC
	goto G
I:
	Fu = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Fu {
		hu = eY
		hv = eZ
		hw = e0
		hx = e1
		hy = e2
		hz = e3
		hA = e4
		hB = e5
		hC = e6
		ds = e7
		goto H
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Fv
	if Fv != 0 {
		hu = eY
		hv = eZ
		hw = e0
		hx = e1
		hy = e2
		hz = e3
		hA = e4
		hB = e5
		hC = e6
		ds = e7
		goto H
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	hu = eY
	hv = eZ
	hw = e0
	hx = e1
	hy = e2
	hz = e3
	hA = e4
	hB = e5
	hC = e6
	ds = e7
	goto H
J:
	if ht == 0 {
		hu = hj
		hv = hk
		hw = hl
		hx = hm
		hy = hn
		hz = ho
		hA = hp
		hB = hq
		hC = hr
		ds = hs
		goto H
	}
	eY = hj
	eZ = hk
	e0 = hl
	e1 = hm
	e2 = hn
	e3 = ho
	e4 = hp
	e5 = hq
	e6 = hr
	e7 = hs
	e8 = ht
	goto I
K:
	Fs = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Fs {
		hj = eM
		hk = eN
		hl = eO
		hm = eP
		hn = eQ
		ho = eR
		hp = eS
		hq = eT
		hr = eU
		hs = eV
		ht = eW
		goto J
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Ft
	if Ft != 0 {
		hj = eM
		hk = eN
		hl = eO
		hm = eP
		hn = eQ
		ho = eR
		hp = eS
		hq = eT
		hr = eU
		hs = eV
		ht = eW
		goto J
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	hj = eM
	hk = eN
	hl = eO
	hm = eP
	hn = eQ
	ho = eR
	hp = eS
	hq = eT
	hr = eU
	hs = eV
	ht = eW
	goto J
L:
	if hi == 0 {
		hj = g7
		hk = g8
		hl = g9
		hm = ha
		hn = hb
		ho = hc
		hp = hd
		hq = he
		hr = hf
		hs = hg
		ht = hh
		goto J
	}
	eM = g7
	eN = g8
	eO = g9
	eP = ha
	eQ = hb
	eR = hc
	eS = hd
	eT = he
	eU = hf
	eV = hg
	eW = hh
	eX = hi
	goto K
aa:
	Fq = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Fq {
		g7 = gU
		g8 = gV
		g9 = gW
		ha = gX
		hb = gY
		hc = gZ
		hd = g0
		he = g1
		hf = g3
		hg = g4
		hh = g5
		hi = g6
		goto L
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Fr
	if Fr != 0 {
		g7 = gU
		g8 = gV
		g9 = gW
		ha = gX
		hb = gY
		hc = gZ
		hd = g0
		he = g1
		hf = g3
		hg = g4
		hh = g5
		hi = g6
		goto L
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	g7 = gU
	g8 = gV
	g9 = gW
	ha = gX
	hb = gY
	hc = gZ
	hd = g0
	he = g1
	hf = g3
	hg = g4
	hh = g5
	hi = g6
	goto L
M:
	if gP == 0 {
		g7 = gH
		g8 = gI
		g9 = gJ
		ha = gK
		hb = gL
		hc = gM
		hd = gN
		he = gO
		hf = gQ
		hg = gR
		hh = gS
		hi = gT
		goto L
	}
	gU = gH
	gV = gI
	gW = gJ
	gX = gK
	gY = gL
	gZ = gM
	g0 = gN
	g1 = gO
	g2 = gP
	g3 = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	goto aa
c:
	Fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Fo {
		gH = x
		gI = b
		gJ = F
		gK = G
		gL = I
		gM = J
		gN = K
		gO = L
		gP = N
		gQ = O
		gR = P
		gS = Q
		gT = R
		goto M
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Fp
	if Fp != 0 {
		gH = x
		gI = b
		gJ = F
		gK = G
		gL = I
		gM = J
		gN = K
		gO = L
		gP = N
		gQ = O
		gR = P
		gS = Q
		gT = R
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	gH = x
	gI = b
	gJ = F
	gK = G
	gL = I
	gM = J
	gN = K
	gO = L
	gP = N
	gQ = O
	gR = P
	gS = Q
	gT = R
	goto M
f:
	Fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Fm {
		goto aR
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Fn
	if Fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	mi = 0
	if ax == mi {
		gH = x
		gI = b
		gJ = av
		gK = aw
		gL = ay
		gM = az
		gN = aA
		gO = aB
		gP = aC
		gQ = mi
		gR = aD
		gS = aE
		gT = aF
		goto M
	}
	F = av
	G = aw
	H = ax
	I = ay
	J = az
	K = aA
	L = aB
	N = aC
	O = mi
	P = aD
	Q = aE
	R = aF
	goto c
ab:
	Fl = 0
	av = l8
	as = l9
	aw = ma
	ax = Fl
	ay = mb
	az = mc
	aA = md
	aB = me
	aC = Fl
	aD = mf
	aE = mg
	aF = mh
	goto f
ac:
	l7 = 0
	l8 = lZ
	l9 = l1
	ma = l2
	mb = l3
	mc = l4
	md = l5
	me = l6
	mf = l7
	mg = l7
	mh = l7
	goto ab
aS:
	lZ = Ff
	l1 = Fg
	l2 = Fh
	l3 = Fi
	l4 = Fj
	l5 = Fk
	l6 = 0
	goto ac
A:
	Fe = 0
	Ff = gD
	Fg = gE
	Fh = Fe
	Fi = Fe
	Fj = gF
	Fk = gG
	goto aS
aT:
	gD = Fb
	gE = Fc
	gF = Fd
	gG = 0
	goto A
ad:
	i6 = 0
	av = lR
	as = lS
	aw = lT
	ax = lU
	ay = lV
	az = lW
	aA = lX
	aB = lY
	aC = i6
	aD = i6
	aE = i6
	aF = i6
	goto f
aU:
	lR = E4
	lS = E5
	lT = E6
	lU = E7
	lV = E8
	lW = E9
	lX = Fa
	lY = 0
	goto ad
aV:
	E4 = EY
	E5 = EZ
	E6 = 0
	E7 = E0
	E8 = E1
	E9 = E2
	Fa = E3
	goto aU
aW:
	EY = ET
	EZ = EU
	E0 = EV
	E1 = 0
	E2 = EW
	E3 = EX
	goto aV
b:
	ES = 0
	gD = t
	gE = u
	gF = ES
	gG = ES
	goto A
d:
	i5 = 0
	lR = ag
	lS = ah
	lT = i5
	lU = ai
	lV = i5
	lW = i5
	lX = i5
	lY = aj
	goto ad
w:
	ER = 0
	EY = eI
	EZ = eJ
	E0 = eK
	E1 = eL
	E2 = ER
	E3 = ER
	goto aV
aX:
	d = 1
	c = b
	e = 105
	goto a
o:
	EQ = 0
	av = di
	as = dj
	aw = dk
	ax = dl
	ay = dm
	az = dn
	aA = do
	aB = dp
	aC = EQ
	aD = dq
	aE = EQ
	aF = dr
	goto f
m:
	di = bX
	dj = bY
	dk = bZ
	dl = b0
	dm = b1
	dn = b2
	do = b3
	dp = b4
	dq = 0
	dr = b5
	goto o
ae:
	bX = lJ
	bY = lK
	bZ = lL
	b0 = lM
	b1 = lN
	b2 = lO
	b3 = lP
	b4 = 0
	b5 = lQ
	goto m
aY:
	lJ = EJ
	lK = EK
	lL = 0
	lM = EL
	lN = EM
	lO = EN
	lP = EO
	lQ = EP
	goto ae
aZ:
	EI = 0
	EJ = ED
	EK = EE
	EL = EF
	EM = EI
	EN = EI
	EO = EG
	EP = EH
	goto aY
x:
	ED = eE
	EE = eF
	EF = eG
	EG = 0
	EH = eH
	goto aZ
N:
	eD = 0
	av = i2
	as = p
	aw = eD
	ax = g
	ay = i3
	az = eD
	aA = eD
	aB = eD
	aC = i4
	aD = eD
	aE = eD
	aF = j
	goto f
a0:
	EC = 0
	av = Es
	as = Et
	aw = Eu
	ax = Ev
	ay = Ew
	az = Ex
	aA = Ey
	aB = Ez
	aC = EC
	aD = EC
	aE = EA
	aF = EB
	goto f
B:
	i1 = 0
	Es = gx
	Et = gy
	Eu = i1
	Ev = gz
	Ew = i1
	Ex = i1
	Ey = i1
	Ez = gA
	EA = gB
	EB = gC
	goto a0
a1:
	i0 = 0
	di = h0
	dj = p
	dk = i0
	dl = g
	dm = Er
	dn = i0
	do = i0
	dp = i0
	dq = bu
	dr = j
	goto o
O:
	Eq = 0
	EJ = iV
	EK = iW
	EL = iX
	EM = iY
	EN = Eq
	EO = Eq
	EP = iZ
	goto aY
a2:
	Ep = 0
	bX = 116
	bY = p
	bZ = co
	b0 = g
	b1 = bv
	b2 = Ep
	b3 = Ep
	b4 = Eo
	b5 = j
	goto m
P:
	iU = 0
	eM = x
	eN = b
	eO = iO
	eP = iP
	eQ = iU
	eR = iU
	eS = iU
	eT = iQ
	eU = iU
	eV = iR
	eW = iS
	eX = iT
	goto K
C:
	iO = gs
	iP = 0
	iQ = gt
	iR = gu
	iS = gv
	iT = gw
	goto P
Q:
	gs = iK
	gt = 0
	gu = iL
	gv = iM
	gw = iN
	goto C
af:
	iK = lG
	iL = 0
	iM = lH
	iN = lI
	goto Q
a3:
	lG = Em
	lH = 0
	lI = En
	goto af
a4:
	El = 0
	F = Eb
	G = Ec
	H = Ed
	I = Ee
	J = El
	K = Ef
	L = Eg
	N = Eh
	O = El
	P = Ei
	Q = Ej
	R = Ek
	goto c
p:
	Ea = 0
	Eb = da
	Ec = db
	Ed = dc
	Ee = Ea
	Ef = Ea
	Eg = dd
	Eh = de
	Ei = df
	Ej = dg
	Ek = dh
	goto a4
y:
	da = ew
	db = 0
	dc = ex
	dd = ey
	de = ez
	df = eA
	dg = eB
	dh = eC
	goto p
ag:
	ew = lA
	ex = lB
	ey = 0
	ez = lC
	eA = lD
	eB = lE
	eC = lF
	goto y
R:
	lA = iF
	lB = iG
	lC = iH
	lD = 0
	lE = iI
	lF = iJ
	goto ag
a5:
	Es = D5
	Et = aX
	Eu = D6
	Ev = S
	Ew = D7
	Ex = D8
	Ey = D9
	Ez = 0
	EA = n
	EB = ao
	goto a0
a6:
	D5 = D1
	D6 = 0
	D7 = D2
	D8 = D3
	D9 = D4
	goto a5
a7:
	D0 = 0
	D1 = DY
	D2 = D0
	D3 = D0
	D4 = DZ
	goto a6
ah:
	DY = lz
	DZ = 0
	goto a7
S:
	gr = 0
	av = jN
	as = aX
	aw = gr
	ax = S
	ay = iE
	az = gr
	aA = gr
	aB = gr
	aC = bd
	aD = gr
	aE = n
	aF = ao
	goto f
a8:
	DX = 0
	D5 = h2
	D6 = bw
	D7 = DW
	D8 = DX
	D9 = DX
	goto a5
a9:
	DV = 0
	D1 = DT
	D2 = DU
	D3 = DV
	D4 = DV
	goto a6
ba:
	gq = 0
	av = DQ
	as = aX
	aw = gq
	ax = S
	ay = gq
	az = gq
	aA = gq
	aB = DR
	aC = gq
	aD = DS
	aE = n
	aF = ao
	goto f
bb:
	gp = 0
	av = h3
	as = aX
	aw = gp
	ax = S
	ay = DP
	az = gp
	aA = gp
	aB = gp
	aC = bx
	aD = gp
	aE = n
	aF = ao
	goto f
bc:
	ly = 0
	F = DG
	G = DH
	H = DI
	I = ly
	J = ly
	K = ly
	L = DJ
	N = DK
	O = DL
	P = DM
	Q = DN
	R = DO
	goto c
bd:
	DG = Dy
	DH = 0
	DI = Dz
	DJ = DA
	DK = DB
	DL = DC
	DM = DD
	DN = DE
	DO = DF
	goto bc
ai:
	Dx = 0
	Dy = ls
	Dz = lt
	DA = Dx
	DB = lu
	DC = lv
	DD = Dx
	DE = lw
	DF = lx
	goto bd
be:
	Dw = 0
	ls = Ds
	lt = Dt
	lu = Dw
	lv = Du
	lw = Dv
	lx = Dw
	goto ai
aj:
	Dy = ll
	Dz = lm
	DA = ln
	DB = lo
	DC = lp
	DD = 0
	DE = lq
	DF = lr
	goto bd
k:
	ll = a3
	lm = a4
	ln = a5
	lo = 0
	lp = a6
	lq = a7
	lr = a8
	goto aj
n:
	Dr = 0
	ew = bS
	ex = bT
	ey = bU
	ez = bV
	eA = Dr
	eB = Dr
	eC = bW
	goto y
bf:
	gn = 0
	F = 181
	G = gn
	H = aH
	I = gn
	J = gn
	K = gn
	L = ak
	N = Dn
	O = Do
	P = gn
	Q = Dp
	R = Dq
	goto c
bg:
	Dn = 0
	Do = Dl
	Dp = al
	Dq = Dm
	goto bf
q:
	lk = 0
	Eb = fE
	Ec = cz
	Ed = aH
	Ee = lk
	Ef = aI
	Eg = ak
	Eh = lk
	Ei = lk
	Ej = al
	Ek = c9
	goto a4
r:
	lj = 0
	eM = x
	eN = b
	eO = c2
	eP = c3
	eQ = lj
	eR = lj
	eS = lj
	eT = c4
	eU = c5
	eV = c6
	eW = c7
	eX = c8
	goto K
ak:
	c2 = ld
	c3 = 0
	c4 = le
	c5 = lf
	c6 = lg
	c7 = lh
	c8 = li
	goto r
bh:
	Dk = 0
	c2 = Df
	c3 = Dg
	c4 = Dk
	c5 = Dh
	c6 = Dk
	c7 = Di
	c8 = Dj
	goto r
T:
	c2 = iy
	c3 = iz
	c4 = iA
	c5 = iB
	c6 = 0
	c7 = iC
	c8 = iD
	goto r
bi:
	De = 0
	ld = Da
	le = De
	lf = Db
	lg = De
	lh = Dc
	li = Dd
	goto ak
s:
	Da = cZ
	Db = c0
	Dc = 0
	Dd = c1
	goto bi
t:
	c2 = u0
	c3 = an
	c4 = ar
	c5 = cY
	c6 = 0
	c7 = aL
	c8 = aK
	goto r
U:
	C9 = 0
	da = is
	db = it
	dc = iu
	dd = iv
	de = iw
	df = C9
	dg = C9
	dh = ix
	goto p
bj:
	ir = 0
	i7 = x
	i8 = b
	i9 = C7
	ja = C8
	jb = ir
	jc = ir
	jd = ir
	je = ir
	goto aQ
bk:
	av = C1
	as = cF
	aw = D
	ax = k
	ay = C2
	az = C3
	aA = C4
	aB = r
	aC = U
	aD = C5
	aE = C6
	aF = 0
	goto f
i:
	iq = 0
	C1 = ke
	C2 = iq
	C3 = iq
	C4 = iq
	C5 = aV
	C6 = iq
	goto bk
bl:
	C1 = CY
	C2 = 0
	C3 = CZ
	C4 = C0
	C5 = aZ
	C6 = kh
	goto bk
al:
	CX = 0
	is = lc
	it = D
	iu = k
	iv = r
	iw = CX
	ix = CX
	goto U
bm:
	CW = 0
	DG = CP
	DH = CQ
	DI = CR
	DJ = CS
	DK = CT
	DL = CU
	DM = CW
	DN = CW
	DO = CV
	goto bc
am:
	CP = k6
	CQ = k7
	CR = k8
	CS = k9
	CT = 0
	CU = la
	CV = lb
	goto bm
bn:
	F = 349
	G = D
	H = k
	I = CI
	J = CJ
	K = CK
	L = r
	N = CL
	O = 0
	P = CM
	Q = CN
	R = CO
	goto c
bo:
	CI = CC
	CJ = 0
	CK = CD
	CL = CE
	CM = CF
	CN = CG
	CO = CH
	goto bn
bp:
	CC = Cx
	CD = 0
	CE = Cy
	CF = Cz
	CG = CA
	CH = CB
	goto bo
bq:
	k5 = 0
	Cx = k5
	Cy = Cv
	Cz = k5
	CA = k5
	CB = Cw
	goto bp
g:
	Cu = 0
	CC = bh
	CD = s
	CE = Cu
	CF = aS
	CG = Cu
	CH = aQ
	goto bo
br:
	k4 = 0
	F = 431
	G = Cp
	H = o
	I = k4
	J = k4
	K = k4
	L = y
	N = Cq
	O = Cr
	P = Cs
	Q = Ct
	R = f
	goto c
D:
	k3 = 0
	Cp = a0
	Cq = k3
	Cr = gm
	Cs = k3
	Ct = k3
	goto br
bs:
	ip = 0
	F = 445
	G = ip
	H = o
	I = ip
	J = ip
	K = ip
	L = y
	N = Cl
	O = Cm
	P = Cn
	Q = Co
	R = f
	goto c
bt:
	Cl = Ci
	Cm = Cj
	Cn = 0
	Co = Ck
	goto bs
bu:
	Ci = 0
	Cj = Ch
	Ck = bE
	goto bt
bv:
	ev = 0
	F = 460
	G = ev
	H = o
	I = ev
	J = ev
	K = ev
	L = y
	N = ev
	O = Cg
	P = bG
	Q = ev
	R = f
	goto c
V:
	k2 = 0
	bX = ij
	bY = ik
	bZ = k2
	b0 = il
	b1 = k2
	b2 = k2
	b3 = im
	b4 = in
	b5 = io
	goto m
bw:
	k1 = 0
	F = 463
	G = Cb
	H = o
	I = k1
	J = k1
	K = k1
	L = y
	N = Cc
	O = Cd
	P = Ce
	Q = Cf
	R = f
	goto c
bx:
	Cb = ek
	Cc = B8
	Cd = B9
	Ce = 0
	Cf = Ca
	goto bw
by:
	B8 = 0
	B9 = B7
	Ca = bI
	goto bx
j:
	k0 = 0
	bX = ic
	bY = i
	bZ = aU
	b0 = w
	b1 = k0
	b2 = k0
	b3 = k0
	b4 = z
	b5 = l
	goto m
bz:
	kZ = 0
	di = B6
	dj = i
	dk = au
	dl = w
	dm = kZ
	dn = kZ
	do = kZ
	dp = z
	dq = id
	dr = l
	goto o
bA:
	kY = 0
	lJ = B1
	lK = B2
	lL = B3
	lM = B4
	lN = kY
	lO = kY
	lP = kY
	lQ = B5
	goto ae
h:
	kX = 0
	di = em
	dj = i
	dk = aP
	dl = w
	dm = A
	dn = kX
	do = kX
	dp = kX
	dq = bL
	dr = l
	goto o
bB:
	kW = 0
	av = BZ
	as = i
	aw = kD
	ax = w
	ay = A
	az = B0
	aA = kW
	aB = kW
	aC = kW
	aD = bL
	aE = a1
	aF = l
	goto f
bC:
	BZ = BY
	B0 = 0
	goto bB
bD:
	kV = 0
	bX = BV
	bY = aN
	bZ = bn
	b0 = BW
	b1 = kV
	b2 = kV
	b3 = kV
	b4 = BX
	b5 = bj
	goto m
an:
	BV = 539
	BW = bN
	BX = kU
	goto bD
u:
	gD = cV
	gE = cW
	gF = 0
	gG = cX
	goto A
v:
	kT = 0
	Ff = cS
	Fg = cT
	Fh = cU
	Fi = kT
	Fj = kT
	Fk = kT
	goto aS
bE:
	ii = 0
	lZ = BS
	l1 = BT
	l2 = ii
	l3 = ii
	l4 = ii
	l5 = ii
	l6 = BU
	goto ac
bF:
	d = 1
	c = b
	e = 610
	goto a
bG:
	kS = 0
	da = BN
	db = BO
	dc = BP
	dd = kS
	de = BQ
	df = kS
	dg = kS
	dh = BR
	goto p
z:
	BN = 610
	BO = cR
	BP = aT
	BQ = 0
	BR = eu
	goto bG
bH:
	BM = 0
	ET = 83
	EU = dT
	EV = dU
	EW = BM
	EX = BM
	goto aW
e8:
	d = 0
	c = b
	e = m2
	goto a
aP:
	Gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gq != 0 {
		goto e
	}
	Gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gr != 0 {
		goto e
	}
	jy = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[13])))
	nf = Fn1324(m, Gs, jy+749608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[14]))) = nf
	if nf != 0 {
		goto fc
	}
	Gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gt != 0 {
		goto e
	}
fc:
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[15])))
	if Gv == 0 {
		goto fd
	}
	jz = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	Gx = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[16])))
	Gy = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[17])))
	Gz = m.Env.PyObject_SetAttr(m, Gw, Gx, Gy)
	a = m.M
	if Gz < 0 {
		goto e
	}
fd:
	jA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if jA == 0 {
		goto e
	}
	GA = m.G1
	GB = m.Env.PyDict_GetItemString(m, jA, GA+67058)
	a = m.M
	if GB != 0 {
		goto fe
	}
	ng = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	GD = m.Env.PyDict_SetItemString(m, jA, ng+67058, GC)
	a = m.M
	if GD < 0 {
		goto e
	}
fe:
	GE = Fn1325(m)
	a = m.M
	if GE < 0 {
		goto e
	}
	GF = Fn1326(m)
	a = m.M
	if GF < 0 {
		goto e
	}
	GG = Fn1327(m)
	a = m.M
	if GG < 0 {
		goto e
	}
	GH = Fn1328(m)
	a = m.M
	if GH < 0 {
		goto e
	}
	GI = Fn1329(m)
	a = m.M
	if GI < 0 {
		goto e
	}
	GJ = Fn1330(m)
	a = m.M
	if GJ < 0 {
		goto e
	}
	GK = Fn1331(m)
	a = m.M
	if GK < 0 {
		goto e
	}
	GL = Fn1332(m)
	a = m.M
	if GL < 0 {
		goto e
	}
	x = 1
	GM = Fn1333(m)
	a = m.M
	if !(0 <= GM) {
		d = x
		c = b
		e = 1
		goto a
	}
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[18])))
	nh = 0
	dB = Fn1334(m, GO, nh, nh)
	a = m.M
	if dB == 0 {
		d = x
		c = b
		e = 65
		goto a
	}
	jB = 0
	ni = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[2])))
	GQ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[18])))
	GR = m.Env.PyDict_SetItem(m, GP, GQ, dB)
	a = m.M
	if !(jB <= GR) {
		gD = 65
		gE = dB
		gF = jB
		gG = 0
		goto A
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nj {
		goto bI
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nk
	if nk != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bI:
	jC = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[21])))
	a9 = Fn1334(m, GU, b+48, 2)
	a = m.M
	if a9 == 0 {
		d = x
		c = b
		e = 66
		goto a
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[20])))
	hU = 66
	nn = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[19])))
	dC = Fn1335(m, a9, nn)
	a = m.M
	if dC == 0 {
		Fb = hU
		Fc = a9
		Fd = jB
		goto aT
	}
	no = 0
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[2])))
	GX = m.Env.PyDict_SetItem(m, GW, nn, dC)
	a = m.M
	if !(no <= GX) {
		ET = hU
		EU = a9
		EV = dC
		EW = 0
		EX = no
		goto aW
	}
	np = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < np {
		goto bJ
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nq
	if nq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bJ:
	dD = Fn1335(m, a9, nm)
	a = m.M
	if dD == 0 {
		t = hU
		u = a9
		goto b
	}
	nr = 0
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[2])))
	G4 = m.Env.PyDict_SetItem(m, GZ, nm, dD)
	a = m.M
	if G4 < nr {
		ag = hU
		ah = a9
		ai = dD
		aj = nr
		goto d
	}
	ns = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ns {
		goto bK
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nt
	if nt != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bK:
	nu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nu {
		goto bL
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nv
	if nv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bL:
	jD = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[24])))
	ba = Fn1334(m, Hc, b+48, 2)
	a = m.M
	if ba == 0 {
		d = x
		c = b
		e = 67
		goto a
	}
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[23])))
	hV = 67
	ny = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[22])))
	dE = Fn1335(m, ba, ny)
	a = m.M
	if dE == 0 {
		t = hV
		u = ba
		goto b
	}
	nz = 0
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[2])))
	Hf = m.Env.PyDict_SetItem(m, He, ny, dE)
	a = m.M
	if Hf < nz {
		eI = hV
		eJ = ba
		eK = dE
		eL = nz
		goto w
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nA {
		goto bM
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nB
	if nB != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bM:
	dF = Fn1335(m, ba, nx)
	a = m.M
	if dF == 0 {
		t = hV
		u = ba
		goto b
	}
	nC = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[2])))
	Hi = m.Env.PyDict_SetItem(m, Hh, nx, dF)
	a = m.M
	if Hi < nC {
		ag = hV
		ah = ba
		ai = dF
		aj = nC
		goto d
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nD {
		goto bN
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nE
	if nE != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bN:
	nF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nF {
		goto bO
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nG
	if nG != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bO:
	nH = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hj
	Hk = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[26])))
	b8 = Fn1334(m, Hk, b+48, 1)
	a = m.M
	if b8 == 0 {
		d = 1
		c = b
		e = 68
		goto a
	}
	nI = 68
	Hl = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[25])))
	dG = Fn1335(m, b8, nJ)
	a = m.M
	if dG == 0 {
		t = nI
		u = b8
		goto b
	}
	nK = 0
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[2])))
	Ho = m.Env.PyDict_SetItem(m, Hn, nJ, dG)
	a = m.M
	if Ho < nK {
		ag = nI
		ah = b8
		ai = dG
		aj = nK
		goto d
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nL {
		goto bP
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nM
	if nM != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bP:
	nN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nN {
		goto bQ
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nO
	if nO != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bQ:
	nP = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[28])))
	b9 = Fn1334(m, Hq, b+48, 1)
	a = m.M
	if b9 == 0 {
		d = 1
		c = b
		e = 69
		goto a
	}
	nQ = 69
	Hr = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[27])))
	dH = Fn1335(m, b9, nR)
	a = m.M
	if dH == 0 {
		t = nQ
		u = b9
		goto b
	}
	nS = 0
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[2])))
	Hu = m.Env.PyDict_SetItem(m, Ht, nR, dH)
	a = m.M
	if Hu < nS {
		ag = nQ
		ah = b9
		ai = dH
		aj = nS
		goto d
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nT {
		goto bR
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nU
	if nU != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bR:
	nV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nV {
		goto bS
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nW
	if nW != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bS:
	nX = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[30])))
	ca = Fn1334(m, Hw, b+48, 1)
	a = m.M
	if ca == 0 {
		d = 1
		c = b
		e = 70
		goto a
	}
	nY = 70
	Hx = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[29])))
	dI = Fn1335(m, ca, nZ)
	a = m.M
	if dI == 0 {
		t = nY
		u = ca
		goto b
	}
	n0 = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[2])))
	HA = m.Env.PyDict_SetItem(m, Hz, nZ, dI)
	a = m.M
	if HA < n0 {
		ag = nY
		ah = ca
		ai = dI
		aj = n0
		goto d
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < n1 {
		goto bT
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = n2
	if n2 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bT:
	n3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < n3 {
		goto bU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = n4
	if n4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bU:
	jE = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[33])))
	bb = Fn1334(m, HD, b+48, 2)
	a = m.M
	if bb == 0 {
		d = 1
		c = b
		e = 72
		goto a
	}
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[32])))
	hW = 72
	n7 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[31])))
	dJ = Fn1335(m, bb, n7)
	a = m.M
	if dJ == 0 {
		t = hW
		u = bb
		goto b
	}
	n8 = 0
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[2])))
	HG = m.Env.PyDict_SetItem(m, HF, n7, dJ)
	a = m.M
	if HG < n8 {
		eI = hW
		eJ = bb
		eK = dJ
		eL = n8
		goto w
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < n9 {
		goto bV
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = oa
	if oa != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bV:
	dK = Fn1335(m, bb, n6)
	a = m.M
	if dK == 0 {
		t = hW
		u = bb
		goto b
	}
	ob = 0
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[2])))
	HJ = m.Env.PyDict_SetItem(m, HI, n6, dK)
	a = m.M
	if HJ < ob {
		ag = hW
		ah = bb
		ai = dK
		aj = ob
		goto d
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oc {
		goto bW
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = od
	if od != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bW:
	oe = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oe {
		goto bX
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = of
	if of != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bX:
	og = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[35])))
	cb = Fn1334(m, HL, b+48, 1)
	a = m.M
	if cb == 0 {
		d = 1
		c = b
		e = 74
		goto a
	}
	oh = 74
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[34])))
	dL = Fn1335(m, cb, HN)
	a = m.M
	if dL == 0 {
		t = oh
		u = cb
		goto b
	}
	oi = 0
	oj = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[2])))
	HP = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[36])))
	HQ = m.Env.PyDict_SetItem(m, HO, HP, dL)
	a = m.M
	if HQ < oi {
		ag = oh
		ah = cb
		ai = dL
		aj = oi
		goto d
	}
	ok = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ok {
		goto bY
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = ol
	if ol != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bY:
	om = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < om {
		goto bZ
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = on
	if on != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bZ:
	oo = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HR
	HS = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[38])))
	cc = Fn1334(m, HS, b+48, 1)
	a = m.M
	if cc == 0 {
		d = 1
		c = b
		e = 75
		goto a
	}
	op = 75
	HT = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[37])))
	dM = Fn1335(m, cc, oq)
	a = m.M
	if dM == 0 {
		t = op
		u = cc
		goto b
	}
	or = 0
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[2])))
	HW = m.Env.PyDict_SetItem(m, HV, oq, dM)
	a = m.M
	if HW < or {
		ag = op
		ah = cc
		ai = dM
		aj = or
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < os {
		goto b0
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ot
	if ot != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
b0:
	ou = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ou {
		goto b1
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ov
	if ov != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
b1:
	ow = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HX
	HY = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[40])))
	cd = Fn1334(m, HY, b+48, 1)
	a = m.M
	if cd == 0 {
		d = 1
		c = b
		e = 76
		goto a
	}
	ox = 76
	HZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[39])))
	dN = Fn1335(m, cd, oy)
	a = m.M
	if dN == 0 {
		t = ox
		u = cd
		goto b
	}
	oz = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[2])))
	H2 = m.Env.PyDict_SetItem(m, H1, oy, dN)
	a = m.M
	if H2 < oz {
		ag = ox
		ah = cd
		ai = dN
		aj = oz
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oA {
		goto b2
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oB
	if oB != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
b2:
	oC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oC {
		goto b3
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = oD
	if oD != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
b3:
	oE = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H3
	H4 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[42])))
	ce = Fn1334(m, H4, b+48, 1)
	a = m.M
	if ce == 0 {
		d = 1
		c = b
		e = 77
		goto a
	}
	oF = 77
	H5 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[41])))
	dO = Fn1335(m, ce, oG)
	a = m.M
	if dO == 0 {
		t = oF
		u = ce
		goto b
	}
	oH = 0
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[2])))
	H8 = m.Env.PyDict_SetItem(m, H7, oG, dO)
	a = m.M
	if H8 < oH {
		ag = oF
		ah = ce
		ai = dO
		aj = oH
		goto d
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < oI {
		goto b4
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = oJ
	if oJ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
b4:
	oK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oK {
		goto b5
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = oL
	if oL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b5:
	hX = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H9
	Ia = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[46])))
	aG = Fn1334(m, Ic, b+48, 3)
	a = m.M
	if aG == 0 {
		d = 1
		c = b
		e = 78
		goto a
	}
	jF = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[45])))
	oN = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[44])))
	dP = 78
	oO = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[43])))
	dQ = Fn1335(m, aG, oO)
	a = m.M
	if dQ == 0 {
		t = dP
		u = aG
		goto b
	}
	oP = 0
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[2])))
	If = m.Env.PyDict_SetItem(m, Ie, oO, dQ)
	a = m.M
	if If < oP {
		eI = dP
		eJ = aG
		eK = dQ
		eL = oP
		goto w
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oQ {
		goto b6
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oR
	if oR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
b6:
	dR = Fn1335(m, aG, oN)
	a = m.M
	if dR == 0 {
		t = dP
		u = aG
		goto b
	}
	oS = 0
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[2])))
	Ii = m.Env.PyDict_SetItem(m, Ih, oN, dR)
	a = m.M
	if Ii < oS {
		eI = dP
		eJ = aG
		eK = dR
		eL = oS
		goto w
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oT {
		goto b7
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oU
	if oU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
b7:
	dS = Fn1335(m, aG, oM)
	a = m.M
	if dS == 0 {
		t = dP
		u = aG
		goto b
	}
	oV = 0
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[2])))
	Il = m.Env.PyDict_SetItem(m, Ik, oM, dS)
	a = m.M
	if Il < oV {
		ag = dP
		ah = aG
		ai = dS
		aj = oV
		goto d
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oW {
		goto b8
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oX
	if oX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
b8:
	oY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oY {
		goto b9
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oZ
	if oZ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b9:
	br = m.G1
	VR = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = VT
	Im = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Im
	VU = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = VW
	In = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[54])))
	dT = Fn1334(m, In, b+48, 13)
	a = m.M
	if dT == 0 {
		d = 1
		c = b
		e = 83
		goto a
	}
	cf = m.G1
	VX = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = VZ
	Io = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Io
	V0 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = V2
	jG = 0
ff:
	o0 = *(*int32)(unsafe.Add(a, uint32(b+48+jG)))
	dU = Fn1335(m, dT, o0)
	a = m.M
	if dU == 0 {
		goto bH
	}
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[2])))
	Ir = m.Env.PyDict_SetItem(m, Iq, o0, dU)
	a = m.M
	if Ir < 0 {
		goto bH
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < o1 {
		goto ca
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = o2
	if o2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ca:
	o3 = jG + 4
	if o3 != 52 {
		jG = o3
		goto ff
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < o4 {
		goto cb
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = o5
	if o5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cb:
	o6 = m.G1
	V3 = *(*int64)(unsafe.Add(a, uint32(o6)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V3
	Is = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[56])))
	bc = Fn1334(m, Is, b+48, 2)
	a = m.M
	if bc == 0 {
		d = 1
		c = b
		e = 98
		goto a
	}
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[57])))
	hY = 98
	o9 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[55])))
	dV = Fn1335(m, bc, o9)
	a = m.M
	if dV == 0 {
		t = hY
		u = bc
		goto b
	}
	pa = 0
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[2])))
	Iv = m.Env.PyDict_SetItem(m, Iu, o9, dV)
	a = m.M
	if Iv < pa {
		eI = hY
		eJ = bc
		eK = dV
		eL = pa
		goto w
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pb {
		goto cc
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pc
	if pc != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cc:
	dW = Fn1335(m, bc, o8)
	a = m.M
	if dW == 0 {
		t = hY
		u = bc
		goto b
	}
	pd = 0
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[2])))
	Iy = m.Env.PyDict_SetItem(m, Ix, o8, dW)
	a = m.M
	if Iy < pd {
		ag = hY
		ah = bc
		ai = dW
		aj = pd
		goto d
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pe {
		goto cd
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pf
	if pf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cd:
	pg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pg {
		goto ce
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ph
	if ph != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ce:
	pi = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iz
	IA = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[59])))
	cg = Fn1334(m, IA, b+48, 1)
	a = m.M
	if cg == 0 {
		d = 1
		c = b
		e = 99
		goto a
	}
	pj = 99
	IB = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[58])))
	dX = Fn1335(m, cg, pk)
	a = m.M
	if dX == 0 {
		t = pj
		u = cg
		goto b
	}
	pl = 0
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[2])))
	IE = m.Env.PyDict_SetItem(m, ID, pk, dX)
	a = m.M
	if IE < pl {
		ag = pj
		ah = cg
		ai = dX
		aj = pl
		goto d
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < pm {
		goto cf
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = pn
	if pn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cf:
	po = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < po {
		goto cg
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pp
	if pp != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cg:
	pq = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[61])))
	ch = Fn1334(m, IG, b+48, 1)
	a = m.M
	if ch == 0 {
		d = 1
		c = b
		e = 100
		goto a
	}
	pr = 100
	IH = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[60])))
	dY = Fn1335(m, ch, ps)
	a = m.M
	if dY == 0 {
		t = pr
		u = ch
		goto b
	}
	pt = 0
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[2])))
	IK = m.Env.PyDict_SetItem(m, IJ, ps, dY)
	a = m.M
	if IK < pt {
		ag = pr
		ah = ch
		ai = dY
		aj = pt
		goto d
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pu {
		goto ch
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pv
	if pv != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ch:
	pw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pw {
		goto ci
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = px
	if px != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ci:
	py = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[63])))
	ci = Fn1334(m, IM, b+48, 1)
	a = m.M
	if ci == 0 {
		d = 1
		c = b
		e = 101
		goto a
	}
	pz = 101
	IN = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[62])))
	dZ = Fn1335(m, ci, pA)
	a = m.M
	if dZ == 0 {
		t = pz
		u = ci
		goto b
	}
	pB = 0
	IO = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[2])))
	IQ = m.Env.PyDict_SetItem(m, IP, pA, dZ)
	a = m.M
	if IQ < pB {
		ag = pz
		ah = ci
		ai = dZ
		aj = pB
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pC {
		goto cj
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pD
	if pD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cj:
	pE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pE {
		goto ck
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pF
	if pF != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ck:
	pG = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IR
	IS = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[65])))
	cj = Fn1334(m, IS, b+48, 1)
	a = m.M
	if cj == 0 {
		d = 1
		c = b
		e = 102
		goto a
	}
	pH = 102
	IT = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[64])))
	d0 = Fn1335(m, cj, pI)
	a = m.M
	if d0 == 0 {
		t = pH
		u = cj
		goto b
	}
	pJ = 0
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[2])))
	IW = m.Env.PyDict_SetItem(m, IV, pI, d0)
	a = m.M
	if IW < pJ {
		ag = pH
		ah = cj
		ai = d0
		aj = pJ
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pK {
		goto cl
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pL
	if pL != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
cl:
	pM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pM {
		goto cm
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pN
	if pN != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cm:
	pO = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IX
	IY = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[67])))
	ck = Fn1334(m, IY, b+48, 1)
	a = m.M
	if ck == 0 {
		d = 1
		c = b
		e = 103
		goto a
	}
	pP = 103
	IZ = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[66])))
	d1 = Fn1335(m, ck, pQ)
	a = m.M
	if d1 == 0 {
		t = pP
		u = ck
		goto b
	}
	pR = 0
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[2])))
	I2 = m.Env.PyDict_SetItem(m, I1, pQ, d1)
	a = m.M
	if I2 < pR {
		ag = pP
		ah = ck
		ai = d1
		aj = pR
		goto d
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pS {
		goto cn
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pT
	if pT != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
cn:
	pU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pU {
		goto co
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pV
	if pV != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
co:
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[27])))
	d2 = Fn1336(m, I4)
	a = m.M
	if d2 == 0 {
		goto aX
	}
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[16])))
	fm = Fn1336(m, I6)
	a = m.M
	if fm == 0 {
		bk = 0
		gU = x
		gV = b
		gW = 105
		gX = bk
		gY = bk
		gZ = bk
		g0 = bk
		g1 = bk
		g2 = d2
		g3 = bk
		g4 = bk
		g5 = bk
		g6 = bk
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	d3 = Fn1337(m, d2, b+52, -2147483647)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pW {
		goto cp
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pX
	if pX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cp:
	pY = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pY {
		goto cq
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pZ
	if pZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cq:
	if d3 == 0 {
		goto aX
	}
	hZ = 0
	p0 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[2])))
	I8 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[68])))
	I9 = m.Env.PyDict_SetItem(m, I7, I8, d3)
	a = m.M
	if !(hZ <= I9) {
		gD = 105
		gE = d3
		gF = hZ
		gG = 0
		goto A
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < p1 {
		goto cr
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = p2
	if p2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cr:
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[19])))
	d4 = Fn1336(m, Jb)
	a = m.M
	if d4 == 0 {
		d = 1
		c = b
		e = 108
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	p3 = 108
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		Fb = p3
		Fc = d4
		Fd = hZ
		goto aT
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < p4 {
		goto cs
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = p5
	if p5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cs:
	p6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p6 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = p6 + 1
fg:
	j = Fn1338(m, V)
	a = m.M
	if j == 0 {
		bs = 0
		av = p3
		as = V
		aw = bs
		ax = bs
		ay = bs
		az = hZ
		aA = bs
		aB = bs
		aC = V
		aD = bs
		aE = bs
		aF = bs
		goto f
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p7 {
		goto ct
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = p8
	if p8 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ct:
	p = Fn1339(m, j)
	a = m.M
	if p == 0 {
		bt = 0
		gU = x
		gV = b
		gW = 108
		gX = bt
		gY = bt
		gZ = bt
		g0 = bt
		g1 = bt
		g2 = V
		g3 = bt
		g4 = bt
		g5 = bt
		g6 = j
		goto aa
	}
	p9 = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[69])))
	Jc = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[70])))
	g = Fn1340(m, p, j, qb, qb, Jc, p9)
	a = m.M
	if g == 0 {
		cl = 0
		av = 108
		as = p
		aw = cl
		ax = cl
		ay = p9
		az = cl
		aA = cl
		aB = cl
		aC = V
		aD = cl
		aE = cl
		aF = j
		goto f
	}
	if j == V {
		goto fh
	}
	qc = 0
	Jd = m.G1
	Je = m.Env.PyDict_SetItemString(m, g, Jd+95045, V)
	a = m.M
	if !(qc <= Je) {
		i2 = 108
		i3 = qc
		i4 = V
		goto N
	}
fh:
	qd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qd {
		goto cu
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qe
	if qe != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cu:
	fn = 109
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		eE = fn
		eF = p
		eG = g
		eH = j
		goto x
	}
	qf = 0
	qg = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[34])))
	Jg = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[71])))
	Jh = m.Env.PyDict_SetItem(m, aW, Jf, Jg)
	a = m.M
	if Jh < qf {
		i2 = fn
		i3 = qf
		i4 = aW
		goto N
	}
	qh = 0
	qi = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[72])))
	Jj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[73])))
	Jk = m.Env.PyDict_SetItem(m, aW, Ji, Jj)
	a = m.M
	if Jk < qh {
		i2 = fn
		i3 = qh
		i4 = aW
		goto N
	}
	jH = 0
	fo = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[74])))
	Jm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[70])))
	Jn = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[2])))
	Jo = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[75])))
	bl = Fn1341(m, fo+749168, Jl, jH, Jm, Jn, Jo)
	a = m.M
	if bl == jH {
		i2 = fn
		i3 = jH
		i4 = aW
		goto N
	}
	Jp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = aW
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp + 1
	if fp == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	Jq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Jr = m.G9
	Js = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[76])))
	if Jq != Jr {
		goto fi
	}
	Jt = m.Env.PyDict_SetItem(m, g, qj, bl)
	a = m.M
	qk = Jt
fj:
	ql = 0
	if qk < ql {
		gx = fn
		gy = p
		gz = g
		gA = ql
		gB = bl
		gC = j
		goto B
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < qm {
		goto cv
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = qn
	if qn != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cv:
	h0 = 112
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		eE = h0
		eF = p
		eG = g
		eH = j
		goto x
	}
	qo = 0
	qp = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[72])))
	Jw = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[71])))
	Jx = m.Env.PyDict_SetItem(m, bu, Jv, Jw)
	a = m.M
	if Jx < qo {
		Er = qo
		goto a1
	}
	jI = 0
	fq = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[77])))
	Jz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[70])))
	JA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	JB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[78])))
	cm = Fn1341(m, fq+749184, Jy, jI, Jz, JA, JB)
	a = m.M
	if cm == jI {
		Er = jI
		goto a1
	}
	JC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = bu
	fr = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fr {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fr + 1
	if fr == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ap:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qq
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	cn = Fn1337(m, JE, b+52, -2147483647)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qr {
		goto cw
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qs
	if qs != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cw:
	if cn == 0 {
		iV = h0
		iW = p
		iX = g
		iY = qq
		iZ = j
		goto O
	}
	JF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	JG = m.G9
	JH = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[34])))
	if JF != JG {
		goto fk
	}
	JI = m.Env.PyDict_SetItem(m, g, qt, cn)
	a = m.M
	qu = JI
fl:
	qv = 0
	if qu < qv {
		gx = h0
		gy = p
		gz = g
		gA = qv
		gB = cn
		gC = j
		goto B
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qw {
		goto cx
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qx
	if qx != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cx:
	jJ = 0
	qy = 117
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[20])))
	co = Fn1336(m, JL)
	a = m.M
	if co == jJ {
		iV = qy
		iW = p
		iX = g
		iY = jJ
		iZ = j
		goto O
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto fm
	}
	qz = 0
	lJ = 116
	lK = p
	lL = co
	lM = g
	lN = jJ
	lO = qz
	lP = qz
	lQ = j
	goto ae
fi:
	Ju = m.Env.PyObject_SetItem(m, g, qj, bl)
	a = m.M
	qk = Ju
	goto fj
fk:
	JJ = m.Env.PyObject_SetItem(m, g, qt, cn)
	a = m.M
	qu = JJ
	goto fl
fm:
	qA = 0
	qB = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[72])))
	JN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[80])))
	JO = m.Env.PyDict_SetItem(m, bv, JM, JN)
	a = m.M
	if JO < qA {
		Eo = qA
		goto a2
	}
	jK = 0
	fs = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[81])))
	JQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[70])))
	JR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[2])))
	JS = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[82])))
	cp = Fn1341(m, fs+749200, JP, jK, JQ, JR, JS)
	a = m.M
	if cp == jK {
		Eo = jK
		goto a2
	}
	JT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = bv
	ft = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ft {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft + 1
	if ft == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	fu = Fn1337(m, co, b+52, -2147483647)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qC {
		goto cy
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qD
	if qD != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cy:
	qE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qE {
		goto cz
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qF
	if qF != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cz:
	if fu == 0 {
		eE = qy
		eF = p
		eG = g
		eH = j
		goto x
	}
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qG
	JU = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu
	cq = Fn1337(m, JV, b+52, -2147483647)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qH {
		goto cA
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qI
	if qI != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cA:
	if cq == 0 {
		iV = 116
		iW = p
		iX = g
		iY = qG
		iZ = j
		goto O
	}
	JW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	JX = m.G9
	JY = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[83])))
	if JW != JX {
		goto fn
	}
	JZ = m.Env.PyDict_SetItem(m, g, qJ, cq)
	a = m.M
	qK = JZ
fo:
	qL = 0
	if qL <= qK {
		goto fp
	}
	gx = 116
	gy = p
	gz = g
	gA = qL
	gB = cq
	gC = j
	goto B
fn:
	J0 = m.Env.PyObject_SetItem(m, g, qJ, cq)
	a = m.M
	qK = J0
	goto fo
fp:
	qM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qM {
		goto cB
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qN
	if qN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cB:
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[69])))
	cr = Fn1342(m, p, J2, j, g)
	a = m.M
	if cr == 0 {
		ED = 108
		EE = p
		EF = g
		EG = 0
		EH = j
		goto aZ
	}
	J3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	qO = 0
	qP = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[2])))
	J5 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[69])))
	J6 = m.Env.PyDict_SetItem(m, J4, J5, cr)
	a = m.M
	if !(qO <= J6) {
		gx = 108
		gy = p
		gz = g
		gA = qO
		gB = cr
		gC = j
		goto B
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qQ {
		goto cC
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qR
	if qR != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cC:
	qS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qS {
		goto cD
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qT
	if qT != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cD:
	qU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < qU {
		goto cE
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = qV
	if qV != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cE:
	qW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qW {
		goto cF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qX
	if qX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cF:
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[69])))
	d5 = Fn1336(m, J8)
	a = m.M
	if d5 == 0 {
		d = 1
		c = b
		e = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W == 0 {
		Em = 122
		En = d5
		goto a3
	}
	qY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qY {
		goto cG
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qZ
	if qZ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cG:
	q0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q0 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = q0 + 1
fq:
	h1 = 122
	S = Fn1338(m, W)
	a = m.M
	if S == 0 {
		cs = 0
		l8 = h1
		l9 = W
		ma = cs
		mb = cs
		mc = cs
		md = cs
		me = cs
		mf = cs
		mg = cs
		mh = W
		goto ab
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q1 {
		goto cH
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = q2
	if q2 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cH:
	jL = 0
	ao = Fn1339(m, S)
	a = m.M
	if ao == jL {
		eI = h1
		eJ = W
		eK = S
		eL = jL
		goto w
	}
	jM = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[84])))
	J9 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[70])))
	Ka = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[85])))
	n = Fn1340(m, ao, S, q3, q3, J9, Ka)
	a = m.M
	if n == 0 {
		iV = h1
		iW = W
		iX = S
		iY = jL
		iZ = ao
		goto O
	}
	if S == W {
		goto fr
	}
	q4 = 0
	Kb = m.G1
	Kc = m.Env.PyDict_SetItemString(m, n, Kb+95045, W)
	a = m.M
	if Kc < q4 {
		gx = h1
		gy = W
		gz = S
		gA = q4
		gB = n
		gC = ao
		goto B
	}
fr:
	q5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q5 {
		goto cI
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = q6
	if q6 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cI:
	q7 = 0
	aX = m.Env.PyList_New(m, q7)
	a = m.M
	if aX == 0 {
		iF = 122
		iG = S
		iH = q7
		iI = n
		iJ = ao
		goto R
	}
	jN = 130
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		lz = jN
		goto ah
	}
	q8 = 0
	q9 = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[34])))
	Ke = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[71])))
	Kf = m.Env.PyDict_SetItem(m, bd, Kd, Ke)
	a = m.M
	if Kf < q8 {
		iE = q8
		goto S
	}
	ra = 0
	rb = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[83])))
	Kh = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[80])))
	Ki = m.Env.PyDict_SetItem(m, bd, Kg, Kh)
	a = m.M
	if Ki < ra {
		iE = ra
		goto S
	}
	rc = 0
	rd = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[72])))
	Kk = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[73])))
	Kl = m.Env.PyDict_SetItem(m, bd, Kj, Kk)
	a = m.M
	if Kl < rc {
		iE = rc
		goto S
	}
	jO = 0
	fv = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[86])))
	Kn = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[70])))
	Ko = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[2])))
	Kp = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[87])))
	aY = Fn1341(m, fv+749216, Km, jO, Kn, Ko, Kp)
	a = m.M
	if aY == jO {
		iE = jO
		goto S
	}
	Kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	Kr = m.Env.PyList_Append(m, aX, aY)
	a = m.M
	Ks = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = jP
	re = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < re {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = re + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = bd
	fw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fw + 1
	if fw == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ar:
	Kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Ku = m.G9
	Kv = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[76])))
	if Kt != Ku {
		goto ft
	}
	Kw = m.Env.PyDict_SetItem(m, n, rf, aY)
	a = m.M
	rg = Kw
fu:
	rh = 0
	if rh <= rg {
		goto fv
	}
	fx = 0
	av = jN
	as = aX
	aw = fx
	ax = S
	ay = fx
	az = fx
	aA = fx
	aB = aY
	aC = fx
	aD = rh
	aE = n
	aF = ao
	goto f
ft:
	Kx = m.Env.PyObject_SetItem(m, n, rf, aY)
	a = m.M
	rg = Kx
	goto fu
fv:
	ri = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ri {
		goto cJ
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rj
	if rj != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cJ:
	h2 = 138
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		lz = h2
		goto ah
	}
	rk = 0
	rl = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[72])))
	Kz = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[80])))
	KA = m.Env.PyDict_SetItem(m, bw, Ky, Kz)
	a = m.M
	if KA < rk {
		DW = rk
		goto a8
	}
	jQ = 0
	fy = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[89])))
	KC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[70])))
	KD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[2])))
	KE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[90])))
	ct = Fn1341(m, fy+749232, KB, jQ, KC, KD, KE)
	a = m.M
	if ct == jQ {
		DW = jQ
		goto a8
	}
	KF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = bw
	fz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz + 1
	if fz == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
as:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	cu = Fn1337(m, KH, b+52, -2147483647)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < rn {
		goto cK
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ro
	if ro != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cK:
	if cu == 0 {
		DT = h2
		DU = rm
		goto a9
	}
	KI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	KJ = m.G9
	KK = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[83])))
	if KI != KJ {
		goto fw
	}
	KL = m.Env.PyDict_SetItem(m, n, rp, cu)
	a = m.M
	rq = KL
fx:
	rr = 0
	if rq < rr {
		DQ = h2
		DR = cu
		DS = rr
		goto ba
	}
	rs = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < rs {
		goto cL
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = rt
	if rt != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cL:
	h3 = 142
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		lz = h3
		goto ah
	}
	ru = 0
	rv = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[72])))
	KO = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[91])))
	KP = m.Env.PyDict_SetItem(m, bx, KN, KO)
	a = m.M
	if KP < ru {
		DP = ru
		goto bb
	}
	jR = 0
	fA = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[92])))
	KR = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[70])))
	KS = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[2])))
	KT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[93])))
	cv = Fn1341(m, fA+749248, KQ, jR, KR, KS, KT)
	a = m.M
	if cv == jR {
		DP = jR
		goto bb
	}
	KU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = bx
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fB + 1
	if fB == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fB
	if fB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rw
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	cw = Fn1337(m, KW, b+52, -2147483647)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rx {
		goto cM
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ry
	if ry != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cM:
	if cw == 0 {
		DT = h3
		DU = rw
		goto a9
	}
	KX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	KY = m.G9
	KZ = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[94])))
	if KX != KY {
		goto fy
	}
	K0 = m.Env.PyDict_SetItem(m, n, rz, cw)
	a = m.M
	rA = K0
fz:
	rB = 0
	if rA < rB {
		DQ = h3
		DR = cw
		DS = rB
		goto ba
	}
	rC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rC {
		goto cN
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = rD
	if rD != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cN:
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[84])))
	by = Fn1342(m, ao, K3, S, n)
	a = m.M
	if by != 0 {
		goto fA
	}
	DY = 122
	DZ = 0
	goto a7
fw:
	KM = m.Env.PyObject_SetItem(m, n, rp, cu)
	a = m.M
	rq = KM
	goto fx
fy:
	K1 = m.Env.PyObject_SetItem(m, n, rz, cw)
	a = m.M
	rA = K1
	goto fz
fA:
	K4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Fn1343(m, aX, by)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rE {
		goto cO
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rF
	if rF != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cO:
	rG = 0
	rH = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[2])))
	K6 = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[84])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, by)
	a = m.M
	if !(rG <= K7) {
		ew = 122
		ex = S
		ey = by
		ez = rG
		eA = 0
		eB = n
		eC = ao
		goto y
	}
	rI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rI {
		goto cP
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rJ
	if rJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cP:
	rK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rK {
		goto cQ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = rL
	if rL != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cQ:
	rM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rM {
		goto cR
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rN
	if rN != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cR:
	rO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < rO {
		goto cS
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = rP
	if rP != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cS:
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[23])))
	cx = Fn1336(m, K9)
	a = m.M
	if cx == 0 {
		d = 1
		c = b
		e = 149
		goto a
	}
	rQ = 149
	rR = 0
	La = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[84])))
	d6 = Fn1336(m, Lb)
	a = m.M
	if d6 == 0 {
		jS = 0
		lA = rQ
		lB = cx
		lC = jS
		lD = rR
		lE = jS
		lF = jS
		goto ag
	}
	d7 = Fn1344(m, cx, d6)
	a = m.M
	if d7 == 0 {
		rS = 0
		lA = rQ
		lB = cx
		lC = rS
		lD = rR
		lE = rS
		lF = d6
		goto ag
	}
	rT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < rT {
		goto cT
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = rU
	if rU != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cT:
	rV = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < rV {
		goto cU
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = rW
	if rW != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cU:
	d8 = Fn1345(m, d7)
	a = m.M
	if d8 != 0 {
		goto fB
	}
	fC = 0
	uM = 149
	uN = fC
	uO = fC
	uP = fC
	uQ = fC
	uR = fC
	uS = d7
fC:
	uT = 0
	eY = x
	eZ = b
	e0 = uM
	e1 = uN
	e2 = uO
	e3 = uP
	e4 = uQ
	e5 = uT
	e6 = uR
	e7 = uT
	e8 = uS
	goto I
fD:
	uU = 247
	j8 = 0
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[95])))
	Nu = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[70])))
	ar = Fn1340(m, aK, an, uW, uW, Nu, j8)
	a = m.M
	if ar == j8 {
		Df = uU
		Dg = an
		Dh = j8
		Di = aa
		Dj = aK
		goto bh
	}
	if an == aa {
		goto fE
	}
	uX = 0
	Nv = m.G1
	Nw = m.Env.PyDict_SetItemString(m, ar, Nv+95045, aa)
	a = m.M
	if Nw < uX {
		iy = uU
		iz = an
		iA = ar
		iB = uX
		iC = aa
		iD = aK
		goto T
	}
fE:
	uY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uY {
		goto cV
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uZ
	if uZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	u0 = 248
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL != 0 {
		goto fF
	}
	u1 = 0
	iO = u0
	iP = an
	iQ = ar
	iR = u1
	iS = u1
	iT = aK
	goto P
fB:
	rX = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < rX {
		goto cW
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = rY
	if rY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cW:
	h4 = 0
	rZ = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[2])))
	Ld = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[96])))
	Le = m.Env.PyDict_SetItem(m, Lc, Ld, d8)
	a = m.M
	if !(h4 <= Le) {
		iK = 149
		iL = h4
		iM = 0
		iN = d8
		goto Q
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < r0 {
		goto cX
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = r1
	if r1 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
cX:
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[25])))
	d9 = Fn1336(m, Lg)
	a = m.M
	if d9 == 0 {
		d = 1
		c = b
		e = 152
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	r2 = 152
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		iK = r2
		iL = h4
		iM = 0
		iN = d9
		goto Q
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < r3 {
		goto cY
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = r4
	if r4 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
cY:
	r5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < r5 {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = r5 + 1
fG:
	T = Fn1338(m, X)
	a = m.M
	if T == 0 {
		iK = r2
		iL = h4
		iM = X
		iN = X
		goto Q
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < r6 {
		goto cZ
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = r7
	if r7 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cZ:
	fD = 152
	jT = 0
	ap = Fn1339(m, T)
	a = m.M
	if ap == jT {
		Ds = fD
		Dt = T
		Du = jT
		Dv = X
		goto be
	}
	jU = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[97])))
	Lh = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[70])))
	Li = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[98])))
	h = Fn1340(m, ap, T, r8, r8, Lh, Li)
	a = m.M
	if h == 0 {
		ls = fD
		lt = T
		lu = 0
		lv = jT
		lw = X
		lx = ap
		goto ai
	}
	if T == X {
		goto fH
	}
	r9 = 0
	Lj = m.G1
	Lk = m.Env.PyDict_SetItemString(m, h, Lj+95045, X)
	a = m.M
	if Lk < r9 {
		a3 = fD
		a4 = T
		a5 = h
		a6 = r9
		a7 = X
		a8 = ap
		goto k
	}
fH:
	sa = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < sa {
		goto c0
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = sb
	if sb != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c0:
	Ll = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Lm = m.G9
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[8])))
	se = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[99])))
	if Ll != Lm {
		goto fI
	}
	Ln = m.Env.PyDict_SetItem(m, h, se, sd)
	a = m.M
	sf = Ln
fJ:
	sg = 0
	if sg <= sf {
		goto fK
	}
	bS = 161
	bT = T
	bU = h
	bV = sg
	bW = ap
	goto n
fI:
	Lo = m.Env.PyObject_SetItem(m, h, se, sd)
	a = m.M
	sf = Lo
	goto fJ
fK:
	Lp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Lq = m.G9
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[9])))
	sj = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[100])))
	if Lp != Lq {
		goto fL
	}
	Lr = m.Env.PyDict_SetItem(m, h, sj, si)
	a = m.M
	sk = Lr
fM:
	sl = 0
	if sl <= sk {
		goto fN
	}
	bS = 165
	bT = T
	bU = h
	bV = sl
	bW = ap
	goto n
fL:
	Ls = m.Env.PyObject_SetItem(m, h, sj, si)
	a = m.M
	sk = Ls
	goto fM
fN:
	Lt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Lu = m.G9
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[10])))
	so = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[101])))
	if Lt != Lu {
		goto fO
	}
	Lv = m.Env.PyDict_SetItem(m, h, so, sn)
	a = m.M
	sp = Lv
fP:
	sq = 0
	if sq <= sp {
		goto fQ
	}
	bS = 168
	bT = T
	bU = h
	bV = sq
	bW = ap
	goto n
fO:
	Lw = m.Env.PyObject_SetItem(m, h, so, sn)
	a = m.M
	sp = Lw
	goto fP
fQ:
	Lx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ly = m.G9
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[11])))
	st = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[102])))
	if Lx != Ly {
		goto fR
	}
	Lz = m.Env.PyDict_SetItem(m, h, st, ss)
	a = m.M
	su = Lz
fS:
	sv = 0
	if sv <= su {
		goto fT
	}
	bS = 173
	bT = T
	bU = h
	bV = sv
	bW = ap
	goto n
fR:
	LA = m.Env.PyObject_SetItem(m, h, st, ss)
	a = m.M
	su = LA
	goto fS
fT:
	LB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	LC = m.G9
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[12])))
	sy = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[103])))
	if LB != LC {
		goto fU
	}
	LD = m.Env.PyDict_SetItem(m, h, sy, sx)
	a = m.M
	sz = LD
fV:
	jV = 0
	if jV <= sz {
		goto fW
	}
	bS = 178
	bT = T
	bU = h
	bV = jV
	bW = ap
	goto n
fU:
	LE = m.Env.PyObject_SetItem(m, h, sy, sx)
	a = m.M
	sz = LE
	goto fV
fW:
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[97])))
	cy = Fn1342(m, ap, LG, T, h)
	a = m.M
	if cy == 0 {
		bS = fD
		bT = T
		bU = h
		bV = jV
		bW = ap
		goto n
	}
	LH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	sA = 0
	sB = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[2])))
	LJ = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[97])))
	LK = m.Env.PyDict_SetItem(m, LI, LJ, cy)
	a = m.M
	if LK < sA {
		a3 = fD
		a4 = T
		a5 = h
		a6 = sA
		a7 = cy
		a8 = ap
		goto k
	}
	sC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sC {
		goto c1
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = sD
	if sD != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
c1:
	sE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sE {
		goto c2
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = sF
	if sF != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c2:
	sG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sG {
		goto c3
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sH
	if sH != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c3:
	sI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < sI {
		goto c4
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = sJ
	if sJ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c4:
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[60])))
	ea = Fn1336(m, LM)
	a = m.M
	if ea == 0 {
		d = 1
		c = b
		e = 181
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	sK = 181
	sL = 0
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		sM = 0
		iF = sK
		iG = ea
		iH = sM
		iI = sL
		iJ = sM
		goto R
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < sN {
		goto c5
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = sO
	if sO != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
c5:
	sP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < sP {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = sP + 1
fX:
	ak = Fn1338(m, Y)
	a = m.M
	if ak == 0 {
		iF = sK
		iG = Y
		iH = 0
		iI = sL
		iJ = Y
		goto R
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < sQ {
		goto c6
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = sR
	if sR != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c6:
	aH = Fn1339(m, ak)
	a = m.M
	if aH == 0 {
		sS = 0
		gs = 181
		gt = ak
		gu = sS
		gv = sS
		gw = Y
		goto C
	}
	sT = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[104])))
	LN = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[70])))
	al = Fn1340(m, aH, ak, sV, sV, LN, sT)
	a = m.M
	if al == 0 {
		sW = 0
		Dn = sW
		Do = sT
		Dp = sW
		Dq = Y
		goto bf
	}
	if ak == Y {
		goto fY
	}
	sX = 0
	LO = m.G1
	LP = m.Env.PyDict_SetItemString(m, al, LO+95045, Y)
	a = m.M
	if LP < sX {
		Dl = sX
		Dm = Y
		goto bg
	}
fY:
	sY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < sY {
		goto c7
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = sZ
	if sZ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c7:
	fE = 182
	s0 = 0
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[20])))
	cz = Fn1336(m, LR)
	a = m.M
	if cz == 0 {
		s1 = 0
		ew = fE
		ex = aH
		ey = ak
		ez = s1
		eA = s1
		eB = al
		eC = s0
		goto y
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		s2 = 0
		da = fE
		db = cz
		dc = aH
		dd = ak
		de = s2
		df = s2
		dg = al
		dh = s0
		goto p
	}
	s3 = 0
	s4 = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[105])))
	LT = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[106])))
	LU = m.Env.PyDict_SetItem(m, aI, LS, LT)
	a = m.M
	if LU < s3 {
		c9 = s3
		goto q
	}
	s5 = 0
	s6 = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[107])))
	LW = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[108])))
	LX = m.Env.PyDict_SetItem(m, aI, LV, LW)
	a = m.M
	if LX < s5 {
		c9 = s5
		goto q
	}
	s7 = 0
	s8 = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[109])))
	LZ = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[108])))
	L0 = m.Env.PyDict_SetItem(m, aI, LY, LZ)
	a = m.M
	if L0 < s7 {
		c9 = s7
		goto q
	}
	s9 = 0
	ta = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[83])))
	L5 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[80])))
	L7 = m.Env.PyDict_SetItem(m, aI, L3, L5)
	a = m.M
	if L7 < s9 {
		c9 = s9
		goto q
	}
	tb = 0
	tc = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[110])))
	Mb = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[31])))
	Mc = m.Env.PyDict_SetItem(m, aI, Ma, Mb)
	a = m.M
	if Mc < tb {
		c9 = tb
		goto q
	}
	td = 0
	te = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[72])))
	Me = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[111])))
	Mf = m.Env.PyDict_SetItem(m, aI, Md, Me)
	a = m.M
	if Mf < td {
		c9 = td
		goto q
	}
	jW = 0
	fF = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[112])))
	Mh = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[70])))
	Mi = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[2])))
	Mj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[113])))
	bz = Fn1341(m, fF+749264, Mg, jW, Mh, Mi, Mj)
	a = m.M
	if bz == jW {
		c9 = jW
		goto q
	}
	Mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Ml = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(bz)+64)) = jX
	tf = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < tf {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = tf + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = aI
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fG + 1
	if fG == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fG
	if fG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	cA = Fn1337(m, cz, b+52, -2147483647)
	a = m.M
	tg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < tg {
		goto c8
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = th
	if th != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c8:
	ti = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ti {
		goto c9
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = tj
	if tj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
c9:
	if cA == 0 {
		jY = 0
		ew = fE
		ex = aH
		ey = ak
		ez = jY
		eA = jY
		eB = al
		eC = jY
		goto y
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Mn = m.G9
	Mo = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[115])))
	if Mm != Mn {
		goto f0
	}
	Mp = m.Env.PyDict_SetItem(m, al, tk, cA)
	a = m.M
	tl = Mp
f1:
	tm = 0
	if tl < tm {
		a3 = fE
		a4 = aH
		a5 = ak
		a6 = tm
		a7 = al
		a8 = cA
		goto k
	}
	tn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < tn {
		goto da
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = to
	if to != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
da:
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[104])))
	cB = Fn1342(m, aH, Ms, ak, al)
	a = m.M
	if cB != 0 {
		goto f2
	}
	bA = 0
	F = 181
	G = bA
	H = aH
	I = bA
	J = bA
	K = bA
	L = ak
	N = bA
	O = bA
	P = bA
	Q = al
	R = bA
	goto c
f0:
	Mq = m.Env.PyObject_SetItem(m, al, tk, cA)
	a = m.M
	tl = Mq
	goto f1
f2:
	Mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	tp = 0
	tq = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[2])))
	Mv = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[104])))
	Mw = m.Env.PyDict_SetItem(m, Mu, Mv, cB)
	a = m.M
	if Mw < tp {
		Dl = tp
		Dm = cB
		goto bg
	}
	tr = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tr {
		goto db
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ts
	if ts != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
db:
	tt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < tt {
		goto dc
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = tu
	if tu != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dc:
	tv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < tv {
		goto dd
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = tw
	if tw != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dd:
	tx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < tx {
		goto de
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ty
	if ty != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
de:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[104])))
	eb = Fn1336(m, My)
	a = m.M
	if eb == 0 {
		d = 1
		c = b
		e = 221
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eb
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		fH = 0
		e9 = x
		fa = b
		fb = 221
		fc = fH
		fd = fH
		fe = fH
		ff = fH
		fg = eb
		fh = fH
		goto G
	}
	tz = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < tz {
		goto df
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = tA
	if tA != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
df:
	tB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tB {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = tB + 1
f3:
	h5 = 221
	q = Fn1338(m, Z)
	a = m.M
	if q == 0 {
		h6 = 0
		ew = h5
		ex = Z
		ey = Z
		ez = h6
		eA = h6
		eB = h6
		eC = h6
		goto y
	}
	tC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tC {
		goto dg
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tD
	if tD != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dg:
	jZ = 0
	B = Fn1339(m, q)
	a = m.M
	if B == jZ {
		Ds = h5
		Dt = Z
		Du = jZ
		Dv = q
		goto be
	}
	j0 = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[116])))
	Mz = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[70])))
	MA = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[117])))
	v = Fn1340(m, B, q, tE, tE, Mz, MA)
	a = m.M
	if v == 0 {
		tF = 0
		ll = h5
		lm = Z
		ln = B
		lo = tF
		lp = jZ
		lq = q
		lr = tF
		goto aj
	}
	if q == Z {
		goto f4
	}
	tG = 0
	MB = m.G1
	MC = m.Env.PyDict_SetItemString(m, v, MB+95045, Z)
	a = m.M
	if MC < tG {
		a3 = h5
		a4 = Z
		a5 = B
		a6 = tG
		a7 = q
		a8 = v
		goto k
	}
f4:
	tH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tH {
		goto dh
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tI
	if tI != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dh:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		gs = 227
		gt = B
		gu = 0
		gv = q
		gw = v
		goto C
	}
	tJ = 0
	cC = 227
	tK = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[105])))
	ME = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[106])))
	MF = m.Env.PyDict_SetItem(m, C, MD, ME)
	a = m.M
	if MF < tJ {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tJ
		a7 = q
		a8 = v
		goto k
	}
	tL = 0
	tM = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[107])))
	MH = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[108])))
	MI = m.Env.PyDict_SetItem(m, C, MG, MH)
	a = m.M
	if MI < tL {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tL
		a7 = q
		a8 = v
		goto k
	}
	tN = 0
	tO = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[109])))
	MK = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[108])))
	ML = m.Env.PyDict_SetItem(m, C, MJ, MK)
	a = m.M
	if ML < tN {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tN
		a7 = q
		a8 = v
		goto k
	}
	tP = 0
	tQ = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[83])))
	MN = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[80])))
	MO = m.Env.PyDict_SetItem(m, C, MM, MN)
	a = m.M
	if MO < tP {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tP
		a7 = q
		a8 = v
		goto k
	}
	tR = 0
	tS = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[110])))
	MQ = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[31])))
	MR = m.Env.PyDict_SetItem(m, C, MP, MQ)
	a = m.M
	if MR < tR {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tR
		a7 = q
		a8 = v
		goto k
	}
	tT = 0
	tU = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[72])))
	MT = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[111])))
	MU = m.Env.PyDict_SetItem(m, C, MS, MT)
	a = m.M
	if MU < tT {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tT
		a7 = q
		a8 = v
		goto k
	}
	j1 = 0
	fI = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[118])))
	MW = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[70])))
	MX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[2])))
	MY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[119])))
	be = Fn1341(m, fI+749280, MV, j1, MW, MX, MY)
	a = m.M
	if be == j1 {
		a3 = cC
		a4 = C
		a5 = B
		a6 = j1
		a7 = q
		a8 = v
		goto k
	}
	MZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	M0 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = j2
	tV = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < tV {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = tV + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = C
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fJ + 1
	if fJ == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	M1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	M2 = m.G9
	M3 = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[115])))
	if M1 != M2 {
		goto f6
	}
	M4 = m.Env.PyDict_SetItem(m, v, tW, be)
	a = m.M
	tX = M4
f7:
	tY = 0
	if tY <= tX {
		goto f8
	}
	iO = 227
	iP = be
	iQ = B
	iR = tY
	iS = q
	iT = v
	goto P
f6:
	M5 = m.Env.PyObject_SetItem(m, v, tW, be)
	a = m.M
	tX = M5
	goto f7
f8:
	tZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < tZ {
		goto di
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = t0
	if t0 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
di:
	t1 = 221
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[116])))
	cD = Fn1342(m, B, M7, q, v)
	a = m.M
	if cD == 0 {
		gs = t1
		gt = B
		gu = 0
		gv = q
		gw = v
		goto C
	}
	M8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	t2 = 0
	t3 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[2])))
	Na = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[116])))
	Nb = m.Env.PyDict_SetItem(m, M9, Na, cD)
	a = m.M
	if !(t2 <= Nb) {
		c2 = t1
		c3 = cD
		c4 = B
		c5 = t2
		c6 = 0
		c7 = q
		c8 = v
		goto r
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < t4 {
		goto dj
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = t5
	if t5 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dj:
	t6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < t6 {
		goto dk
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = t7
	if t7 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dk:
	t8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < t8 {
		goto dl
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = t9
	if t9 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dl:
	ua = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ua {
		goto dm
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ub
	if ub != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
dm:
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[116])))
	ec = Fn1336(m, Nd)
	a = m.M
	if ec == 0 {
		d = 1
		c = b
		e = 240
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	uc = 0
	ud = 240
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		ed = 0
		eY = x
		eZ = b
		e0 = ud
		e1 = ed
		e2 = ed
		e3 = ed
		e4 = ed
		e5 = ed
		e6 = uc
		e7 = ed
		e8 = ec
		goto I
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ue {
		goto dn
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = uf
	if uf != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
dn:
	ug = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ug {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ug + 1
f9:
	aq = Fn1338(m, am)
	a = m.M
	if aq == 0 {
		fK = 0
		eY = x
		eZ = b
		e0 = ud
		e1 = fK
		e2 = fK
		e3 = fK
		e4 = fK
		e5 = am
		e6 = uc
		e7 = fK
		e8 = am
		goto I
	}
	uh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < uh {
		goto do
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ui
	if ui != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
do:
	j3 = 240
	aJ = Fn1339(m, aq)
	a = m.M
	if aJ != 0 {
		goto ga
	}
	uk = 0
gb:
	ld = j3
	le = am
	lf = 0
	lg = 0
	lh = uk
	li = aq
	goto ak
gc:
	if aq == am {
		goto dp
	}
	ul = 0
	Ng = m.G1
	Nh = m.Env.PyDict_SetItemString(m, aR, Ng+95045, am)
	a = m.M
	if ul <= Nh {
		goto dp
	}
	c2 = j3
	c3 = aR
	c4 = am
	c5 = ul
	c6 = 0
	c7 = aJ
	c8 = aq
	goto r
ga:
	j4 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[120])))
	Ne = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[70])))
	Nf = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[117])))
	aR = Fn1340(m, aJ, aq, uj, uj, Ne, Nf)
	a = m.M
	if aR != 0 {
		goto gc
	}
	uk = aJ
	goto gb
dp:
	um = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < um {
		goto dq
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = un
	if un != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dq:
	j5 = 0
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[120])))
	bf = Fn1342(m, aJ, Nj, aq, aR)
	a = m.M
	if bf == j5 {
		Df = j3
		Dg = aR
		Dh = j5
		Di = aJ
		Dj = aq
		goto bh
	}
	Nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	j6 = 239
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[32])))
	fL = Fn1336(m, Nm)
	a = m.M
	if fL == 0 {
		iy = j6
		iz = aR
		iA = bf
		iB = j5
		iC = aJ
		iD = aq
		goto T
	}
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = No
	fM = Fn1337(m, fL, b+52, -2147483647)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < up {
		goto dr
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = uq
	if uq != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
dr:
	if fM == 0 {
		iy = j6
		iz = aR
		iA = bf
		iB = uo
		iC = aJ
		iD = aq
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	ur = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ur
	ee = Fn1337(m, fM, b+52, -2147483647)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < us {
		goto ds
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = ut
	if ut != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
ds:
	if ee == 0 {
		iy = j6
		iz = aR
		iA = bf
		iB = ur
		iC = aJ
		iD = aq
		goto T
	}
	uu = 0
	uv = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[2])))
	Nq = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[120])))
	Nr = m.Env.PyDict_SetItem(m, Np, Nq, ee)
	a = m.M
	if !(uu <= Nr) {
		da = 240
		db = aR
		dc = ee
		dd = bf
		de = uu
		df = 0
		dg = aJ
		dh = aq
		goto p
	}
	uw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < uw {
		goto dt
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ux
	if ux != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
dt:
	uy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < uy {
		goto du
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = uz
	if uz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
du:
	uA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < uA {
		goto dv
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uB
	if uB != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dv:
	uC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < uC {
		goto dw
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = uD
	if uD != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dw:
	uE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < uE {
		goto dx
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uF
	if uF != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dx:
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[104])))
	ef = Fn1336(m, Nt)
	a = m.M
	if ef == 0 {
		d = 1
		c = b
		e = 247
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	uG = 247
	j7 = 0
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == j7 {
		cZ = uG
		c0 = j7
		c1 = ef
		goto s
	}
	uH = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < uH {
		goto dy
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = uI
	if uI != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dy:
	uJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uJ {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = uJ + 1
gd:
	an = Fn1338(m, aa)
	a = m.M
	if an == 0 {
		Da = uG
		Db = j7
		Dc = aa
		Dd = aa
		goto bi
	}
	uK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uK {
		goto dz
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uL
	if uL != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dz:
	aK = Fn1339(m, an)
	a = m.M
	if aK != 0 {
		goto fD
	}
	h7 = 0
	uM = 247
	uN = an
	uO = h7
	uP = h7
	uQ = h7
	uR = h7
	uS = aa
	goto fC
fF:
	u2 = 0
	u3 = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[105])))
	Ny = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[106])))
	Nz = m.Env.PyDict_SetItem(m, aL, Nx, Ny)
	a = m.M
	if Nz < u2 {
		cY = u2
		goto t
	}
	u4 = 0
	u5 = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[107])))
	NB = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[108])))
	NC = m.Env.PyDict_SetItem(m, aL, NA, NB)
	a = m.M
	if NC < u4 {
		cY = u4
		goto t
	}
	u6 = 0
	u7 = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[109])))
	NE = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[108])))
	NF = m.Env.PyDict_SetItem(m, aL, ND, NE)
	a = m.M
	if NF < u6 {
		cY = u6
		goto t
	}
	u8 = 0
	u9 = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[83])))
	NH = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[80])))
	NI = m.Env.PyDict_SetItem(m, aL, NG, NH)
	a = m.M
	if NI < u8 {
		cY = u8
		goto t
	}
	va = 0
	vb = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[110])))
	NK = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[31])))
	NL = m.Env.PyDict_SetItem(m, aL, NJ, NK)
	a = m.M
	if NL < va {
		cY = va
		goto t
	}
	vc = 0
	vd = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[72])))
	NN = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[111])))
	NO = m.Env.PyDict_SetItem(m, aL, NM, NN)
	a = m.M
	if NO < vc {
		cY = vc
		goto t
	}
	j9 = 0
	fN = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[122])))
	NQ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[70])))
	NR = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[2])))
	NS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[123])))
	bg = Fn1341(m, fN+749296, NP, j9, NQ, NR, NS)
	a = m.M
	if bg == j9 {
		cY = j9
		goto t
	}
	NT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	NU = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = ka
	ve = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < ve {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = ve + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = aL
	fO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO + 1
	if fO == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	NV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	NW = m.G9
	NX = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[115])))
	if NV != NW {
		goto gf
	}
	NY = m.Env.PyDict_SetItem(m, ar, vf, bg)
	a = m.M
	vg = NY
gg:
	vh = 0
	if vh <= vg {
		goto gh
	}
	is = 248
	it = an
	iu = bg
	iv = ar
	iw = vh
	ix = aK
	goto U
gf:
	NZ = m.Env.PyObject_SetItem(m, ar, vf, bg)
	a = m.M
	vg = NZ
	goto gg
gh:
	vi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < vi {
		goto dA
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = vj
	if vj != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dA:
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[95])))
	cE = Fn1342(m, aK, N1, an, ar)
	a = m.M
	if cE == 0 {
		eg = 0
		eM = x
		eN = b
		eO = 247
		eP = an
		eQ = eg
		eR = eg
		eS = eg
		eT = ar
		eU = eg
		eV = eg
		eW = eg
		eX = aK
		goto K
	}
	N2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	vk = 0
	vl = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[2])))
	N4 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[95])))
	N5 = m.Env.PyDict_SetItem(m, N3, N4, cE)
	a = m.M
	if !(vk <= N5) {
		is = 247
		it = an
		iu = cE
		iv = ar
		iw = vk
		ix = aK
		goto U
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < vm {
		goto dB
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = vn
	if vn != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dB:
	vo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vo {
		goto dC
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vp
	if vp != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dC:
	vq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vq {
		goto dD
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vr
	if vr != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dD:
	vs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vs {
		goto dE
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vt
	if vt != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dE:
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[60])))
	eh = Fn1336(m, N7)
	a = m.M
	if eh == 0 {
		d = 1
		c = b
		e = 271
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eh
	ab = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ab == 0 {
		C7 = 271
		C8 = eh
		goto bj
	}
	vu = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < vu {
		goto dF
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = vv
	if vv != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dF:
	vw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vw {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = vw + 1
gi:
	kb = 271
	r = Fn1338(m, ab)
	a = m.M
	if r == 0 {
		kc = 0
		iO = kb
		iP = ab
		iQ = kc
		iR = kc
		iS = kc
		iT = ab
		goto P
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vx {
		goto dG
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vy
	if vy != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dG:
	vz = 0
	D = Fn1339(m, r)
	a = m.M
	if D == 0 {
		vA = 0
		ld = kb
		le = r
		lf = vz
		lg = vA
		lh = vA
		li = ab
		goto ak
	}
	kd = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[124])))
	N8 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[70])))
	N9 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[125])))
	k = Fn1340(m, D, r, vB, vB, N8, N9)
	a = m.M
	if k == 0 {
		vC = 0
		c2 = kb
		c3 = D
		c4 = r
		c5 = vz
		c6 = vC
		c7 = vC
		c8 = ab
		goto r
	}
	if r == ab {
		goto gj
	}
	vD = 0
	Oa = m.G1
	Ob = m.Env.PyDict_SetItemString(m, k, Oa+95045, ab)
	a = m.M
	if !(vD <= Ob) {
		is = 271
		it = D
		iu = k
		iv = r
		iw = vD
		ix = ab
		goto U
	}
gj:
	vE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vE {
		goto dH
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vF
	if vF != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dH:
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[20])))
	cF = Fn1336(m, Od)
	a = m.M
	if cF == 0 {
		lc = 278
		goto al
	}
	ke = 278
	U = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if U == 0 {
		kf = 0
		lR = ke
		lS = cF
		lT = D
		lU = k
		lV = kf
		lW = kf
		lX = kf
		lY = r
		goto ad
	}
	vG = 0
	vH = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[126])))
	Of = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[106])))
	Og = m.Env.PyDict_SetItem(m, U, Oe, Of)
	a = m.M
	if Og < vG {
		aV = vG
		goto i
	}
	vI = 0
	vJ = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[34])))
	Oi = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[127])))
	Oj = m.Env.PyDict_SetItem(m, U, Oh, Oi)
	a = m.M
	if Oj < vI {
		aV = vI
		goto i
	}
	vK = 0
	vL = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[128])))
	Ol = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[97])))
	Om = m.Env.PyDict_SetItem(m, U, Ok, Ol)
	a = m.M
	if Om < vK {
		aV = vK
		goto i
	}
	vM = 0
	vN = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[83])))
	Oo = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[80])))
	Op = m.Env.PyDict_SetItem(m, U, On, Oo)
	a = m.M
	if Op < vM {
		aV = vM
		goto i
	}
	vO = 0
	vP = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[129])))
	Or = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[96])))
	Os = m.Env.PyDict_SetItem(m, U, Oq, Or)
	a = m.M
	if Os < vO {
		aV = vO
		goto i
	}
	vQ = 0
	vR = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[130])))
	Ou = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[131])))
	Ov = m.Env.PyDict_SetItem(m, U, Ot, Ou)
	a = m.M
	if Ov < vQ {
		aV = vQ
		goto i
	}
	vS = 0
	vT = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[132])))
	Ox = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[133])))
	Oy = m.Env.PyDict_SetItem(m, U, Ow, Ox)
	a = m.M
	if Oy < vS {
		aV = vS
		goto i
	}
	vU = 0
	vV = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[134])))
	OA = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[133])))
	OB = m.Env.PyDict_SetItem(m, U, Oz, OA)
	a = m.M
	if OB < vU {
		aV = vU
		goto i
	}
	vW = 0
	vX = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[135])))
	OD = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[108])))
	OE = m.Env.PyDict_SetItem(m, U, OC, OD)
	a = m.M
	if OE < vW {
		aV = vW
		goto i
	}
	vY = 0
	vZ = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[110])))
	OG = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[31])))
	OH = m.Env.PyDict_SetItem(m, U, OF, OG)
	a = m.M
	if OH < vY {
		aV = vY
		goto i
	}
	v0 = 0
	v1 = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[72])))
	OJ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[136])))
	OK = m.Env.PyDict_SetItem(m, U, OI, OJ)
	a = m.M
	if OK < v0 {
		aV = v0
		goto i
	}
	kg = 0
	fP = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[137])))
	OM = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[70])))
	ON = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[2])))
	OO = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[138])))
	aZ = Fn1341(m, fP+749312, OL, kg, OM, ON, OO)
	a = m.M
	if aZ == kg {
		aV = kg
		goto i
	}
	OP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	kh = 0
	OQ = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[139])))
	v2 = m.Env.PyObject_CallObject(m, OR, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = v2
	if v2 == kh {
		v4 = ke
		goto gk
	}
	v3 = 283
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[97])))
	bB = Fn1336(m, OT)
	a = m.M
	if bB != 0 {
		goto gl
	}
	v4 = v3
gk:
	v5 = 0
	CY = v4
	CZ = v5
	C0 = v5
	goto bl
gl:
	OU = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[99])))
	OV = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(OV)+72))
	if v7 == 0 {
		goto gm
	}
	OW = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, bB, v6)
	a = m.M
	ki = OW
gn:
	if ki != 0 {
		goto gp
	}
	CY = v3
	CZ = 0
	C0 = bB
	goto bl
gm:
	OX = m.Env.PyObject_GetAttr(m, bB, v6)
	a = m.M
	ki = OX
	goto gn
gp:
	v8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < v8 {
		goto dI
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = v9
	if v9 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = U
	OY = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(OY)+8)) = ki
	OZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(aZ)+72)) = OZ + 623
	fQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fQ + 1
	if fQ == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fQ
	if fQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	cG = Fn1337(m, cF, b+52, -2147483647)
	a = m.M
	wa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < wa {
		goto dJ
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = wb
	if wb != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dJ:
	wc = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < wc {
		goto dK
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = wd
	if wd != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dK:
	we = 278
	if cG == 0 {
		lc = we
		goto al
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O1 = m.G9
	O2 = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[140])))
	if O0 != O1 {
		goto gq
	}
	O3 = m.Env.PyDict_SetItem(m, k, wf, cG)
	a = m.M
	wg = O3
gr:
	wh = 0
	if wg < wh {
		k6 = we
		k7 = D
		k8 = k
		k9 = r
		la = wh
		lb = cG
		goto am
	}
	wi = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < wi {
		goto dL
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = wj
	if wj != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dL:
	kj = 0
	O5 = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[62])))
	aS = Fn1336(m, O6)
	a = m.M
	if aS != 0 {
		goto gs
	}
	Cv = 0
	Cw = kj
	goto bq
gq:
	O4 = m.Env.PyObject_SetItem(m, k, wf, cG)
	a = m.M
	wg = O4
	goto gr
gs:
	wk = 350
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[20])))
	bh = Fn1336(m, O8)
	a = m.M
	if bh == 0 {
		wl = 0
		da = wk
		db = D
		dc = k
		dd = r
		de = wl
		df = aS
		dg = wl
		dh = kj
		goto p
	}
	s = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if s == 0 {
		wm = 0
		Cx = bh
		Cy = wm
		Cz = aS
		CA = wm
		CB = kj
		goto bp
	}
	wn = 0
	wo = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[126])))
	Pa = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[106])))
	Pb = m.Env.PyDict_SetItem(m, s, O9, Pa)
	a = m.M
	if Pb < wn {
		aQ = wn
		goto g
	}
	wp = 0
	wq = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[34])))
	Pd = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[127])))
	Pe = m.Env.PyDict_SetItem(m, s, Pc, Pd)
	a = m.M
	if Pe < wp {
		aQ = wp
		goto g
	}
	wr = 0
	ws = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[128])))
	Pg = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[97])))
	Ph = m.Env.PyDict_SetItem(m, s, Pf, Pg)
	a = m.M
	if Ph < wr {
		aQ = wr
		goto g
	}
	wt = 0
	wu = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[83])))
	Pj = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[80])))
	Pk = m.Env.PyDict_SetItem(m, s, Pi, Pj)
	a = m.M
	if Pk < wt {
		aQ = wt
		goto g
	}
	wv = 0
	ww = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[129])))
	Pm = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[96])))
	Pn = m.Env.PyDict_SetItem(m, s, Pl, Pm)
	a = m.M
	if Pn < wv {
		aQ = wv
		goto g
	}
	wx = 0
	wy = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[130])))
	Pp = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[131])))
	Pq = m.Env.PyDict_SetItem(m, s, Po, Pp)
	a = m.M
	if Pq < wx {
		aQ = wx
		goto g
	}
	wz = 0
	wA = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[132])))
	Ps = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[133])))
	Pt = m.Env.PyDict_SetItem(m, s, Pr, Ps)
	a = m.M
	if Pt < wz {
		aQ = wz
		goto g
	}
	wB = 0
	wC = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[134])))
	Pv = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[133])))
	Pw = m.Env.PyDict_SetItem(m, s, Pu, Pv)
	a = m.M
	if Pw < wB {
		aQ = wB
		goto g
	}
	wD = 0
	wE = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[141])))
	Py = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[133])))
	Pz = m.Env.PyDict_SetItem(m, s, Px, Py)
	a = m.M
	if Pz < wD {
		aQ = wD
		goto g
	}
	wF = 0
	wG = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[135])))
	PB = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[108])))
	PC = m.Env.PyDict_SetItem(m, s, PA, PB)
	a = m.M
	if PC < wF {
		aQ = wF
		goto g
	}
	wH = 0
	wI = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[110])))
	PE = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[31])))
	PF = m.Env.PyDict_SetItem(m, s, PD, PE)
	a = m.M
	if PF < wH {
		aQ = wH
		goto g
	}
	wJ = 0
	wK = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[72])))
	PH = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[142])))
	PI = m.Env.PyDict_SetItem(m, s, PG, PH)
	a = m.M
	if PI < wJ {
		aQ = wJ
		goto g
	}
	kk = 0
	fR = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[143])))
	PK = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[70])))
	PL = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[2])))
	PM = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[144])))
	aM = Fn1341(m, fR+749328, PJ, kk, PK, PL, PM)
	a = m.M
	if aM == kk {
		aQ = kk
		goto g
	}
	PN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	h8 = 0
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[139])))
	wL = m.Env.PyObject_CallObject(m, PP, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = wL
	if wL == 0 {
		wM = 0
		CI = bh
		CJ = aM
		CK = s
		CL = wM
		CM = aS
		CN = wM
		CO = h8
		goto bn
	}
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[97])))
	bC = Fn1336(m, PR)
	a = m.M
	if bC == 0 {
		kl = 0
		F = 355
		G = D
		H = k
		I = bh
		J = aM
		K = s
		L = r
		N = kl
		O = kl
		P = aS
		Q = kl
		R = h8
		goto c
	}
	PS = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[99])))
	PT = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(PT)+72))
	if wO == 0 {
		goto gt
	}
	PU = m.T0[wO].(func(*base.Module, int32, int32) int32)(m, bC, wN)
	a = m.M
	km = PU
gu:
	if km != 0 {
		goto gv
	}
	wP = 0
	F = 355
	G = D
	H = k
	I = bh
	J = aM
	K = s
	L = r
	N = wP
	O = bC
	P = aS
	Q = wP
	R = h8
	goto c
gt:
	PV = m.Env.PyObject_GetAttr(m, bC, wN)
	a = m.M
	km = PV
	goto gu
gv:
	wQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wQ {
		goto dM
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wR
	if wR != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = s
	PW = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	*(*int32)(unsafe.Add(a, uint32(PW)+8)) = km
	PX = m.G2
	*(*int32)(unsafe.Add(a, uint32(aM)+72)) = PX + 624
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fS + 1
	if fS == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	fT = Fn1337(m, bh, b+52, -2147483647)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < wS {
		goto dN
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wT
	if wT != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dN:
	wU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < wU {
		goto dO
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = wV
	if wV != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dO:
	if fT == 0 {
		kn = 0
		da = wk
		db = D
		dc = k
		dd = r
		de = kn
		df = aS
		dg = kn
		dh = kn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT
	cH = Fn1337(m, aS, b+52, -2147483647)
	a = m.M
	wW = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < wW {
		goto dP
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = wX
	if wX != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
dP:
	wY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < wY {
		goto dQ
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = wZ
	if wZ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dQ:
	if cH == 0 {
		w0 = 0
		Cv = w0
		Cw = w0
		goto bq
	}
	PY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	PZ = m.G9
	P0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[145])))
	if PY != PZ {
		goto gw
	}
	P1 = m.Env.PyDict_SetItem(m, k, w1, cH)
	a = m.M
	w2 = P1
gx:
	w3 = 0
	if w3 <= w2 {
		goto gy
	}
	ei = 0
	F = 349
	G = D
	H = k
	I = ei
	J = ei
	K = ei
	L = r
	N = ei
	O = w3
	P = ei
	Q = ei
	R = cH
	goto c
gw:
	P2 = m.Env.PyObject_SetItem(m, k, w1, cH)
	a = m.M
	w2 = P2
	goto gx
gy:
	w4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < w4 {
		goto dR
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = w5
	if w5 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dR:
	w6 = 271
	P3 = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[124])))
	cI = Fn1342(m, D, P4, r, k)
	a = m.M
	if cI == 0 {
		lc = w6
		goto al
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	w7 = 0
	w8 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[2])))
	P7 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[124])))
	P8 = m.Env.PyDict_SetItem(m, P6, P7, cI)
	a = m.M
	if P8 < w7 {
		k6 = w6
		k7 = D
		k8 = k
		k9 = r
		la = w7
		lb = cI
		goto am
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < w9 {
		goto dS
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = xa
	if xa != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dS:
	xb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < xb {
		goto dT
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = xc
	if xc != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dT:
	xd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xd {
		goto dU
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xe
	if xe != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dU:
	xf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < xf {
		goto dV
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = xg
	if xg != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dV:
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[124])))
	ej = Fn1336(m, Qa)
	a = m.M
	if ej == 0 {
		d = 1
		c = b
		e = 429
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	xh = 0
	xi = 429
	ac = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ac == 0 {
		h9 = 0
		e9 = x
		fa = b
		fb = xi
		fc = h9
		fd = h9
		fe = h9
		ff = h9
		fg = ej
		fh = xh
		goto G
	}
	xj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < xj {
		goto dW
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = xk
	if xk != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
dW:
	xl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xl {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = xl + 1
gz:
	o = Fn1338(m, ac)
	a = m.M
	if o == 0 {
		ko = 0
		e9 = x
		fa = b
		fb = xi
		fc = ac
		fd = ko
		fe = ko
		ff = ko
		fg = ac
		fh = xh
		goto G
	}
	xm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xm {
		goto dX
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xn
	if xn != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dX:
	ia = 429
	y = Fn1339(m, o)
	a = m.M
	if y == 0 {
		xo = 0
		BN = ia
		BO = ac
		BP = o
		BQ = xo
		BR = xo
		goto bG
	}
	xp = 0
	xq = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[146])))
	Qb = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[70])))
	f = Fn1340(m, y, o, xr, xr, Qb, xp)
	a = m.M
	if f == 0 {
		xs = 0
		CP = ia
		CQ = ac
		CR = o
		CS = y
		CT = xs
		CU = xp
		CV = xs
		goto bm
	}
	if o == ac {
		goto gA
	}
	xt = 0
	Qc = m.G1
	Qd = m.Env.PyDict_SetItemString(m, f, Qc+95045, ac)
	a = m.M
	if Qd < xt {
		k6 = ia
		k7 = ac
		k8 = o
		k9 = y
		la = xt
		lb = f
		goto am
	}
gA:
	xu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xu {
		goto dY
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xv
	if xv != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dY:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		bD = 0
		F = 431
		G = bD
		H = o
		I = bD
		J = bD
		K = bD
		L = y
		N = bD
		O = bD
		P = bD
		Q = bD
		R = f
		goto c
	}
	xw = 0
	xx = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[105])))
	Qf = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[106])))
	Qg = m.Env.PyDict_SetItem(m, a0, Qe, Qf)
	a = m.M
	if Qg < xw {
		gm = xw
		goto D
	}
	xy = 0
	xz = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[107])))
	Qi = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[108])))
	Qj = m.Env.PyDict_SetItem(m, a0, Qh, Qi)
	a = m.M
	if Qj < xy {
		gm = xy
		goto D
	}
	xA = 0
	xB = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[109])))
	Ql = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[108])))
	Qm = m.Env.PyDict_SetItem(m, a0, Qk, Ql)
	a = m.M
	if Qm < xA {
		gm = xA
		goto D
	}
	xC = 0
	xD = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[83])))
	Qo = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[80])))
	Qp = m.Env.PyDict_SetItem(m, a0, Qn, Qo)
	a = m.M
	if Qp < xC {
		gm = xC
		goto D
	}
	kp = 0
	fU = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[147])))
	Qr = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[70])))
	Qs = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[2])))
	Qt = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[148])))
	bi = Fn1341(m, fU+749344, Qq, kp, Qr, Qs, Qt)
	a = m.M
	if bi == kp {
		gm = kp
		goto D
	}
	Qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Qv = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = kq
	xE = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < xE {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = xE + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = a0
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV + 1
	if fV == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
az:
	Qw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qx = m.G9
	Qy = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[76])))
	if Qw != Qx {
		goto gC
	}
	Qz = m.Env.PyDict_SetItem(m, f, xF, bi)
	a = m.M
	xG = Qz
gD:
	xH = 0
	if xH <= xG {
		goto gE
	}
	kr = 0
	Cp = kr
	Cq = kr
	Cr = xH
	Cs = bi
	Ct = kr
	goto br
gC:
	QA = m.Env.PyObject_SetItem(m, f, xF, bi)
	a = m.M
	xG = QA
	goto gD
gE:
	xI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < xI {
		goto dZ
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = xJ
	if xJ != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dZ:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		bF = 0
		F = 445
		G = bF
		H = o
		I = bF
		J = bF
		K = bF
		L = y
		N = bF
		O = bF
		P = bF
		Q = bF
		R = f
		goto c
	}
	xK = 0
	xL = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[72])))
	QC = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[124])))
	QD = m.Env.PyDict_SetItem(m, bE, QB, QC)
	a = m.M
	if QD < xK {
		Ch = xK
		goto bu
	}
	ks = 0
	fW = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[149])))
	QF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[70])))
	QG = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[2])))
	QH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[150])))
	cJ = Fn1341(m, fW+749360, QE, ks, QF, QG, QH)
	a = m.M
	if cJ == ks {
		Ch = ks
		goto bu
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = bE
	fX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX + 1
	if fX == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aA:
	xM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xM
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = Fn1337(m, QK, b+52, -2147483647)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < xN {
		goto d0
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = xO
	if xO != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
d0:
	if cK == 0 {
		xP = 0
		Ci = xP
		Cj = xM
		Ck = xP
		goto bt
	}
	QL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	QM = m.G9
	QN = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[151])))
	if QL != QM {
		goto gF
	}
	QO = m.Env.PyDict_SetItem(m, f, xQ, cK)
	a = m.M
	xR = QO
gG:
	xS = 0
	if xS <= xR {
		goto gH
	}
	xT = 0
	Cl = xT
	Cm = xS
	Cn = cK
	Co = xT
	goto bs
gF:
	QP = m.Env.PyObject_SetItem(m, f, xQ, cK)
	a = m.M
	xR = QP
	goto gG
gH:
	xU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < xU {
		goto d1
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = xV
	if xV != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
d1:
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		bH = 0
		F = 460
		G = bH
		H = o
		I = bH
		J = bH
		K = bH
		L = y
		N = bH
		O = bH
		P = bH
		Q = bH
		R = f
		goto c
	}
	xW = 0
	xX = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[72])))
	QR = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[51])))
	QS = m.Env.PyDict_SetItem(m, bG, QQ, QR)
	a = m.M
	if QS < xW {
		Cg = xW
		goto bv
	}
	kt = 0
	fY = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[152])))
	QU = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[70])))
	QV = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[2])))
	QW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[153])))
	bm = Fn1341(m, fY+749376, QT, kt, QU, QV, QW)
	a = m.M
	if bm == kt {
		Cg = kt
		goto bv
	}
	QX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = bG
	fZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fZ + 1
	if fZ == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fZ
	if fZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aB:
	QY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	QZ = m.G9
	Q0 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[140])))
	if QY != QZ {
		goto gI
	}
	Q1 = m.Env.PyDict_SetItem(m, f, xY, bm)
	a = m.M
	xZ = Q1
gJ:
	x0 = 0
	if x0 <= xZ {
		goto gK
	}
	ij = 460
	ik = bm
	il = o
	im = x0
	in = y
	io = f
	goto V
gI:
	Q2 = m.Env.PyObject_SetItem(m, f, xY, bm)
	a = m.M
	xZ = Q2
	goto gJ
gK:
	x1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < x1 {
		goto d2
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = x2
	if x2 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
d2:
	x3 = 0
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[62])))
	ek = Fn1336(m, Q4)
	a = m.M
	if ek == 0 {
		ib = 0
		Cb = ib
		Cc = ib
		Cd = x3
		Ce = ib
		Cf = ib
		goto bw
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		x4 = 0
		B8 = x4
		B9 = x3
		Ca = x4
		goto bx
	}
	x5 = 0
	x6 = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[72])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[154])))
	Q7 = m.Env.PyDict_SetItem(m, bI, Q5, Q6)
	a = m.M
	if Q7 < x5 {
		B7 = x5
		goto by
	}
	ku = 0
	f0 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[155])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[70])))
	Ra = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[2])))
	Rb = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[156])))
	cL = Fn1341(m, f0+749392, Q8, ku, Q9, Ra, Rb)
	a = m.M
	if cL == ku {
		B7 = ku
		goto by
	}
	Rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = bI
	f1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1 + 1
	if f1 == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1
	if f1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = Fn1337(m, ek, b+52, -2147483647)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < x7 {
		goto d3
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = x8
	if x8 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
d3:
	x9 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < x9 {
		goto d4
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ya
	if ya != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
d4:
	if cM == 0 {
		bJ = 0
		F = 463
		G = bJ
		H = o
		I = bJ
		J = bJ
		K = bJ
		L = y
		N = bJ
		O = bJ
		P = bJ
		Q = bJ
		R = f
		goto c
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Re = m.G9
	Rf = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[145])))
	if Rd != Re {
		goto gL
	}
	Rg = m.Env.PyDict_SetItem(m, f, yb, cM)
	a = m.M
	yc = Rg
gM:
	yd = 0
	if yd <= yc {
		goto gN
	}
	ij = 463
	ik = cM
	il = o
	im = yd
	in = y
	io = f
	goto V
gL:
	Rh = m.Env.PyObject_SetItem(m, f, yb, cM)
	a = m.M
	yc = Rh
	goto gM
gN:
	ye = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ye {
		goto d5
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = yf
	if yf != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
d5:
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[146])))
	cN = Fn1342(m, y, Rj, o, f)
	a = m.M
	if cN == 0 {
		bS = ia
		bT = o
		bU = y
		bV = 0
		bW = f
		goto n
	}
	Rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	yg = 0
	yh = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[2])))
	Rm = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[146])))
	Rn = m.Env.PyDict_SetItem(m, Rl, Rm, cN)
	a = m.M
	if !(yg <= Rn) {
		ij = 429
		ik = cN
		il = o
		im = yg
		in = y
		io = f
		goto V
	}
	yi = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < yi {
		goto d6
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = yj
	if yj != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
d6:
	yk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < yk {
		goto d7
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = yl
	if yl != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d7:
	ym = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ym {
		goto d8
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = yn
	if yn != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d8:
	yo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < yo {
		goto d9
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = yp
	if yp != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d9:
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[124])))
	el = Fn1336(m, Rp)
	a = m.M
	if el == 0 {
		d = 1
		c = b
		e = 469
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	yq = 469
	yr = 0
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ad == 0 {
		kv = 0
		ls = yq
		lt = el
		lu = kv
		lv = yr
		lw = kv
		lx = kv
		goto ai
	}
	ys = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ys {
		goto ea
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = yt
	if yt != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
ea:
	yu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yu {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = yu + 1
gO:
	l = Fn1338(m, ad)
	a = m.M
	if l == 0 {
		kw = 0
		ll = yq
		lm = ad
		ln = ad
		lo = kw
		lp = yr
		lq = kw
		lr = kw
		goto aj
	}
	yv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yv {
		goto eb
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = yw
	if yw != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
eb:
	w = Fn1339(m, l)
	a = m.M
	if w == 0 {
		yx = 0
		gs = 469
		gt = ad
		gu = yx
		gv = yx
		gw = l
		goto C
	}
	kx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[157])))
	Rq = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[70])))
	Rr = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[158])))
	i = Fn1340(m, w, l, yy, yy, Rq, Rr)
	a = m.M
	if i == 0 {
		bS = 469
		bT = w
		bU = ad
		bV = 0
		bW = l
		goto n
	}
	if l == ad {
		goto gP
	}
	yz = 0
	Rs = m.G1
	Rt = m.Env.PyDict_SetItemString(m, i, Rs+95045, ad)
	a = m.M
	if !(yz <= Rt) {
		ij = 469
		ik = i
		il = w
		im = yz
		in = ad
		io = l
		goto V
	}
gP:
	yA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yA {
		goto ec
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = yB
	if yB != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ec:
	ic = 475
	z = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if z == 0 {
		eE = ic
		eF = i
		eG = w
		eH = l
		goto x
	}
	yC = 0
	yD = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[126])))
	Rv = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[106])))
	Rw = m.Env.PyDict_SetItem(m, z, Ru, Rv)
	a = m.M
	if Rw < yC {
		aU = yC
		goto j
	}
	yE = 0
	yF = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[34])))
	Ry = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[127])))
	Rz = m.Env.PyDict_SetItem(m, z, Rx, Ry)
	a = m.M
	if Rz < yE {
		aU = yE
		goto j
	}
	yG = 0
	yH = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[128])))
	RB = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[97])))
	RC = m.Env.PyDict_SetItem(m, z, RA, RB)
	a = m.M
	if RC < yG {
		aU = yG
		goto j
	}
	yI = 0
	yJ = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[83])))
	RE = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[80])))
	RF = m.Env.PyDict_SetItem(m, z, RD, RE)
	a = m.M
	if RF < yI {
		aU = yI
		goto j
	}
	yK = 0
	yL = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[129])))
	RH = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[96])))
	RI = m.Env.PyDict_SetItem(m, z, RG, RH)
	a = m.M
	if RI < yK {
		aU = yK
		goto j
	}
	yM = 0
	yN = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[130])))
	RK = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[131])))
	RL = m.Env.PyDict_SetItem(m, z, RJ, RK)
	a = m.M
	if RL < yM {
		aU = yM
		goto j
	}
	yO = 0
	yP = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[132])))
	RN = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[133])))
	RO = m.Env.PyDict_SetItem(m, z, RM, RN)
	a = m.M
	if RO < yO {
		aU = yO
		goto j
	}
	yQ = 0
	yR = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[134])))
	RQ = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[133])))
	RR = m.Env.PyDict_SetItem(m, z, RP, RQ)
	a = m.M
	if RR < yQ {
		aU = yQ
		goto j
	}
	yS = 0
	yT = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[135])))
	RT = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[108])))
	RU = m.Env.PyDict_SetItem(m, z, RS, RT)
	a = m.M
	if RU < yS {
		aU = yS
		goto j
	}
	yU = 0
	yV = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[110])))
	RW = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[31])))
	RX = m.Env.PyDict_SetItem(m, z, RV, RW)
	a = m.M
	if RX < yU {
		aU = yU
		goto j
	}
	yW = 0
	yX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[72])))
	RZ = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[136])))
	R0 = m.Env.PyDict_SetItem(m, z, RY, RZ)
	a = m.M
	if R0 < yW {
		aU = yW
		goto j
	}
	ky = 0
	f2 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[159])))
	R2 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[70])))
	R3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[2])))
	R4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[160])))
	au = Fn1341(m, f2+749408, R1, ky, R2, R3, R4)
	a = m.M
	if au == ky {
		aU = ky
		goto j
	}
	R5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	id = 0
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[139])))
	yY = m.Env.PyObject_CallObject(m, R7, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = yY
	if yY == id {
		B6 = ic
		goto bz
	}
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[97])))
	bK = Fn1336(m, R9)
	a = m.M
	if bK == 0 {
		B6 = 479
		goto bz
	}
	Sa = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[99])))
	Sb = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	y0 = *(*int32)(unsafe.Add(a, uint32(Sb)+72))
	if y0 == 0 {
		goto gQ
	}
	Sc = m.T0[y0].(func(*base.Module, int32, int32) int32)(m, bK, yZ)
	a = m.M
	kz = Sc
gR:
	if kz != 0 {
		goto gS
	}
	y1 = 0
	di = 479
	dj = i
	dk = au
	dl = w
	dm = bK
	dn = y1
	do = y1
	dp = z
	dq = id
	dr = l
	goto o
gQ:
	Sd = m.Env.PyObject_GetAttr(m, bK, yZ)
	a = m.M
	kz = Sd
	goto gR
gS:
	y2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < y2 {
		goto ed
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = y3
	if y3 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ed:
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = z
	Se = *(*int32)(unsafe.Add(a, uint32(au)+56))
	*(*int32)(unsafe.Add(a, uint32(Se)+8)) = kz
	Sf = m.G2
	*(*int32)(unsafe.Add(a, uint32(au)+72)) = Sf + 625
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3 + 1
	if f3 == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3
	if f3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	Sg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Sh = m.G9
	Si = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[140])))
	if Sg != Sh {
		goto gT
	}
	Sj = m.Env.PyDict_SetItem(m, i, y4, au)
	a = m.M
	y5 = Sj
gU:
	y6 = 0
	if y6 <= y5 {
		goto gV
	}
	kA = 0
	bX = ic
	bY = i
	bZ = au
	b0 = w
	b1 = kA
	b2 = kA
	b3 = kA
	b4 = y6
	b5 = l
	goto m
gT:
	Sk = m.Env.PyObject_SetItem(m, i, y4, au)
	a = m.M
	y5 = Sk
	goto gU
gV:
	y7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < y7 {
		goto ee
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = y8
	if y8 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ee:
	kB = 0
	em = 503
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[62])))
	bL = Fn1336(m, Sm)
	a = m.M
	if bL == kB {
		B1 = em
		B2 = i
		B3 = kB
		B4 = w
		B5 = l
		goto bA
	}
	A = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if A == 0 {
		ie = 0
		di = em
		dj = i
		dk = kB
		dl = w
		dm = ie
		dn = ie
		do = ie
		dp = ie
		dq = bL
		dr = l
		goto o
	}
	y9 = 0
	za = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[126])))
	So = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[106])))
	Sp = m.Env.PyDict_SetItem(m, A, Sn, So)
	a = m.M
	if Sp < y9 {
		aP = y9
		goto h
	}
	zb = 0
	zc = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[34])))
	Sr = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[127])))
	Ss = m.Env.PyDict_SetItem(m, A, Sq, Sr)
	a = m.M
	if Ss < zb {
		aP = zb
		goto h
	}
	zd = 0
	ze = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[128])))
	Su = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[97])))
	Sv = m.Env.PyDict_SetItem(m, A, St, Su)
	a = m.M
	if Sv < zd {
		aP = zd
		goto h
	}
	zf = 0
	zg = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[83])))
	Sx = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[80])))
	Sy = m.Env.PyDict_SetItem(m, A, Sw, Sx)
	a = m.M
	if Sy < zf {
		aP = zf
		goto h
	}
	zh = 0
	zi = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[129])))
	SA = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[96])))
	SB = m.Env.PyDict_SetItem(m, A, Sz, SA)
	a = m.M
	if SB < zh {
		aP = zh
		goto h
	}
	zj = 0
	zk = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[130])))
	SD = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[131])))
	SE = m.Env.PyDict_SetItem(m, A, SC, SD)
	a = m.M
	if SE < zj {
		aP = zj
		goto h
	}
	zl = 0
	zm = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[132])))
	SG = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[133])))
	SH = m.Env.PyDict_SetItem(m, A, SF, SG)
	a = m.M
	if SH < zl {
		aP = zl
		goto h
	}
	zn = 0
	zo = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[134])))
	SJ = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[133])))
	SK = m.Env.PyDict_SetItem(m, A, SI, SJ)
	a = m.M
	if SK < zn {
		aP = zn
		goto h
	}
	zp = 0
	zq = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[141])))
	SM = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[133])))
	SN = m.Env.PyDict_SetItem(m, A, SL, SM)
	a = m.M
	if SN < zp {
		aP = zp
		goto h
	}
	zr = 0
	zs = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[135])))
	SP = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[108])))
	SQ = m.Env.PyDict_SetItem(m, A, SO, SP)
	a = m.M
	if SQ < zr {
		aP = zr
		goto h
	}
	zt = 0
	zu = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[110])))
	SS = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[31])))
	ST = m.Env.PyDict_SetItem(m, A, SR, SS)
	a = m.M
	if ST < zt {
		aP = zt
		goto h
	}
	zv = 0
	zw = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[72])))
	SV = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[142])))
	SW = m.Env.PyDict_SetItem(m, A, SU, SV)
	a = m.M
	if SW < zv {
		aP = zv
		goto h
	}
	kC = 0
	f4 = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[161])))
	SY = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[70])))
	SZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[2])))
	S0 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[162])))
	a1 = Fn1341(m, f4+749424, SX, kC, SY, SZ, S0)
	a = m.M
	if a1 == kC {
		aP = kC
		goto h
	}
	S1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kD = 0
	S2 = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[139])))
	zx = m.Env.PyObject_CallObject(m, S3, kD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+56)) = zx
	if zx == kD {
		BY = em
		goto bC
	}
	S4 = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[97])))
	bM = Fn1336(m, S5)
	a = m.M
	if bM == 0 {
		BY = 508
		goto bC
	}
	S6 = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[99])))
	S7 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	zz = *(*int32)(unsafe.Add(a, uint32(S7)+72))
	if zz == 0 {
		goto gW
	}
	S8 = m.T0[zz].(func(*base.Module, int32, int32) int32)(m, bM, zy)
	a = m.M
	kE = S8
gX:
	if kE != 0 {
		goto gY
	}
	BZ = 508
	B0 = bM
	goto bB
gW:
	S9 = m.Env.PyObject_GetAttr(m, bM, zy)
	a = m.M
	kE = S9
	goto gX
gY:
	zA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < zA {
		goto ef
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = zB
	if zB != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = A
	Ta = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	*(*int32)(unsafe.Add(a, uint32(Ta)+8)) = kE
	Tb = m.G2
	*(*int32)(unsafe.Add(a, uint32(a1)+72)) = Tb + 626
	f5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f5 + 1
	if f5 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f5
	if f5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	cO = Fn1337(m, bL, b+52, -2147483647)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zC {
		goto eg
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zD
	if zD != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
eg:
	zE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < zE {
		goto eh
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = zF
	if zF != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eh:
	if cO == 0 {
		eE = em
		eF = i
		eG = w
		eH = l
		goto x
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Td = m.G9
	Te = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[145])))
	if Tc != Td {
		goto gZ
	}
	Tf = m.Env.PyDict_SetItem(m, i, zG, cO)
	a = m.M
	zH = Tf
g0:
	zI = 0
	if zI <= zH {
		goto g1
	}
	kF = 0
	bX = em
	bY = i
	bZ = cO
	b0 = w
	b1 = kF
	b2 = kF
	b3 = kF
	b4 = zI
	b5 = l
	goto m
gZ:
	Tg = m.Env.PyObject_SetItem(m, i, zG, cO)
	a = m.M
	zH = Tg
	goto g0
g1:
	zJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < zJ {
		goto ei
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = zK
	if zK != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ei:
	zL = 469
	Th = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[157])))
	cP = Fn1342(m, w, Ti, l, i)
	a = m.M
	if cP == 0 {
		eE = zL
		eF = i
		eG = w
		eH = l
		goto x
	}
	Tj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	zM = 0
	zN = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[2])))
	Tl = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[157])))
	Tm = m.Env.PyDict_SetItem(m, Tk, Tl, cP)
	a = m.M
	if !(zM <= Tm) {
		kG = 0
		bX = zL
		bY = i
		bZ = cP
		b0 = w
		b1 = kG
		b2 = kG
		b3 = kG
		b4 = zM
		b5 = l
		goto m
	}
	zO = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < zO {
		goto ej
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = zP
	if zP != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ej:
	zQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < zQ {
		goto ek
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = zR
	if zR != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ek:
	zS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < zS {
		goto el
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = zT
	if zT != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
el:
	zU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < zU {
		goto em
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = zV
	if zV != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
em:
	Tn = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[157])))
	en = Fn1336(m, To)
	a = m.M
	if en == 0 {
		d = 1
		c = b
		e = 540
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		Em = 540
		En = en
		goto a3
	}
	zW = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < zW {
		goto en
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = zX
	if zX != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
en:
	zY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zY {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = zY + 1
g2:
	aN = Fn1338(m, ae)
	a = m.M
	if aN == 0 {
		zZ = 0
		iF = 540
		iG = ae
		iH = zZ
		iI = zZ
		iJ = ae
		goto R
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z0 {
		goto eo
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = z1
	if z1 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
eo:
	z2 = 0
	f6 = 540
	bj = Fn1339(m, aN)
	a = m.M
	if bj == 0 {
		kH = 0
		E4 = f6
		E5 = aN
		E6 = z2
		E7 = ae
		E8 = kH
		E9 = kH
		Fa = kH
		goto aU
	}
	kI = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[163])))
	Tp = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[70])))
	Tq = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[158])))
	bn = Fn1340(m, bj, aN, z3, z3, Tp, Tq)
	a = m.M
	if bn == 0 {
		B1 = f6
		B2 = aN
		B3 = z2
		B4 = ae
		B5 = bj
		goto bA
	}
	if aN == ae {
		goto g3
	}
	z4 = 0
	Tr = m.G1
	Ts = m.Env.PyDict_SetItemString(m, bn, Tr+95045, ae)
	a = m.M
	if Ts < z4 {
		BV = f6
		BW = ae
		BX = z4
		goto bD
	}
g3:
	z5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z5 {
		goto ep
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = z6
	if z6 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ep:
	z7 = 0
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[163])))
	bN = Fn1342(m, bj, Tu, aN, bn)
	a = m.M
	if bN == 0 {
		f7 = 0
		l8 = f6
		l9 = aN
		ma = bn
		mb = f7
		mc = f7
		md = f7
		me = z7
		mf = f7
		mg = f7
		mh = bj
		goto ab
	}
	Tv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[32])))
	f8 = Fn1336(m, Tx)
	a = m.M
	if f8 == 0 {
		kU = z7
		goto an
	}
	z8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z8
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Tz
	f9 = Fn1337(m, f8, b+52, -2147483647)
	a = m.M
	z9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < z9 {
		goto eq
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = Aa
	if Aa != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
eq:
	if f9 == 0 {
		kU = z8
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	Ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ab
	eo = Fn1337(m, f9, b+52, -2147483647)
	a = m.M
	Ac = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Ac {
		goto er
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Ad
	if Ad != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
er:
	if eo == 0 {
		kU = Ab
		goto an
	}
	Ae = 0
	Af = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[2])))
	TB = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[163])))
	TC = m.Env.PyDict_SetItem(m, TA, TB, eo)
	a = m.M
	if !(Ae <= TC) {
		kJ = 0
		di = f6
		dj = aN
		dk = bn
		dl = bN
		dm = kJ
		dn = kJ
		do = kJ
		dp = Ae
		dq = eo
		dr = bj
		goto o
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Ag {
		goto es
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Ah
	if Ah != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
es:
	Ai = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Ai {
		goto et
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Aj
	if Aj != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
et:
	Ak = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Ak {
		goto eu
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Al
	if Al != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
eu:
	Am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Am {
		goto ev
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = An
	if An != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ev:
	Ao = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Ao {
		goto ew
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Ap
	if Ap != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ew:
	Aq = 547
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[64])))
	ga = Fn1336(m, TE)
	a = m.M
	if ga == 0 {
		d = 1
		c = b
		e = Aq
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ep = Fn1337(m, ga, b+52, -2147483648)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Ar {
		goto ex
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = As
	if As != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
ex:
	if ep == 0 {
		d = 1
		c = b
		e = Aq
		goto a
	}
	At = 0
	Au = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[2])))
	TG = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[165])))
	TH = m.Env.PyDict_SetItem(m, TF, TG, ep)
	a = m.M
	if !(At <= TH) {
		cV = 547
		cW = ep
		cX = At
		goto u
	}
	Av = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < Av {
		goto ey
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = Aw
	if Aw != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ey:
	Ax = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[2])))
	TJ = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[166])))
	TK = m.G5
	TL = m.Env.PyDict_SetItem(m, TI, TJ, TK)
	a = m.M
	if !(0 <= TL) {
		d = 1
		c = b
		e = 548
		goto a
	}
	Ay = 549
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[95])))
	gb = Fn1336(m, TN)
	a = m.M
	if gb == 0 {
		d = 1
		c = b
		e = Ay
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	eq = Fn1337(m, gb, b+52, -2147483648)
	a = m.M
	Az = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < Az {
		goto ez
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = AA
	if AA != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
ez:
	if eq == 0 {
		d = 1
		c = b
		e = Ay
		goto a
	}
	AB = 0
	AC = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[2])))
	TP = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[167])))
	TQ = m.Env.PyDict_SetItem(m, TO, TP, eq)
	a = m.M
	if !(AB <= TQ) {
		cV = 549
		cW = eq
		cX = AB
		goto u
	}
	AD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < AD {
		goto eA
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = AE
	if AE != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
eA:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = 1
		c = b
		e = 552
		goto a
	}
	AF = 0
	cQ = 552
	AG = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[105])))
	TS = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[106])))
	TT = m.Env.PyDict_SetItem(m, E, TR, TS)
	a = m.M
	if TT < AF {
		cS = cQ
		cT = E
		cU = AF
		goto v
	}
	AH = 0
	AI = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[107])))
	TV = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[108])))
	TW = m.Env.PyDict_SetItem(m, E, TU, TV)
	a = m.M
	if TW < AH {
		cS = cQ
		cT = E
		cU = AH
		goto v
	}
	AJ = 0
	AK = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[168])))
	TY = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[169])))
	TZ = m.Env.PyDict_SetItem(m, E, TX, TY)
	a = m.M
	if TZ < AJ {
		cS = cQ
		cT = E
		cU = AJ
		goto v
	}
	AL = 0
	AM = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[109])))
	T2 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[108])))
	T3 = m.Env.PyDict_SetItem(m, E, T1, T2)
	a = m.M
	if T3 < AL {
		cS = cQ
		cT = E
		cU = AL
		goto v
	}
	AN = 0
	AO = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[83])))
	T5 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[80])))
	T6 = m.Env.PyDict_SetItem(m, E, T4, T5)
	a = m.M
	if T6 < AN {
		cS = cQ
		cT = E
		cU = AN
		goto v
	}
	AP = 0
	AQ = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[72])))
	T8 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[111])))
	T9 = m.Env.PyDict_SetItem(m, E, T7, T8)
	a = m.M
	if T9 < AP {
		cS = cQ
		cT = E
		cU = AP
		goto v
	}
	kK = 0
	gc = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[115])))
	Ub = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[70])))
	Uc = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[2])))
	Ud = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[170])))
	bo = Fn1341(m, gc+749440, Ua, kK, Ub, Uc, Ud)
	a = m.M
	if bo == kK {
		BS = cQ
		BT = E
		BU = kK
		goto bE
	}
	Ue = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	Uf = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = kL
	AR = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < AR {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = AR + 1
g4:
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = E
	gd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gd + 1
	if gd == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	AS = 0
	AT = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[2])))
	Uh = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[115])))
	Ui = m.Env.PyDict_SetItem(m, Ug, Uh, bo)
	a = m.M
	if !(AS <= Ui) {
		lG = 552
		lH = AS
		lI = bo
		goto af
	}
	AU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < AU {
		goto eB
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = AV
	if AV != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eB:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		d = 1
		c = b
		e = 576
		goto a
	}
	AW = 0
	ig = 576
	AX = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[168])))
	Uk = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[104])))
	Ul = m.Env.PyDict_SetItem(m, aO, Uj, Uk)
	a = m.M
	if Ul < AW {
		cZ = ig
		c0 = AW
		c1 = aO
		goto s
	}
	AY = 0
	AZ = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[172])))
	Un = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[133])))
	Uo = m.Env.PyDict_SetItem(m, aO, Um, Un)
	a = m.M
	if Uo < AY {
		cZ = ig
		c0 = AY
		c1 = aO
		goto s
	}
	A0 = 0
	A1 = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[72])))
	Uq = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[73])))
	Ur = m.Env.PyDict_SetItem(m, aO, Up, Uq)
	a = m.M
	if Ur < A0 {
		cZ = ig
		c0 = A0
		c1 = aO
		goto s
	}
	kM = 0
	ge = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[173])))
	Ut = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[70])))
	Uu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[2])))
	Uv = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[174])))
	bO = Fn1341(m, ge+749456, Us, kM, Ut, Uu, Uv)
	a = m.M
	if bO == kM {
		cZ = ig
		c0 = kM
		c1 = aO
		goto s
	}
	Uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = aO
	gf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gf + 1
	if gf == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gf
	if gf != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aG:
	A2 = 0
	A3 = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[2])))
	Uy = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[173])))
	Uz = m.Env.PyDict_SetItem(m, Ux, Uy, bO)
	a = m.M
	if !(A2 <= Uz) {
		cV = 576
		cW = bO
		cX = A2
		goto u
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < A4 {
		goto eC
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = A5
	if A5 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
eC:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		d = 1
		c = b
		e = 587
		goto a
	}
	A6 = 0
	kN = 587
	A7 = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[168])))
	UB = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[104])))
	UC = m.Env.PyDict_SetItem(m, a2, UA, UB)
	a = m.M
	if UC < A6 {
		cS = kN
		cT = a2
		cU = A6
		goto v
	}
	A8 = 0
	A9 = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[72])))
	UE = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[73])))
	UF = m.Env.PyDict_SetItem(m, a2, UD, UE)
	a = m.M
	if !(A8 <= UF) {
		ih = 0
		lZ = kN
		l1 = a2
		l2 = ih
		l3 = ih
		l4 = ih
		l5 = ih
		l6 = A8
		goto ac
	}
	kO = 0
	gg = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[175])))
	UH = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[70])))
	UI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[2])))
	UJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[176])))
	bP = Fn1341(m, gg+749472, UG, kO, UH, UI, UJ)
	a = m.M
	if bP == kO {
		BS = kN
		BT = a2
		BU = kO
		goto bE
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = a2
	gh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh + 1
	if gh == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	Ba = 0
	Bb = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[2])))
	UM = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[175])))
	UN = m.Env.PyDict_SetItem(m, UL, UM, bP)
	a = m.M
	if !(Ba <= UN) {
		lG = 587
		lH = Ba
		lI = bP
		goto af
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Bc {
		goto eD
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Bd
	if Bd != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
eD:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		d = 1
		c = b
		e = 596
		goto a
	}
	Be = 0
	Bf = 596
	Bg = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[72])))
	UP = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[104])))
	UQ = m.Env.PyDict_SetItem(m, bp, UO, UP)
	a = m.M
	if UQ < Be {
		cZ = Bf
		c0 = Be
		c1 = bp
		goto s
	}
	kP = 0
	gi = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[177])))
	US = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[70])))
	UT = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	UU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[178])))
	bQ = Fn1341(m, gi+749488, UR, kP, US, UT, UU)
	a = m.M
	if bQ == kP {
		cZ = Bf
		c0 = kP
		c1 = bp
		goto s
	}
	UV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = bp
	gj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gj + 1
	if gj == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gj
	if gj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aI:
	Bh = 0
	Bi = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[2])))
	UX = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[177])))
	UY = m.Env.PyDict_SetItem(m, UW, UX, bQ)
	a = m.M
	if !(Bh <= UY) {
		cV = 596
		cW = bQ
		cX = Bh
		goto u
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Bj {
		goto eE
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Bk
	if Bk != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eE:
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[62])))
	cR = Fn1336(m, U0)
	a = m.M
	if cR == 0 {
		goto bF
	}
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		C7 = 610
		C8 = cR
		goto bj
	}
	Bl = 0
	Bm = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[179])))
	U2 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[51])))
	U3 = m.Env.PyDict_SetItem(m, aT, U1, U2)
	a = m.M
	if U3 < Bl {
		eu = Bl
		goto z
	}
	Bn = 0
	Bo = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[141])))
	U5 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[133])))
	U6 = m.Env.PyDict_SetItem(m, aT, U4, U5)
	a = m.M
	if U6 < Bn {
		eu = Bn
		goto z
	}
	Bp = 0
	Bq = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[132])))
	U8 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[133])))
	U9 = m.Env.PyDict_SetItem(m, aT, U7, U8)
	a = m.M
	if U9 < Bp {
		eu = Bp
		goto z
	}
	Br = 0
	Bs = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[134])))
	Vb = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[133])))
	Vc = m.Env.PyDict_SetItem(m, aT, Va, Vb)
	a = m.M
	if Vc < Br {
		eu = Br
		goto z
	}
	Bt = 0
	Bu = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[72])))
	Ve = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[154])))
	Vf = m.Env.PyDict_SetItem(m, aT, Vd, Ve)
	a = m.M
	if Vf < Bt {
		eu = Bt
		goto z
	}
	kQ = 0
	gk = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[180])))
	Vh = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[70])))
	Vi = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[2])))
	Vj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[181])))
	bR = Fn1341(m, gk+749504, Vg, kQ, Vh, Vi, Vj)
	a = m.M
	if bR == kQ {
		eu = kQ
		goto z
	}
	Vk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	Vl = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = kR
	Bv = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Bv {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = Bv + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aT
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	if gl == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl
	if gl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	er = Fn1337(m, cR, b+52, -2147483647)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Bw {
		goto eF
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Bx
	if Bx != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
eF:
	By = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < By {
		goto eG
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Bz
	if Bz != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eG:
	if er == 0 {
		goto bF
	}
	BA = 0
	BB = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[2])))
	Vn = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[180])))
	Vo = m.Env.PyDict_SetItem(m, Vm, Vn, er)
	a = m.M
	if !(BA <= Vo) {
		cV = 610
		cW = er
		cX = BA
		goto u
	}
	BC = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < BC {
		goto eH
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = BD
	if BD != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
eH:
	af = m.G1
	V4 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V6
	Vp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vp
	Vq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Vq
	V7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V8
	Vr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Vr
	Vs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Vs
	V9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V9
	Vt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Vt
	Wa = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = Wa
	Vu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Vu
	Wb = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Wb
	Vv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Vv
	Vw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Vw
	Vx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Vx
	es = Fn1350(m, b+48, 25)
	a = m.M
	if es == 0 {
		d = 1
		c = b
		e = 667
		goto a
	}
	BE = 0
	BF = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[2])))
	Vz = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[184])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, es)
	a = m.M
	if !(BE <= VA) {
		cV = 667
		cW = es
		cX = BE
		goto u
	}
	BG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < BG {
		goto eI
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = BH
	if BH != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
eI:
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		goto e
	}
	BI = 0
	BJ = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[2])))
	VC = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[185])))
	VD = m.Env.PyDict_SetItem(m, VB, VC, et)
	a = m.M
	if !(BI <= VD) {
		cV = 1
		cW = et
		cX = BI
		goto u
	}
	BK = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < BK {
		bq = b
		goto l
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = BL
	if BL != 0 {
		bq = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	bq = b
	goto l
eN:
	VL = m.Env.PyErr_Occurred(m)
	a = m.M
	if VL != 0 {
		bq = c
		goto l
	}
	VM = m.G1
	VN = m.G3
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	m.Env.PyErr_SetString(m, VO, VM+67053)
	a = m.M
	bq = c
	goto l
eP:
	FR = 0
	goto eQ
}
func Fn9802(m *base.Module, l0 int32) int32 {
	a := m.M
	var f2, yj, b, yk, iR, yl, ym, yn, iS, iT, f3, hf, iU, iV, iW, iX int32
	var iY, iZ, hg, yo, yp, yq, yr, hh, i0, hi, i1, ys, i2, hj, yt, i3 int32
	var yu, i4, i5, i6, i7, i8, i9, ja, hk, ac, ex, jb, jc, hl, yv, yw int32
	var c0, f4, cb, yx, yy, jd, je, yz, jf, jg, hm, ey, yA, yB, hn, f5 int32
	var ho, hp, f6, f7, hq, hr, f8, hs, yC, yD, jh, ji, f9, yE, ga, jj int32
	var jk, yF, jl, jm, ht, gb, jn, yG, jo, jp, hu, hv, jq, jr, js, jt int32
	var ju, hw, jv, yH, yI, yJ, jw, cc, yK, jx, ez, yL, jy, yM, jz, yN int32
	var jA, yO, jB, yP, yQ, jC, eA, jD, jE, jF, jG, yR, yS, jH, yT, yU int32
	var hx, yV, jI, yW, yX, yY, hy, yZ, y0, y1, y2, hz, y3, y4, jJ, y5 int32
	var y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, hA, zh, zi, cd, g int32
	var jK, zj, zk, zl, jL, jM, hB, zm, zn, ce, jN, zo, zp, zq, jO, jP int32
	var gc, zr, zs, cf, jQ, zt, zu, zv, jR, jS, jT, zw, zx, a1, jU, zy int32
	var jV, c1, jW, zz, zA, zB, jX, jY, jZ, j0, j1, zC, zD, a2, j2, zE int32
	var j3, c2, j4, zF, zG, zH, j5, j6, j7, j8, c3, j9, zI, hC, zJ, c4 int32
	var zK, ka, c5, zL, zM, zN, hD, zO, zP, zQ, gd, kb, kc, kd, zR, zS int32
	var zT, ke, kf, kg, kh, zU, ki, zV, zW, am, zX, zY, zZ, z0, z1, z2 int32
	var z3, z4, z5, z6, cg, az, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, hE int32
	var kj, c6, Ag, Ah, Ai, kk, kl, km, kn, ko, kp, Aj, Ak, a3, kq, Al int32
	var kr, c7, ks, Am, An, Ao, kt, ku, kv, kw, kx, Ap, Aq, a4, ky, Ar int32
	var kz, c8, kA, As, At, Au, kB, kC, kD, kE, eB, Av, Aw, Ax, Ay, Az int32
	var I, ge, kF, kG, kH, a5, kI, c9, kJ, AA, AB, AC, kK, kL, da, kM int32
	var AD, AE, AF, kN, kO, db, kP, AG, AH, AI, kQ, kR, dc, kS, AJ, AK int32
	var AL, kT, kU, kV, kW, kX, AM, AN, a6, kY, AO, kZ, dd, k0, AP, AQ int32
	var AR, k1, k2, k3, k4, k5, AS, AT, a7, k6, AU, k7, de, k8, AV, AW int32
	var AX, k9, la, lb, lc, gf, AY, AZ, A0, J, gg, ld, le, lf, a8, lg int32
	var df, lh, A1, A2, A3, li, lj, dg, lk, A4, A5, A6, ll, lm, dh, ln int32
	var A7, A8, A9, lo, lp, di, lq, Ba, Bb, Bc, lr, ls, lt, lu, hF, Bd int32
	var Be, Bf, an, lv, lw, gh, lx, dj, ly, Bg, Bh, Bi, lz, lA, dk, lB int32
	var Bj, Bk, Bl, lC, lD, lE, lF, lG, Bm, Bn, a9, lH, Bo, lI, dl, lJ int32
	var Bp, Bq, Br, lK, lL, lM, lN, Bs, Bt, aA, Bu, Bv, Bw, Bx, lO, lP int32
	var By, Bz, BA, lQ, lR, lS, lT, lU, BB, BC, ba, lV, BD, lW, dm, lX int32
	var BE, BF, BG, lY, lZ, l1, l2, hG, BH, BI, BJ, ao, l3, l4, gi, l5 int32
	var dn, l6, BK, BL, BM, l7, l8, do, l9, BN, BO, BP, ma, mb, mc, md int32
	var BQ, BR, dp, hH, hI, BS, BT, ch, me, dq, mf, mg, mh, mi, mj, eC int32
	var dr, mk, BU, BV, BW, ml, mm, BX, BY, aJ, gj, BZ, B0, bb, mn, B1 int32
	var B2, mo, B3, B4, B5, ci, mp, mq, B6, B7, ds, mr, ms, dt, mt, mu int32
	var mv, mw, hJ, mx, B8, B9, Ca, my, mz, mA, Cb, Cc, h, i, mB, aB int32
	var mC, Cd, Ce, Cf, mD, mE, Cg, Ch, Ci, mF, mG, Cj, Ck, Cl, mH, mI int32
	var Cm, Cn, Co, mJ, mK, Cp, Cq, Cr, mL, mM, Cs, Ct, Cu, mN, mO, Cv int32
	var Cw, Cx, mP, mQ, Cy, Cz, CA, mR, mS, CB, CC, CD, CE, CF, CG, mT int32
	var CH, CI, mU, mV, mW, mX, ad, mY, gk, mZ, CJ, CK, CL, m0, m1, CM int32
	var CN, CO, m2, m3, CP, CQ, CR, gl, eD, CS, CT, CU, CV, aK, CW, eE int32
	var CX, CY, CZ, m4, C0, C1, m5, m6, m7, m8, ap, m9, hK, na, C2, C3 int32
	var C4, nb, nc, C5, C6, C7, hL, eF, C8, C9, Da, Db, bc, Dc, eG, cj int32
	var nd, ne, Dd, De, Df, nf, Dg, Dh, ng, nh, ni, nj, ae, nk, gm, nl int32
	var Di, Dj, Dk, nm, nn, Dl, Dm, Dn, no, np, Do, Dp, Dq, hM, eH, Dr int32
	var Ds, Dt, Du, bd, Dv, eI, ck, nq, nr, Dw, Dx, Dy, ns, Dz, DA, nt int32
	var nu, nv, nw, nx, DB, DC, cl, DD, ny, nz, DE, DF, DG, nA, nB, nC int32
	var nD, eJ, DH, DI, DJ, DK, DL, du, nE, nF, DM, DN, DO, nG, nH, nI int32
	var DP, DQ, eK, nJ, DR, DS, dv, nK, nL, hN, nM, DT, DU, DV, nN, nO int32
	var DW, DX, be, DY, nP, DZ, nQ, D0, D1, cm, nR, nS, nT, D2, D3, D4 int32
	var nU, nV, nW, D5, D6, x, hO, D7, D8, bf, hP, D9, nX, Ea, nY, Eb int32
	var Ec, bg, hQ, nZ, n0, Ed, Ee, dw, n1, dx, n2, n3, n4, n5, n6, n7 int32
	var Ef, cn, n8, aC, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int32
	var Eg, Eh, bh, hR, y, ol, om, Ei, Ej, Ek, El, on, Em, En, Eo, Ep int32
	var oo, Eq, Er, Es, Et, op, Eu, Ev, Ew, Ex, oq, Ey, Ez, EA, EB, or int32
	var EC, ED, EE, EF, os, EG, EH, EI, EJ, ot, EK, EL, EM, EN, ou, EO int32
	var EP, EQ, ER, hS, ES, ET, EU, EV, z, ov, ow, EW, EX, EY, ox, oy int32
	var EZ, E0, E1, oz, oA, E2, E3, E4, oB, oC, E5, E6, E7, oD, oE, E8 int32
	var E9, Fa, oF, oG, Fb, Fc, Fd, oH, oI, Fe, Ff, Fg, oJ, oK, Fh, Fi int32
	var Fj, oL, oM, Fk, Fl, Fm, oN, oO, Fn, Fo, Fp, oP, oQ, Fq, Fr, Fs int32
	var gn, eL, Ft, Fu, Fv, Fw, bi, Fx, oR, oS, oT, oU, oV, oW, oX, eM int32
	var oY, oZ, o0, o1, o2, dy, o3, o4, o5, o6, o7, o8, Fy, Fz, FA, o9 int32
	var pa, FB, FC, aD, pb, FD, FE, bj, FF, pc, FG, pd, FH, FI, bk, pe int32
	var pf, pg, FJ, FK, dz, dA, ph, pi, pj, pk, hT, FL, co, pl, bl, pm int32
	var pn, po, pp, pq, pr, ps, pt, pu, hU, FM, FN, cp, E, FO, FP, FQ int32
	var FR, FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6 int32
	var F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm int32
	var Gn, Go, Gp, Gq, Gr, p, pv, Gs, Gt, Gu, pw, Gv, Gw, Gx, px, Gy int32
	var Gz, GA, py, GB, GC, GD, pz, GE, GF, GG, pA, GH, GI, GJ, pB, GK int32
	var GL, GM, pC, GN, GO, GP, pD, GQ, GR, GS, pE, GT, GU, GV, pF, GW int32
	var GX, GY, pG, GZ, G4, Ha, eN, hV, Hb, Hc, Hd, He, bm, Hf, pH, pI int32
	var pJ, pK, pL, pM, pN, eO, pO, pP, pQ, pR, pS, dB, pT, pU, pV, pW int32
	var pX, pY, Hg, Hh, Hi, pZ, p0, Hj, Hk, bn, p1, Hl, p2, Hm, p3, Hn int32
	var Ho, bo, gp, p4, p5, Hp, Hq, dC, dD, eP, p6, p7, p8, p9, qa, Hr int32
	var cq, qb, aE, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, Hs, Ht, bp int32
	var F, qm, qn, qo, qp, qq, Hu, Hv, Hw, Hx, qr, Hy, Hz, HA, HB, qs int32
	var HC, HD, HE, HF, qt, HG, HH, HI, HJ, qu, HK, HL, HM, HN, qv, HO int32
	var HP, HQ, HR, qw, HS, HT, HU, HV, qx, HW, HX, HY, HZ, hW, H0, H1 int32
	var H2, H3, G, qy, qz, H4, H5, H6, qA, qB, H7, H8, H9, qC, qD, Ia int32
	var Ib, Ic, qE, qF, Id, Ie, If, qG, qH, Ig, Ih, Ii, qI, qJ, Ij, Ik int32
	var Il, qK, qL, Im, In, Io, qM, qN, Ip, Iq, Ir, qO, qP, Is, It, Iu int32
	var qQ, qR, Iv, Iw, Ix, gq, eQ, Iy, Iz, IA, IB, bq, IC, qS, qT, qU int32
	var qV, qW, qX, qY, eR, qZ, q0, q1, q2, q3, dE, q4, q5, q6, q7, q8 int32
	var q9, ID, IE, IF, ra, rb, IG, IH, aL, II, IJ, br, IK, rc, IL, rd int32
	var IM, IN, cr, re, rf, IO, IP, dF, dG, rg, rh, ri, rj, rk, rl, IQ int32
	var cs, rm, aF, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, IR, IS int32
	var bs, H, IT, IU, IV, IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5, I6 int32
	var I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm int32
	var Jn, Jo, Jp, Jq, Jr, Js, A, ry, rz, Jt, Ju, Jv, rA, rB, Jw, Jx int32
	var Jy, rC, rD, Jz, JA, JB, rE, rF, JC, JD, JE, rG, rH, JF, JG, JH int32
	var rI, rJ, JI, JJ, JK, rK, rL, JL, JM, JN, rM, rN, JO, JP, JQ, rO int32
	var rP, JR, JS, JT, rQ, rR, JU, JV, JW, rS, rT, JX, JY, JZ, gr, eS int32
	var J0, J1, J2, J3, bt, J4, rU, rV, rW, rX, rY, rZ, r0, eT, r1, r2 int32
	var r3, r4, r5, r6, dH, r7, r8, r9, sa, sb, sc, J5, J6, J7, sd, se int32
	var sf, J8, J9, aG, Ka, Kb, bu, Kc, sg, Kd, sh, Ke, Kf, bv, si, sj int32
	var Kg, Kh, dI, gs, dJ, sk, sl, sm, sn, hX, Ki, ct, so, aM, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, gt, sy, q, sz, sA, hY, Kj, Kk, Kl int32
	var Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB int32
	var KC, KD, KE, KF, KG, KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR int32
	var KS, KT, KU, KV, KW, k, sB, sC, sD, KX, KY, KZ, sE, sF, K0, K1 int32
	var K2, sG, sH, K3, K4, K5, sI, sJ, K6, K7, K8, sK, sL, K9, La, Lb int32
	var sM, sN, Lc, Ld, Le, sO, sP, Lf, Lg, Lh, sQ, sR, Li, Lj, Lk, sS int32
	var sT, Ll, Lm, Ln, sU, sV, Lo, Lp, Lq, sW, sX, Lr, Ls, Lt, sY, sZ int32
	var Lu, Lv, Lw, gu, eU, Lx, Ly, Lz, LA, aN, LB, LC, hZ, s0, s1, s2 int32
	var s3, s4, s5, s6, s7, dK, s8, s9, ta, tb, tc, td, LD, LE, LF, te int32
	var tf, LG, LH, cu, tg, aH, th, ti, tj, LI, LJ, LK, tk, tl, LL, LM int32
	var LN, tm, tn, LO, LP, LQ, gv, eV, LR, LS, LT, LU, cv, LV, eW, to int32
	var dL, tp, tq, tr, ts, tt, tu, LW, LX, LY, tv, tw, tx, LZ, L0, f int32
	var L3, L4, ty, tz, tA, L6, Ma, tB, h0, aq, tC, h1, tD, Mb, Mc, Md int32
	var tE, tF, Me, Mf, Mg, gw, eX, Mh, Mi, Mj, Mk, aO, Ml, eY, Mm, Mn int32
	var Mo, tG, Mp, Mq, tH, tI, tJ, tK, aj, tL, h2, tM, Mr, Ms, Mt, tN int32
	var tO, Mu, Mv, Mw, tP, tQ, Mx, My, Mz, gx, eZ, MA, MB, MC, MD, aP int32
	var ME, e0, MF, MG, MH, tR, MI, MJ, tS, tT, tU, tV, ar, tW, h3, tX int32
	var MK, ML, MM, tY, tZ, MN, MO, MP, gy, e1, MQ, MR, MS, MT, aQ, MU int32
	var e2, MV, MW, MX, t0, MY, MZ, t1, t2, t3, t4, af, t5, gz, t6, M0 int32
	var M1, M2, t7, t8, M3, M4, M5, t9, ua, M6, M7, M8, gA, e3, M9, Na int32
	var Nb, Nc, aR, Nd, e4, Ne, Nf, Ng, ub, Nh, Ni, uc, ud, ue, uf, as int32
	var ug, h4, uh, Nj, Nk, Nl, ui, uj, Nm, Nn, No, gB, e5, Np, Nq, Nr int32
	var Ns, aS, Nt, e6, Nu, Nv, Nw, uk, Nx, Ny, ul, um, un, uo, aT, up int32
	var uq, ur, Nz, NA, NB, gC, e7, NC, ND, NE, NF, aU, NG, e8, NH, NI int32
	var NJ, us, NK, NL, ut, uu, uv, uw, at, ux, h5, uy, NM, NN, NO, uz int32
	var uA, NP, NQ, NR, gD, e9, NS, NT, NU, NV, aV, NW, fa, NX, NY, NZ int32
	var uB, N0, N1, uC, uD, uE, uF, uG, N2, N3, cw, N4, uH, uI, N5, N6 int32
	var N7, uJ, uK, uL, uM, K, uN, dM, uO, N8, N9, Oa, uP, uQ, Ob, Oc int32
	var Od, uR, uS, Oe, Of, Og, uT, uU, Oh, Oi, Oj, uV, uW, Ok, Ol, Om int32
	var gE, fb, On, Oo, Op, Oq, bw, Or, fc, uX, uY, Os, Ot, Ou, uZ, u0 int32
	var au, u1, h6, u2, Ov, Ow, Ox, u3, u4, Oy, Oz, OA, gF, fd, OB, OC int32
	var OD, OE, bx, OF, fe, u5, u6, OG, OH, OI, u7, u8, ag, u9, gG, va int32
	var OJ, OK, OL, vb, vc, OM, ON, OO, vd, ve, OP, OQ, OR, gH, ff, OS int32
	var OT, OU, OV, by, OW, fg, vf, vg, OX, OY, OZ, vh, vi, L, vj, dN int32
	var vk, O0, O1, O2, vl, vm, O3, O4, O5, vn, vo, O6, O7, O8, vp, vq int32
	var O9, Pa, Pb, gI, fh, Pc, Pd, Pe, Pf, ah, Pg, h7, Ph, Pi, vr, vs int32
	var Pj, Pk, vt, Pl, Pm, fi, h8, vu, Pn, Po, Pp, vv, vw, Pq, Pr, bz int32
	var Ps, vx, Pt, vy, Pu, Pv, cx, vz, vA, vB, Pw, Px, Py, vC, vD, vE int32
	var j, vF, gJ, vG, Pz, PA, PB, vH, vI, PC, PD, PE, vJ, vK, PF, PG int32
	var PH, gK, fj, PI, PJ, PK, PL, bA, PM, fk, vL, vM, PN, PO, PP, vN int32
	var vO, vP, vQ, PQ, PR, PS, vR, vS, PT, PU, PV, vT, vU, PW, PX, PY int32
	var gL, fl, PZ, P0, P1, P2, bB, P3, fm, vV, vW, P4, P5, P6, vX, vY int32
	var vZ, av, v0, h9, v1, P7, P8, P9, v2, v3, Qa, Qb, Qc, gM, fn, Qd int32
	var Qe, Qf, Qg, bC, Qh, fo, v4, v5, Qi, Qj, Qk, v6, v7, R, v8, fp int32
	var v9, Ql, Qm, Qn, wa, wb, Qo, Qp, Qq, wc, wd, Qr, Qs, Qt, we, wf int32
	var Qu, Qv, Qw, gN, fq, Qx, Qy, Qz, QA, bD, QB, fr, wg, wh, QC, QD int32
	var QE, wi, wj, aw, wk, ia, wl, QF, QG, QH, wm, wn, QI, QJ, QK, gO int32
	var fs, QL, QM, QN, QO, bE, QP, ft, wo, wp, QQ, QR, QS, wq, wr, ai int32
	var ws, gP, wt, QT, QU, QV, wu, wv, QW, QX, QY, ww, wx, QZ, Q0, Q1 int32
	var gQ, fu, Q2, Q3, Q4, Q5, bF, Q6, fv, wy, wz, Q7, Q8, Q9, wA, wB int32
	var dO, wC, wD, Ra, Rb, Rc, wE, wF, wG, wH, wI, gR, fw, S, T, U int32
	var wJ, gS, gT, gU, wK, B, C, D, fx, bG, bH, bI, gV, wL, wM, N int32
	var O, P, Q, wN, gW, ib, gX, aW, ic, id, ie, ig, ih, wO, ak, ii int32
	var wP, wQ, wR, wS, wT, wU, ij, ik, il, im, in, io, ip, wV, ax, aI int32
	var wW, wX, wY, wZ, w0, w1, w2, w3, iq, al, ay, w4, w5, w6, l, n int32
	var o, w7, w8, w9, xa, gY, xb, xc, xd, gZ, cy, cz, cA, V, W, X int32
	var g0, aX, aY, aZ, xe, xf, xg, xh, ir, fy, fz, fA, fB, is, it, iu int32
	var iv, iw, xi, bJ, bK, bL, bM, xj, ix, iy, iz, iA, iB, iC, xk, r int32
	var s, xl, t, u, v, w, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv int32
	var xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, Y, Z, aa, ab int32
	var xI, cB, cC, cD, cE, cF, cG, xJ, xK, xL, xM, xN, xO, xP, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, g1, g2, g3, g4, g5, g6, g7, g8, g9, xQ int32
	var xR, fC, fD, fE, fF, fG, fH, fI, fJ, iL, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, xS, xT, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, xU, xV, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, ea, eb, ec, ed, ee, ef, eg, eh, ei, xW int32
	var xX, ej, ek, el, em, en, eo, ep, eq, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, xY, xZ, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, x0, x1, er, es, et, eu, ev, ew, b5, b6, b7, b8, b9, ca, x2 int32
	var x3, fT, fU, fV, fW, fX, cV, cW, cX, cY, cZ, x4, x5, fY, fZ, f0 int32
	var f1, ha, hb, hc, hd, x6, x7, x8, Rd, Re, Rf, iM, iN, x9, ya, yb int32
	var yc, yd, d, c, e, Rg, ye, Rh, Ri, iO, yf, he, Rj, yg, yh, Rk int32
	var Rl, Rm, Rn, a0, Ro, Rp, yi, iP, iQ int32
	var Rq, Rr, Rs int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ys, CW, Dc, Dv, DD, Fx, Hf, IC, J4, LB, LV, Ml, ME, MU, Nd, Nt
	_, _, _, _, _, _, _, _, _, _, _, _, _ = NG, NW, N4, Or, OF, OW, Pg, PM, P3, Qh, QB, QP, Q6
	f2 = 0
	yj = m.G0
	b = yj - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f2
	yk = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[186])))
	if iR == f2 {
		goto dn
	}
	if iR == l0 {
		iP = b
		iQ = f2
		goto ax
	}
	yl = m.G1
	ym = m.G6
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	m.Env.PyErr_SetString(m, yn, yl+118202)
	a = m.M
	iP = b
	iQ = -1
ax:
	m.G0 = iP + 272
	return iQ
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	iS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iS {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iS + 1
do:
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[186]))) = l0
	f3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[187]))) = f3
	hf = 0
	if f3 != 0 {
		goto dp
	}
	d = hf
	c = b
	e = 1
a:
	Rg = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[186])))
	if ye == 0 {
		goto dq
	}
	Rh = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[187])))
	if d^1|base.B2i32(Ri == 0) != 0 {
		he = ye
		goto dr
	}
	iO = m.G1
	Fn9830(m, iO+23747, e, iO+2063)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[186])))
	if yf == 0 {
		a0 = c
		goto v
	}
	he = yf
dr:
	Rj = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[186]))) = 0
	yg = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < yg {
		a0 = c
		goto v
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = yh
	if yh != 0 {
		a0 = c
		goto v
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	a0 = c
v:
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[186])))
	if Rp != 0 {
		goto ds
	}
	yi = -1
dt:
	iP = a0
	iQ = yi
	goto ax
dp:
	iU = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < iU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = iU + 1
du:
	iV = m.G1
	iW = m.Env.PyImport_AddModuleRef(m, iV+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[188]))) = iW
	if iW == 0 {
		d = hf
		c = b
		e = 1
		goto a
	}
	iX = m.G1
	iY = m.Env.PyImport_AddModuleRef(m, iX+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[189]))) = iY
	if iY == 0 {
		d = hf
		c = b
		e = 1
		goto a
	}
	iZ = 0
	hg = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[186])))
	yp = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[188])))
	yq = m.Env.PyObject_SetAttrString(m, yo, hg+93996, yp)
	a = m.M
	if !(iZ <= yq) {
		d = iZ
		c = b
		e = 1
		goto a
	}
	yr = m.G7
	hh = *(*int32)(unsafe.Add(a, uint32(yr)))
	if hh&-65536 == 51314688 {
		goto dv
	}
	i0 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(hh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(hh)>>(uint(i0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hi + 23752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi + 53884
	i1 = b + 64
	ys = m.Env.PyOS_snprintf(m, i1, int32(200), hi+71310, b+i0)
	a = m.M
	i2 = 1
	hj = 0
	yt = m.Env.PyErr_WarnEx(m, hj, i1, i2)
	a = m.M
	if yt < hj {
		d = hj
		c = b
		e = i2
		goto a
	}
dv:
	i3 = 0
	yu = m.G1
	i4 = m.Env.PyTuple_New(m, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[190]))) = i4
	if i4 == 0 {
		d = i3
		c = b
		e = 1
		goto a
	}
	i5 = 0
	i6 = m.G1
	i7 = m.Env.PyBytes_FromStringAndSize(m, i6+122704, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[191]))) = i7
	if i7 == 0 {
		d = i5
		c = b
		e = 1
		goto a
	}
	i8 = 0
	i9 = m.G1
	ja = m.Env.PyUnicode_FromStringAndSize(m, i9+122704, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[192]))) = ja
	if ja == 0 {
		d = i8
		c = b
		e = 1
		goto a
	}
	hk = 0
	ac = m.Env.PyBytes_FromStringAndSize(m, hk, int32(5741))
	a = m.M
	if ac == hk {
		d = hk
		c = b
		e = 1
		goto a
	}
	ex = ac + 16
	jb = 0
	jc = jb
	hl = jb
dw:
	yv = m.G1
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(yv+669760+hl))))
	c0 = jc
	f4 = yw | 65280
	cb = hl + 1
dx:
	if f4&1 == 0 {
		goto dy
	}
	yx = m.G1
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(yx+669760+cb))))
	*(*uint8)(unsafe.Add(a, uint32(ex+c0))) = uint8(yy)
	jd = 1
	f6 = c0 + jd
	f7 = cb + jd
dz:
	if 5741 <= uint32(f6) {
		goto dA
	}
	if f4&512 == 0 {
		jc = f6
		hl = f7
		goto dw
	}
	c0 = f6
	f4 = int32(uint32(f4) >> 1)
	cb = f7
	goto dx
dA:
	if f7 != 3670 {
		goto dB
	}
	hq = 0
	hr = hq
	f8 = hq
	hs = hq
dC:
	yC = m.G1
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(yC+668608+f8))))
	jh = yD & 127
	ji = 0
	f9 = m.Env.PyUnicode_DecodeUTF8(m, ex+hr, jh, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f9
	if f9 == ji {
		ga = f9
		goto ay
	}
	if uint32(hs) < 32 {
		ga = f9
		goto ay
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	yE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ga = yE
ay:
	if ga != 0 {
		goto dD
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jj {
		goto az
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jk
	if jk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	yd = 1
dE:
	d = 0
	c = b
	e = yd
	goto a
dy:
	je = cb + 2
	yz = m.G1
	jf = yz + 669760 + cb
	jg = int32(*(*int8)(unsafe.Add(a, uint32(jf))))
	hm = jg & 255
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(jf+1))))
	if jg <= -1 {
		goto dF
	}
	hn = je
	f5 = ey
	ho = hm
aA:
	hp = f5 + 3
	if hp == 0 {
		goto dG
	}
	base.MemoryCopy(m, ex+c0, ex+(c0-(ho+f5))+-3, hp)
dG:
	f6 = hp + c0
	f7 = hn
	goto dz
dF:
	if !(base.I32_extend8_s(ey) < 0) {
		hn = je
		f5 = ey & 31
		ho = ey<<2&384 + hm
		goto aA
	}
	yA = m.G1
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(yA+669760+cb+2))))
	hn = cb + 3
	f5 = yB
	ho = ey<<7&16256 + hm
	goto aA
aB:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = yb
	c = b
	e = yc
	goto a
dB:
	Rd = m.G1
	Re = m.G6
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)))
	m.Env.PyErr_SetString(m, Rf, Rd+70322)
	a = m.M
	iM = 1
	iN = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < x9 {
		d = iN
		c = b
		e = iM
		goto a
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ya
	if ya != 0 {
		d = iN
		c = b
		e = iM
		goto a
	}
	yb = iN
	yc = iM
	goto aB
dH:
	ht = jl
	gb = -120
dI:
	jn = m.G1
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(jn+669632+gb+120))))
	jo = yG & 511
	jp = m.Env.PyBytes_FromStringAndSize(m, ex+ht, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn+995652+gb+1460))) = jp
	if jp != 0 {
		goto dJ
	}
	hu = 1
	hv = 0
	jq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jq {
		d = hv
		c = b
		e = hu
		goto a
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jr
	if jr == 0 {
		yb = hv
		yc = hu
		goto aB
	}
	d = hv
	c = b
	e = hu
	goto a
dD:
	yF = m.G1
	*(*int32)(unsafe.Add(a, uint32(yF+995652+f8+320))) = ga
	jl = hr + jh
	jm = hs + 1
	if jm != 255 {
		hr = jl
		f8 = f8 + 4
		hs = jm
		goto dC
	}
	goto dH
dK:
	jt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	hw = 320
dL:
	jv = 1
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH+995652+hw)))
	yJ = m.Env.PyObject_Hash(m, yI)
	a = m.M
	if yJ == -1 {
		yd = jv
		goto dE
	}
	jw = hw + 4
	if jw != 1460 {
		hw = jw
		goto dL
	}
	cc = 0
	yK = m.G1
	jx = m.Env.PyLong_FromLong(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[193]))) = jx
	if jx == cc {
		d = cc
		c = b
		e = jv
		goto a
	}
	ez = 1
	yL = m.G1
	jy = m.Env.PyLong_FromLong(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[194]))) = jy
	if jy == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yM = m.G1
	jz = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[195]))) = jz
	if jz == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yN = m.G1
	jA = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[196]))) = jA
	if jA == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yO = m.G1
	jB = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[197]))) = jB
	if jB == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yP = m.Env.PyErr_Occurred(m)
	a = m.M
	if yP != 0 {
		goto f
	}
	yQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yQ
	jC = 1
	eA = m.Env.PyTuple_Pack(m, jC, b)
	a = m.M
	if eA == 0 {
		goto dM
	}
	jD = m.G1
	jE = Fn9803(m, 0, jD+876704, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[198]))) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jF {
		jH = jE
		goto dN
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = jG
	if jG != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dO:
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[198])))
	jH = yS
dN:
	if jH != 0 {
		goto aD
	}
dM:
	yT = m.Env.PyErr_Occurred(m)
	a = m.M
	if yT == 0 {
		goto aD
	}
	d = jC
	c = b
	e = 1
	goto a
dJ:
	js = gb + 4
	if js != 0 {
		ht = ht + jo
		gb = js
		goto dI
	}
	goto dK
f:
	x8 = 1
	d = x8
	c = b
	e = x8
	goto a
aD:
	yU = m.Env.PyErr_Occurred(m)
	a = m.M
	if yU != 0 {
		goto f
	}
	hx = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[198])))
	jI = Fn9803(m, yV, hx+876792, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[199]))) = jI
	if jI != 0 {
		goto dP
	}
	yW = m.Env.PyErr_Occurred(m)
	a = m.M
	if yW != 0 {
		goto f
	}
dP:
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[200])))
	if yY == 0 {
		goto dQ
	}
	hy = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[186])))
	y0 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[201])))
	y1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[202])))
	y2 = m.Env.PyObject_SetAttr(m, yZ, y0, y1)
	a = m.M
	if y2 < 0 {
		goto f
	}
dQ:
	hz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hz == 0 {
		goto f
	}
	y3 = m.G1
	y4 = m.Env.PyDict_GetItemString(m, hz, y3+23752)
	a = m.M
	if y4 != 0 {
		goto dR
	}
	jJ = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[186])))
	y6 = m.Env.PyDict_SetItemString(m, hz, jJ+23752, y5)
	a = m.M
	if y6 < 0 {
		goto f
	}
dR:
	y7 = Fn9804(m)
	a = m.M
	if y7 < 0 {
		goto f
	}
	y8 = Fn9805(m)
	a = m.M
	if y8 < 0 {
		goto f
	}
	y9 = Fn9806(m)
	a = m.M
	if y9 < 0 {
		goto f
	}
	za = Fn9807(m)
	a = m.M
	if za < 0 {
		goto f
	}
	zb = Fn9808(m)
	a = m.M
	if zb < 0 {
		goto f
	}
	zc = Fn9809(m)
	a = m.M
	if zc < 0 {
		goto f
	}
	zd = Fn9810(m)
	a = m.M
	if zd < 0 {
		goto f
	}
	ze = Fn9811(m)
	a = m.M
	if ze < 0 {
		goto f
	}
	zf = Fn9812(m)
	a = m.M
	if zf < 0 {
		goto f
	}
	zg = Fn9813(m)
	a = m.M
	if zg < 0 {
		goto f
	}
	hA = 0
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[203])))
	cd = Fn9814(m, zi, hA, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	g = 1
	if cd == 0 {
		d = g
		c = b
		e = 34
		goto a
	}
	jK = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[187])))
	zk = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[203])))
	zl = m.Env.PyDict_SetItem(m, zj, zk, cd)
	a = m.M
	if 0 <= zl {
		goto dS
	}
	Y = 34
	Z = cd
	aa = hA
	ab = 0
j:
	xI = 0
	cB = Y
	cC = Z
	cD = xI
	cE = aa
	cF = ab
	cG = xI
z:
	xJ = cB
	xK = cC
	xL = 0
	xM = cD
	xN = cE
	xO = cF
	xP = cG
dT:
	iD = xJ
	iE = xK
	iF = xL
	iG = xM
	iH = xN
	iI = xO
	iJ = xP
	iK = 0
aE:
	g1 = iD
	g2 = iE
	g3 = iF
	g4 = 0
	g5 = iG
	g6 = iH
	g7 = iI
	g8 = iJ
	g9 = iK
dU:
	xQ = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < xQ {
		fC = g1
		fD = g3
		fE = g4
		fF = g5
		fG = g6
		fH = g7
		fI = g8
		fJ = g9
		goto R
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = xR
	if xR != 0 {
		fC = g1
		fD = g3
		fE = g4
		fF = g5
		fG = g6
		fH = g7
		fI = g8
		fJ = g9
		goto R
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	fC = g1
	fD = g3
	fE = g4
	fF = g5
	fG = g6
	fH = g7
	fI = g8
	fJ = g9
R:
	iL = 0
	if fE == iL {
		d0 = g
		d1 = b
		d2 = fC
		d3 = fD
		d4 = fF
		d5 = fG
		d6 = fH
		d7 = fI
		d8 = fJ
		d9 = iL
		goto H
	}
	dP = g
	dQ = b
	dR = fC
	dS = fD
	dT = fE
	dU = fF
	dV = fG
	dW = fH
	dX = fI
	dY = fJ
	dZ = iL
S:
	xS = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < xS {
		d0 = dP
		d1 = dQ
		d2 = dR
		d3 = dS
		d4 = dU
		d5 = dV
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		goto H
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = xT
	if xT != 0 {
		d0 = dP
		d1 = dQ
		d2 = dR
		d3 = dS
		d4 = dU
		d5 = dV
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		goto H
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	d0 = dP
	d1 = dQ
	d2 = dR
	d3 = dS
	d4 = dU
	d5 = dV
	d6 = dW
	d7 = dX
	d8 = dY
	d9 = dZ
H:
	if d8 == 0 {
		fK = d0
		fL = d1
		fM = d2
		fN = d3
		fO = d4
		fP = d5
		fQ = d6
		fR = d7
		fS = d9
		goto T
	}
	bN = d0
	bO = d1
	bP = d2
	bQ = d3
	bR = d4
	bS = d5
	bT = d6
	bU = d7
	bV = d8
	bW = d9
A:
	xU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < xU {
		fK = bN
		fL = bO
		fM = bP
		fN = bQ
		fO = bR
		fP = bS
		fQ = bT
		fR = bU
		fS = bW
		goto T
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = xV
	if xV != 0 {
		fK = bN
		fL = bO
		fM = bP
		fN = bQ
		fO = bR
		fP = bS
		fQ = bT
		fR = bU
		fS = bW
		goto T
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	fK = bN
	fL = bO
	fM = bP
	fN = bQ
	fO = bR
	fP = bS
	fQ = bT
	fR = bU
	fS = bW
T:
	if fN == 0 {
		ej = fK
		ek = fL
		el = fM
		em = fO
		en = fP
		eo = fQ
		ep = fR
		eq = fS
		goto I
	}
	ea = fK
	eb = fL
	ec = fM
	ed = fN
	ee = fO
	ef = fP
	eg = fQ
	eh = fR
	ei = fS
U:
	xW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < xW {
		ej = ea
		ek = eb
		el = ec
		em = ee
		en = ef
		eo = eg
		ep = eh
		eq = ei
		goto I
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = xX
	if xX != 0 {
		ej = ea
		ek = eb
		el = ec
		em = ee
		en = ef
		eo = eg
		ep = eh
		eq = ei
		goto I
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	ej = ea
	ek = eb
	el = ec
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
I:
	if eq == 0 {
		cH = ej
		cI = ek
		cJ = el
		cK = em
		cL = en
		cM = eo
		cN = ep
		goto B
	}
	bX = ej
	bY = ek
	bZ = el
	b0 = em
	b1 = en
	b2 = eo
	b3 = ep
	b4 = eq
C:
	xY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < xY {
		cH = bX
		cI = bY
		cJ = bZ
		cK = b0
		cL = b1
		cM = b2
		cN = b3
		goto B
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = xZ
	if xZ != 0 {
		cH = bX
		cI = bY
		cJ = bZ
		cK = b0
		cL = b1
		cM = b2
		cN = b3
		goto B
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	cH = bX
	cI = bY
	cJ = bZ
	cK = b0
	cL = b1
	cM = b2
	cN = b3
B:
	if cK == 0 {
		er = cH
		es = cI
		et = cJ
		eu = cL
		ev = cM
		ew = cN
		goto J
	}
	cO = cH
	cP = cI
	cQ = cJ
	cR = cK
	cS = cL
	cT = cM
	cU = cN
K:
	x0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < x0 {
		er = cO
		es = cP
		et = cQ
		eu = cS
		ev = cT
		ew = cU
		goto J
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = x1
	if x1 != 0 {
		er = cO
		es = cP
		et = cQ
		eu = cS
		ev = cT
		ew = cU
		goto J
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	er = cO
	es = cP
	et = cQ
	eu = cS
	ev = cT
	ew = cU
J:
	if ew == 0 {
		fT = er
		fU = es
		fV = et
		fW = eu
		fX = ev
		goto V
	}
	b5 = er
	b6 = es
	b7 = et
	b8 = eu
	b9 = ev
	ca = ew
D:
	x2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < x2 {
		fT = b5
		fU = b6
		fV = b7
		fW = b8
		fX = b9
		goto V
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = x3
	if x3 != 0 {
		fT = b5
		fU = b6
		fV = b7
		fW = b8
		fX = b9
		goto V
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	fT = b5
	fU = b6
	fV = b7
	fW = b8
	fX = b9
V:
	if fX == 0 {
		fY = fT
		fZ = fU
		f0 = fV
		f1 = fW
		goto W
	}
	cV = fT
	cW = fU
	cX = fV
	cY = fW
	cZ = fX
L:
	x4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < x4 {
		fY = cV
		fZ = cW
		f0 = cX
		f1 = cY
		goto W
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = x5
	if x5 != 0 {
		fY = cV
		fZ = cW
		f0 = cX
		f1 = cY
		goto W
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	fY = cV
	fZ = cW
	f0 = cX
	f1 = cY
W:
	if f1 == 0 {
		d = fY
		c = fZ
		e = f0
		goto a
	}
	ha = fY
	hb = fZ
	hc = f0
	hd = f1
dV:
	x6 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < x6 {
		d = ha
		c = hb
		e = hc
		goto a
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = x7
	if x7 != 0 {
		d = ha
		c = hb
		e = hc
		goto a
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	d = ha
	c = hb
	e = hc
	goto a
dS:
	jL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jL {
		goto aF
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jM
	if jM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aF:
	hB = 0
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[204])))
	ce = Fn9814(m, zn, hB, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	if ce == 0 {
		d = g
		c = b
		e = 35
		goto a
	}
	jN = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[187])))
	zp = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[204])))
	zq = m.Env.PyDict_SetItem(m, zo, zp, ce)
	a = m.M
	if !(0 <= zq) {
		Y = 35
		Z = ce
		aa = hB
		ab = 0
		goto j
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jO {
		goto aG
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jP
	if jP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aG:
	gc = 0
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[205])))
	cf = Fn9814(m, zs, gc, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	if cf == 0 {
		d = g
		c = b
		e = 36
		goto a
	}
	jQ = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[187])))
	zu = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[205])))
	zv = m.Env.PyDict_SetItem(m, zt, zu, cf)
	a = m.M
	if !(0 <= zv) {
		Y = 36
		Z = cf
		aa = gc
		ab = 0
		goto j
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jR {
		goto aH
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jS
	if jS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aH:
	jT = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[207])))
	a1 = Fn9814(m, zx, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if a1 == 0 {
		d = 1
		c = b
		e = 37
		goto a
	}
	jU = 37
	zy = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[206])))
	c1 = Fn9815(m, a1, jV)
	a = m.M
	if c1 == 0 {
		xF = jU
		xG = a1
		xH = gc
		goto aI
	}
	jW = 0
	zz = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[187])))
	zB = m.Env.PyDict_SetItem(m, zA, jV, c1)
	a = m.M
	if zB < jW {
		t = jU
		u = a1
		v = c1
		w = jW
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < jX {
		goto aJ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jY
	if jY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aJ:
	jZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jZ {
		goto aK
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j0
	if j0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aK:
	j1 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zC
	zD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[209])))
	a2 = Fn9814(m, zD, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	if a2 != 0 {
		goto dW
	}
	d = 1
	c = b
	e = 38
	goto a
aI:
	Y = xF
	Z = xG
	aa = xH
	ab = 0
	goto j
aL:
	xE = 0
	g1 = xx
	g2 = xy
	g3 = xE
	g4 = xz
	g5 = xA
	g6 = xB
	g7 = xC
	g8 = xD
	g9 = xE
	goto dU
aM:
	xx = xr
	xy = xs
	xz = xt
	xA = 0
	xB = xu
	xC = xv
	xD = xw
	goto aL
aN:
	xr = xm
	xs = xn
	xt = xo
	xu = xp
	xv = xq
	xw = 0
	goto aM
b:
	xm = t
	xn = u
	xo = v
	xp = 0
	xq = w
	goto aN
dW:
	j2 = 38
	zE = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[208])))
	c2 = Fn9815(m, a2, j3)
	a = m.M
	if c2 == 0 {
		r = j2
		s = a2
		goto c
	}
	j4 = 0
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[187])))
	zH = m.Env.PyDict_SetItem(m, zG, j3, c2)
	a = m.M
	if zH < j4 {
		t = j2
		u = a2
		v = c2
		w = j4
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < j5 {
		goto aO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = j6
	if j6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aO:
	j7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j7 {
		goto aP
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j8
	if j8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9816(m, c3, b+60, b+56, b+52)
	a = m.M
	j9 = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zI
	hC = 0
	zJ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[209])))
	c4 = Fn9814(m, zJ, b+64, 1)
	a = m.M
	if c4 == hC {
		hD = hC
		goto aQ
	}
	zK = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[210])))
	c5 = Fn9815(m, c4, ka)
	a = m.M
	if c5 == 0 {
		hD = hC
		goto aQ
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[187])))
	zN = m.Env.PyDict_SetItem(m, zM, ka, c5)
	a = m.M
	if 0 <= zN {
		goto dX
	}
	hD = c5
aQ:
	Fn9801(m, c4)
	a = m.M
	Fn9801(m, hD)
	a = m.M
	zO = m.G3
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = Fn9817(m, c3, zP)
	a = m.M
	if zQ == 0 {
		goto dY
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(c3)+88)) = kb
	if gd == kb {
		goto X
	}
	kc = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kc {
		goto X
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kd
	if kd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
X:
	zR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	zS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9818(m, c3, zR, zS, zT)
	a = m.M
dZ:
	am = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zX
	zY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zY
	zZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zZ
	z0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z1
	z2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z2
	z3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z3
	Rq = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Rq
	z4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z4
	z5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[221])))
	cg = Fn9814(m, z6, b+64, 11)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	if cg != 0 {
		goto d0
	}
	d = 1
	c = b
	e = 46
	goto a
c:
	xl = 0
	Y = r
	Z = s
	aa = xl
	ab = xl
	goto j
aR:
	lS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lS {
		goto aS
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lT
	if lT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aS:
	if lR == 0 {
		goto M
	}
	lU = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = BB
	BC = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[223])))
	ba = Fn9814(m, BC, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	if ba != 0 {
		goto d1
	}
	d = 1
	c = b
	e = 59
	goto a
aT:
	lQ = 0
	xm = 46
	xn = cg
	xo = c6
	xp = lQ
	xq = lQ
	goto aN
dY:
	By = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9818(m, c3, By, Bz, BA)
	a = m.M
	d = 1
	c = b
	e = 41
	goto a
dX:
	ke = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ke {
		goto aU
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kf
	if kf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aU:
	kg = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kg {
		goto aV
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kh
	if kh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aV:
	zU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9801(m, zU)
	a = m.M
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ki
	zV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9801(m, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ki
	zW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9801(m, zW)
	a = m.M
	goto dZ
d0:
	az = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Aa
	Ab = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ac
	Ad = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ad
	Rr = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Rr
	Ae = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Af
	hE = 0
d2:
	kj = *(*int32)(unsafe.Add(a, uint32(b+64+hE)))
	c6 = Fn9815(m, cg, kj)
	a = m.M
	if c6 == 0 {
		goto aT
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[187])))
	Ai = m.Env.PyDict_SetItem(m, Ah, kj, c6)
	a = m.M
	if Ai < 0 {
		goto aT
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kk {
		goto aW
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kl
	if kl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aW:
	km = hE + 4
	if km != 44 {
		hE = km
		goto d2
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kn {
		goto aX
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ko
	if ko != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aX:
	kp = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[225])))
	a3 = Fn9814(m, Ak, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if a3 == 0 {
		d = 1
		c = b
		e = 48
		goto a
	}
	kq = 48
	Al = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[224])))
	c7 = Fn9815(m, a3, kr)
	a = m.M
	if c7 == 0 {
		r = kq
		s = a3
		goto c
	}
	ks = 0
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[187])))
	Ao = m.Env.PyDict_SetItem(m, An, kr, c7)
	a = m.M
	if Ao < ks {
		t = kq
		u = a3
		v = c7
		w = ks
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kt {
		goto aY
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ku
	if ku != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aY:
	kv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aZ:
	kx = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[227])))
	a4 = Fn9814(m, Aq, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if a4 == 0 {
		d = 1
		c = b
		e = 50
		goto a
	}
	ky = 50
	Ar = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[226])))
	c8 = Fn9815(m, a4, kz)
	a = m.M
	if c8 == 0 {
		r = ky
		s = a4
		goto c
	}
	kA = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[187])))
	Au = m.Env.PyDict_SetItem(m, At, kz, c8)
	a = m.M
	if Au < kA {
		t = ky
		u = a4
		v = c8
		w = kA
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kB {
		goto a0
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kC
	if kC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
a0:
	kD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kD {
		goto a1
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kE
	if kE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	eB = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Av
	Aw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ax
	Ay = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[232])))
	I = Fn9814(m, Az, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	if I == 0 {
		d = 1
		c = b
		e = 51
		goto a
	}
	ge = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[231])))
	kG = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[230])))
	kH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[229])))
	a5 = 51
	kI = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[228])))
	c9 = Fn9815(m, I, kI)
	a = m.M
	if c9 == 0 {
		r = a5
		s = I
		goto c
	}
	kJ = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[187])))
	AC = m.Env.PyDict_SetItem(m, AB, kI, c9)
	a = m.M
	if AC < kJ {
		t = a5
		u = I
		v = c9
		w = kJ
		goto b
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kK {
		goto a2
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kL
	if kL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a2:
	da = Fn9815(m, I, kH)
	a = m.M
	if da == 0 {
		r = a5
		s = I
		goto c
	}
	kM = 0
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[187])))
	AF = m.Env.PyDict_SetItem(m, AE, kH, da)
	a = m.M
	if AF < kM {
		t = a5
		u = I
		v = da
		w = kM
		goto b
	}
	kN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kN {
		goto a3
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kO
	if kO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
a3:
	db = Fn9815(m, I, kG)
	a = m.M
	if db == 0 {
		r = a5
		s = I
		goto c
	}
	kP = 0
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[187])))
	AI = m.Env.PyDict_SetItem(m, AH, kG, db)
	a = m.M
	if AI < kP {
		t = a5
		u = I
		v = db
		w = kP
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kQ {
		goto a4
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kR
	if kR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
a4:
	dc = Fn9815(m, I, kF)
	a = m.M
	if dc == 0 {
		r = a5
		s = I
		goto c
	}
	kS = 0
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[187])))
	AL = m.Env.PyDict_SetItem(m, AK, kF, dc)
	a = m.M
	if AL < kS {
		t = a5
		u = I
		v = dc
		w = kS
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kT {
		goto a5
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kU
	if kU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a5:
	kV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kV {
		goto a6
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kW
	if kW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	kX = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[234])))
	a6 = Fn9814(m, AN, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	if a6 == 0 {
		d = 1
		c = b
		e = 52
		goto a
	}
	kY = 52
	AO = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[233])))
	dd = Fn9815(m, a6, kZ)
	a = m.M
	if dd == 0 {
		r = kY
		s = a6
		goto c
	}
	k0 = 0
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[187])))
	AR = m.Env.PyDict_SetItem(m, AQ, kZ, dd)
	a = m.M
	if AR < k0 {
		t = kY
		u = a6
		v = dd
		w = k0
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < k1 {
		goto a7
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = k2
	if k2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
a7:
	k3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k3 {
		goto a8
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k4
	if k4 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a8:
	k5 = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AS
	AT = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[236])))
	a7 = Fn9814(m, AT, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	if a7 == 0 {
		d = 1
		c = b
		e = 53
		goto a
	}
	k6 = 53
	AU = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[235])))
	de = Fn9815(m, a7, k7)
	a = m.M
	if de == 0 {
		r = k6
		s = a7
		goto c
	}
	k8 = 0
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[187])))
	AX = m.Env.PyDict_SetItem(m, AW, k7, de)
	a = m.M
	if AX < k8 {
		t = k6
		u = a7
		v = de
		w = k8
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < k9 {
		goto a9
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = la
	if la != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a9:
	lb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lb {
		goto ba
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lc
	if lc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ba:
	gf = m.G1
	Rs = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Rs
	AY = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[240])))
	J = Fn9814(m, A0, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		d = 1
		c = b
		e = 54
		goto a
	}
	gg = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[239])))
	le = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[238])))
	lf = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[241])))
	a8 = 54
	lg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[237])))
	df = Fn9815(m, J, lg)
	a = m.M
	if df == 0 {
		r = a8
		s = J
		goto c
	}
	lh = 0
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[187])))
	A3 = m.Env.PyDict_SetItem(m, A2, lg, df)
	a = m.M
	if A3 < lh {
		t = a8
		u = J
		v = df
		w = lh
		goto b
	}
	li = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < li {
		goto bb
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lj
	if lj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bb:
	dg = Fn9815(m, J, lf)
	a = m.M
	if dg == 0 {
		r = a8
		s = J
		goto c
	}
	lk = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[187])))
	A6 = m.Env.PyDict_SetItem(m, A5, lf, dg)
	a = m.M
	if A6 < lk {
		t = a8
		u = J
		v = dg
		w = lk
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ll {
		goto bc
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lm
	if lm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bc:
	dh = Fn9815(m, J, le)
	a = m.M
	if dh == 0 {
		r = a8
		s = J
		goto c
	}
	ln = 0
	A7 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[187])))
	A9 = m.Env.PyDict_SetItem(m, A8, le, dh)
	a = m.M
	if A9 < ln {
		t = a8
		u = J
		v = dh
		w = ln
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lo {
		goto bd
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lp
	if lp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bd:
	di = Fn9815(m, J, ld)
	a = m.M
	if di == 0 {
		r = a8
		s = J
		goto c
	}
	lq = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[187])))
	Bc = m.Env.PyDict_SetItem(m, Bb, ld, di)
	a = m.M
	if Bc < lq {
		t = a8
		u = J
		v = di
		w = lq
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lr {
		goto be
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ls
	if ls != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
be:
	lt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lt {
		goto bf
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lu
	if lu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	hF = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bd
	Be = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[223])))
	an = Fn9814(m, Bf, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	if an == 0 {
		d = 1
		c = b
		e = 55
		goto a
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[243])))
	gh = 55
	lx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[242])))
	dj = Fn9815(m, an, lx)
	a = m.M
	if dj == 0 {
		r = gh
		s = an
		goto c
	}
	ly = 0
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[187])))
	Bi = m.Env.PyDict_SetItem(m, Bh, lx, dj)
	a = m.M
	if Bi < ly {
		t = gh
		u = an
		v = dj
		w = ly
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lz {
		goto bg
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lA
	if lA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bg:
	dk = Fn9815(m, an, lw)
	a = m.M
	if dk == 0 {
		r = gh
		s = an
		goto c
	}
	lB = 0
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[187])))
	Bl = m.Env.PyDict_SetItem(m, Bk, lw, dk)
	a = m.M
	if Bl < lB {
		t = gh
		u = an
		v = dk
		w = lB
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bh:
	lE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lE {
		goto bi
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lF
	if lF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bi:
	lG = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bm
	Bn = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[245])))
	a9 = Fn9814(m, Bn, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	if a9 == 0 {
		d = 1
		c = b
		e = 56
		goto a
	}
	lH = 56
	Bo = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[244])))
	dl = Fn9815(m, a9, lI)
	a = m.M
	if dl == 0 {
		r = lH
		s = a9
		goto c
	}
	lJ = 0
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[187])))
	Br = m.Env.PyDict_SetItem(m, Bq, lI, dl)
	a = m.M
	if Br < lJ {
		t = lH
		u = a9
		v = dl
		w = lJ
		goto b
	}
	lK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lK {
		goto bj
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lL
	if lL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bj:
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lM {
		goto bk
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lN
	if lN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bk:
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[211])))
	aA = Fn9819(m, Bt)
	a = m.M
	if aA == 0 {
		d = 1
		c = b
		e = 58
		goto a
	}
	Bu = m.G22
	if aA == Bu {
		goto bl
	}
	Bv = m.G21
	if aA == Bv {
		goto bl
	}
	Bw = m.G5
	if aA != Bw {
		goto d3
	}
bl:
	Bx = m.G22
	lR = base.B2i32(aA == Bx)
	goto aR
d3:
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if lO <= lP {
		lR = lP
		goto aR
	}
	Y = 58
	Z = aA
	aa = lO
	ab = 0
	goto j
Y:
	xk = 0
	iD = ix
	iE = iy
	iF = xk
	iG = xk
	iH = iz
	iI = iA
	iJ = iB
	iK = iC
	goto aE
w:
	xj = 0
	ix = bJ
	iy = bK
	iz = bL
	iA = xj
	iB = xj
	iC = bM
	goto Y
Z:
	xi = 0
	xJ = is
	xK = it
	xL = iu
	xM = xi
	xN = iv
	xO = iw
	xP = xi
	goto dT
E:
	is = fy
	it = fz
	iu = fA
	iv = fB
	iw = 0
	goto Z
bm:
	ir = 0
	ea = g
	eb = b
	ec = xe
	ed = xf
	ee = xg
	ef = ir
	eg = ir
	eh = ir
	ei = xh
	goto U
t:
	xe = aX
	xf = aY
	xg = 0
	xh = aZ
	goto bm
h:
	g0 = 0
	bN = g
	bO = b
	bP = V
	bQ = h
	bR = g0
	bS = g0
	bT = g0
	bU = g0
	bV = W
	bW = X
	goto A
y:
	is = cy
	it = cz
	iu = h
	iv = 0
	iw = cA
	goto Z
bn:
	gZ = 0
	bN = g
	bO = b
	bP = xb
	bQ = h
	bR = gZ
	bS = xc
	bT = gZ
	bU = gZ
	bV = xd
	bW = gZ
	goto A
M:
	eJ = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DH
	DI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = DI
	DJ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = DJ
	DK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = DK
	DL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DL
	du = Fn9826(m, b+64, 5)
	a = m.M
	if du != 0 {
		goto d4
	}
	d = 1
	c = b
	e = 92
	goto a
d1:
	lV = 59
	BD = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[222])))
	dm = Fn9815(m, ba, lW)
	a = m.M
	if dm == 0 {
		r = lV
		s = ba
		goto c
	}
	lX = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[187])))
	BG = m.Env.PyDict_SetItem(m, BF, lW, dm)
	a = m.M
	if BG < lX {
		t = lV
		u = ba
		v = dm
		w = lX
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lY {
		goto bo
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lZ
	if lZ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bo:
	l1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < l1 {
		goto bp
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = l2
	if l2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	hG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = BH
	BI = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[253])))
	ao = Fn9814(m, BJ, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if ao == 0 {
		d = 1
		c = b
		e = 60
		goto a
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[252])))
	gi = 60
	l5 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[251])))
	dn = Fn9815(m, ao, l5)
	a = m.M
	if dn == 0 {
		r = gi
		s = ao
		goto c
	}
	l6 = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[187])))
	BM = m.Env.PyDict_SetItem(m, BL, l5, dn)
	a = m.M
	if BM < l6 {
		t = gi
		u = ao
		v = dn
		w = l6
		goto b
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < l7 {
		goto bq
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = l8
	if l8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bq:
	do = Fn9815(m, ao, l4)
	a = m.M
	if do == 0 {
		r = gi
		s = ao
		goto c
	}
	l9 = 0
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[187])))
	BP = m.Env.PyDict_SetItem(m, BO, l4, do)
	a = m.M
	if BP < l9 {
		t = gi
		u = ao
		v = do
		w = l9
		goto b
	}
	ma = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ma {
		goto br
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mb
	if mb != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
br:
	mc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mc {
		goto bs
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = md
	if md != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[254])))
	dp = Fn9819(m, BR)
	a = m.M
	if dp == 0 {
		d = 1
		c = b
		e = 62
		goto a
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BS
	BT = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BT
	ch = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[257])))
	if ch == hH {
		mj = dp
		goto d5
	}
	me = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < me {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = me + 1
d6:
	dq = m.Env.PyObject_Vectorcall(m, dp, b+68, int32(-2147483647), ch)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mf {
		goto bt
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mg
	if mg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bt:
	mh = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mh {
		goto bu
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mi
	if mi != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bu:
	if dq != 0 {
		goto d7
	}
	mj = 0
d5:
	eC = 0
	d0 = g
	d1 = b
	d2 = 62
	d3 = hH
	d4 = eC
	d5 = eC
	d6 = eC
	d7 = eC
	d8 = mj
	d9 = eC
	goto H
d7:
	dr = 0
	mk = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[187])))
	BV = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[255])))
	BW = m.Env.PyDict_SetItem(m, BU, BV, dq)
	a = m.M
	if !(dr <= BW) {
		Y = 62
		Z = dq
		aa = dr
		ab = 0
		goto j
	}
	ml = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ml {
		goto bv
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mm
	if mm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bv:
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[219])))
	aJ = Fn9819(m, BY)
	a = m.M
	if aJ == 0 {
		d = 1
		c = b
		e = 64
		goto a
	}
	gj = 64
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[218])))
	bb = Fn9819(m, B0)
	a = m.M
	if bb == 0 {
		xF = gj
		xG = aJ
		xH = dr
		goto aI
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	B1 = m.G9
	B2 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[256])))
	if mn == B1 {
		goto d8
	}
	B3 = m.G33
	if mn != B3 {
		goto d9
	}
d8:
	B4 = Fn9820(m, bb, mo)
	a = m.M
	ci = B4
ea:
	if ci == 0 {
		bJ = gj
		bK = aJ
		bL = dr
		bM = bb
		goto w
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mp {
		goto bw
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mq
	if mq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B7
	ds = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ds == 0 {
		fy = gj
		fz = aJ
		fA = ci
		fB = dr
		goto E
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mr {
		goto bx
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ms
	if ms != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bx:
	dt = Fn9821(m, aJ, ds)
	a = m.M
	if dt == 0 {
		bJ = gj
		bK = aJ
		bL = dr
		bM = ds
		goto w
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mt {
		goto by
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mu
	if mu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
by:
	mv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mv {
		goto bz
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mw
	if mw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bz:
	hJ = 0
	mx = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[187])))
	B9 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[259])))
	Ca = m.Env.PyDict_SetItem(m, B8, B9, dt)
	a = m.M
	if hJ <= Ca {
		goto eb
	}
	aX = 64
	aY = dt
	aZ = hJ
	goto t
d9:
	B5 = m.Env.PyObject_GetItem(m, bb, mo)
	a = m.M
	ci = B5
	goto ea
eb:
	my = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < my {
		goto bA
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mz
	if mz != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bA:
	mA = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[256])))
	Cc = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[260])))
	h = Fn9822(m, Cb, Cc)
	a = m.M
	if h == 0 {
		d = 1
		c = b
		e = 66
		goto a
	}
	i = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if i == 0 {
		aX = 66
		aY = h
		aZ = hJ
		goto t
	}
	mB = 0
	aB = 66
	mC = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[261])))
	Ce = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[262])))
	Cf = m.Env.PyDict_SetItem(m, i, Cd, Ce)
	a = m.M
	if Cf < mB {
		V = aB
		W = i
		X = mB
		goto h
	}
	mD = 0
	mE = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[263])))
	Ch = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[264])))
	Ci = m.Env.PyDict_SetItem(m, i, Cg, Ch)
	a = m.M
	if Ci < mD {
		V = aB
		W = i
		X = mD
		goto h
	}
	mF = 0
	mG = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[265])))
	Ck = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[266])))
	Cl = m.Env.PyDict_SetItem(m, i, Cj, Ck)
	a = m.M
	if Cl < mF {
		V = aB
		W = i
		X = mF
		goto h
	}
	mH = 0
	mI = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[267])))
	Cn = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[268])))
	Co = m.Env.PyDict_SetItem(m, i, Cm, Cn)
	a = m.M
	if Co < mH {
		V = aB
		W = i
		X = mH
		goto h
	}
	mJ = 0
	mK = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[269])))
	Cq = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[266])))
	Cr = m.Env.PyDict_SetItem(m, i, Cp, Cq)
	a = m.M
	if Cr < mJ {
		V = aB
		W = i
		X = mJ
		goto h
	}
	mL = 0
	mM = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[270])))
	Ct = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[268])))
	Cu = m.Env.PyDict_SetItem(m, i, Cs, Ct)
	a = m.M
	if Cu < mL {
		V = aB
		W = i
		X = mL
		goto h
	}
	mN = 0
	mO = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[271])))
	Cw = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[272])))
	Cx = m.Env.PyDict_SetItem(m, i, Cv, Cw)
	a = m.M
	if Cx < mN {
		V = aB
		W = i
		X = mN
		goto h
	}
	mP = 0
	mQ = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[273])))
	Cz = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[274])))
	CA = m.Env.PyDict_SetItem(m, i, Cy, Cz)
	a = m.M
	if CA < mP {
		V = aB
		W = i
		X = mP
		goto h
	}
	mR = 0
	mS = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[275])))
	CC = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[268])))
	CD = m.Env.PyDict_SetItem(m, i, CB, CC)
	a = m.M
	if CD < mR {
		V = aB
		W = i
		X = mR
		goto h
	}
	CE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	CF = m.G9
	CG = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[276])))
	if CE != CF {
		goto ec
	}
	CH = m.Env.PyDict_SetItem(m, h, mT, i)
	a = m.M
	mU = CH
ed:
	mV = 0
	if mU < mV {
		V = aB
		W = i
		X = mV
		goto h
	}
	mW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mW {
		goto bB
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mX
	if mX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad != 0 {
		goto ee
	}
	aX = 80
	aY = h
	aZ = 0
	goto t
ec:
	CI = m.Env.PyObject_SetItem(m, h, mT, i)
	a = m.M
	mU = CI
	goto ed
ee:
	mY = 0
	gk = 80
	mZ = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[277])))
	CK = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[278])))
	CL = m.Env.PyDict_SetItem(m, ad, CJ, CK)
	a = m.M
	if CL < mY {
		V = gk
		W = ad
		X = mY
		goto h
	}
	m0 = 0
	m1 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[279])))
	CN = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[278])))
	CO = m.Env.PyDict_SetItem(m, ad, CM, CN)
	a = m.M
	if CO < m0 {
		V = gk
		W = ad
		X = m0
		goto h
	}
	m2 = 0
	m3 = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[280])))
	CQ = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[281])))
	CR = m.Env.PyDict_SetItem(m, ad, CP, CQ)
	a = m.M
	if CR < m2 {
		V = gk
		W = ad
		X = m2
		goto h
	}
	gl = 0
	eD = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[282])))
	CT = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[260])))
	CU = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[187])))
	CV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[283])))
	aK = Fn9823(m, eD+876288, gl, CS, gl, CT, CU, CV)
	a = m.M
	if aK == gl {
		V = gk
		W = ad
		X = gl
		goto h
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ad
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eE + 1
	if eE == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eE
	if eE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	CX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	CY = m.G9
	CZ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[284])))
	if CX != CY {
		goto ef
	}
	C0 = m.Env.PyDict_SetItem(m, h, m4, aK)
	a = m.M
	m5 = C0
eg:
	m6 = 0
	if m6 <= m5 {
		goto eh
	}
	fy = 80
	fz = aK
	fA = h
	fB = m6
	goto E
ef:
	C1 = m.Env.PyObject_SetItem(m, h, m4, aK)
	a = m.M
	m5 = C1
	goto eg
eh:
	m7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < m7 {
		goto bC
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = m8
	if m8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		aX = 83
		aY = h
		aZ = 0
		goto t
	}
	m9 = 0
	hK = 83
	na = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[285])))
	C3 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[286])))
	C4 = m.Env.PyDict_SetItem(m, ap, C2, C3)
	a = m.M
	if C4 < m9 {
		cy = hK
		cz = ap
		cA = m9
		goto y
	}
	nb = 0
	nc = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[280])))
	C6 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[287])))
	C7 = m.Env.PyDict_SetItem(m, ap, C5, C6)
	a = m.M
	if C7 < nb {
		cy = hK
		cz = ap
		cA = nb
		goto y
	}
	hL = 0
	eF = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[288])))
	C9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[260])))
	Da = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[187])))
	Db = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[289])))
	bc = Fn9823(m, eF+876304, 2, C8, hL, C9, Da, Db)
	a = m.M
	if bc == hL {
		cy = hK
		cz = ap
		cA = hL
		goto y
	}
	Dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = ap
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG + 1
	if eG == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	cj = Fn9824(m, bc)
	a = m.M
	if cj == 0 {
		xb = 83
		xc = 0
		xd = bc
		goto bn
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nd {
		goto bD
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ne
	if ne != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bD:
	Dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	De = m.G9
	Df = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[290])))
	if Dd != De {
		goto ei
	}
	Dg = m.Env.PyDict_SetItem(m, h, nf, cj)
	a = m.M
	ng = Dg
ej:
	nh = 0
	if nh <= ng {
		goto ek
	}
	fy = 83
	fz = cj
	fA = h
	fB = nh
	goto E
ei:
	Dh = m.Env.PyObject_SetItem(m, h, nf, cj)
	a = m.M
	ng = Dh
	goto ej
ek:
	ni = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bE:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		aX = 87
		aY = h
		aZ = 0
		goto t
	}
	nk = 0
	gm = 87
	nl = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[285])))
	Dj = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[291])))
	Dk = m.Env.PyDict_SetItem(m, ae, Di, Dj)
	a = m.M
	if Dk < nk {
		cy = gm
		cz = ae
		cA = nk
		goto y
	}
	nm = 0
	nn = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[292])))
	Dm = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[212])))
	Dn = m.Env.PyDict_SetItem(m, ae, Dl, Dm)
	a = m.M
	if Dn < nm {
		cy = gm
		cz = ae
		cA = nm
		goto y
	}
	no = 0
	np = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[280])))
	Dp = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[293])))
	Dq = m.Env.PyDict_SetItem(m, ae, Do, Dp)
	a = m.M
	if Dq < no {
		cy = gm
		cz = ae
		cA = no
		goto y
	}
	hM = 0
	eH = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[294])))
	Ds = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[260])))
	Dt = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[187])))
	Du = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[295])))
	bd = Fn9823(m, eH+876320, 2, Dr, hM, Ds, Dt, Du)
	a = m.M
	if bd == hM {
		cy = gm
		cz = ae
		cA = hM
		goto y
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = ae
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI + 1
	if eI == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI
	if eI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	ck = Fn9824(m, bd)
	a = m.M
	if ck == 0 {
		xb = 87
		xc = 0
		xd = bd
		goto bn
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nq {
		goto bF
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nr
	if nr != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bF:
	Dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Dx = m.G9
	Dy = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[296])))
	if Dw != Dx {
		goto el
	}
	Dz = m.Env.PyDict_SetItem(m, h, ns, ck)
	a = m.M
	nt = Dz
em:
	nu = 0
	if nu <= nt {
		goto en
	}
	fy = 87
	fz = ck
	fA = h
	fB = nu
	goto E
el:
	DA = m.Env.PyObject_SetItem(m, h, ns, ck)
	a = m.M
	nt = DA
	goto em
en:
	nv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nv {
		goto bG
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nw
	if nw != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bG:
	nx = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[256])))
	DC = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[190])))
	cl = Fn9825(m, DB, DC, h)
	a = m.M
	if cl == 0 {
		aX = 66
		aY = h
		aZ = 0
		goto t
	}
	DD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	ny = 0
	nz = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[187])))
	DF = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[256])))
	DG = m.Env.PyDict_SetItem(m, DE, DF, cl)
	a = m.M
	if !(ny <= DG) {
		fy = 66
		fz = cl
		fA = h
		fB = ny
		goto E
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nA {
		goto bH
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nB
	if nB != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bH:
	nC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nC {
		goto M
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nD
	if nD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto M
d4:
	nE = 0
	nF = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[187])))
	DN = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[297])))
	DO = m.Env.PyDict_SetItem(m, DM, DN, du)
	a = m.M
	if !(nE <= DO) {
		aX = 92
		aY = du
		aZ = nE
		goto t
	}
	nG = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nG {
		goto bI
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nH
	if nH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bI:
	nI = 100
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[254])))
	eK = Fn9819(m, DQ)
	a = m.M
	if eK == 0 {
		d = 1
		c = b
		e = nI
		goto a
	}
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nJ
	DR = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = DS
	dv = Fn9827(m, eK, b+68, -2147483647, nJ)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nK {
		goto bJ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = nL
	if nL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bJ:
	if dv == 0 {
		d = 1
		c = b
		e = nI
		goto a
	}
	hN = 0
	nM = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[187])))
	DU = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[298])))
	DV = m.Env.PyDict_SetItem(m, DT, DU, dv)
	a = m.M
	if !(hN <= DV) {
		aX = 100
		aY = dv
		aZ = hN
		goto t
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nN {
		goto bK
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = nO
	if nO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bK:
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[205])))
	be = Fn9819(m, DX)
	a = m.M
	if be == 0 {
		d = 1
		c = b
		e = 102
		goto a
	}
	DY = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[299])))
	DZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(DZ)+72))
	if nQ == 0 {
		goto eo
	}
	D0 = m.T0[nQ].(func(*base.Module, int32, int32) int32)(m, be, nP)
	a = m.M
	cm = D0
ep:
	if cm != 0 {
		goto eq
	}
	aX = 102
	aY = be
	aZ = hN
	goto t
eo:
	D1 = m.Env.PyObject_GetAttr(m, be, nP)
	a = m.M
	cm = D1
	goto ep
eq:
	nR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nR {
		goto bL
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nS
	if nS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bL:
	nT = 0
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[300])))
	D4 = m.Env.PyObject_RichCompare(m, cm, D3, int32(5))
	a = m.M
	nU = Fn9828(m, D4)
	a = m.M
	if nT <= nU {
		goto er
	}
	l = 102
	n = nT
	o = cm
d:
	w7 = l
	w8 = n
	w9 = 0
	xa = o
es:
	gY = 0
	bN = g
	bO = b
	bP = w7
	bQ = gY
	bR = gY
	bS = w8
	bT = w9
	bU = gY
	bV = xa
	bW = gY
	goto A
er:
	nV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nV {
		goto bM
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = nW
	if nW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bM:
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[224])))
	x = Fn9819(m, D6)
	a = m.M
	if nU == 0 {
		goto et
	}
	if x == 0 {
		goto bN
	}
	hO = 104
	D7 = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[204])))
	bf = Fn9819(m, D8)
	a = m.M
	if bf != 0 {
		goto eu
	}
	hP = 0
	w4 = hP
	w5 = hP
	w6 = hP
ev:
	bX = g
	bY = b
	bZ = hO
	b0 = 0
	b1 = w4
	b2 = w5
	b3 = w6
	b4 = x
	goto C
bN:
	d = 1
	c = b
	e = 104
	goto a
n:
	xr = 104
	xs = aC
	xt = y
	xu = 0
	xv = bh
	xw = ay
	goto aM
l:
	xx = 104
	xy = aC
	xz = y
	xA = al
	xB = 0
	xC = bh
	xD = z
	goto aL
bO:
	d = 1
	c = b
	e = 121
	goto a
bP:
	iq = 0
	bX = g
	bY = b
	bZ = 122
	b0 = iq
	b1 = w3
	b2 = iq
	b3 = iq
	b4 = bl
	goto C
bQ:
	w2 = 0
	bX = g
	bY = b
	bZ = wY
	b0 = w2
	b1 = wZ
	b2 = w2
	b3 = w0
	b4 = w1
	goto C
bR:
	wX = 0
	ea = g
	eb = b
	ec = 121
	ed = E
	ee = wW
	ef = wX
	eg = wX
	eh = cp
	ei = bl
	goto U
o:
	wW = 0
	goto bR
k:
	wW = p
	goto bR
bS:
	d = 1
	c = b
	e = 141
	goto a
r:
	cB = 141
	cC = F
	cD = bp
	cE = 0
	cF = aE
	cG = aI
	goto z
p:
	cB = 141
	cC = F
	cD = bp
	cE = G
	cF = aE
	cG = ax
	goto z
bT:
	d = 1
	c = b
	e = 157
	goto a
ad:
	wV = 0
	dP = g
	dQ = b
	dR = ij
	dS = ik
	dT = il
	dU = im
	dV = wV
	dW = wV
	dX = in
	dY = io
	dZ = ip
	goto S
bU:
	ij = wP
	ik = wQ
	il = wR
	im = wS
	in = 0
	io = wT
	ip = wU
	goto ad
s:
	wY = 157
	wZ = bs
	w0 = aF
	w1 = H
	goto bQ
m:
	ii = 0
	dP = g
	dQ = b
	dR = 157
	dS = ii
	dT = A
	dU = ii
	dV = bs
	dW = ii
	dX = aF
	dY = ak
	dZ = H
	goto S
bV:
	d = 1
	c = b
	e = 175
	goto a
ew:
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[301])))
	Kl = m.G22
	Km = m.Env.PyDict_SetItem(m, q, Kk, Kl)
	a = m.M
	if Km < 0 {
		goto q
	}
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[302])))
	Kp = m.G22
	Kq = m.Env.PyDict_SetItem(m, q, Ko, Kp)
	a = m.M
	if Kq < 0 {
		goto q
	}
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[303])))
	Kt = m.G22
	Ku = m.Env.PyDict_SetItem(m, q, Ks, Kt)
	a = m.M
	if Ku < 0 {
		goto q
	}
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[304])))
	Kx = m.G21
	Ky = m.Env.PyDict_SetItem(m, q, Kw, Kx)
	a = m.M
	if Ky < 0 {
		goto q
	}
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[305])))
	KB = m.G21
	KC = m.Env.PyDict_SetItem(m, q, KA, KB)
	a = m.M
	if KC < 0 {
		goto q
	}
	KD = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[306])))
	KF = m.G21
	KG = m.Env.PyDict_SetItem(m, q, KE, KF)
	a = m.M
	if KG < 0 {
		goto q
	}
	KH = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[307])))
	KJ = m.G5
	KK = m.Env.PyDict_SetItem(m, q, KI, KJ)
	a = m.M
	if KK < 0 {
		goto q
	}
	KL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[308])))
	KN = m.G5
	KO = m.Env.PyDict_SetItem(m, q, KM, KN)
	a = m.M
	if KO < 0 {
		goto q
	}
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[309])))
	KR = m.G5
	KS = m.Env.PyDict_SetItem(m, q, KQ, KR)
	a = m.M
	if KS < 0 {
		goto q
	}
	KT = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[310])))
	KV = m.G21
	KW = m.Env.PyDict_SetItem(m, q, KU, KV)
	a = m.M
	if KW < 0 {
		goto q
	}
	k = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if k == 0 {
		goto q
	}
	sB = 0
	sC = 175
	sD = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[311])))
	KY = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[312])))
	KZ = m.Env.PyDict_SetItem(m, k, KX, KY)
	a = m.M
	if KZ < sB {
		aW = sB
		goto u
	}
	sE = 0
	sF = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[301])))
	K1 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[313])))
	K2 = m.Env.PyDict_SetItem(m, k, K0, K1)
	a = m.M
	if K2 < sE {
		aW = sE
		goto u
	}
	sG = 0
	sH = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[302])))
	K4 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[313])))
	K5 = m.Env.PyDict_SetItem(m, k, K3, K4)
	a = m.M
	if K5 < sG {
		aW = sG
		goto u
	}
	sI = 0
	sJ = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[303])))
	K7 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[313])))
	K8 = m.Env.PyDict_SetItem(m, k, K6, K7)
	a = m.M
	if K8 < sI {
		aW = sI
		goto u
	}
	sK = 0
	sL = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[304])))
	La = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[313])))
	Lb = m.Env.PyDict_SetItem(m, k, K9, La)
	a = m.M
	if Lb < sK {
		aW = sK
		goto u
	}
	sM = 0
	sN = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[305])))
	Ld = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[313])))
	Le = m.Env.PyDict_SetItem(m, k, Lc, Ld)
	a = m.M
	if Le < sM {
		aW = sM
		goto u
	}
	sO = 0
	sP = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[306])))
	Lg = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[313])))
	Lh = m.Env.PyDict_SetItem(m, k, Lf, Lg)
	a = m.M
	if Lh < sO {
		aW = sO
		goto u
	}
	sQ = 0
	sR = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[307])))
	Lj = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[314])))
	Lk = m.Env.PyDict_SetItem(m, k, Li, Lj)
	a = m.M
	if Lk < sQ {
		aW = sQ
		goto u
	}
	sS = 0
	sT = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[308])))
	Lm = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[315])))
	Ln = m.Env.PyDict_SetItem(m, k, Ll, Lm)
	a = m.M
	if Ln < sS {
		aW = sS
		goto u
	}
	sU = 0
	sV = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[309])))
	Lp = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[315])))
	Lq = m.Env.PyDict_SetItem(m, k, Lo, Lp)
	a = m.M
	if Lq < sU {
		gX = sU
		goto N
	}
	sW = 0
	sX = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[310])))
	Ls = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[313])))
	Lt = m.Env.PyDict_SetItem(m, k, Lr, Ls)
	a = m.M
	if Lt < sW {
		gX = sW
		goto N
	}
	sY = 0
	sZ = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[280])))
	Lv = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[316])))
	Lw = m.Env.PyDict_SetItem(m, k, Lu, Lv)
	a = m.M
	if Lw < sY {
		gX = sY
		goto N
	}
	gu = 0
	eU = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[246])))
	Ly = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[260])))
	Lz = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[187])))
	LA = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[317])))
	aN = Fn9823(m, eU+876400, gu, Lx, gu, Ly, Lz, LA)
	a = m.M
	if aN == gu {
		gX = gu
		goto N
	}
	LB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	LC = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = hZ
	s0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < s0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = s0 + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = q
	s1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s1 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s1 + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = k
	s2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s2 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s2 + 1
ez:
	s3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s3 {
		goto bW
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = s4
	if s4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bW:
	s5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s5 {
		goto bX
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s6
	if s6 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bX:
	s7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dK = Fn9827(m, aM, b+68, -2147483647, s7)
	a = m.M
	s8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < s8 {
		goto bY
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = s9
	if s9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bY:
	ta = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ta {
		goto bZ
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = tb
	if tb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bZ:
	if dK == 0 {
		goto bV
	}
	tc = 0
	td = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[187])))
	LE = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[246])))
	LF = m.Env.PyDict_SetItem(m, LD, LE, dK)
	a = m.M
	if tc <= LF {
		goto eA
	}
	l = 175
	n = tc
	o = dK
	goto d
b0:
	hY = 0
	cO = g
	cP = b
	cQ = sz
	cR = sA
	cS = hY
	cT = hY
	cU = hY
	goto K
F:
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[224])))
	aG = Fn9819(m, J9)
	a = m.M
	if aG == 0 {
		goto bV
	}
	Ka = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[204])))
	bu = Fn9819(m, Kb)
	a = m.M
	if bu != 0 {
		goto eB
	}
	ha = g
	hb = b
	hc = 175
	hd = aG
	goto dV
b1:
	m.Env.X_Py_Dealloc(m, sf)
	a = m.M
	goto F
eC:
	qq = 0
	Hu = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[301])))
	Hw = m.G22
	Hx = m.Env.PyDict_SetItem(m, F, Hv, Hw)
	a = m.M
	if Hx < qq {
		aI = qq
		goto r
	}
	qr = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[302])))
	HA = m.G22
	HB = m.Env.PyDict_SetItem(m, F, Hz, HA)
	a = m.M
	if HB < qr {
		aI = qr
		goto r
	}
	qs = 0
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[303])))
	HE = m.G22
	HF = m.Env.PyDict_SetItem(m, F, HD, HE)
	a = m.M
	if HF < qs {
		aI = qs
		goto r
	}
	qt = 0
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[304])))
	HI = m.G21
	HJ = m.Env.PyDict_SetItem(m, F, HH, HI)
	a = m.M
	if HJ < qt {
		aI = qt
		goto r
	}
	qu = 0
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[305])))
	HM = m.G21
	HN = m.Env.PyDict_SetItem(m, F, HL, HM)
	a = m.M
	if HN < qu {
		aI = qu
		goto r
	}
	qv = 0
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[306])))
	HQ = m.G21
	HR = m.Env.PyDict_SetItem(m, F, HP, HQ)
	a = m.M
	if HR < qv {
		aI = qv
		goto r
	}
	qw = 0
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[307])))
	HU = m.G5
	HV = m.Env.PyDict_SetItem(m, F, HT, HU)
	a = m.M
	if HV < qw {
		aI = qw
		goto r
	}
	qx = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[308])))
	HY = m.G5
	HZ = m.Env.PyDict_SetItem(m, F, HX, HY)
	a = m.M
	if HZ < qx {
		aI = qx
		goto r
	}
	hW = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[309])))
	H2 = m.G5
	H3 = m.Env.PyDict_SetItem(m, F, H1, H2)
	a = m.M
	if H3 < hW {
		aI = hW
		goto r
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if G == 0 {
		aI = hW
		goto r
	}
	qy = 0
	qz = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[301])))
	H5 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[313])))
	H6 = m.Env.PyDict_SetItem(m, G, H4, H5)
	a = m.M
	if H6 < qy {
		ax = qy
		goto p
	}
	qA = 0
	qB = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[302])))
	H8 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[313])))
	H9 = m.Env.PyDict_SetItem(m, G, H7, H8)
	a = m.M
	if H9 < qA {
		ax = qA
		goto p
	}
	qC = 0
	qD = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[303])))
	Ib = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[313])))
	Ic = m.Env.PyDict_SetItem(m, G, Ia, Ib)
	a = m.M
	if Ic < qC {
		ax = qC
		goto p
	}
	qE = 0
	qF = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[304])))
	Ie = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[313])))
	If = m.Env.PyDict_SetItem(m, G, Id, Ie)
	a = m.M
	if If < qE {
		ax = qE
		goto p
	}
	qG = 0
	qH = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[305])))
	Ih = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[313])))
	Ii = m.Env.PyDict_SetItem(m, G, Ig, Ih)
	a = m.M
	if Ii < qG {
		ax = qG
		goto p
	}
	qI = 0
	qJ = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[306])))
	Ik = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[313])))
	Il = m.Env.PyDict_SetItem(m, G, Ij, Ik)
	a = m.M
	if Il < qI {
		ax = qI
		goto p
	}
	qK = 0
	qL = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[307])))
	In = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[314])))
	Io = m.Env.PyDict_SetItem(m, G, Im, In)
	a = m.M
	if Io < qK {
		ax = qK
		goto p
	}
	qM = 0
	qN = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[308])))
	Iq = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[315])))
	Ir = m.Env.PyDict_SetItem(m, G, Ip, Iq)
	a = m.M
	if Ir < qM {
		ax = qM
		goto p
	}
	qO = 0
	qP = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[309])))
	It = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[315])))
	Iu = m.Env.PyDict_SetItem(m, G, Is, It)
	a = m.M
	if Iu < qO {
		ax = qO
		goto p
	}
	qQ = 0
	qR = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[280])))
	Iw = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[319])))
	Ix = m.Env.PyDict_SetItem(m, G, Iv, Iw)
	a = m.M
	if Ix < qQ {
		ax = qQ
		goto p
	}
	gq = 0
	eQ = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[246])))
	Iz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[260])))
	IA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[187])))
	IB = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[320])))
	bq = Fn9823(m, eQ+876368, gq, Iy, gq, Iz, IA, IB)
	a = m.M
	if bq == gq {
		ax = gq
		goto p
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+68)) = F
	qS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qS {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = qS + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = G
	qT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qT {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = qT + 1
eE:
	qU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qU {
		goto b2
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qV
	if qV != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b2:
	qW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qW {
		goto b3
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qX
	if qX != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b3:
	qY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	eR = Fn9827(m, bp, b+68, -2147483647, qY)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qZ {
		goto b4
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = q0
	if q0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b4:
	q1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < q1 {
		goto b5
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = q2
	if q2 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b5:
	if eR != 0 {
		goto eF
	}
	cV = g
	cW = b
	cX = ql
	cY = 0
	cZ = aE
	goto L
b6:
	qp = 0
	cO = g
	cP = b
	cQ = qm
	cR = qn
	cS = qp
	cT = qo
	cU = qp
	goto K
et:
	if x == 0 {
		goto bS
	}
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[204])))
	bn = Fn9819(m, Hk)
	a = m.M
	if bn != 0 {
		goto eG
	}
	p1 = 0
	b5 = g
	b6 = b
	b7 = 141
	b8 = p1
	b9 = p1
	ca = x
	goto D
eu:
	D9 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[321])))
	Ea = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(Ea)+72))
	if nY == 0 {
		goto eH
	}
	Eb = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, bf, nX)
	a = m.M
	bg = Eb
eI:
	if bg != 0 {
		goto eJ
	}
	hQ = 0
	bX = g
	bY = b
	bZ = hO
	b0 = bf
	b1 = hQ
	b2 = hQ
	b3 = hQ
	b4 = x
	goto C
eH:
	Ec = m.Env.PyObject_GetAttr(m, bf, nX)
	a = m.M
	bg = Ec
	goto eI
eJ:
	nZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nZ {
		goto b7
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = n0
	if n0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b7:
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[237])))
	dw = Fn9819(m, Ee)
	a = m.M
	if dw == 0 {
		n1 = 0
		w4 = n1
		w5 = n1
		w6 = bg
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	dx = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dx == 0 {
		n2 = 0
		bX = g
		bY = b
		bZ = hO
		b0 = dw
		b1 = n2
		b2 = n2
		b3 = bg
		b4 = x
		goto C
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < n3 {
		goto b8
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = n4
	if n4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b8:
	n5 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < n5 {
		goto b9
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = n6
	if n6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n7
	Ef = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[322])))
	if cn != 0 {
		goto eK
	}
	og = dx
	oh = x
eL:
	oi = 0
	ej = g
	ek = b
	el = 104
	em = n7
	en = oi
	eo = og
	ep = oi
	eq = oh
	goto I
eM:
	oj = 0
	ok = 105
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[220])))
	bh = Fn9819(m, Eh)
	a = m.M
	if bh != 0 {
		goto eN
	}
	hR = 0
	cB = ok
	cC = aC
	cD = hR
	cE = hR
	cF = hR
	cG = oj
	goto z
eK:
	n8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < n8 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = n8 + 1
eO:
	aC = m.Env.PyObject_Vectorcall(m, x, b+68, int32(-2147483648), cn)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < n9 {
		goto ca
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oa
	if oa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ca:
	ob = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ob {
		goto cb
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = oc
	if oc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cb:
	od = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < od {
		goto cc
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oe
	if oe != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cc:
	if aC != 0 {
		goto eM
	}
	of = 0
	og = of
	oh = of
	goto eL
eN:
	y = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if y == 0 {
		ol = 0
		cB = 104
		cC = aC
		cD = ol
		cE = ol
		cF = bh
		cG = oj
		goto z
	}
	om = 0
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[301])))
	Ek = m.G22
	El = m.Env.PyDict_SetItem(m, y, Ej, Ek)
	a = m.M
	if El < om {
		ay = om
		goto n
	}
	on = 0
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[302])))
	Eo = m.G22
	Ep = m.Env.PyDict_SetItem(m, y, En, Eo)
	a = m.M
	if Ep < on {
		ay = on
		goto n
	}
	oo = 0
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[303])))
	Es = m.G22
	Et = m.Env.PyDict_SetItem(m, y, Er, Es)
	a = m.M
	if Et < oo {
		ay = oo
		goto n
	}
	op = 0
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[304])))
	Ew = m.G21
	Ex = m.Env.PyDict_SetItem(m, y, Ev, Ew)
	a = m.M
	if Ex < op {
		ay = op
		goto n
	}
	oq = 0
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[305])))
	EA = m.G21
	EB = m.Env.PyDict_SetItem(m, y, Ez, EA)
	a = m.M
	if EB < oq {
		ay = oq
		goto n
	}
	or = 0
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[306])))
	EE = m.G21
	EF = m.Env.PyDict_SetItem(m, y, ED, EE)
	a = m.M
	if EF < or {
		ay = or
		goto n
	}
	os = 0
	EG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[307])))
	EI = m.G5
	EJ = m.Env.PyDict_SetItem(m, y, EH, EI)
	a = m.M
	if EJ < os {
		ay = os
		goto n
	}
	ot = 0
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[308])))
	EM = m.G5
	EN = m.Env.PyDict_SetItem(m, y, EL, EM)
	a = m.M
	if EN < ot {
		ay = ot
		goto n
	}
	ou = 0
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[309])))
	EQ = m.G5
	ER = m.Env.PyDict_SetItem(m, y, EP, EQ)
	a = m.M
	if ER < ou {
		ay = ou
		goto n
	}
	hS = 0
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[310])))
	EU = m.G47
	EV = m.Env.PyDict_SetItem(m, y, ET, EU)
	a = m.M
	if EV < hS {
		ay = hS
		goto n
	}
	z = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if z == 0 {
		ay = hS
		goto n
	}
	ov = 0
	ow = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[301])))
	EX = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[313])))
	EY = m.Env.PyDict_SetItem(m, z, EW, EX)
	a = m.M
	if EY < ov {
		al = ov
		goto l
	}
	ox = 0
	oy = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[302])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[313])))
	E1 = m.Env.PyDict_SetItem(m, z, EZ, E0)
	a = m.M
	if E1 < ox {
		al = ox
		goto l
	}
	oz = 0
	oA = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[303])))
	E3 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[313])))
	E4 = m.Env.PyDict_SetItem(m, z, E2, E3)
	a = m.M
	if E4 < oz {
		al = oz
		goto l
	}
	oB = 0
	oC = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[304])))
	E6 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[313])))
	E7 = m.Env.PyDict_SetItem(m, z, E5, E6)
	a = m.M
	if E7 < oB {
		al = oB
		goto l
	}
	oD = 0
	oE = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[305])))
	E9 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[313])))
	Fa = m.Env.PyDict_SetItem(m, z, E8, E9)
	a = m.M
	if Fa < oD {
		al = oD
		goto l
	}
	oF = 0
	oG = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[306])))
	Fc = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[313])))
	Fd = m.Env.PyDict_SetItem(m, z, Fb, Fc)
	a = m.M
	if Fd < oF {
		al = oF
		goto l
	}
	oH = 0
	oI = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[307])))
	Ff = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[314])))
	Fg = m.Env.PyDict_SetItem(m, z, Fe, Ff)
	a = m.M
	if Fg < oH {
		al = oH
		goto l
	}
	oJ = 0
	oK = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[308])))
	Fi = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[315])))
	Fj = m.Env.PyDict_SetItem(m, z, Fh, Fi)
	a = m.M
	if Fj < oJ {
		al = oJ
		goto l
	}
	oL = 0
	oM = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[309])))
	Fl = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[315])))
	Fm = m.Env.PyDict_SetItem(m, z, Fk, Fl)
	a = m.M
	if Fm < oL {
		al = oL
		goto l
	}
	oN = 0
	oO = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[310])))
	Fo = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[313])))
	Fp = m.Env.PyDict_SetItem(m, z, Fn, Fo)
	a = m.M
	if Fp < oN {
		al = oN
		goto l
	}
	oP = 0
	oQ = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[280])))
	Fr = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[319])))
	Fs = m.Env.PyDict_SetItem(m, z, Fq, Fr)
	a = m.M
	if Fs < oP {
		al = oP
		goto l
	}
	gn = 0
	eL = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[246])))
	Fu = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[260])))
	Fv = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[187])))
	Fw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[323])))
	bi = Fn9823(m, eL+876336, gn, Ft, gn, Fu, Fv, Fw)
	a = m.M
	if bi == gn {
		al = gn
		goto l
	}
	Fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+68)) = y
	oR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oR {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = oR + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = z
	oS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oS {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = oS + 1
eQ:
	oT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oT {
		goto cd
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oU
	if oU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cd:
	oV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oV {
		goto ce
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oW
	if oW != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ce:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	eM = Fn9827(m, bh, b+68, -2147483647, oX)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oY {
		goto cf
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = oZ
	if oZ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cf:
	o0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < o0 {
		goto cg
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = o1
	if o1 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cg:
	if eM == 0 {
		r = ok
		s = aC
		goto c
	}
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	dy = Fn9827(m, aC, b+68, -2147483647, o2)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < o3 {
		goto ch
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = o4
	if o4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ch:
	o5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < o5 {
		goto ci
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = o6
	if o6 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ci:
	if dy == 0 {
		goto bN
	}
	o7 = 0
	o8 = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[187])))
	Fz = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[246])))
	FA = m.Env.PyDict_SetItem(m, Fy, Fz, dy)
	a = m.M
	if !(o7 <= FA) {
		l = 104
		n = o7
		o = dy
		goto d
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < o9 {
		goto cj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = pa
	if pa != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cj:
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[224])))
	aD = Fn9819(m, FC)
	a = m.M
	if aD == 0 {
		goto bO
	}
	pb = 121
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[204])))
	bj = Fn9819(m, FE)
	a = m.M
	if bj == 0 {
		cV = g
		cW = b
		cX = pb
		cY = 0
		cZ = aD
		goto L
	}
	FF = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[321])))
	FG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(FG)+72))
	if pd == 0 {
		goto eR
	}
	FH = m.T0[pd].(func(*base.Module, int32, int32) int32)(m, bj, pc)
	a = m.M
	bk = FH
eS:
	if bk != 0 {
		goto eT
	}
	cV = g
	cW = b
	cX = pb
	cY = bj
	cZ = aD
	goto L
eR:
	FI = m.Env.PyObject_GetAttr(m, bj, pc)
	a = m.M
	bk = FI
	goto eS
eT:
	pe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pe {
		goto ck
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pf
	if pf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	pg = 121
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[237])))
	dz = Fn9819(m, FK)
	a = m.M
	if dz == 0 {
		qm = pg
		qn = bk
		qo = aD
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	dA = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dA == 0 {
		cO = g
		cP = b
		cQ = pg
		cR = bk
		cS = dz
		cT = aD
		cU = 0
		goto K
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ph {
		goto cl
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pi
	if pi != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cl:
	pj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pj {
		goto cm
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pk
	if pk != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	FL = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[322])))
	if co == hT {
		pt = aD
		pu = dA
		goto eU
	}
	pl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pl {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = pl + 1
eV:
	bl = m.Env.PyObject_Vectorcall(m, aD, b+68, int32(-2147483648), co)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pm {
		goto cn
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pn
	if pn != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cn:
	po = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < po {
		goto co
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pp
	if pp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
co:
	pq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pq {
		goto cp
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pr
	if pr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cp:
	if bl != 0 {
		goto eW
	}
	ps = 0
	pt = ps
	pu = ps
eU:
	er = g
	es = b
	et = 121
	eu = hT
	ev = pt
	ew = pu
	goto J
eW:
	hU = 0
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[220])))
	cp = Fn9819(m, FN)
	a = m.M
	if cp == hU {
		w3 = hU
		goto bP
	}
	E = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if E == 0 {
		wY = 121
		wZ = hU
		w0 = cp
		w1 = bl
		goto bQ
	}
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[301])))
	FQ = m.G22
	FR = m.Env.PyDict_SetItem(m, E, FP, FQ)
	a = m.M
	if FR < 0 {
		goto o
	}
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[302])))
	FU = m.G22
	FV = m.Env.PyDict_SetItem(m, E, FT, FU)
	a = m.M
	if FV < 0 {
		goto o
	}
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[303])))
	FY = m.G22
	FZ = m.Env.PyDict_SetItem(m, E, FX, FY)
	a = m.M
	if FZ < 0 {
		goto o
	}
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[304])))
	F2 = m.G21
	F3 = m.Env.PyDict_SetItem(m, E, F1, F2)
	a = m.M
	if F3 < 0 {
		goto o
	}
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[305])))
	F6 = m.G21
	F7 = m.Env.PyDict_SetItem(m, E, F5, F6)
	a = m.M
	if F7 < 0 {
		goto o
	}
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[306])))
	Ga = m.G21
	Gb = m.Env.PyDict_SetItem(m, E, F9, Ga)
	a = m.M
	if Gb < 0 {
		goto o
	}
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[307])))
	Ge = m.G5
	Gf = m.Env.PyDict_SetItem(m, E, Gd, Ge)
	a = m.M
	if Gf < 0 {
		goto o
	}
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[308])))
	Gi = m.G5
	Gj = m.Env.PyDict_SetItem(m, E, Gh, Gi)
	a = m.M
	if Gj < 0 {
		goto o
	}
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[309])))
	Gm = m.G5
	Gn = m.Env.PyDict_SetItem(m, E, Gl, Gm)
	a = m.M
	if Gn < 0 {
		goto o
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[310])))
	Gq = m.G47
	Gr = m.Env.PyDict_SetItem(m, E, Gp, Gq)
	a = m.M
	if Gr < 0 {
		goto o
	}
	p = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if p == 0 {
		goto o
	}
	pv = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[311])))
	Gt = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[324])))
	Gu = m.Env.PyDict_SetItem(m, p, Gs, Gt)
	a = m.M
	if Gu < 0 {
		goto k
	}
	pw = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[301])))
	Gw = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[313])))
	Gx = m.Env.PyDict_SetItem(m, p, Gv, Gw)
	a = m.M
	if Gx < 0 {
		goto k
	}
	px = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[302])))
	Gz = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[313])))
	GA = m.Env.PyDict_SetItem(m, p, Gy, Gz)
	a = m.M
	if GA < 0 {
		goto k
	}
	py = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[303])))
	GC = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[313])))
	GD = m.Env.PyDict_SetItem(m, p, GB, GC)
	a = m.M
	if GD < 0 {
		goto k
	}
	pz = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[304])))
	GF = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[313])))
	GG = m.Env.PyDict_SetItem(m, p, GE, GF)
	a = m.M
	if GG < 0 {
		goto k
	}
	pA = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[305])))
	GI = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[313])))
	GJ = m.Env.PyDict_SetItem(m, p, GH, GI)
	a = m.M
	if GJ < 0 {
		goto k
	}
	pB = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[306])))
	GL = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[313])))
	GM = m.Env.PyDict_SetItem(m, p, GK, GL)
	a = m.M
	if GM < 0 {
		goto k
	}
	pC = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[307])))
	GO = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[314])))
	GP = m.Env.PyDict_SetItem(m, p, GN, GO)
	a = m.M
	if GP < 0 {
		goto k
	}
	pD = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[308])))
	GR = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[315])))
	GS = m.Env.PyDict_SetItem(m, p, GQ, GR)
	a = m.M
	if GS < 0 {
		goto k
	}
	pE = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[309])))
	GU = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[315])))
	GV = m.Env.PyDict_SetItem(m, p, GT, GU)
	a = m.M
	if GV < 0 {
		goto k
	}
	pF = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[310])))
	GX = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[313])))
	GY = m.Env.PyDict_SetItem(m, p, GW, GX)
	a = m.M
	if GY < 0 {
		goto k
	}
	pG = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[280])))
	G4 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[325])))
	Ha = m.Env.PyDict_SetItem(m, p, GZ, G4)
	a = m.M
	if Ha < 0 {
		goto k
	}
	eN = m.G1
	hV = 0
	Hb = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[246])))
	Hc = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[260])))
	Hd = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[187])))
	He = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[326])))
	bm = Fn9823(m, eN+876352, hV, Hb, hV, Hc, Hd, He)
	a = m.M
	if bm == hV {
		goto k
	}
	Hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+68)) = E
	pH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pH {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = pH + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = p
	pI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pI {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = pI + 1
eY:
	pJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pJ {
		goto cq
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pK
	if pK != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cq:
	pL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pL {
		goto cr
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pM
	if pM != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cr:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	eO = Fn9827(m, cp, b+68, -2147483647, pN)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pO {
		goto cs
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pP
	if pP != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cs:
	pQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pQ {
		goto ct
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pR
	if pR != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ct:
	if eO == 0 {
		w3 = 0
		goto bP
	}
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	dB = Fn9827(m, bl, b+68, -2147483647, pS)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < pT {
		goto cu
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = pU
	if pU != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cu:
	pV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pV {
		goto cv
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pW
	if pW != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cv:
	if dB == 0 {
		goto bO
	}
	pX = 0
	pY = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[187])))
	Hh = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[246])))
	Hi = m.Env.PyDict_SetItem(m, Hg, Hh, dB)
	a = m.M
	if !(pX <= Hi) {
		l = 121
		n = pX
		o = dB
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pZ {
		goto F
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = p0
	if p0 == 0 {
		sf = dB
		goto b1
	}
	goto F
eG:
	Hl = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[321])))
	Hm = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Hm)+72))
	if p3 == 0 {
		goto eZ
	}
	Hn = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, bn, p2)
	a = m.M
	bo = Hn
e0:
	if bo != 0 {
		goto e1
	}
	gp = 0
	ij = 141
	ik = gp
	il = bn
	im = gp
	in = x
	io = gp
	ip = gp
	goto ad
eZ:
	Ho = m.Env.PyObject_GetAttr(m, bn, p2)
	a = m.M
	bo = Ho
	goto e0
e1:
	p4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p4 {
		goto cw
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p5
	if p5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cw:
	Hp = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[237])))
	dC = Fn9819(m, Hq)
	a = m.M
	if dC == 0 {
		b5 = g
		b6 = b
		b7 = 141
		b8 = bo
		b9 = 0
		ca = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	dD = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dD == 0 {
		eP = 0
		dP = g
		dQ = b
		dR = 141
		dS = eP
		dT = dC
		dU = eP
		dV = bo
		dW = eP
		dX = x
		dY = eP
		dZ = eP
		goto S
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < p6 {
		goto cx
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = p7
	if p7 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cx:
	p8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < p8 {
		goto cy
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = p9
	if p9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qa
	Hr = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[322])))
	if cq != 0 {
		goto e2
	}
	qj = dD
	qk = x
e3:
	cH = g
	cI = b
	cJ = 141
	cK = qj
	cL = qa
	cM = 0
	cN = qk
	goto B
e4:
	ql = 142
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[220])))
	bp = Fn9819(m, Ht)
	a = m.M
	if bp != 0 {
		goto e5
	}
	cV = g
	cW = b
	cX = ql
	cY = 0
	cZ = aE
	goto L
e2:
	qb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qb {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = qb + 1
e6:
	aE = m.Env.PyObject_Vectorcall(m, x, b+68, int32(-2147483648), cq)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < qc {
		goto cz
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = qd
	if qd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cz:
	qe = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qe {
		goto cA
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qf
	if qf != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cA:
	qg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qg {
		goto cB
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qh
	if qh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cB:
	if aE != 0 {
		goto e4
	}
	qi = 0
	qj = qi
	qk = qi
	goto e3
e5:
	F = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if F != 0 {
		goto eC
	}
	qm = 141
	qn = bp
	qo = aE
	goto b6
eF:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	dE = Fn9827(m, aE, b+68, -2147483647, q3)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < q4 {
		goto cC
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = q5
	if q5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cC:
	q6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < q6 {
		goto cD
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q7
	if q7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cD:
	if dE == 0 {
		goto bS
	}
	q8 = 0
	q9 = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[187])))
	IE = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[246])))
	IF = m.Env.PyDict_SetItem(m, ID, IE, dE)
	a = m.M
	if !(q8 <= IF) {
		l = 141
		n = q8
		o = dE
		goto d
	}
	ra = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ra {
		goto cE
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rb
	if rb != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cE:
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[224])))
	aL = Fn9819(m, IH)
	a = m.M
	if aL == 0 {
		goto bT
	}
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[204])))
	br = Fn9819(m, IJ)
	a = m.M
	if br == 0 {
		sz = 157
		sA = aL
		goto b0
	}
	IK = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[321])))
	IL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(IL)+72))
	if rd == 0 {
		goto e7
	}
	IM = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, br, rc)
	a = m.M
	cr = IM
e8:
	if cr != 0 {
		goto e9
	}
	xe = 157
	xf = br
	xg = aL
	xh = 0
	goto bm
e7:
	IN = m.Env.PyObject_GetAttr(m, br, rc)
	a = m.M
	cr = IN
	goto e8
e9:
	re = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < re {
		goto cF
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rf
	if rf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cF:
	IO = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[237])))
	dF = Fn9819(m, IP)
	a = m.M
	if dF != 0 {
		goto fa
	}
	rg = 0
fb:
	wP = 157
	wQ = rg
	wR = cr
	wS = aL
	wT = 0
	wU = 0
	goto bU
fc:
	rh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < rh {
		goto cG
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ri
	if ri != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cG:
	rj = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < rj {
		goto cH
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rk
	if rk != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rl
	IQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[322])))
	if cs != 0 {
		goto fd
	}
	ru = aL
	rv = dG
fe:
	cH = g
	cI = b
	cJ = 157
	cK = ru
	cL = rv
	cM = rl
	cN = 0
	goto B
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	dG = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dG != 0 {
		goto fc
	}
	rg = dF
	goto fb
ff:
	rw = 0
	rx = 158
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[220])))
	bs = Fn9819(m, IS)
	a = m.M
	if bs != 0 {
		goto fg
	}
	b5 = g
	b6 = b
	b7 = rx
	b8 = 0
	b9 = rw
	ca = aF
	goto D
fd:
	rm = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < rm {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = rm + 1
fh:
	aF = m.Env.PyObject_Vectorcall(m, aL, b+68, int32(-2147483648), cs)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < rn {
		goto cI
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ro
	if ro != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cI:
	rp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < rp {
		goto cJ
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = rq
	if rq != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cJ:
	rr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < rr {
		goto cK
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = rs
	if rs != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cK:
	if aF != 0 {
		goto ff
	}
	rt = 0
	ru = rt
	rv = rt
	goto fe
fg:
	H = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if H == 0 {
		b5 = g
		b6 = b
		b7 = 157
		b8 = bs
		b9 = rw
		ca = aF
		goto D
	}
	IT = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[301])))
	IV = m.G22
	IW = m.Env.PyDict_SetItem(m, H, IU, IV)
	a = m.M
	if IW < 0 {
		goto s
	}
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[302])))
	IZ = m.G22
	I0 = m.Env.PyDict_SetItem(m, H, IY, IZ)
	a = m.M
	if I0 < 0 {
		goto s
	}
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[303])))
	I3 = m.G22
	I4 = m.Env.PyDict_SetItem(m, H, I2, I3)
	a = m.M
	if I4 < 0 {
		goto s
	}
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[304])))
	I7 = m.G21
	I8 = m.Env.PyDict_SetItem(m, H, I6, I7)
	a = m.M
	if I8 < 0 {
		goto s
	}
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[305])))
	Jb = m.G21
	Jc = m.Env.PyDict_SetItem(m, H, Ja, Jb)
	a = m.M
	if Jc < 0 {
		goto s
	}
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[306])))
	Jf = m.G21
	Jg = m.Env.PyDict_SetItem(m, H, Je, Jf)
	a = m.M
	if Jg < 0 {
		goto s
	}
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[307])))
	Jj = m.G5
	Jk = m.Env.PyDict_SetItem(m, H, Ji, Jj)
	a = m.M
	if Jk < 0 {
		goto s
	}
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[308])))
	Jn = m.G5
	Jo = m.Env.PyDict_SetItem(m, H, Jm, Jn)
	a = m.M
	if Jo < 0 {
		goto s
	}
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[309])))
	Jr = m.G5
	Js = m.Env.PyDict_SetItem(m, H, Jq, Jr)
	a = m.M
	if Js < 0 {
		goto s
	}
	A = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if A == 0 {
		goto s
	}
	ry = 0
	rz = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[311])))
	Ju = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[324])))
	Jv = m.Env.PyDict_SetItem(m, A, Jt, Ju)
	a = m.M
	if Jv < ry {
		ak = ry
		goto m
	}
	rA = 0
	rB = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[301])))
	Jx = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[313])))
	Jy = m.Env.PyDict_SetItem(m, A, Jw, Jx)
	a = m.M
	if Jy < rA {
		ak = rA
		goto m
	}
	rC = 0
	rD = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[302])))
	JA = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[313])))
	JB = m.Env.PyDict_SetItem(m, A, Jz, JA)
	a = m.M
	if JB < rC {
		ak = rC
		goto m
	}
	rE = 0
	rF = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[303])))
	JD = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[313])))
	JE = m.Env.PyDict_SetItem(m, A, JC, JD)
	a = m.M
	if JE < rE {
		ak = rE
		goto m
	}
	rG = 0
	rH = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[304])))
	JG = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[313])))
	JH = m.Env.PyDict_SetItem(m, A, JF, JG)
	a = m.M
	if JH < rG {
		ak = rG
		goto m
	}
	rI = 0
	rJ = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[305])))
	JJ = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[313])))
	JK = m.Env.PyDict_SetItem(m, A, JI, JJ)
	a = m.M
	if JK < rI {
		ak = rI
		goto m
	}
	rK = 0
	rL = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[306])))
	JM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[313])))
	JN = m.Env.PyDict_SetItem(m, A, JL, JM)
	a = m.M
	if JN < rK {
		ak = rK
		goto m
	}
	rM = 0
	rN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[307])))
	JP = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[314])))
	JQ = m.Env.PyDict_SetItem(m, A, JO, JP)
	a = m.M
	if JQ < rM {
		ak = rM
		goto m
	}
	rO = 0
	rP = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[308])))
	JS = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[315])))
	JT = m.Env.PyDict_SetItem(m, A, JR, JS)
	a = m.M
	if JT < rO {
		ak = rO
		goto m
	}
	rQ = 0
	rR = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[309])))
	JV = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[315])))
	JW = m.Env.PyDict_SetItem(m, A, JU, JV)
	a = m.M
	if JW < rQ {
		ak = rQ
		goto m
	}
	rS = 0
	rT = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[280])))
	JY = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[325])))
	JZ = m.Env.PyDict_SetItem(m, A, JX, JY)
	a = m.M
	if JZ < rS {
		ak = rS
		goto m
	}
	gr = 0
	eS = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[246])))
	J1 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[260])))
	J2 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[187])))
	J3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[327])))
	bt = Fn9823(m, eS+876384, gr, J0, gr, J1, J2, J3)
	a = m.M
	if bt == gr {
		ak = gr
		goto m
	}
	J4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+68)) = H
	rU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rU {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = rU + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = A
	rV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rV {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = rV + 1
fj:
	rW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rW {
		goto cL
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rX
	if rX != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cL:
	rY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rY {
		goto cM
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rZ
	if rZ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cM:
	r0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	eT = Fn9827(m, bs, b+68, -2147483647, r0)
	a = m.M
	r1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < r1 {
		goto cN
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = r2
	if r2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cN:
	r3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < r3 {
		goto cO
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = r4
	if r4 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cO:
	if eT == 0 {
		r5 = 0
		b5 = g
		b6 = b
		b7 = rx
		b8 = r5
		b9 = r5
		ca = aF
		goto D
	}
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	dH = Fn9827(m, aF, b+68, -2147483647, r6)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < r7 {
		goto cP
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = r8
	if r8 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cP:
	r9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < r9 {
		goto cQ
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = sa
	if sa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cQ:
	if dH == 0 {
		goto bT
	}
	sb = 0
	sc = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[187])))
	J6 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[246])))
	J7 = m.Env.PyDict_SetItem(m, J5, J6, dH)
	a = m.M
	if !(sb <= J7) {
		l = 157
		n = sb
		o = dH
		goto d
	}
	sd = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < sd {
		goto F
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = se
	if se != 0 {
		goto F
	}
	sf = dH
	goto b1
eB:
	Kc = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[321])))
	Kd = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(Kd)+72))
	if sh == 0 {
		goto fk
	}
	Ke = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, bu, sg)
	a = m.M
	bv = Ke
fl:
	if bv != 0 {
		goto fm
	}
	Y = 175
	Z = bu
	aa = aG
	ab = 0
	goto j
fk:
	Kf = m.Env.PyObject_GetAttr(m, bu, sg)
	a = m.M
	bv = Kf
	goto fl
fm:
	si = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < si {
		goto cR
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = sj
	if sj != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cR:
	Kg = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[237])))
	dI = Fn9819(m, Kh)
	a = m.M
	if dI == 0 {
		gs = 0
		ea = g
		eb = b
		ec = 175
		ed = bv
		ee = gs
		ef = aG
		eg = gs
		eh = gs
		ei = gs
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	dJ = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dJ == 0 {
		is = 175
		it = dI
		iu = bv
		iv = aG
		iw = 0
		goto Z
	}
	sk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < sk {
		goto cS
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = sl
	if sl != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cS:
	sm = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sm {
		goto cT
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sn
	if sn != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hX
	Ki = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[322])))
	if ct == hX {
		sw = dJ
		sx = aG
		goto fn
	}
	so = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < so {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = so + 1
fo:
	aM = m.Env.PyObject_Vectorcall(m, aG, b+68, int32(-2147483648), ct)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sp {
		goto cU
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sq
	if sq != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cU:
	sr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < sr {
		goto cV
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ss
	if ss != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cV:
	st = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < st {
		goto cW
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = su
	if su != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cW:
	if aM != 0 {
		goto fp
	}
	sv = 0
	sw = sv
	sx = sv
fn:
	gt = 0
	fC = 175
	fD = gt
	fE = sw
	fF = gt
	fG = sx
	fH = hX
	fI = gt
	fJ = gt
	goto R
fp:
	sy = 175
	q = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if q != 0 {
		goto ew
	}
	sz = sy
	sA = aM
	goto b0
q:
	wO = 0
	cO = g
	cP = b
	cQ = sy
	cR = aM
	cS = q
	cT = wO
	cU = wO
	goto K
ae:
	cB = ic
	cC = id
	cD = ie
	cE = ig
	cF = ih
	cG = 0
	goto z
u:
	ic = sC
	id = k
	ie = aM
	ig = q
	ih = aW
	goto ae
N:
	cB = sC
	cC = k
	cD = aM
	cE = q
	cF = 0
	cG = gX
	goto z
eA:
	te = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < te {
		goto cX
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tf
	if tf != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cX:
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[206])))
	cu = Fn9819(m, LH)
	a = m.M
	if cu == 0 {
		goto cY
	}
	tg = 242
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH != 0 {
		goto fq
	}
	th = 0
	N = tg
	O = th
	P = cu
	Q = th
g:
	wN = 0
	wP = N
	wQ = O
	wR = P
	wS = wN
	wT = Q
	wU = wN
	goto bU
cY:
	d = 1
	c = b
	e = 242
	goto a
O:
	ib = 0
	ij = tg
	ik = ib
	il = cu
	im = ib
	in = aH
	io = gW
	ip = ib
	goto ad
fq:
	ti = 0
	tj = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[285])))
	LJ = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[291])))
	LK = m.Env.PyDict_SetItem(m, aH, LI, LJ)
	a = m.M
	if LK < ti {
		gW = ti
		goto O
	}
	tk = 0
	tl = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[328])))
	LM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[313])))
	LN = m.Env.PyDict_SetItem(m, aH, LL, LM)
	a = m.M
	if LN < tk {
		gW = tk
		goto O
	}
	tm = 0
	tn = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[280])))
	LP = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[329])))
	LQ = m.Env.PyDict_SetItem(m, aH, LO, LP)
	a = m.M
	if LQ < tm {
		gW = tm
		goto O
	}
	gv = 0
	eV = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[247])))
	LS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[260])))
	LT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[187])))
	LU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[330])))
	cv = Fn9823(m, eV+876416, gv, LR, gv, LS, LT, LU)
	a = m.M
	if cv == gv {
		gW = gv
		goto O
	}
	LV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = aH
	eW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW + 1
	if eW == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
af:
	to = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = to
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	dL = Fn9827(m, cu, b+68, -2147483647, to)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tp {
		goto cZ
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tq
	if tq != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cZ:
	tr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < tr {
		goto c0
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ts
	if ts != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
c0:
	if dL == 0 {
		goto cY
	}
	tt = 0
	tu = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[187])))
	LX = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[247])))
	LY = m.Env.PyDict_SetItem(m, LW, LX, dL)
	a = m.M
	if !(tt <= LY) {
		l = 242
		n = tt
		o = dL
		goto d
	}
	tv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tv {
		goto c1
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tw
	if tw != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
c1:
	tx = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[258])))
	L0 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[260])))
	f = Fn9822(m, LZ, L0)
	a = m.M
	if f == 0 {
		d = 1
		c = b
		e = 252
		goto a
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L4 = m.G9
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[331])))
	tA = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[332])))
	if L3 != L4 {
		goto fr
	}
	L6 = m.Env.PyDict_SetItem(m, f, tA, tz)
	a = m.M
	tB = L6
fs:
	h0 = 0
	if h0 <= tB {
		goto ft
	}
	l = 253
	n = h0
	o = f
	goto d
fr:
	Ma = m.Env.PyObject_SetItem(m, f, tA, tz)
	a = m.M
	tB = Ma
	goto fs
ft:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		l = 255
		n = h0
		o = f
		goto d
	}
	tC = 0
	h1 = 255
	tD = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[333])))
	Mc = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[286])))
	Md = m.Env.PyDict_SetItem(m, aq, Mb, Mc)
	a = m.M
	if Md < tC {
		N = h1
		O = tC
		P = aq
		Q = f
		goto g
	}
	tE = 0
	tF = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[280])))
	Mf = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[281])))
	Mg = m.Env.PyDict_SetItem(m, aq, Me, Mf)
	a = m.M
	if Mg < tE {
		N = h1
		O = tE
		P = aq
		Q = f
		goto g
	}
	gw = 0
	eX = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[334])))
	Mi = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[260])))
	Mj = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[187])))
	Mk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[335])))
	aO = Fn9823(m, eX+876432, gw, Mh, gw, Mi, Mj, Mk)
	a = m.M
	if aO == gw {
		N = h1
		O = gw
		P = aq
		Q = f
		goto g
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = aq
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY + 1
	if eY == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY
	if eY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	Mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Mn = m.G9
	Mo = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[284])))
	if Mm != Mn {
		goto fu
	}
	Mp = m.Env.PyDict_SetItem(m, f, tG, aO)
	a = m.M
	tH = Mp
fv:
	tI = 0
	if tI <= tH {
		goto fw
	}
	bJ = 255
	bK = aO
	bL = tI
	bM = f
	goto w
fu:
	Mq = m.Env.PyObject_SetItem(m, f, tG, aO)
	a = m.M
	tH = Mq
	goto fv
fw:
	tJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < tJ {
		goto c2
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = tK
	if tK != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c2:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		l = 258
		n = 0
		o = f
		goto d
	}
	tL = 0
	h2 = 258
	tM = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[277])))
	Ms = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[212])))
	Mt = m.Env.PyDict_SetItem(m, aj, Mr, Ms)
	a = m.M
	if Mt < tL {
		wL = tL
		goto c3
	}
	tN = 0
	tO = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[279])))
	Mv = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[212])))
	Mw = m.Env.PyDict_SetItem(m, aj, Mu, Mv)
	a = m.M
	if Mw < tN {
		wL = tN
		goto c3
	}
	tP = 0
	tQ = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[280])))
	My = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[212])))
	Mz = m.Env.PyDict_SetItem(m, aj, Mx, My)
	a = m.M
	if Mz < tP {
		bG = h2
		bH = aj
		bI = tP
		goto x
	}
	gx = 0
	eZ = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[336])))
	MB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[260])))
	MC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[187])))
	MD = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[337])))
	aP = Fn9823(m, eZ+876448, gx, MA, gx, MB, MC, MD)
	a = m.M
	if aP == gx {
		bG = h2
		bH = aj
		bI = gx
		goto x
	}
	ME = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aj
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e0 + 1
	if e0 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e0
	if e0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	MF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	MG = m.G9
	MH = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[338])))
	if MF != MG {
		goto fx
	}
	MI = m.Env.PyDict_SetItem(m, f, tR, aP)
	a = m.M
	tS = MI
fy:
	tT = 0
	if tT <= tS {
		goto fz
	}
	N = 258
	O = tT
	P = aP
	Q = f
	goto g
c3:
	wM = 0
	ix = h2
	iy = aj
	iz = wM
	iA = wM
	iB = wL
	iC = f
	goto Y
x:
	gV = 0
	iD = bG
	iE = bH
	iF = gV
	iG = bI
	iH = gV
	iI = gV
	iJ = gV
	iK = f
	goto aE
fx:
	MJ = m.Env.PyObject_SetItem(m, f, tR, aP)
	a = m.M
	tS = MJ
	goto fy
fz:
	tU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tU {
		goto c4
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = tV
	if tV != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
c4:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		l = 262
		n = 0
		o = f
		goto d
	}
	tW = 0
	h3 = 262
	tX = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[339])))
	ML = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[340])))
	MM = m.Env.PyDict_SetItem(m, ar, MK, ML)
	a = m.M
	if MM < tW {
		N = h3
		O = tW
		P = ar
		Q = f
		goto g
	}
	tY = 0
	tZ = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[280])))
	MO = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[212])))
	MP = m.Env.PyDict_SetItem(m, ar, MN, MO)
	a = m.M
	if MP < tY {
		N = h3
		O = tY
		P = ar
		Q = f
		goto g
	}
	gy = 0
	e1 = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[341])))
	MR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[260])))
	MS = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[187])))
	MT = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[342])))
	aQ = Fn9823(m, e1+876464, gy, MQ, gy, MR, MS, MT)
	a = m.M
	if aQ == gy {
		N = h3
		O = gy
		P = ar
		Q = f
		goto g
	}
	MU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = ar
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2 + 1
	if e2 == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	MV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	MW = m.G9
	MX = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[343])))
	if MV != MW {
		goto fA
	}
	MY = m.Env.PyDict_SetItem(m, f, t0, aQ)
	a = m.M
	t1 = MY
fB:
	t2 = 0
	if t2 <= t1 {
		goto fC
	}
	bJ = 262
	bK = aQ
	bL = t2
	bM = f
	goto w
fA:
	MZ = m.Env.PyObject_SetItem(m, f, t0, aQ)
	a = m.M
	t1 = MZ
	goto fB
fC:
	t3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < t3 {
		goto c5
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = t4
	if t4 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
c5:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		l = 265
		n = 0
		o = f
		goto d
	}
	t5 = 0
	gz = 265
	t6 = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[344])))
	M1 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[340])))
	M2 = m.Env.PyDict_SetItem(m, af, M0, M1)
	a = m.M
	if M2 < t5 {
		bG = gz
		bH = af
		bI = t5
		goto x
	}
	t7 = 0
	t8 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[345])))
	M4 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[212])))
	M5 = m.Env.PyDict_SetItem(m, af, M3, M4)
	a = m.M
	if M5 < t7 {
		bG = gz
		bH = af
		bI = t7
		goto x
	}
	t9 = 0
	ua = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[280])))
	M7 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[281])))
	M8 = m.Env.PyDict_SetItem(m, af, M6, M7)
	a = m.M
	if M8 < t9 {
		bG = gz
		bH = af
		bI = t9
		goto x
	}
	gA = 0
	e3 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[346])))
	Na = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[260])))
	Nb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[187])))
	Nc = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[347])))
	aR = Fn9823(m, e3+876480, gA, M9, gA, Na, Nb, Nc)
	a = m.M
	if aR == gA {
		bG = gz
		bH = af
		bI = gA
		goto x
	}
	Nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = af
	e4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e4 + 1
	if e4 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e4
	if e4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	Ne = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Nf = m.G9
	Ng = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[348])))
	if Ne != Nf {
		goto fD
	}
	Nh = m.Env.PyDict_SetItem(m, f, ub, aR)
	a = m.M
	uc = Nh
fE:
	ud = 0
	if ud <= uc {
		goto fF
	}
	N = 265
	O = ud
	P = aR
	Q = f
	goto g
fD:
	Ni = m.Env.PyObject_SetItem(m, f, ub, aR)
	a = m.M
	uc = Ni
	goto fE
fF:
	ue = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ue {
		goto c6
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uf
	if uf != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c6:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		l = 268
		n = 0
		o = f
		goto d
	}
	ug = 0
	h4 = 268
	uh = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[349])))
	Nk = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[212])))
	Nl = m.Env.PyDict_SetItem(m, as, Nj, Nk)
	a = m.M
	if Nl < ug {
		N = h4
		O = ug
		P = as
		Q = f
		goto g
	}
	ui = 0
	uj = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[280])))
	Nn = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[313])))
	No = m.Env.PyDict_SetItem(m, as, Nm, Nn)
	a = m.M
	if No < ui {
		N = h4
		O = ui
		P = as
		Q = f
		goto g
	}
	gB = 0
	e5 = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[350])))
	Nq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[260])))
	Nr = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[187])))
	Ns = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[351])))
	aS = Fn9823(m, e5+876496, gB, Np, gB, Nq, Nr, Ns)
	a = m.M
	if aS == gB {
		N = h4
		O = gB
		P = as
		Q = f
		goto g
	}
	Nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = as
	e6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e6 + 1
	if e6 == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e6
	if e6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ak:
	Nu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Nv = m.G9
	Nw = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[352])))
	if Nu != Nv {
		goto fG
	}
	Nx = m.Env.PyDict_SetItem(m, f, uk, aS)
	a = m.M
	ul = Nx
fH:
	um = 0
	if um <= ul {
		goto fI
	}
	bJ = 268
	bK = aS
	bL = um
	bM = f
	goto w
fG:
	Ny = m.Env.PyObject_SetItem(m, f, uk, aS)
	a = m.M
	ul = Ny
	goto fH
fI:
	un = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < un {
		goto c7
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = uo
	if uo != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
c7:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		l = 271
		n = 0
		o = f
		goto d
	}
	up = 0
	uq = 271
	ur = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[280])))
	NA = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[353])))
	NB = m.Env.PyDict_SetItem(m, aT, Nz, NA)
	a = m.M
	if NB < up {
		bG = uq
		bH = aT
		bI = up
		goto x
	}
	gC = 0
	e7 = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[354])))
	ND = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[260])))
	NE = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[187])))
	NF = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[355])))
	aU = Fn9823(m, e7+876512, gC, NC, gC, ND, NE, NF)
	a = m.M
	if aU == gC {
		bG = uq
		bH = aT
		bI = gC
		goto x
	}
	NG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = aT
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8 + 1
	if e8 == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
al:
	NH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	NI = m.G9
	NJ = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[356])))
	if NH != NI {
		goto fJ
	}
	NK = m.Env.PyDict_SetItem(m, f, us, aU)
	a = m.M
	ut = NK
fK:
	uu = 0
	if uu <= ut {
		goto fL
	}
	N = 271
	O = uu
	P = aU
	Q = f
	goto g
fJ:
	NL = m.Env.PyObject_SetItem(m, f, us, aU)
	a = m.M
	ut = NL
	goto fK
fL:
	uv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uv {
		goto c8
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uw
	if uw != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c8:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		l = 274
		n = 0
		o = f
		goto d
	}
	ux = 0
	h5 = 274
	uy = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[357])))
	NN = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[212])))
	NO = m.Env.PyDict_SetItem(m, at, NM, NN)
	a = m.M
	if NO < ux {
		N = h5
		O = ux
		P = at
		Q = f
		goto g
	}
	uz = 0
	uA = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[280])))
	NQ = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[353])))
	NR = m.Env.PyDict_SetItem(m, at, NP, NQ)
	a = m.M
	if NR < uz {
		N = h5
		O = uz
		P = at
		Q = f
		goto g
	}
	gD = 0
	e9 = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[358])))
	NT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[260])))
	NU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[187])))
	NV = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[359])))
	aV = Fn9823(m, e9+876528, gD, NS, gD, NT, NU, NV)
	a = m.M
	if aV == gD {
		N = h5
		O = gD
		P = at
		Q = f
		goto g
	}
	NW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = at
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fa {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fa + 1
	if fa == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fa
	if fa != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	NX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	NY = m.G9
	NZ = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[360])))
	if NX != NY {
		goto fM
	}
	N0 = m.Env.PyDict_SetItem(m, f, uB, aV)
	a = m.M
	uC = N0
fN:
	uD = 0
	if uD <= uC {
		goto fO
	}
	bJ = 274
	bK = aV
	bL = uD
	bM = f
	goto w
fM:
	N1 = m.Env.PyObject_SetItem(m, f, uB, aV)
	a = m.M
	uC = N1
	goto fN
fO:
	uE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uE {
		goto c9
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uF
	if uF != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c9:
	uG = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[258])))
	N3 = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[190])))
	cw = Fn9825(m, N2, N3, f)
	a = m.M
	if cw == 0 {
		l = 252
		n = 0
		o = f
		goto d
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	uH = 0
	uI = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[187])))
	N6 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[258])))
	N7 = m.Env.PyDict_SetItem(m, N5, N6, cw)
	a = m.M
	if !(uH <= N7) {
		bJ = 252
		bK = cw
		bL = uH
		bM = f
		goto w
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < uJ {
		goto da
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = uK
	if uK != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
da:
	uL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < uL {
		goto db
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = uM
	if uM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
db:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = 1
		c = b
		e = 278
		goto a
	}
	uN = 0
	dM = 278
	uO = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[333])))
	N9 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[286])))
	Oa = m.Env.PyDict_SetItem(m, K, N8, N9)
	a = m.M
	if Oa < uN {
		B = dM
		C = K
		D = uN
		goto e
	}
	uP = 0
	uQ = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[307])))
	Oc = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[361])))
	Od = m.Env.PyDict_SetItem(m, K, Ob, Oc)
	a = m.M
	if Od < uP {
		B = dM
		C = K
		D = uP
		goto e
	}
	uR = 0
	uS = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[308])))
	Of = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[313])))
	Og = m.Env.PyDict_SetItem(m, K, Oe, Of)
	a = m.M
	if Og < uR {
		B = dM
		C = K
		D = uR
		goto e
	}
	uT = 0
	uU = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[362])))
	Oi = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[340])))
	Oj = m.Env.PyDict_SetItem(m, K, Oh, Oi)
	a = m.M
	if Oj < uT {
		B = dM
		C = K
		D = uT
		goto e
	}
	uV = 0
	uW = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[280])))
	Ol = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[281])))
	Om = m.Env.PyDict_SetItem(m, K, Ok, Ol)
	a = m.M
	if Om < uV {
		B = dM
		C = K
		D = uV
		goto e
	}
	gE = 0
	fb = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[363])))
	Oo = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[260])))
	Op = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[187])))
	Oq = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[364])))
	bw = Fn9823(m, fb+876544, gE, On, gE, Oo, Op, Oq)
	a = m.M
	if bw == gE {
		B = dM
		C = K
		D = gE
		goto e
	}
	Or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = K
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fc + 1
	if fc == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	uX = 0
	uY = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[187])))
	Ot = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[363])))
	Ou = m.Env.PyDict_SetItem(m, Os, Ot, bw)
	a = m.M
	if uX <= Ou {
		goto fP
	}
	Y = 278
	Z = bw
	aa = uX
	ab = 0
	goto j
e:
	fx = 0
	bN = g
	bO = b
	bP = B
	bQ = fx
	bR = fx
	bS = fx
	bT = fx
	bU = fx
	bV = C
	bW = D
	goto A
fP:
	uZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < uZ {
		goto dc
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = u0
	if u0 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
dc:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = 1
		c = b
		e = 366
		goto a
	}
	u1 = 0
	h6 = 366
	u2 = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[285])))
	Ow = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[325])))
	Ox = m.Env.PyDict_SetItem(m, au, Ov, Ow)
	a = m.M
	if Ox < u1 {
		gS = h6
		gT = au
		gU = u1
		goto P
	}
	u3 = 0
	u4 = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[280])))
	Oz = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[287])))
	OA = m.Env.PyDict_SetItem(m, au, Oy, Oz)
	a = m.M
	if OA < u3 {
		gS = h6
		gT = au
		gU = u3
		goto P
	}
	gF = 0
	fd = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[365])))
	OC = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[260])))
	OD = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[187])))
	OE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[366])))
	bx = Fn9823(m, fd+876560, gF, OB, gF, OC, OD, OE)
	a = m.M
	if bx == gF {
		gS = h6
		gT = au
		gU = gF
		goto P
	}
	OF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = au
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fe + 1
	if fe == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	u5 = 0
	u6 = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[187])))
	OH = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[365])))
	OI = m.Env.PyDict_SetItem(m, OG, OH, bx)
	a = m.M
	if u5 <= OI {
		goto fQ
	}
	l = 366
	n = u5
	o = bx
	goto d
P:
	wK = 0
	ic = gS
	id = gT
	ie = gU
	ig = wK
	ih = wK
	goto ae
fQ:
	u7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < u7 {
		goto dd
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = u8
	if u8 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dd:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		d = 1
		c = b
		e = 370
		goto a
	}
	u9 = 0
	gG = 370
	va = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[285])))
	OK = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[291])))
	OL = m.Env.PyDict_SetItem(m, ag, OJ, OK)
	a = m.M
	if OL < u9 {
		B = gG
		C = ag
		D = u9
		goto e
	}
	vb = 0
	vc = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[292])))
	ON = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[212])))
	OO = m.Env.PyDict_SetItem(m, ag, OM, ON)
	a = m.M
	if OO < vb {
		B = gG
		C = ag
		D = vb
		goto e
	}
	vd = 0
	ve = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[280])))
	OQ = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[293])))
	OR = m.Env.PyDict_SetItem(m, ag, OP, OQ)
	a = m.M
	if OR < vd {
		B = gG
		C = ag
		D = vd
		goto e
	}
	gH = 0
	ff = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[367])))
	OT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[260])))
	OU = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[187])))
	OV = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[368])))
	by = Fn9823(m, ff+876576, gH, OS, gH, OT, OU, OV)
	a = m.M
	if by == gH {
		B = gG
		C = ag
		D = gH
		goto e
	}
	OW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = ag
	fg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fg + 1
	if fg == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	vf = 0
	vg = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[187])))
	OY = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[367])))
	OZ = m.Env.PyDict_SetItem(m, OX, OY, by)
	a = m.M
	if !(vf <= OZ) {
		Y = 370
		Z = by
		aa = vf
		ab = 0
		goto j
	}
	vh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vh {
		goto de
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vi
	if vi != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
de:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		d = 1
		c = b
		e = 383
		goto a
	}
	vj = 0
	dN = 383
	vk = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[333])))
	O1 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[286])))
	O2 = m.Env.PyDict_SetItem(m, L, O0, O1)
	a = m.M
	if O2 < vj {
		gS = dN
		gT = L
		gU = vj
		goto P
	}
	vl = 0
	vm = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[307])))
	O4 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[369])))
	O5 = m.Env.PyDict_SetItem(m, L, O3, O4)
	a = m.M
	if O5 < vl {
		S = dN
		T = L
		U = vl
		goto i
	}
	vn = 0
	vo = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[362])))
	O7 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[370])))
	O8 = m.Env.PyDict_SetItem(m, L, O6, O7)
	a = m.M
	if O8 < vn {
		S = dN
		T = L
		U = vn
		goto i
	}
	vp = 0
	vq = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[280])))
	Pa = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[371])))
	Pb = m.Env.PyDict_SetItem(m, L, O9, Pa)
	a = m.M
	if Pb < vp {
		S = dN
		T = L
		U = vp
		goto i
	}
	gI = 0
	fh = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[248])))
	Pd = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[260])))
	Pe = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[187])))
	Pf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[372])))
	ah = Fn9823(m, fh+876592, gI, Pc, gI, Pd, Pe, Pf)
	a = m.M
	if ah == gI {
		S = dN
		T = L
		U = gI
		goto i
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	h7 = 0
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[373])))
	vr = m.Env.PyObject_CallObject(m, Pi, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = vr
	if vr != 0 {
		goto fR
	}
	vs = 0
	ix = dN
	iy = L
	iz = h7
	iA = vs
	iB = vs
	iC = ah
	goto Y
i:
	wJ = 0
	ic = S
	id = T
	ie = U
	ig = wJ
	ih = wJ
	goto ae
fR:
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[228])))
	vt = Fn9819(m, Pk)
	a = m.M
	if vt == 0 {
		bJ = 385
		bK = L
		bL = h7
		bM = ah
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = L
	Pl = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, uint32(Pl)+8)) = vt
	Pm = m.G2
	*(*int32)(unsafe.Add(a, uint32(ah)+72)) = Pm + 5416
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fi + 1
	if fi == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	h8 = 0
	vu = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[187])))
	Po = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[248])))
	Pp = m.Env.PyDict_SetItem(m, Pn, Po, ah)
	a = m.M
	if !(h8 <= Pp) {
		l = 383
		n = h8
		o = ah
		goto d
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < vv {
		goto df
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = vw
	if vw != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
df:
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[205])))
	bz = Fn9819(m, Pr)
	a = m.M
	if bz == 0 {
		d = 1
		c = b
		e = 422
		goto a
	}
	Ps = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[299])))
	Pt = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(Pt)+72))
	if vy == 0 {
		goto fS
	}
	Pu = m.T0[vy].(func(*base.Module, int32, int32) int32)(m, bz, vx)
	a = m.M
	cx = Pu
fT:
	if cx != 0 {
		goto fU
	}
	l = 422
	n = h8
	o = bz
	goto d
fS:
	Pv = m.Env.PyObject_GetAttr(m, bz, vx)
	a = m.M
	cx = Pv
	goto fT
fU:
	vz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < vz {
		goto dg
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = vA
	if vA != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dg:
	vB = 0
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[374])))
	Py = m.Env.PyObject_RichCompare(m, cx, Px, int32(5))
	a = m.M
	vC = Fn9828(m, Py)
	a = m.M
	if !(vB <= vC) {
		Y = 422
		Z = cx
		aa = vB
		ab = 0
		goto j
	}
	vD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vD {
		goto dh
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vE
	if vE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dh:
	j = m.Env.PyDict_New(m)
	a = m.M
	if vC == 0 {
		goto fV
	}
	if j != 0 {
		goto fW
	}
	d = 1
	c = b
	e = 424
	goto a
Q:
	fw = 0
	bN = g
	bO = b
	bP = 429
	bQ = fw
	bR = fw
	bS = fw
	bT = fw
	bU = fw
	bV = j
	bW = gR
	goto A
G:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av != 0 {
		goto fX
	}
	d = 1
	c = b
	e = 433
	goto a
di:
	m.Env.X_Py_Dealloc(m, vZ)
	a = m.M
	goto G
fV:
	if j != 0 {
		goto fY
	}
	d = 1
	c = b
	e = 429
	goto a
fW:
	vF = 0
	gJ = 424
	vG = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[375])))
	PA = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[376])))
	PB = m.Env.PyDict_SetItem(m, j, Pz, PA)
	a = m.M
	if PB < vF {
		S = gJ
		T = j
		U = vF
		goto i
	}
	vH = 0
	vI = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[377])))
	PD = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[340])))
	PE = m.Env.PyDict_SetItem(m, j, PC, PD)
	a = m.M
	if PE < vH {
		S = gJ
		T = j
		U = vH
		goto i
	}
	vJ = 0
	vK = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[280])))
	PG = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[313])))
	PH = m.Env.PyDict_SetItem(m, j, PF, PG)
	a = m.M
	if PH < vJ {
		S = gJ
		T = j
		U = vJ
		goto i
	}
	gK = 0
	fj = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[378])))
	PJ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[260])))
	PK = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[187])))
	PL = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[379])))
	bA = Fn9823(m, fj+876608, gK, PI, gK, PJ, PK, PL)
	a = m.M
	if bA == gK {
		S = gJ
		T = j
		U = gK
		goto i
	}
	PM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = j
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fk + 1
	if fk == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	vL = 0
	vM = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[187])))
	PO = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[378])))
	PP = m.Env.PyDict_SetItem(m, PN, PO, bA)
	a = m.M
	if !(vL <= PP) {
		l = 424
		n = vL
		o = bA
		goto d
	}
	vN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vN {
		goto G
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vO
	if vO == 0 {
		vZ = bA
		goto di
	}
	goto G
fY:
	vP = 0
	vQ = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[375])))
	PR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[376])))
	PS = m.Env.PyDict_SetItem(m, j, PQ, PR)
	a = m.M
	if PS < vP {
		gR = vP
		goto Q
	}
	vR = 0
	vS = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[377])))
	PU = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[340])))
	PV = m.Env.PyDict_SetItem(m, j, PT, PU)
	a = m.M
	if PV < vR {
		gR = vR
		goto Q
	}
	vT = 0
	vU = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[280])))
	PX = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[313])))
	PY = m.Env.PyDict_SetItem(m, j, PW, PX)
	a = m.M
	if PY < vT {
		gR = vT
		goto Q
	}
	gL = 0
	fl = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[378])))
	P0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[260])))
	P1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[187])))
	P2 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[380])))
	bB = Fn9823(m, fl+876624, gL, PZ, gL, P0, P1, P2)
	a = m.M
	if bB == gL {
		gR = gL
		goto Q
	}
	P3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = j
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fm + 1
	if fm == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fm
	if fm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	vV = 0
	vW = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[187])))
	P5 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[378])))
	P6 = m.Env.PyDict_SetItem(m, P4, P5, bB)
	a = m.M
	if !(vV <= P6) {
		Y = 429
		Z = bB
		aa = vV
		ab = 0
		goto j
	}
	vX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vX {
		goto G
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vY
	if vY != 0 {
		goto G
	}
	vZ = bB
	goto di
fX:
	v0 = 0
	h9 = 433
	v1 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[381])))
	P8 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[376])))
	P9 = m.Env.PyDict_SetItem(m, av, P7, P8)
	a = m.M
	if P9 < v0 {
		S = h9
		T = av
		U = v0
		goto i
	}
	v2 = 0
	v3 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[280])))
	Qb = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[281])))
	Qc = m.Env.PyDict_SetItem(m, av, Qa, Qb)
	a = m.M
	if Qc < v2 {
		S = h9
		T = av
		U = v2
		goto i
	}
	gM = 0
	fn = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[382])))
	Qe = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[260])))
	Qf = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[187])))
	Qg = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[383])))
	bC = Fn9823(m, fn+876640, gM, Qd, gM, Qe, Qf, Qg)
	a = m.M
	if bC == gM {
		S = h9
		T = av
		U = gM
		goto i
	}
	Qh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = av
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fo + 1
	if fo == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fo
	if fo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	v4 = 0
	v5 = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[187])))
	Qj = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[382])))
	Qk = m.Env.PyDict_SetItem(m, Qi, Qj, bC)
	a = m.M
	if !(v4 <= Qk) {
		l = 433
		n = v4
		o = bC
		goto d
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < v6 {
		goto dj
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = v7
	if v7 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dj:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = 1
		c = b
		e = 455
		goto a
	}
	v8 = 0
	fp = 455
	v9 = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[381])))
	Qm = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[376])))
	Qn = m.Env.PyDict_SetItem(m, R, Ql, Qm)
	a = m.M
	if Qn < v8 {
		B = fp
		C = R
		D = v8
		goto e
	}
	wa = 0
	wb = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[339])))
	Qp = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[340])))
	Qq = m.Env.PyDict_SetItem(m, R, Qo, Qp)
	a = m.M
	if Qq < wa {
		B = fp
		C = R
		D = wa
		goto e
	}
	wc = 0
	wd = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[328])))
	Qs = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[212])))
	Qt = m.Env.PyDict_SetItem(m, R, Qr, Qs)
	a = m.M
	if Qt < wc {
		B = fp
		C = R
		D = wc
		goto e
	}
	we = 0
	wf = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[280])))
	Qv = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[281])))
	Qw = m.Env.PyDict_SetItem(m, R, Qu, Qv)
	a = m.M
	if Qw < we {
		B = fp
		C = R
		D = we
		goto e
	}
	gN = 0
	fq = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[384])))
	Qy = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[260])))
	Qz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[187])))
	QA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[385])))
	bD = Fn9823(m, fq+876656, gN, Qx, gN, Qy, Qz, QA)
	a = m.M
	if bD == gN {
		B = fp
		C = R
		D = gN
		goto e
	}
	QB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = R
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fr + 1
	if fr == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	wg = 0
	wh = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[187])))
	QD = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[384])))
	QE = m.Env.PyDict_SetItem(m, QC, QD, bD)
	a = m.M
	if !(wg <= QE) {
		Y = 455
		Z = bD
		aa = wg
		ab = 0
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wi {
		goto dk
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wj
	if wj != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dk:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		d = 1
		c = b
		e = 468
		goto a
	}
	wk = 0
	ia = 468
	wl = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[311])))
	QG = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[369])))
	QH = m.Env.PyDict_SetItem(m, aw, QF, QG)
	a = m.M
	if QH < wk {
		S = ia
		T = aw
		U = wk
		goto i
	}
	wm = 0
	wn = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[280])))
	QJ = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[313])))
	QK = m.Env.PyDict_SetItem(m, aw, QI, QJ)
	a = m.M
	if QK < wm {
		S = ia
		T = aw
		U = wm
		goto i
	}
	gO = 0
	fs = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[249])))
	QM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[260])))
	QN = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[187])))
	QO = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[386])))
	bE = Fn9823(m, fs+876672, gO, QL, gO, QM, QN, QO)
	a = m.M
	if bE == gO {
		S = ia
		T = aw
		U = gO
		goto i
	}
	QP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
	if ft == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft
	if ft != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	wo = 0
	wp = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[187])))
	QR = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[249])))
	QS = m.Env.PyDict_SetItem(m, QQ, QR, bE)
	a = m.M
	if !(wo <= QS) {
		w7 = 468
		w8 = 0
		w9 = wo
		xa = bE
		goto es
	}
	wq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < wq {
		goto dl
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = wr
	if wr != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dl:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = 1
		c = b
		e = 497
		goto a
	}
	ws = 0
	gP = 497
	wt = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[333])))
	QU = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[286])))
	QV = m.Env.PyDict_SetItem(m, ai, QT, QU)
	a = m.M
	if QV < ws {
		B = gP
		C = ai
		D = ws
		goto e
	}
	wu = 0
	wv = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[307])))
	QX = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[361])))
	QY = m.Env.PyDict_SetItem(m, ai, QW, QX)
	a = m.M
	if QY < wu {
		B = gP
		C = ai
		D = wu
		goto e
	}
	ww = 0
	wx = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[280])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[287])))
	Q1 = m.Env.PyDict_SetItem(m, ai, QZ, Q0)
	a = m.M
	if Q1 < ww {
		B = gP
		C = ai
		D = ww
		goto e
	}
	gQ = 0
	fu = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[250])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[260])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[187])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[387])))
	bF = Fn9823(m, fu+876688, gQ, Q2, gQ, Q3, Q4, Q5)
	a = m.M
	if bF == gQ {
		B = gP
		C = ai
		D = gQ
		goto e
	}
	Q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = ai
	fv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv + 1
	if fv == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv
	if fv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	wy = 0
	wz = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[187])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[250])))
	Q9 = m.Env.PyDict_SetItem(m, Q7, Q8, bF)
	a = m.M
	if wy <= Q9 {
		goto fZ
	}
	wG = 497
	wH = bF
	wI = wy
f0:
	Y = wG
	Z = wH
	aa = 0
	ab = wI
	goto j
fZ:
	wA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wA {
		goto dm
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wB
	if wB != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dm:
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		goto f
	}
	wC = 0
	wD = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[187])))
	Rb = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[388])))
	Rc = m.Env.PyDict_SetItem(m, Ra, Rb, dO)
	a = m.M
	if !(wC <= Rc) {
		wG = 1
		wH = dO
		wI = wC
		goto f0
	}
	wE = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < wE {
		a0 = b
		goto v
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = wF
	if wF != 0 {
		a0 = b
		goto v
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	a0 = b
	goto v
dq:
	Rk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rk != 0 {
		a0 = c
		goto v
	}
	Rl = m.G1
	Rm = m.G3
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	m.Env.PyErr_SetString(m, Rn, Rl+23747)
	a = m.M
	a0 = c
	goto v
ds:
	yi = 0
	goto dt
}
